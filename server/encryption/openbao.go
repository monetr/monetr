package encryption

import (
	"context"
	"encoding/base64"
	"fmt"
	"log/slog"
	"math"
	"net/http"
	"net/url"
	"os"
	"sync"
	"sync/atomic"
	"time"

	"github.com/monetr/monetr/server/certs"
	"github.com/monetr/monetr/server/config"
	"github.com/monetr/monetr/server/crumbs"
	"github.com/monetr/monetr/server/logging"
	"github.com/monetr/monetr/server/models"
	"github.com/monetr/monetr/server/round"
	openbao "github.com/openbao/openbao/api/v2"
	"github.com/pkg/errors"
)

type openBaoWrapper struct {
	log   *slog.Logger
	bao   *OpenBaoTransit
	keyId string
}

func newOpenBaoWrapper(
	ctx context.Context,
	log *slog.Logger,
	config config.OpenBaoTransit,
) (*openBaoWrapper, error) {
	// Without a key the transit path is just transit/encrypt/, which OpenBao
	// answers with an unhelpful 404.
	if config.KeyID == "" {
		return nil, errors.New("encryption.openbao.keyID is required")
	}

	client, err := NewOpenBaoTransit(ctx, log, config)
	if err != nil {
		return nil, err
	}

	return &openBaoWrapper{
		log:   log,
		bao:   client,
		keyId: config.KeyID,
	}, nil
}

func (o *openBaoWrapper) Close(ctx context.Context) error {
	return o.bao.Close(ctx)
}

func (o *openBaoWrapper) Kind() models.RootKeyKind {
	return models.RootKeyKindOpenBao
}

func (o *openBaoWrapper) Matches(w models.RootKeyWrapper) bool {
	return w.Kind == models.RootKeyKindOpenBao && w.Reference == o.keyId
}

func (o *openBaoWrapper) Wrap(
	ctx context.Context,
	rootKey, aad []byte,
) (models.RootKeyWrapper, error) {
	span := crumbs.StartFnTrace(ctx)
	defer span.Finish()

	result, err := o.bao.Write(
		span.Context(),
		fmt.Sprintf("transit/encrypt/%s", o.keyId),
		map[string]any{
			"plaintext":       base64.StdEncoding.EncodeToString(rootKey),
			"associated_data": base64.StdEncoding.EncodeToString(aad),
		},
	)
	if err != nil {
		o.log.ErrorContext(
			span.Context(),
			"failed to wrap root key using openbao",
			"keyId", o.keyId,
			"err", err,
		)
		return models.RootKeyWrapper{}, errors.Wrap(err, "openbao failed to wrap root key")
	}

	wrapped := result.Data["ciphertext"].(string)
	return models.RootKeyWrapper{
		Kind:      models.RootKeyKindOpenBao,
		Reference: o.keyId,
		Data:      models.EncryptionEncoding.EncodeToString([]byte(wrapped)),
	}, nil
}

func (o *openBaoWrapper) Unwrap(
	ctx context.Context,
	wrapper models.RootKeyWrapper,
	aad []byte,
) ([]byte, error) {
	span := crumbs.StartFnTrace(ctx)
	defer span.Finish()

	blob, err := models.EncryptionEncoding.DecodeString(wrapper.Data)
	if err != nil {
		return nil, errors.Wrap(err, "KMS wrapper is not valid base32")
	}
	o.log.DebugContext(
		span.Context(),
		"unwrapping root key using openbao",
		"keyId", wrapper.Reference,
	)

	result, err := o.bao.Write(
		span.Context(),
		// When we decrypt data we don't use the key ID from the config, we use the
		// key ID from the wrapper because then if the key ID changes over time we
		// still properly decrypt old values. This would mean that the operator
		// changed the config at some point tho, not that openbao automatically
		// rotated something.
		fmt.Sprintf("transit/decrypt/%s", wrapper.Reference),
		map[string]any{
			// I don't think this needs to be base64 encoded since it is the value
			// that came FROM openbao in the wrap stage.
			"ciphertext": string(blob),
			// associated_data should be the exact same as what was provided when we
			// encrypted it.
			// https://openbao.org/docs/api/secret/transit/#decrypt-data
			"associated_data": base64.StdEncoding.EncodeToString(aad),
		},
	)
	if err != nil {
		o.log.ErrorContext(
			span.Context(),
			"failed to unwrap root key using openbao",
			"keyId", wrapper.Reference,
			"err", err,
		)
		return nil, errors.Wrap(err, "KMS failed to unwrap root key")
	}

	value, err := base64.StdEncoding.DecodeString(result.Data["plaintext"].(string))
	if err != nil {
		return nil, errors.Wrap(err, "failed to decode decrypted root key")
	}

	return value, nil
}

type OpenBaoTransit struct {
	tokenTTL        sync.Once
	tokenSync       sync.RWMutex
	tokenExpiration int64
	tokenCloser     chan chan error
	host            string
	config          config.OpenBaoTransit
	log             *slog.Logger
	client          *openbao.Client
	usingCustomTLS  bool
	certificates    certs.Source
}

func NewOpenBaoTransit(
	ctx context.Context,
	log *slog.Logger,
	config config.OpenBaoTransit,
) (*OpenBaoTransit, error) {
	host, err := url.Parse(config.Endpoint)
	if err != nil {
		log.ErrorContext(
			ctx, "failed to parse openbao URL",
			"url", config.Endpoint,
			"err", err,
		)
		return nil, errors.Wrap(err, "failed to parse openbao URL")
	}

	usingCustomTLS := config.TLSCAPath != "" ||
		config.TLSCertificatePath != "" ||
		config.TLSKeyPath != "" ||
		config.InsecureSkipVerify
	helper := &OpenBaoTransit{
		host:           host.Hostname(),
		config:         config,
		log:            log,
		client:         nil,
		usingCustomTLS: usingCustomTLS,
	}

	transport := &http.Transport{
		IdleConnTimeout: config.IdleConnTimeout,
	}
	trip := round.NewObservabilityRoundTripper(
		transport,
		func(
			ctx context.Context,
			request *http.Request,
			_ *http.Response,
			err error,
			_ time.Duration,
		) {
			logEntry := log.With(slog.Group(
				"openbao",
				"method", request.Method,
				"url", request.URL.String(),
			))
			if err != nil {
				logEntry = logEntry.With("err", err)
			}
			logEntry.Log(ctx, logging.LevelTrace, "making request to openbao API")
		},
	)

	openbaoConfig := &openbao.Config{
		Address: config.Endpoint,
		HttpClient: &http.Client{
			Transport: trip,
			Timeout:   config.Timeout,
		},
		MaxRetries:       3,
		Timeout:          config.Timeout,
		Error:            nil,
		Backoff:          nil,
		CheckRetry:       nil,
		Limiter:          nil,
		OutputCurlString: false,
		SRVLookup:        false,
	}

	// If any TLS settings are specified then we need our own TLS config. Without
	// a CA the system pool is still used to verify the server. We need to watch
	// the certificate files to see if they change at all.
	if helper.usingCustomTLS {
		helper.certificates, err = certs.NewFileSource(log, certs.Options{
			CACertificatePath:  config.TLSCAPath,
			CertificatePath:    config.TLSCertificatePath,
			KeyPath:            config.TLSKeyPath,
			ServerName:         helper.host,
			InsecureSkipVerify: config.InsecureSkipVerify,
		})
		if err != nil {
			log.ErrorContext(ctx, "failed to configure TLS", "err", err)
			return nil, errors.Wrap(err, "failed to configure TLS")
		}
		if err := helper.certificates.Start(); err != nil {
			return nil, err
		}
		// Set the TLS config on the inner transport so requests still go through
		// the observability round tripper.
		transport.TLSClientConfig = helper.certificates.ClientConfig()
	}

	helper.client, err = openbao.NewClient(openbaoConfig)
	if err != nil {
		log.ErrorContext(ctx, "failed to create openbao client", "err", err)
		return nil, errors.Wrap(err, "failed to create openbao client")
	}

	if err = helper.authenticate(ctx); err != nil {
		return nil, err
	}

	// Start the authentication worker.
	helper.authenticationWorker()

	return helper, nil
}

func (o *OpenBaoTransit) authenticationWorker() {
	o.tokenTTL.Do(func() {
		log := o.log
		if atomic.LoadInt64(&o.tokenExpiration) == math.MaxInt64 {
			log.Info("openbao token will never expire, background token refresher will not be started")
			return
		}

		// Made before the goroutine starts so a Close right after construction
		// always finds it and can stop the worker.
		o.tokenCloser = make(chan chan error, 1)
		go func() {
			log.Debug("openbao token refresh worker has started, tokens will be refreshed before they expire")

			// Check to see if the token is going to expire every minute
			frequency := 30 * time.Second
			ticker := time.NewTicker(frequency)
			for {
				select {
				case <-ticker.C:
					// If the token will expire before we check it next, then refresh the token.
					if atomic.LoadInt64(&o.tokenExpiration) < time.Now().Add(frequency).Unix() {
						log.Debug("token will expire before the next check, refreshing token")
						err := func() error {
							ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
							defer cancel()
							return o.authenticate(ctx)
						}()
						if err != nil {
							log.Error(
								"failed to refresh openbao token",
								"err", err,
							)
						}
					}
				case promise := <-o.tokenCloser:
					log.Info("stopping refresh token worker")
					promise <- nil
					return
				}
			}
		}()
	})
}

func (o *OpenBaoTransit) authenticate(ctx context.Context) error {
	o.tokenSync.Lock()
	defer o.tokenSync.Unlock()
	log := o.log.With("method", o.config.AuthMethod)

	var auth *openbao.SecretAuth
	switch o.config.AuthMethod {
	// TODO Implement app role authentication
	// https://openbao.org/docs/auth/approle/
	case "userpass":
		// https://openbao.org/docs/auth/userpass/
		log.Log(ctx, logging.LevelTrace, "authenticating to openbao")
		result, err := o.client.Logical().WriteWithContext(
			ctx,
			"auth/userpass/login/"+o.config.Username,
			map[string]any{
				"password": o.config.Password,
				"role":     o.config.Role,
			},
		)
		if err != nil {
			log.ErrorContext(
				ctx,
				"failed to authenticate to openbao",
				"err", err,
			)
			return errors.Wrap(err, "failed to authenticate to openbao")
		}
		auth = result.Auth
	case "token":
		// https://openbao.org/docs/auth/token/
		o.client.SetToken(o.config.Token)
		_, err := o.client.Auth().Token().LookupSelfWithContext(ctx)
		if err != nil {
			log.ErrorContext(
				ctx,
				"failed to authenticate to openbao",
				"err", err,
			)
			return errors.Wrap(err, "failed to authenticate to openbao")
		}
		auth = &openbao.SecretAuth{
			ClientToken:   o.config.Token,
			LeaseDuration: 0,
		}
	case "kubernetes":
		// https://openbao.org/docs/auth/kubernetes/
		log.Log(ctx, logging.LevelTrace, "authenticating to openbao")
		var token string
		tokenPath := "/var/run/secrets/kubernetes.io/serviceaccount/token"

		switch {
		case o.config.Token != "":
			log.Log(ctx, logging.LevelTrace, "using included token")
			token = o.config.Token
		case o.config.TokenFile != "":
			tokenPath = o.config.TokenFile
			fallthrough
		default:
			log.Log(
				ctx, logging.LevelTrace,
				"reading token from specified file",
				"file", tokenPath,
			)
			data, err := os.ReadFile(tokenPath)
			if err != nil {
				log.ErrorContext(
					ctx,
					"failed to read token from specified file",
					"file", tokenPath,
					"err", err,
				)
				return errors.Wrap(err, "failed to read token from specified file")
			}
			token = string(data)
		}

		log.Log(ctx, logging.LevelTrace, "authenticating to openbao")
		result, err := o.client.Logical().WriteWithContext(
			ctx,
			"auth/kubernetes/login",
			map[string]any{
				"role": o.config.Role,
				"jwt":  token,
			},
		)
		if err != nil {
			log.ErrorContext(ctx, "failed to authenticate to openbao", "err", err)
			return errors.Wrap(err, "failed to authenticate to openbao")
		}
		auth = result.Auth
	default:
		return errors.Errorf("%s authentication not implemented", o.config.AuthMethod)
	}

	if auth == nil {
		log.ErrorContext(ctx, "no authentication returned from openbao")
		return errors.Errorf("no authentication returned from openbao")
	}

	var nextExpiration int64
	if auth.LeaseDuration == 0 {
		// If the token does not expire, store a timestamp so far in the future that we won't ever re-auth
		nextExpiration = math.MaxInt64
	} else {
		// If the token does expire, store the expiration time (minus 1 minute) to have a safe buffer.
		nextExpiration = time.Now().Add(time.Duration(auth.LeaseDuration)*time.Second - 1*time.Minute).Unix()
		log.DebugContext(ctx, fmt.Sprintf("openbao authentication will refresh by %s", time.Unix(nextExpiration, 0)))
	}

	atomic.StoreInt64(&o.tokenExpiration, nextExpiration)

	o.client.SetToken(auth.ClientToken)
	log.Log(ctx, logging.LevelTrace, "successfully authenticated to openbao")

	return nil
}

func (o *OpenBaoTransit) Write(
	ctx context.Context,
	key string,
	value map[string]any,
) (*openbao.Secret, error) {
	span := crumbs.StartFnTrace(ctx)
	defer span.Finish()
	span.Data = map[string]any{
		"key": key,
	}

	log := o.log.With("key", key, "action", "write")
	log.Log(
		span.Context(), logging.LevelTrace,
		"handling secret with openbao",
	)
	secret, err := o.client.Logical().WriteWithContext(
		span.Context(),
		key,
		value,
	)
	if err != nil {
		log.ErrorContext(
			span.Context(),
			"failed to write secret to openbao",
			"err", err,
		)
		return nil, errors.Wrap(err, "failed to write secret")
	}

	return secret, nil
}

func (o *OpenBaoTransit) Close(ctx context.Context) error {
	var err error
	if o.certificates != nil {
		err = o.certificates.Stop()
		if err != nil {
			o.log.ErrorContext(
				ctx, "failed to close TLS worker",
				"err", err,
			)
		}
	}

	if o.tokenCloser != nil {
		promise := make(chan error)
		o.tokenCloser <- promise

		err = <-promise
		if err != nil {
			o.log.ErrorContext(
				ctx, "failed to close token refresh worker",
				"err", err,
			)
		}
	}

	return err
}
