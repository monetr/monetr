package repository

import (
	"context"
	"time"

	"github.com/benbjohnson/clock"
	"github.com/monetr/monetr/server/crumbs"
	. "github.com/monetr/monetr/server/models"
	"github.com/pkg/errors"
	"github.com/uptrace/bun"
)

type JobRepository interface {
	GetFundingSchedulesToProcess(
		ctx context.Context,
	) ([]ProcessFundingSchedulesItem, error)
	GetLinksForExpiredAccounts(ctx context.Context) ([]Link, error)
	GetBankAccountsWithStaleSpending(
		ctx context.Context,
	) ([]BankAccountWithStaleSpendingItem, error)
	GetAccountsWithTooManyFiles(
		ctx context.Context,
	) ([]AccountWithTooManyFiles, error)
	GetLunchFlowAccountsToSync(ctx context.Context) ([]BankAccount, error)
	GetStaleLunchFlowLinks(ctx context.Context) ([]LunchFlowLink, error)
	GetStaleSimpleFinLinks(ctx context.Context) ([]SimpleFinLink, error)
	GetSimpleFinLinksToSync(ctx context.Context) ([]Link, error)
}

type ProcessFundingSchedulesItem struct {
	AccountId          ID[Account]           `bun:"account_id"`
	BankAccountId      ID[BankAccount]       `bun:"bank_account_id"`
	FundingScheduleIds []ID[FundingSchedule] `bun:"funding_schedule_ids,array"`
}

type CheckingPendingTransactionsItem struct {
	AccountId ID[Account] `bun:"account_id"`
	LinkId    ID[Link]    `bun:"link_id"`
}

type PlaidLinksForAccount struct {
	bun.BaseModel `bun:"table:links,alias:plaid_links_for_account"`

	AccountId ID[Account] `bun:"account_id"`
	LinkIds   []ID[Link]  `bun:"link_ids,array"`
}

type BankAccountWithStaleSpendingItem struct {
	AccountId     ID[Account]     `bun:"account_id"`
	BankAccountId ID[BankAccount] `bun:"bank_account_id"`
}

type jobRepository struct {
	txn   bun.IDB
	clock clock.Clock
}

func NewJobRepository(db bun.IDB, clock clock.Clock) JobRepository {
	return &jobRepository{
		txn:   db,
		clock: clock,
	}
}

func (j *jobRepository) GetFundingSchedulesToProcess(
	ctx context.Context,
) ([]ProcessFundingSchedulesItem, error) {
	span := crumbs.StartFnTrace(ctx)
	defer span.Finish()

	var items []ProcessFundingSchedulesItem
	err := j.txn.NewSelect().Model(&FundingSchedule{}).
		ColumnExpr(`"funding_schedule"."account_id"`).
		ColumnExpr(`"funding_schedule"."bank_account_id"`).
		ColumnExpr(`array_agg("funding_schedule"."funding_schedule_id") AS "funding_schedule_ids"`).
		Join(`INNER JOIN "bank_accounts" AS "bank_account"`).
		JoinOn(`"bank_account"."account_id" = "funding_schedule"."account_id"`).
		JoinOn(`"bank_account"."bank_account_id" = "funding_schedule"."bank_account_id"`).
		Where(`"funding_schedule"."next_recurrence" < ?`, j.clock.Now()).
		Where(`"bank_account"."deleted_at" IS NULL`).
		GroupExpr(`"funding_schedule"."account_id"`).
		GroupExpr(`"funding_schedule"."bank_account_id"`).
		Scan(span.Context(), &items)
	if err != nil {
		return nil, errors.Wrap(
			err,
			"failed to retrieve accounts and their funding schedules",
		)
	}

	return items, nil
}

func (r *repositoryBase) GetJob(jobId string) (Job, error) {
	var result Job
	err := r.txn.NewSelect().Model(&result).
		Where(`"job"."account_id" = ?`, r.AccountId()).
		Where(`"job"."job_id" = ?`, jobId).
		Limit(1).
		Scan(context.Background())

	return result, errors.Wrap(err, "failed to retrieve job")
}

func (j *jobRepository) GetLinksForExpiredAccounts(
	ctx context.Context,
) ([]Link, error) {
	span := crumbs.StartFnTrace(ctx)
	defer span.Finish()

	// Links should be seen as expired if the account subscription is not active for 90 days.
	expirationCutoff := j.clock.Now().Add(-90 * 24 * time.Hour).UTC()

	var result []Link
	err := j.txn.NewSelect().Model(&result).
		Join(`INNER JOIN "accounts" AS "account"`).
		JoinOn(`"account"."account_id" = "link"."account_id"`).
		Where(`"link"."link_type" = ?`, PlaidLinkType).
		Where(`GREATEST("account"."subscription_active_until", "account"."trial_ends_at") < ?`, expirationCutoff).
		Scan(span.Context())
	if err != nil {
		return nil, errors.Wrap(
			err,
			"failed to retrieve Plaid links for expired accounts",
		)
	}

	return result, nil
}

// GetBankAccountsWithStaleSpending will return all of the bank accounts
// globally that have a non-paused expense with a next recurrence that is in the
// past. Goals are excluded since they never go stale, see Spending.GetIsStale.
// This is used to find spending objects that need to be updated as they have
// not been spent from for at least once cycle.
func (j *jobRepository) GetBankAccountsWithStaleSpending(
	ctx context.Context,
) ([]BankAccountWithStaleSpendingItem, error) {
	span := crumbs.StartFnTrace(ctx)
	defer span.Finish()

	var result []BankAccountWithStaleSpendingItem
	err := j.txn.NewSelect().Model(&BankAccount{}).
		ColumnExpr(`"bank_account"."account_id"`).
		ColumnExpr(`"bank_account"."bank_account_id"`).
		Join(`INNER JOIN "spending" AS "spending"`).
		JoinOn(`"spending"."account_id" = "bank_account"."account_id" AND "spending"."bank_account_id" = "bank_account"."bank_account_id"`).
		Where(`"spending"."next_recurrence" < ?`, j.clock.Now()).
		Where(`"spending"."is_paused" = ?`, false).
		Where(`"spending"."spending_type" = ?`, SpendingTypeExpense).
		Where(`"bank_account"."deleted_at" IS NULL`).
		GroupExpr(`"bank_account"."account_id"`).
		GroupExpr(`"bank_account"."bank_account_id"`).
		Scan(span.Context(), &result)
	if err != nil {
		return nil, errors.Wrap(
			err,
			"failed to retrieve bank accounts with stale spending objects",
		)
	}

	return result, err
}

type AccountWithTooManyFiles struct {
	bun.BaseModel `bun:"table:files,alias:account_with_too_many_files"`

	AccountId ID[Account] `bun:"account_id"`
	Count     int64       `bun:"count"`
}

func (j *jobRepository) GetAccountsWithTooManyFiles(
	ctx context.Context,
) ([]AccountWithTooManyFiles, error) {
	span := crumbs.StartFnTrace(ctx)
	defer span.Finish()

	var result []AccountWithTooManyFiles
	err := j.txn.NewSelect().Model(&result).
		ColumnExpr(`"account_id"`).
		ColumnExpr(`COUNT("file_id") AS "count"`).
		GroupExpr(`"account_id"`).
		Having(`COUNT("file_id") > ?`, 10).
		Scan(span.Context())
	if err != nil {
		return nil, errors.Wrap(
			err,
			"failed to find accounts with too many files",
		)
	}

	return result, nil
}

// GetLunchFlowAccountsToSync will return an array of bank account objects only
// that have lunch_flow links associated with them, but have not attempted a sync
// in the past 6 hours.
func (j *jobRepository) GetLunchFlowAccountsToSync(
	ctx context.Context,
) ([]BankAccount, error) {
	span := crumbs.StartFnTrace(ctx)
	defer span.Finish()

	bankAccounts := make([]BankAccount, 0)
	cutoff := j.clock.Now().Add(-6 * time.Hour)
	err := j.txn.NewSelect().Model(&bankAccounts).
		Relation("LunchFlowBankAccount").
		// Retrieve all of the bank accounts and their associated links.
		Join(`INNER JOIN "links" AS "link"`).
		JoinOn(`"link"."link_id" = "bank_account"."link_id" AND "link"."account_id" = "bank_account"."account_id"`).

		// But only the links that have a lunch_flow associated record.
		Join(`INNER JOIN "lunch_flow_links" AS "lunch_flow_link"`).
		JoinOn(`"lunch_flow_link"."lunch_flow_link_id" = "link"."lunch_flow_link_id" AND "lunch_flow_link"."account_id" = "link"."account_id"`).

		// But make sure it is still a lunch_flow link. This check makes sure that we
		// don't accidently check this for a link that was converted to be a manual
		// link.
		Where(`"link"."link_type" = ?`, LunchFlowLinkType).
		// Where the lunch_flow link is active and an attempt to update it has not
		// been made in the past 6 hours.
		Where(`"lunch_flow_link"."status" = ?`, LunchFlowLinkStatusActive).
		Where(`"lunch_flow_bank_account"."status" = ?`, LunchFlowBankAccountStatusActive).
		Where(`"lunch_flow_bank_account"."lunch_flow_status" = ?`, LunchFlowBankAccountExternalStatusActive).
		Where(`("lunch_flow_link"."last_attempted_update" < ? OR "lunch_flow_link"."last_attempted_update" IS NULL)`, cutoff).

		// And make sure that nothing has been deleted.
		Where(`"lunch_flow_link"."deleted_at" IS NULL`).
		Where(`"lunch_flow_bank_account"."deleted_at" IS NULL`).
		Where(`"link"."deleted_at" IS NULL`).
		Where(`"bank_account"."deleted_at" IS NULL`).
		Scan(ctx)
	if err != nil {
		return nil, errors.Wrap(
			err,
			"failed to find lunch flow bank accounts to sync",
		)
	}

	return bankAccounts, nil
}

// GetStaleLunchFlowLinks returns Lunch Flow links that are in a pending status
// 24 hours after having been created. These links are considered stale and are
// safe to be removed.
func (j *jobRepository) GetStaleLunchFlowLinks(
	ctx context.Context,
) ([]LunchFlowLink, error) {
	span := crumbs.StartFnTrace(ctx)
	defer span.Finish()

	links := make([]LunchFlowLink, 0)
	cutoff := j.clock.Now().Add(-24 * time.Hour)
	err := j.txn.NewSelect().Model(&links).
		Where(`"created_at" < ?`, cutoff).
		Where(`"status" = ?`, LunchFlowLinkStatusPending).
		Order(`lunch_flow_link_id DESC`).
		Scan(ctx)
	if err != nil {
		return nil, errors.Wrap(err, "failed to find stale lunch flow links")
	}

	return links, nil
}

// GetStaleSimpleFinLinks returns SimpleFIN links that are in a pending status
// 24 hours after having been created. These links are considered stale and are
// safe to be removed.
func (j *jobRepository) GetStaleSimpleFinLinks(
	ctx context.Context,
) ([]SimpleFinLink, error) {
	span := crumbs.StartFnTrace(ctx)
	defer span.Finish()

	links := make([]SimpleFinLink, 0)
	cutoff := j.clock.Now().Add(-24 * time.Hour)
	err := j.txn.NewSelect().Model(&links).
		Where(`"simplefin_link"."created_at" < ?`, cutoff).
		Where(`"simplefin_link"."status" = ?`, SimpleFinLinkStatusPending).
		Order(`simplefin_link_id DESC`).
		Scan(ctx)
	if err != nil {
		return nil, errors.Wrap(err, "failed to find stale SimpleFIN links")
	}

	return links, nil
}

// GetSimpleFinLinksToSync returns one row per monetr link that has an active
// SimpleFIN link with at least one active bank account, and has not attempted a
// sync in the past 6 hours. Only the account ID and link ID are populated on the
// returned links.
func (j *jobRepository) GetSimpleFinLinksToSync(
	ctx context.Context,
) ([]Link, error) {
	span := crumbs.StartFnTrace(ctx)
	defer span.Finish()

	links := make([]Link, 0)
	cutoff := j.clock.Now().Add(-6 * time.Hour)
	err := j.txn.NewSelect().Model(&links).
		ColumnExpr(`"link"."account_id"`).
		ColumnExpr(`"link"."link_id"`).
		// Only the links that have a simplefin associated record.
		Join(`INNER JOIN "simplefin_links" AS "simplefin_link"`).
		JoinOn(`"simplefin_link"."simplefin_link_id" = "link"."simplefin_link_id" AND "simplefin_link"."account_id" = "link"."account_id"`).

		// But make sure it is still a simplefin link. This check makes sure that we
		// don't accidently check this for a link that was converted to be a manual
		// link.
		Where(`"link"."link_type" = ?`, SimpleFinLinkType).
		// Where the simplefin link is active and an attempt to update it has not
		// been made in the past 6 hours.
		Where(`"simplefin_link"."status" = ?`, SimpleFinLinkStatusActive).
		Where(`("simplefin_link"."last_attempted_update" < ? OR "simplefin_link"."last_attempted_update" IS NULL)`, cutoff).

		// And make sure that nothing has been deleted.
		Where(`"simplefin_link"."deleted_at" IS NULL`).
		Where(`"link"."deleted_at" IS NULL`).
		// Every sync spends a request against the daily quota, so a link needs at
		// least one bank account that would actually be synced.
		Where(`EXISTS (
			SELECT 1
			FROM "simplefin_bank_accounts" AS "simplefin_bank_account"
			INNER JOIN "bank_accounts" AS "bank_account"
				ON "bank_account"."simplefin_bank_account_id" = "simplefin_bank_account"."simplefin_bank_account_id"
				AND "bank_account"."account_id" = "simplefin_bank_account"."account_id"
			WHERE "simplefin_bank_account"."simplefin_link_id" = "simplefin_link"."simplefin_link_id"
				AND "simplefin_bank_account"."account_id" = "simplefin_link"."account_id"
				AND "simplefin_bank_account"."status" = ?
				AND "simplefin_bank_account"."deleted_at" IS NULL
				AND "bank_account"."deleted_at" IS NULL
		)`, SimpleFinBankAccountStatusActive).
		Scan(ctx)
	if err != nil {
		return nil, errors.Wrap(err, "failed to find SimpleFIN links to sync")
	}

	return links, nil
}
