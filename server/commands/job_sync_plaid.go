package commands

import (
	"context"
	"fmt"

	"github.com/benbjohnson/clock"
	"github.com/monetr/monetr/server/cache"
	"github.com/monetr/monetr/server/config"
	"github.com/monetr/monetr/server/database"
	"github.com/monetr/monetr/server/datasources/plaid/plaid_jobs"
	"github.com/monetr/monetr/server/logging"
	"github.com/monetr/monetr/server/models"
	"github.com/monetr/monetr/server/platypus"
	"github.com/monetr/monetr/server/pubsub"
	"github.com/monetr/monetr/server/queue"
	"github.com/monetr/monetr/server/secrets"
	"github.com/pkg/errors"
	"github.com/spf13/cobra"
)

func jobSyncPlaid(parent *cobra.Command) {
	var arguments struct {
		All       bool
		AccountID string
		LinkID    string
		DryRun    bool
		Local     bool
	}

	command := &cobra.Command{
		Use:   "sync-plaid",
		Short: "Pull latest transactions for a specific link and account.",
		RunE: func(cmd *cobra.Command, _ []string) error {
			clock := clock.New()
			if arguments.AccountID == "" && !arguments.All {
				return errors.New(
					"--account must be specified if you are not running against --all",
				)
			}
			if arguments.LinkID == "" && arguments.AccountID != "" {
				return errors.New(
					"--link must be specified if you are running against a single account",
				)
			}

			configuration := config.LoadConfiguration()
			log := logging.NewLoggerWithConfig(configuration.Logging)
			if arguments.AccountID != "" && arguments.All {
				log.Warn("--account flag does nothing when --all is specified")
			}
			if arguments.LinkID != "" && arguments.All {
				log.Warn("--link flag does nothing when --all is specified")
			}

			db, err := database.GetDatabase(log, configuration)
			if err != nil {
				return errors.Wrap(err, "failed to get database instance")
			}

			ctx := context.Background()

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

			kms, err := secrets.GetKMS(log, configuration)
			if err != nil {
				log.Error("failed to initialize KMS", "err", err)
				return err
			}

			jobs := make([]plaid_jobs.SyncPlaidArguments, 0)
			if !arguments.All {
				jobArgs := plaid_jobs.SyncPlaidArguments{
					AccountId: models.ID[models.Account](arguments.AccountID),
					LinkId:    models.ID[models.Link](arguments.LinkID),
					Trigger:   "command",
				}
				jobs = append(jobs, jobArgs)
			} else {
				var links []models.Link
				if err := db.NewSelect().
					Model(&links).
					Where(`"link"."link_type" = ?`, models.PlaidLinkType).
					Where(`"link"."plaid_link_id" IS NOT NULL`).
					Scan(ctx); err != nil {
					return errors.Wrap(err, "failed to retrieve plaid links")
				}
				for _, link := range links {
					jobs = append(jobs, plaid_jobs.SyncPlaidArguments{
						AccountId: link.AccountId,
						LinkId:    link.LinkId,
						Trigger:   "command",
					})
				}
			}

			log.Info(fmt.Sprintf("syncing %d link(s)", len(jobs)))

			for _, jobArgs := range jobs {
				if arguments.Local || arguments.DryRun {
					txn, err := db.BeginTx(ctx, nil)
					if err != nil {
						log.Error(
							"failed to begin transaction to cleanup jobs",
							"err",
							err,
						)
						return err
					}

					// This needs to be done inside the transaction, otherwise it won't
					// support true dry run.
					jobQueue := queue.NewPostgresQueue(
						cmd.Context(),
						clock,
						log,
						configuration,
						txn,
						pubsub.NewPostgresPubSub(log, db),
						platypus.NewPlaid(
							log,
							clock,
							kms,
							txn,
							configuration.Plaid,
						),
						kms,
						nil,
						nil,
						nil,
					)

					if err := plaid_jobs.SyncPlaid(
						jobQueue.JobContext(cmd.Context(), nil),
						jobArgs,
					); err != nil {
						log.Error(
							"failed to run sync latest transactions",
							"err",
							err,
						)
						_ = txn.Rollback()
						continue
					}

					if arguments.DryRun {
						log.Info("dry run... rolling changes back")
						return txn.Rollback()
					} else {
						return txn.Commit()
					}
				} else {
					jobQueue := queue.NewPostgresQueue(
						cmd.Context(),
						clock,
						log,
						configuration,
						db,
						nil,
						nil,
						nil,
						nil,
						nil,
						nil,
					)

					return queue.Enqueue(
						cmd.Context(),
						jobQueue,
						plaid_jobs.SyncPlaid,
						jobArgs,
					)
				}
			}

			return nil
		},
	}

	command.PersistentFlags().
		BoolVar(&arguments.All, "all", false, "Pull transactions for all accounts. This job should not be run locally unless you are debugging as it may take a very long time. Will ignore 'account' and 'link' flags.")
	command.PersistentFlags().
		StringVarP(&arguments.AccountID, "account", "a", "", "Account ID to target for the task. Will only run against this account. (required)")
	command.PersistentFlags().
		StringVarP(&arguments.LinkID, "link", "l", "", "Link ID to target for the task. Will only affect objects for this Link. Must belong to the account specified. (required)")
	command.PersistentFlags().
		BoolVarP(&arguments.DryRun, "dry-run", "d", false, "Dry run the retrieval of transactions, this will log what transactions might be changed or created. No changes will be persisted. [local]")
	command.PersistentFlags().
		BoolVar(&arguments.Local, "local", false, "Run the job locally, this means the job is not dispatched to the external scheduler like RabbitMQ or Redis. This defaults to true when dry running or when the job engine is in-memory.")

	parent.AddCommand(command)
}
