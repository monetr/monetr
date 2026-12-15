package commands

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/benbjohnson/clock"
	"github.com/getsentry/sentry-go"
	"github.com/labstack/echo/v5"
	"github.com/monetr/monetr/server/application"
	"github.com/monetr/monetr/server/billing"
	"github.com/monetr/monetr/server/build"
	"github.com/monetr/monetr/server/cache"
	"github.com/monetr/monetr/server/certs"
	"github.com/monetr/monetr/server/communication"
	"github.com/monetr/monetr/server/config"
	"github.com/monetr/monetr/server/controller"
	"github.com/monetr/monetr/server/database"
	"github.com/monetr/monetr/server/encryption"
	"github.com/monetr/monetr/server/icons"
	"github.com/monetr/monetr/server/internal/myownsanity"
	"github.com/monetr/monetr/server/internal/source"
	"github.com/monetr/monetr/server/jobs"
	"github.com/monetr/monetr/server/logging"
	"github.com/monetr/monetr/server/metrics"
	"github.com/monetr/monetr/server/models"
	"github.com/monetr/monetr/server/platypus"
	"github.com/monetr/monetr/server/powchallenge"
	"github.com/monetr/monetr/server/pubsub"
	"github.com/monetr/monetr/server/queue"
	"github.com/monetr/monetr/server/repository"
	"github.com/monetr/monetr/server/secrets"
	"github.com/monetr/monetr/server/security"
	"github.com/monetr/monetr/server/storage"
	"github.com/monetr/monetr/server/stripe_helper"
	"github.com/monetr/monetr/server/ui"
	"github.com/monetr/monetr/server/zoneinfo"
	"github.com/pkg/errors"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

func ServeCommand(parent *cobra.Command) {
	var arguments struct {
		MigrateDatabase      bool
		GenerateCertificates bool
		Port                 int
		InitEncryption       bool
	}

	command := &cobra.Command{
		Use:   "serve",
		Short: "Run the monetr HTTP server",
		// Bind here instead of at registration: viper keeps one flag per key, so
		// only the command actually running may own PostgreSQL.Migrate.
		PreRunE: func(cmd *cobra.Command, _ []string) error {
			return viper.BindPFlag("PostgreSQL.Migrate", cmd.Flags().Lookup("migrate"))
		},
		RunE: func(cmd *cobra.Command, _ []string) error {
			clock := clock.New()
			configuration := config.LoadConfiguration()

			log := logging.NewLoggerWithConfig(configuration.Logging)
			if configFileName := configuration.GetConfigFileName(); configFileName != "" {
				log.Info("config file loaded", "config", configFileName)
			}

			if configuration.Email.Enabled && len(configuration.Email.BlockedDomains) > 0 {
				log.Info("blocked email domains loaded", "count", len(configuration.Email.BlockedDomains))
			}

			// Icon indexes are built lazily so that other commands don't pay for
			// them. Start building them now in the background so it overlaps with the
			// rest of the server setup instead of landing on the first request.
			go func() {
				start := time.Now()
				icons.Load()
				log.Debug(
					"icon indexes loaded",
					"indexes", icons.GetIconIndexes(),
					"duration", time.Since(start),
				)
			}()

			// As soon as we load the config try to validate it. In the future, other
			// validation functions can be added here in order to prevent
			// misconfiguration. This is done AFTER the logger is loaded so that if
			// there are validation functions in the future that require a logger in
			// order to present warnings then that can be done at the configuration
			// code level.
			if err := myownsanity.FirstError(
				configuration.LunchFlow.ValidateConfig(),
				configuration.Server.ValidateConfig(),
				configuration.SimpleFin.ValidateConfig(),
			); err != nil {
				return errors.Wrap(err, "there are configuration problems")
			}

			// Proof of work relies on the browser's Web Crypto API, which is only
			// available in a secure context (HTTPS, or a localhost address). If proof
			// of work is enabled but monetr is served over plain http on a non
			// localhost origin then clients cannot solve challenges and all auth will
			// fail, so warn loudly.
			if configuration.ProofOfWork.Enabled {
				baseURL := configuration.Server.GetBaseURL()
				host := baseURL.Hostname()
				// Only HTTPS and loopback (127.0.0.0/8, ::1) plus the localhost names
				// are secure contexts. A LAN/private IP over http (10.x, 192.168.x,
				// and so on) is NOT, so do not treat those as safe.
				secureContext := baseURL.Scheme == "https" ||
					host == "localhost" ||
					strings.HasSuffix(host, ".localhost") ||
					strings.HasPrefix(host, "127.") ||
					host == "::1"
				if !secureContext {
					log.Warn(
						"proof of work is enabled but the external URL is not a secure context; browsers only expose the Web Crypto API over HTTPS or on localhost, so clients will not be able to solve challenges and authentication will fail. Serve monetr over HTTPS or disable proof of work.",
						"externalUrl", baseURL.String(),
					)
				}
			}

			// Load any timezone aliases from the host operating system.
			zoneinfo.LoadAliasesFromHost(cmd.Context(), log)
			privateKey, err := loadCertificates(
				configuration,
				log,
				arguments.GenerateCertificates,
			)
			if err != nil {
				log.Error("failed to load ed25519 public and private key", "err", err)
				return err
			}

			clientTokens, err := security.NewPasetoClientTokens(
				log,
				clock,
				configuration.Server.GetBaseURL().String(),
				privateKey,
			)
			if err != nil {
				log.Error("failed to init paseto client tokens interface", "err", err)
				return err
			}

			if configuration.Plaid.WebhooksEnabled {
				log.Log(cmd.Context(), logging.LevelTrace, "plaid webhooks are enabled", "domain", configuration.Plaid.WebhooksDomain)
			}

			stats := metrics.NewStats()
			stats.Listen(fmt.Sprintf(":%d", configuration.Server.StatsPort))
			defer stats.Close()

			if configuration.Sentry.Enabled {
				log.Debug("sentry is enabled, setting up")
				hostname, err := os.Hostname()
				if err != nil {
					log.Warn("failed to get hostname for sentry", "err", err)
				}

				err = sentry.Init(sentry.ClientOptions{
					Dsn:              configuration.Sentry.DSN,
					Debug:            false,
					AttachStacktrace: true,
					ServerName:       hostname,
					Dist:             build.Revision,
					Release:          "v" + strings.TrimPrefix(build.Release, "v"),
					Environment:      configuration.Environment,
					SampleRate:       configuration.Sentry.SampleRate,
					EnableTracing:    configuration.Sentry.TraceSampleRate > 0,
					TracesSampleRate: configuration.Sentry.TraceSampleRate,
					Integrations: func(i []sentry.Integration) []sentry.Integration {
						// Add our own contextify frames integration
						return append(i, new(source.ContextifyFramesIntegration))
					},
					BeforeSend: func(event *sentry.Event, _ *sentry.EventHint) *sentry.Event {
						// Make sure user authentication doesn't make its way into sentry.
						if event.Request != nil {
							event.Request.Cookies = ""
							if event.Request.Headers != nil {
								delete(event.Request.Headers, "Authorization")
								delete(event.Request.Headers, "Cookie")
								delete(event.Request.Headers, "Cookies")
								delete(event.Request.Headers, "M-Token")
								delete(event.Request.Headers, "Plaid-Verification")
								delete(event.Request.Headers, "Stripe-Signature")
							}
						}

						return event
					},
				})
				if err != nil {
					log.Error("failed to init sentry", "err", err)
				}

				sentry.ConfigureScope(func(scope *sentry.Scope) {
					scope.AddEventProcessor(func(event *sentry.Event, _ *sentry.EventHint) *sentry.Event {
						if event.Request != nil {
							event.Request.Cookies = ""
							if event.Request.Headers != nil {
								delete(event.Request.Headers, "Authorization")
								delete(event.Request.Headers, "Cookie")
								delete(event.Request.Headers, "Cookies")
								delete(event.Request.Headers, "M-Token")
								delete(event.Request.Headers, "Plaid-Verification")
								delete(event.Request.Headers, "Stripe-Signature")
							}
						}
						return event
					})
				})

				defer sentry.Flush(10 * time.Second)
			}

			db, err := database.GetDatabase(log, configuration)
			if err != nil {
				log.Error("failed to setup database connection", "err", err)
				return err
			}
			defer db.Close()

			// These read their values when prometheus scrapes us, so they only need
			// to be registered once here.
			prometheus.MustRegister(
				collectors.NewDBStatsCollector(db.DB, metrics.Namespace),
				// Note, redis/valkey used to register their collector here, but the new
				// code registers it in the client wrapper itself
			)

			// Set once serve writes a secretbox key file during setup, so it can be
			// removed if setup fails.
			var keyFile string
			keyring, err := encryption.Start(
				cmd.Context(),
				log,
				clock,
				configuration,
				db,
				encryption.Bootstrap{
					Initialize: arguments.InitEncryption,
					DeliverSecret: func(ctx context.Context, secret string) error {
						switch models.RootKeyKind(configuration.Encryption.Kind) {
						case models.RootKeyKindSecretBox:
							path := configuration.Encryption.Secretbox.Path
							if path == nil || *path == "" {
								return errors.New("cannot initialize encryption with secretbox path unset and no KMS configured, see https://monetr.app/documentation/configure/encryption")
							}

							if err := encryption.WriteSecretboxKeyFile(
								*path,
								secret,
							); err != nil {
								return errors.Wrapf(err, "failed to write secretbox key to path: %q", *path)
							}
							keyFile = *path
							log.InfoContext(
								ctx,
								"encryption initialized and secret has been written to disk",
								"path", *path,
							)
						case models.RootKeyKindAWS, models.RootKeyKindOpenBao:
							// In this we don't write the secret at all, there is a way to
							// recover it using the kms at a later time.
							// Run `monetr encryption show-secret` to recover the secret if
							// you initialized via a KMS
						default:
							return errors.Errorf("invalid encryption kind: %+v", configuration.Encryption.Kind)
						}

						return nil
					},
				},
			)
			switch {
			case errors.Is(err, encryption.ErrEncryptionNotInitialized):
				// Not set up yet is fine for now, everything keeps using the secrets
				// table and the controller sees a nil keyring. This becomes a hard
				// error once encryption is required. Anything else, like a missing or
				// wrong key when encryption is already set up, still fails below.
				log.WarnContext(
					cmd.Context(),
					strings.Join([]string{
						"encryption is not configured, monetr will require it in a future",
						"update and will not start without it. Start monetr with",
						"--init-encryption and encryption.secretbox.path set to have a",
						"secretbox key generated and written there, or run monetr",
						"encryption init and configure the secretbox key it generates",
					}, " "),
					"kind", configuration.Encryption.Kind,
					"documentation", "https://monetr.app/documentation/guides/setup-encryption",
				)
			case err != nil:
				// Setup failing means nothing was committed, so the key file written
				// for it doesn't belong to any keys. Remove it, otherwise the next
				// start refuses to overwrite it and can never set up encryption.
				if keyFile != "" && errors.Is(err, encryption.ErrEncryptionSetupFailed) {
					if err := os.Remove(keyFile); err != nil {
						log.Error("failed to remove secretbox key file after encryption setup failed", "path", keyFile, "err", err)
					}
				}
				return errors.Wrap(err, "failed to start encryption")
			}
			if keyring != nil {
				defer func() {
					if err := keyring.Close(context.Background()); err != nil {
						log.Error("failed to close encryption keyring gracefully", "err", err)
					}
				}()
			}

			dataCache, err := cache.GetCache(
				cmd.Context(),
				log,
				clock,
				configuration,
			)
			if err != nil {
				log.Error("failed to create cache", "err", err)
				return err
			}
			defer dataCache.Close()

			fileStorage, err := storage.GetStorage(log, configuration)
			if err != nil {
				log.Error("could not setup file storage", "err", err)
				return err
			}

			var pubSub pubsub.PublishSubscribe
			{ // At the moment only postgresql publish and subscribe is supported.
				pubSub = pubsub.NewPostgresPubSub(log, db)
			}

			var accountsRepo repository.AccountsRepository
			{ // Create the accounts repository that will be used by many things.
				accountsRepo = repository.NewAccountRepository(
					log,
					dataCache,
					db,
				)
			}

			var stripe stripe_helper.Stripe
			var bill billing.Billing
			if configuration.Stripe.IsBillingEnabled() {
				log.Debug("stripe is enabled, creating client")
				stripe = stripe_helper.NewStripeHelperWithCache(
					log,
					configuration.Stripe.APIKey,
					dataCache,
				)

				bill = billing.NewBilling(
					log,
					clock,
					configuration,
					accountsRepo,
					stripe,
					pubSub,
				)
			}

			kms, err := secrets.GetKMS(log, configuration)
			if err != nil {
				log.Error("failed to initialize KMS", "err", err)
				return err
			}

			var plaidClient *platypus.Plaid
			if configuration.Plaid.Enabled {
				log.Debug("plaid is enabled and will be setup")
				if configuration.Plaid.WebhooksEnabled {
					log.Debug(fmt.Sprintf("plaid webhooks are enabled and will be sent to: %s", configuration.Plaid.WebhooksDomain))
				}
				plaidClient = platypus.NewPlaid(log, clock, kms, db, configuration.Plaid)
			}

			plaidInstitutions := platypus.NewPlaidInstitutionWrapper(
				log,
				plaidClient,
				dataCache,
			)

			plaidWebhooks := platypus.NewInMemoryWebhookVerification(
				log,
				plaidClient,
				1*time.Hour,
			)

			// Derive the proof of work HMAC secret from our existing ED25519 seed
			// using HKDF. This way we do not have to introduce and manage a brand
			// new secret just for proof of work, and because HKDF is one way the
			// derived secret cannot be used to work backwards to the signing key.
			// That keeps the PASETO token signing and the proof of work HMAC
			// cryptographically independent even though they share a root. We build
			// the challenger unconditionally, when proof of work is disabled it just
			// never gets called.
			powSecret := powchallenge.DeriveSecret(privateKey.Seed())
			challenger := powchallenge.NewChallenger(
				log,
				dataCache,
				clock,
				powSecret,
				configuration.ProofOfWork.Difficulty,
				configuration.ProofOfWork.Lifetime,
			)

			var email communication.EmailCommunication
			if configuration.Email.Enabled {
				email = communication.NewEmailCommunication(log, configuration)
			}

			var jobQueue queue.Processor
			{ // Setup the new job queue
				jobQueue = queue.NewPostgresQueue(
					context.Background(),
					clock,
					log,
					configuration,
					db,
					pubSub,
					plaidClient,
					kms,
					fileStorage,
					bill,
					email,
					keyring,
				)
				if err := jobs.RegisterJobs(
					cmd.Context(),
					configuration,
					jobQueue,
				); err != nil {
					log.Error("failed to register jobs", "err", err)
					return err
				}
				if err = jobQueue.Start(); err != nil {
					log.Error("failed to start job queue processor", "err", err)
					return err
				}
				defer func() {
					if err := jobQueue.Close(); err != nil {
						log.Error("failed to close job queue processor gracefully", "err", err)
					}
				}()
			}

			applicationControllers := []application.Controller{
				&controller.Controller{
					Accounts:                 accountsRepo,
					Billing:                  bill,
					Cache:                    dataCache,
					Challenger:               challenger,
					ClientTokens:             clientTokens,
					Clock:                    clock,
					Configuration:            configuration,
					DB:                       db,
					Email:                    email,
					Encryption:               keyring,
					FileStorage:              fileStorage,
					KMS:                      kms,
					Log:                      log,
					Plaid:                    plaidClient,
					PlaidInstitutions:        plaidInstitutions,
					PlaidWebhookVerification: plaidWebhooks,
					PubSub:                   pubSub,
					Queue:                    jobQueue,
					Stripe:                   stripe,
				},
				ui.NewUIController(log, configuration),
			}

			// Create the actual application for echo to run.
			app := application.NewApp(configuration, applicationControllers...)

			protocol := "http"
			if configuration.Server.TLSCertificate != "" && configuration.Server.TLSKey != "" {
				protocol = "https"
			}
			listenAddress := net.JoinHostPort(
				configuration.Server.ListenAddress,
				strconv.Itoa(configuration.Server.ListenPort),
			)
			// echo v5 no longer exposes Start/Shutdown on the app itself, the
			// server lifecycle now lives on a StartConfig. It does its own
			// graceful shutdown once the context we hand it is canceled, which
			// signal.NotifyContext does for us on the same signals we used to
			// watch by hand.
			serverCtx, stop := signal.NotifyContext(
				context.Background(),
				os.Interrupt,
				syscall.SIGTERM,
				syscall.SIGQUIT,
			)
			defer stop()

			start := echo.StartConfig{
				Address:         listenAddress,
				HideBanner:      true,
				HidePort:        true,
				GracefulTimeout: 10 * time.Second,
				OnShutdownError: func(err error) {
					log.Error("failed to gracefully shutdown the server", "err", err)
				},
				// BeforeServeFunc runs after echo sets its own defaults, so our
				// slowloris timeouts win. This replaces the old app.Server
				// assignments.
				BeforeServeFunc: func(server *http.Server) error {
					application.ConfigureServer(server)
					return nil
				},
			}

			if configuration.Server.TLSCertificate != "" && configuration.Server.TLSKey != "" {
				log.Info("server will start a TLS listener")
				if configuration.Server.TLSClientCertificateAuthority != "" {
					log.Info("server will require client certificates signed by the configured certificate authority")
				}
				certificates, err := certs.NewFileSource(log, certs.Options{
					CertificatePath:   configuration.Server.TLSCertificate,
					KeyPath:           configuration.Server.TLSKey,
					CACertificatePath: configuration.Server.TLSClientCertificateAuthority,
				})
				if err != nil {
					log.Error("failed to load TLS certificates", "err", err)
					return errors.Wrap(err, "failed to load TLS certificates")
				}
				// The certificates are watched while the server is running, new
				// connections will pick up rotated certificates without restarting the
				// listener.
				certificates.Start()
				defer certificates.Stop()

				// Echo wraps its listener in TLS whenever a TLS config is provided, so
				// Start is used instead of StartTLS. StartTLS only reads the
				// certificate once.
				start.TLSConfig = certificates.ServerConfig()
			}

			serverErr := make(chan error, 1)
			go func() {
				err := start.Start(serverCtx, app)
				if err != nil && err != http.ErrServerClosed {
					log.Error("failed to start the server", "err", err)
				}
				serverErr <- err
			}()

			log.Info(
				"monetr is running",
				"listenAddress", fmt.Sprintf("%s://%s", protocol, listenAddress),
				"externalAddress", configuration.Server.GetBaseURL().String(),
			)

			// Block until we receive a shutdown signal, then wait for echo to
			// drain in flight requests (it does this itself once serverCtx is
			// canceled) before we actually return. If the server exits on its own
			// first, like when it can't bind the listen address, there is nothing
			// left to serve so return the error instead of waiting on a signal.
			select {
			case err := <-serverErr:
				if err != nil && !errors.Is(err, http.ErrServerClosed) {
					return errors.Wrap(err, "http server exited unexpectedly")
				}
				log.Warn("http server stopped without a shutdown signal")
				return nil
			case <-serverCtx.Done():
			}
			log.Info("shutting down")
			<-serverErr
			log.Info("http server shutdown complete")

			return nil
		},
	}

	command.PersistentFlags().BoolVarP(&arguments.MigrateDatabase, "migrate", "m", false, "Automatically run database migrations on startup. Defaults to: false")
	command.PersistentFlags().BoolVarP(&arguments.GenerateCertificates, "generate-certificates", "g", false, "Generate certificates for authentication if they do not already exist. Defaults to: false")
	command.PersistentFlags().IntVarP(&arguments.Port, "port", "p", 0, "Specify a port to serve HTTP traffic on for monetr.")
	command.PersistentFlags().BoolVar(&arguments.InitEncryption, "init-encryption", false, "Set up encryption on startup if it hasn't been set up yet. The generated secret is written to the configured encryption.secretbox.path, which must be defined, and which must not already exist. Defaults to: false")

	parent.AddCommand(command)
}
