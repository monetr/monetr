package repository

import (
	"context"

	"github.com/monetr/monetr/server/crumbs"
	. "github.com/monetr/monetr/server/models"
	"github.com/pkg/errors"
)

func (r *repositoryBase) CreateLunchFlowBankAccount(
	ctx context.Context,
	bankAccount *LunchFlowBankAccount,
) error {
	span := crumbs.StartFnTrace(ctx)
	defer span.Finish()

	now := r.clock.Now()
	bankAccount.AccountId = r.AccountId()
	bankAccount.CreatedAt = now
	bankAccount.UpdatedAt = now
	bankAccount.CreatedBy = r.UserId()

	_, err := r.txn.NewInsert().
		Model(bankAccount).
		Returning("*").
		Exec(span.Context())
	return errors.Wrap(err, "failed to create Lunch Flow Bank Account")
}

func (r *repositoryBase) GetLunchFlowBankAccount(
	ctx context.Context,
	id ID[LunchFlowBankAccount],
) (*LunchFlowBankAccount, error) {
	span := crumbs.StartFnTrace(ctx)
	defer span.Finish()

	var bankAccount LunchFlowBankAccount
	err := r.txn.NewSelect().Model(&bankAccount).
		Where(`"lunch_flow_bank_account"."account_id" = ?`, r.AccountId()).
		Where(`"lunch_flow_bank_account"."lunch_flow_bank_account_id" = ?`, id).
		Limit(1).
		Scan(span.Context(), &bankAccount)
	if err != nil {
		return nil, errors.WithStack(err)
	}

	return &bankAccount, nil
}

func (r *repositoryBase) GetLunchFlowBankAccountForLunchFlowLink(
	ctx context.Context,
	linkId ID[LunchFlowLink],
	id ID[LunchFlowBankAccount],
) (*LunchFlowBankAccount, error) {
	span := crumbs.StartFnTrace(ctx)
	defer span.Finish()

	var bankAccount LunchFlowBankAccount
	err := r.txn.NewSelect().Model(&bankAccount).
		Where(`"lunch_flow_bank_account"."account_id" = ?`, r.AccountId()).
		Where(`"lunch_flow_bank_account"."lunch_flow_link_id" = ?`, linkId).
		Where(`"lunch_flow_bank_account"."lunch_flow_bank_account_id" = ?`, id).
		Where(`"lunch_flow_bank_account"."deleted_at" IS NULL`).
		Limit(1).
		Scan(span.Context(), &bankAccount)
	if err != nil {
		return nil, errors.WithStack(err)
	}

	return &bankAccount, nil
}

func (r *repositoryBase) UpdateLunchFlowBankAccount(
	ctx context.Context,
	bankAccount *LunchFlowBankAccount,
) error {
	span := crumbs.StartFnTrace(ctx)
	defer span.Finish()

	bankAccount.AccountId = r.AccountId()
	bankAccount.UpdatedAt = r.clock.Now()
	_, err := r.txn.NewUpdate().Model(bankAccount).
		WherePK().
		Exec(span.Context())
	return errors.WithStack(err)
}

func (r *repositoryBase) GetLunchFlowBankAccountsByLunchFlowLink(
	ctx context.Context, id ID[LunchFlowLink],
) ([]LunchFlowBankAccount, error) {
	span := crumbs.StartFnTrace(ctx)
	defer span.Finish()

	result := make([]LunchFlowBankAccount, 0)
	err := r.txn.NewSelect().Model(&result).
		Where(`"lunch_flow_bank_account"."account_id" = ?`, r.AccountId()).
		Where(`"lunch_flow_bank_account"."lunch_flow_link_id" = ?`, id).
		Where(`"lunch_flow_bank_account"."deleted_at" IS NULL`).
		Order(`lunch_flow_bank_account_id DESC`).
		Scan(span.Context(), &result)
	if err != nil {
		return nil, errors.Wrap(
			err,
			"failed to retrieve Lunch Flow bank account",
		)
	}

	return result, nil
}

// GetAllLunchFlowBankAccountsByLunchFlowLink is the same as
// [GetLunchFlowBankAccountsByLunchFlowLink] except this function does not
// exclude deleted items, this is specifically used for matching against what
// the lunch flow API has versus what we have to prevent duplicates.
func (r *repositoryBase) GetAllLunchFlowBankAccountsByLunchFlowLink(
	ctx context.Context, id ID[LunchFlowLink],
) ([]LunchFlowBankAccount, error) {
	span := crumbs.StartFnTrace(ctx)
	defer span.Finish()

	result := make([]LunchFlowBankAccount, 0)
	err := r.txn.NewSelect().Model(&result).
		Where(`"lunch_flow_bank_account"."account_id" = ?`, r.AccountId()).
		Where(`"lunch_flow_bank_account"."lunch_flow_link_id" = ?`, id).
		Order(`lunch_flow_bank_account_id DESC`).
		Scan(span.Context(), &result)
	if err != nil {
		return nil, errors.Wrap(
			err,
			"failed to retrieve Lunch Flow bank account",
		)
	}

	return result, nil
}
