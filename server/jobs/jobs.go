package jobs

import (
	"context"

	"github.com/monetr/monetr/server/billing/billing_jobs"
	"github.com/monetr/monetr/server/config"
	"github.com/monetr/monetr/server/datasources/csv/csv_jobs"
	"github.com/monetr/monetr/server/datasources/lunch_flow/lunch_flow_jobs"
	"github.com/monetr/monetr/server/datasources/ofx/ofx_jobs"
	"github.com/monetr/monetr/server/datasources/plaid/plaid_jobs"
	"github.com/monetr/monetr/server/datasources/simplefin/simplefin_jobs"
	"github.com/monetr/monetr/server/funding/funding_jobs"
	"github.com/monetr/monetr/server/internal/myownsanity"
	"github.com/monetr/monetr/server/links/link_jobs"
	"github.com/monetr/monetr/server/queue"
	"github.com/monetr/monetr/server/recurring/recurring_jobs"
	"github.com/monetr/monetr/server/similar/similar_jobs"
	"github.com/monetr/monetr/server/spending/spending_jobs"
	"github.com/monetr/monetr/server/storage/storage_jobs"
)

func RegisterJobs(
	ctx context.Context,
	config config.Configuration,
	processor queue.Processor,
) error {
	// Only include lunch flow jobs if its actually enabled.
	if config.LunchFlow.Enabled {
		if err := myownsanity.FirstError(
			queue.Register(ctx, processor, lunch_flow_jobs.CleanupLunchFlow),
			queue.Register(ctx, processor, lunch_flow_jobs.SyncLunchFlow),
			queue.RegisterCron(
				ctx,
				processor,
				lunch_flow_jobs.CleanupLunchFlowCron,
				"0 15 1 * * *",
			),
			queue.RegisterCron(
				ctx,
				processor,
				lunch_flow_jobs.SyncLunchFlowCron,
				"0 20 */6 * * *",
			),
		); err != nil {
			return err
		}
	}

	if config.SimpleFin.IsEnabled() {
		if err := myownsanity.FirstError(
			queue.Register(ctx, processor, simplefin_jobs.CleanupSimpleFin),
			queue.Register(ctx, processor, simplefin_jobs.SyncSimpleFin),
			queue.RegisterCron(
				ctx,
				processor,
				simplefin_jobs.CleanupSimpleFinCron,
				"0 25 1 * * *",
			),
			queue.RegisterCron(
				ctx,
				processor,
				simplefin_jobs.SyncSimpleFinCron,
				"0 47 * * * *",
			),
		); err != nil {
			return err
		}
	}

	// Same with billing/billing related jobs.
	if config.Stripe.IsBillingEnabled() {
		if err := myownsanity.FirstError(
			queue.Register(
				ctx,
				processor,
				billing_jobs.NotificationTrialExpiry,
			),
			queue.Register(ctx, processor, billing_jobs.ReconcileSubscription),
			queue.RegisterCron(
				ctx,
				processor,
				billing_jobs.NotificationTrialExpiryCron,
				"0 30 */6 * * *",
			),
			queue.RegisterCron(
				ctx,
				processor,
				billing_jobs.ReconcileSubscriptionCron,
				"0 15 */12 * * *",
			),
			queue.RegisterCron(
				ctx,
				processor,
				plaid_jobs.DeactivatePlaidLinkCron,
				"0 0 0 * * *",
			),
		); err != nil {
			return err
		}
	}

	return myownsanity.FirstError(
		queue.Register(ctx, processor, csv_jobs.PreviewCSVImport),
		queue.Register(ctx, processor, funding_jobs.ProcessFundingSchedule),
		queue.Register(ctx, processor, link_jobs.RemoveLink),
		queue.Register(ctx, processor, ofx_jobs.ProcessOFXUpload),
		queue.Register(ctx, processor, plaid_jobs.DeactivatePlaidLink),
		queue.Register(ctx, processor, plaid_jobs.SyncPlaid),
		queue.Register(ctx, processor, plaid_jobs.SyncPlaidAccounts),
		queue.Register(
			ctx,
			processor,
			recurring_jobs.AutoAssignRecurringTransactions,
		),
		queue.Register(
			ctx,
			processor,
			recurring_jobs.CalculateRecurringTransactions,
		),
		queue.Register(
			ctx,
			processor,
			recurring_jobs.MatchRecurringTransactionsToSpending,
		),
		queue.Register(
			ctx,
			processor,
			similar_jobs.CalculateTransactionClusters,
		),
		queue.Register(ctx, processor, spending_jobs.ProcessSpending),
		queue.Register(ctx, processor, storage_jobs.RemoveFile),
		queue.RegisterCron(ctx, processor, CleanupJobsCron, "0 0 8 * * *"),
		queue.RegisterCron(
			ctx,
			processor,
			RecoverStalledJobsCron,
			"0 */15 * * * *",
		),
		queue.RegisterCron(
			ctx,
			processor,
			funding_jobs.ProcessFundingSchedulesCron,
			"0 0 * * * *",
		),
		queue.RegisterCron(
			ctx,
			processor,
			plaid_jobs.SyncPlaidAccountsCron,
			"0 15 */12 * * *",
		),
		queue.RegisterCron(
			ctx,
			processor,
			plaid_jobs.SyncPlaidCron,
			"0 0 */12 * * *",
		),
		queue.RegisterCron(
			ctx,
			processor,
			spending_jobs.ProcessSpendingCron,
			"0 30 * * * *",
		),
		queue.RegisterCron(
			ctx,
			processor,
			storage_jobs.CleanupFilesCron,
			"0 28 * * * *",
		),
	)
}
