package commands

import (
	"context"
	"fmt"
	"os"

	"github.com/benbjohnson/clock"
	"github.com/monetr/monetr/server/config"
	"github.com/monetr/monetr/server/database"
	"github.com/monetr/monetr/server/encryption"
	"github.com/monetr/monetr/server/logging"
	"github.com/monetr/monetr/server/models"
	"github.com/pkg/errors"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

func encryptionInit(parent *cobra.Command) {
	var arguments struct {
		MigrateDatabase bool
		SecretFile      string
		PrintSecret     bool
	}

	command := &cobra.Command{
		Use:   "init",
		Short: "Initializes monetr's secret key, root key, and key encryption key.",
		// Bind here instead of at registration: viper keeps one flag per key, so
		// only the command actually running may own PostgreSQL.Migrate.
		PreRunE: func(cmd *cobra.Command, _ []string) error {
			return viper.BindPFlag("PostgreSQL.Migrate", cmd.Flags().Lookup("migrate"))
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			clock := clock.New()
			configuration := config.LoadConfiguration()
			log := logging.NewLoggerWithConfig(configuration.Logging)

			// Check before touching the database. With a KMS the secret can be
			// recovered later through the KMS, so discarding it is fine. With
			// secretbox the secret is the only way to unseal, so it has to go
			// somewhere.
			switch models.RootKeyKind(configuration.Encryption.Kind) {
			case models.RootKeyKindSecretBox:
				if arguments.SecretFile == "" && !arguments.PrintSecret {
					return errors.New("encryption kind is secretbox, so --secret-file or --print-secret is required, otherwise the generated secret would be lost")
				}
			case models.RootKeyKindAWS, models.RootKeyKindOpenBao:
			default:
				return errors.Errorf("unknown encryption kind %q, must be secretbox, aws, or openbao", configuration.Encryption.Kind)
			}

			db, err := database.GetDatabase(log, configuration)
			if err != nil {
				log.Error("failed to setup database connection", "err", err)
				return err
			}
			defer db.Close()

			// If this is empty then the file already exists or basically it wasnt
			// created by the code below. So we'd only want to delete it if we
			// actually did something in the init function here.
			var keyFile string
			err = encryption.Initialize(
				cmd.Context(),
				log,
				clock,
				configuration.Encryption,
				db,
				func(ctx context.Context, secret string) error {
					if arguments.SecretFile != "" {
						if err := encryption.WriteSecretboxKeyFile(
							arguments.SecretFile,
							secret,
						); err != nil {
							return errors.Wrapf(err, "failed to write secretbox key to path: %q", arguments.SecretFile)
						}
						keyFile = arguments.SecretFile
						log.InfoContext(
							ctx,
							"secretbox key has been written to disk",
							"path", arguments.SecretFile,
						)
					}

					if arguments.PrintSecret {
						// Logs go to stderr, so stdout only ever has the key on it and can
						// be redirected or piped. If this write fails setup is rolled back,
						// so the key is never committed without being delivered.
						if _, err := fmt.Fprintln(cmd.OutOrStdout(), secret); err != nil {
							return errors.Wrap(err, "failed to print secretbox key")
						}
					}

					return nil
				},
			)
			// Initialize only fails when nothing was committed, so a key file written
			// during it doesn't belong to any keys. Remove it so init can be retried.
			if err != nil && keyFile != "" {
				if err := os.Remove(keyFile); err != nil {
					log.Error("failed to remove secretbox key file after encryption setup failed", "path", keyFile, "err", err)
				}
			}
			return err
		},
	}

	command.PersistentFlags().BoolVarP(&arguments.MigrateDatabase, "migrate", "m", false, "Automatically run database migrations on startup. Defaults to: false")
	command.PersistentFlags().BoolVarP(&arguments.PrintSecret, "print-secret", "p", false, "Prints the generated secret to stdout, it is what monetr uses to unseal its encrypted data. Store the secret safely. Defaults to: false")
	command.PersistentFlags().StringVarP(&arguments.SecretFile, "secret-file", "f", "", "Write the generated secret to the specified file on the disk, this file must not already exist.")

	parent.AddCommand(command)
}
