package commands

import (
	"context"
	"database/sql"
	"strings"
	"time"

	"log/slog"

	"github.com/monetr/monetr/server/config"
	"github.com/monetr/monetr/server/database"
	"github.com/monetr/monetr/server/logging"
	"github.com/monetr/monetr/server/models"
	"github.com/monetr/monetr/server/secrets"
	"github.com/pkg/errors"
	"github.com/spf13/cobra"
)

func adminKMSMigrate(parent *cobra.Command) {
	var arguments struct {
		FromKMS string
		ToKMS   string
		DryRun  bool
	}

	command := &cobra.Command{
		Use:   "kms:migrate",
		Short: "Migrate all stored secrets from one method of encryption to another.",
		Long: strings.Join([]string{
			"Migrate all stored secrets from one method of encryption to another.",
			"This can be used to go from plaintext secret storage to an encrypted",
			"storage setup or vice versa. It can also allow you to easily migrate",
			"from one encrypted KMS provider to another. In order to perform the",
			"migration, specify the configuration for both KMS providers you require,",
			"and specify the new one as the provider in the config. Specify the old",
			"one as an argument to this command `--from-provider=`.",
		}, " "),
		RunE: func(_ *cobra.Command, _ []string) error {
			configuration := config.LoadConfiguration()
			fromConfiguration := configuration
			toConfiguration := configuration
			fromConfiguration.KeyManagement.Provider = arguments.FromKMS
			toConfiguration.KeyManagement.Provider = arguments.ToKMS

			log := logging.NewLoggerWithConfig(configuration.Logging)

			kms, err := secrets.GetKMS(log, toConfiguration)
			if err != nil {
				log.Error("failed to setup new KMS", "err", err)
				return err
			}

			oldKms, err := secrets.GetKMS(log, fromConfiguration)
			if err != nil {
				log.Error("failed to setup old KMS", "err", err)
				return err
			}

			db, err := database.GetDatabase(log, configuration)
			if err != nil {
				log.Error("failed to initialze database", "err", err)
				return errors.Wrap(err, "failed to initialize database")
			}

			// Serializable so every batch reads from the same snapshot. Otherwise a
			// secret being deleted mid-run shifts the offset and a row gets skipped.
			// If the app changes a secret we've already rewritten then this fails
			// and rolls back instead of overwriting it.
			txn, err := db.BeginTx(context.Background(), &sql.TxOptions{
				Isolation: sql.LevelSerializable,
			})
			if err != nil {
				log.Error("failed to begin database transaction", "err", err)
				return errors.Wrap(err, "failed to being database transaction")
			}

			offset := 0
			for {
				log.Log(
					context.Background(),
					logging.LevelTrace,
					"querying batch of 100 secrets",
					"offset",
					offset,
				)
				var secrets []models.Secret
				err := txn.NewSelect().
					Model(&secrets).
					Order(`secret_id ASC`).
					Limit(100).
					Offset(int64(offset)).
					Scan(context.Background())
				if err != nil {
					log.Error(
						"failed to retrieve batch of secrets",
						"offset",
						offset,
						"err",
						err,
					)
					return err
				}

				for i := range secrets {
					secret := secrets[i]
					func() {
						ctx, cancel := context.WithTimeout(
							context.Background(),
							5*time.Second,
						)
						defer cancel()

						plaintext, err := oldKms.Decrypt(
							ctx,
							secret.KeyID,
							secret.Version,
							secret.Secret,
						)
						if err != nil {
							log.Error(
								"failed to decrypt secret using old provider",
								"secretId",
								secret.SecretId,
								"accountId",
								secret.AccountId,
								"keyId",
								secret.KeyID,
								"version",
								secret.Version,
								"err",
								err,
							)
							panic(err)
						}

						newKeyId, newVersion, newCiphertext, err := kms.Encrypt(
							ctx,
							plaintext,
						)
						if err != nil {
							log.Error(
								"failed to re-encrypt secret using new provider",
								"secretId",
								secret.SecretId,
								"accountId",
								secret.AccountId,
								"err",
								err,
							)
							panic(err)
						}

						if arguments.DryRun {
							log.Info(
								"successfully re-encrypted secret with new kms, changes wont be persisted due to dry run",
								"secretId",
								secret.SecretId,
								"accountId",
								secret.AccountId,
								slog.Group(
									"old",
									"keyId",
									secret.KeyID,
									"version",
									secret.Version,
								),
								slog.Group(
									"new",
									"keyId",
									newKeyId,
									"version",
									newVersion,
								),
							)
							return
						}

						secret.KeyID = newKeyId
						secret.Version = newVersion
						secret.Secret = newCiphertext
						_, err = txn.NewUpdate().
							Model(&secret).
							WherePK().
							Returning("*").
							Exec(ctx)
						if err != nil {
							log.Error(
								"failed to update secret with rotated ciphertext",
								"secretId",
								secret.SecretId,
								"accountId",
								secret.AccountId,
								"err",
								err,
							)
							panic(err)
						}

						log.Info(
							"successfully re-encrypted secret with new kms",
							"secretId",
							secret.SecretId,
							"accountId",
							secret.AccountId,
							slog.Group(
								"old",
								"keyId",
								secret.KeyID,
								"version",
								secret.Version,
							),
							slog.Group(
								"new",
								"keyId",
								newKeyId,
								"version",
								newVersion,
							),
						)
					}()
				}

				if len(secrets) < 100 {
					log.Info("no more secrets to update")
					break
				}

				offset += len(secrets)
			}

			if arguments.DryRun {
				log.Info("dry run! changes will not be persisted!")
				return txn.Rollback()
			}

			log.Info("all changes will now be committed!")
			return txn.Commit()
		},
	}

	command.PersistentFlags().StringVar(
		&arguments.FromKMS,
		"from-provider",
		"",
		"Specify the KMS provider you are migrating from. Valid values are: "+
			"plaintext, aws, openbao, vault",
	)
	command.PersistentFlags().StringVar(
		&arguments.ToKMS,
		"to-provider",
		"",
		"Specify the KMS provider you are migrating to. Valid values are: "+
			"plaintext, aws, openbao, vault",
	)
	command.PersistentFlags().BoolVar(
		&arguments.DryRun,
		"dry-run",
		false,
		"Don't persist the changes to the database, but still perform all the "+
			"rotations in memory to ensure they all succeed.",
	)

	_ = command.MarkPersistentFlagRequired("from-provider")
	_ = command.MarkPersistentFlagRequired("to-provider")

	parent.AddCommand(command)
}
