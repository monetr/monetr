package repository

import (
	"context"

	"github.com/getsentry/sentry-go"
	"github.com/monetr/monetr/server/crumbs"
	. "github.com/monetr/monetr/server/models"
	"github.com/pkg/errors"
)

func (r *repositoryBase) GetSpending(
	ctx context.Context,
	bankAccountId ID[BankAccount],
) ([]Spending, error) {
	span := crumbs.StartFnTrace(ctx)
	defer span.Finish()

	span.Data = map[string]any{
		"accountId":     r.AccountId(),
		"bankAccountId": bankAccountId,
	}

	result := make([]Spending, 0)
	err := r.txn.NewSelect().
		Model(&result).
		Where(`"spending"."account_id" = ?`, r.AccountId()).
		Where(`"spending"."bank_account_id" = ?`, bankAccountId).
		Scan(span.Context())
	if err != nil {
		span.Status = sentry.SpanStatusInternalError
		return nil, errors.Wrap(err, "failed to retrieve spending")
	}

	span.Status = sentry.SpanStatusOK

	return result, nil
}

func (r *repositoryBase) GetSpendingExists(
	ctx context.Context,
	bankAccountId ID[BankAccount],
	spendingId ID[Spending],
) (bool, error) {
	span := crumbs.StartFnTrace(ctx)
	defer span.Finish()

	span.Data = map[string]any{
		"accountId":     r.AccountId(),
		"bankAccountId": bankAccountId,
		"spendingId":    spendingId,
	}

	ok, err := r.txn.NewSelect().
		Model(&Spending{}).
		Where(`"spending"."account_id" = ?`, r.AccountId()).
		Where(`"spending"."bank_account_id" = ?`, bankAccountId).
		Where(`"spending"."spending_id" = ?`, spendingId).
		Limit(1).
		Exists(span.Context())
	if err != nil {
		span.Status = sentry.SpanStatusInternalError
	} else {
		span.Status = sentry.SpanStatusOK
	}

	return ok, errors.Wrap(err, "failed to verify spending object exists")
}

func (r *repositoryBase) GetSpendingByFundingSchedule(
	ctx context.Context,
	bankAccountId ID[BankAccount],
	fundingScheduleId ID[FundingSchedule],
) ([]Spending, error) {
	span := crumbs.StartFnTrace(ctx)
	defer span.Finish()

	span.Data = map[string]any{
		"accountId":         r.AccountId(),
		"bankAccountId":     bankAccountId,
		"fundingScheduleId": fundingScheduleId,
	}

	result := make([]Spending, 0)
	err := r.txn.NewSelect().
		Model(&result).
		Where(`"spending"."account_id" = ?`, r.AccountId()).
		Where(`"spending"."bank_account_id" = ?`, bankAccountId).
		Where(`"spending"."funding_schedule_id" = ?`, fundingScheduleId).
		Scan(span.Context())
	if err != nil {
		span.Status = sentry.SpanStatusInternalError
		return nil, errors.Wrap(
			err,
			"failed to retrieve expenses for funding schedule",
		)
	}

	span.Status = sentry.SpanStatusOK

	return result, nil
}

func (r *repositoryBase) CreateSpending(
	ctx context.Context,
	spending *Spending,
) error {
	span := crumbs.StartFnTrace(ctx)
	defer span.Finish()

	span.Data = map[string]any{
		"accountId":     r.AccountId(),
		"bankAccountId": spending.BankAccountId,
	}

	spending.AccountId = r.AccountId()
	spending.CreatedAt = r.clock.Now().UTC()

	if _, err := r.txn.NewInsert().
		Model(spending).
		Returning("*").
		Exec(span.Context()); err != nil {
		span.Status = sentry.SpanStatusInternalError
		return errors.Wrap(err, "failed to create spending")
	}

	span.Data["spendingId"] = spending.SpendingId
	span.Status = sentry.SpanStatusOK

	return nil
}

// UpdateSpending should only be called with complete expense  Do not use
// partial models with missing data for this action.
func (r *repositoryBase) UpdateSpending(
	ctx context.Context,
	bankAccountId ID[BankAccount],
	updates []Spending,
) error {
	span := crumbs.StartFnTrace(ctx)
	defer span.Finish()

	spendingIds := make([]ID[Spending], len(updates))
	for i := range updates {
		updates[i].AccountId = r.AccountId()
		updates[i].BankAccountId = bankAccountId
		spendingIds[i] = updates[i].SpendingId
	}

	span.Data = map[string]any{
		"accountId":     r.AccountId(),
		"bankAccountId": bankAccountId,
		"spendingIds":   spendingIds,
	}

	_, err := r.txn.NewUpdate().
		Model(&updates).
		Bulk().
		Returning("*").
		Exec(span.Context())
	if err != nil {
		span.Status = sentry.SpanStatusInternalError
		return errors.Wrap(err, "failed to update expenses")
	}

	span.Status = sentry.SpanStatusOK

	return nil
}

func (r *repositoryBase) GetSpendingById(
	ctx context.Context,
	bankAccountId ID[BankAccount],
	spendingId ID[Spending],
) (*Spending, error) {
	span := crumbs.StartFnTrace(ctx)
	defer span.Finish()

	span.Data = map[string]any{
		"accountId":     r.AccountId(),
		"bankAccountId": bankAccountId,
		"spendingId":    spendingId,
	}

	var result Spending
	err := r.txn.NewSelect().
		Model(&result).
		Relation("FundingSchedule").
		Where(`"spending"."account_id" = ?`, r.AccountId()).
		Where(`"spending"."bank_account_id" = ?`, bankAccountId).
		Where(`"spending"."spending_id" = ?`, spendingId).
		Scan(span.Context())
	if err != nil {
		span.Status = sentry.SpanStatusInternalError
		return nil, errors.Wrap(err, "failed to retrieve expense")
	}

	span.Status = sentry.SpanStatusOK

	return &result, nil
}

func (r *repositoryBase) DeleteSpending(
	ctx context.Context,
	bankAccountId ID[BankAccount],
	spendingId ID[Spending],
) error {
	span := crumbs.StartFnTrace(ctx)
	defer span.Finish()

	span.Data = map[string]any{
		"accountId":     r.AccountId(),
		"bankAccountId": bankAccountId,
		"spendingId":    spendingId,
	}

	_, err := r.txn.NewUpdate().
		Model(&Transaction{}).
		Set(`"spending_id" = NULL`).
		Set(`"spending_amount" = NULL`).
		Where(`"transaction"."account_id" = ?`, r.AccountId()).
		Where(`"transaction"."bank_account_id" = ?`, bankAccountId).
		Where(`"transaction"."spending_id" = ?`, spendingId).
		Exec(span.Context())
	if err != nil {
		span.Status = sentry.SpanStatusInternalError
		return errors.Wrap(
			err,
			"failed to remove spending from any transactions",
		)
	}

	// The FK will null out the spending ID on any recurring transactions linked
	// to this, but auto assign can't be on without a spending so it has to be
	// turned off first or the delete will fail the check constraint.
	_, err = r.txn.NewUpdate().
		Model(&TransactionRecurring{}).
		Set(`"auto_assign" = false`).
		Where(`"transaction_recurring"."account_id" = ?`, r.AccountId()).
		Where(`"transaction_recurring"."bank_account_id" = ?`, bankAccountId).
		Where(`"transaction_recurring"."spending_id" = ?`, spendingId).
		Exec(span.Context())
	if err != nil {
		span.Status = sentry.SpanStatusInternalError
		return errors.Wrap(
			err,
			"failed to turn off auto assign for recurring transactions",
		)
	}

	result, err := r.txn.NewDelete().
		Model(&Spending{}).
		Where(`"spending"."account_id" = ?`, r.AccountId()).
		Where(`"spending"."bank_account_id" = ?`, bankAccountId).
		Where(`"spending"."spending_id" = ?`, spendingId).
		Exec(span.Context())
	if err != nil {
		span.Status = sentry.SpanStatusInternalError
		return errors.Wrap(err, "failed to delete spending")
	}

	span.Status = sentry.SpanStatusOK

	affected, _ := result.RowsAffected()
	if affected != 1 {
		span.Status = sentry.SpanStatusDataLoss
		return errors.Errorf(
			"invalid number of spending(s) deleted: %d",
			affected,
		)
	}

	span.Status = sentry.SpanStatusOK

	return nil
}
