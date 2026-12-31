package repository

import (
	"context"

	"github.com/getsentry/sentry-go"
	"github.com/monetr/monetr/server/crumbs"
	. "github.com/monetr/monetr/server/models"
	"github.com/pkg/errors"
)

func (r *repositoryBase) CreateSimpleFinLink(
	ctx context.Context,
	link *SimpleFinLink,
) error {
	span := crumbs.StartFnTrace(ctx)
	defer span.Finish()
	span.SetData("accountId", r.AccountId())

	now := r.clock.Now().UTC()
	link.AccountId = r.AccountId()
	link.CreatedAt = now
	link.CreatedBy = r.UserId()
	link.UpdatedAt = now

	if _, err := r.txn.NewInsert().
		Model(link).
		Returning("*").
		Exec(span.Context()); err != nil {
		span.Status = sentry.SpanStatusInternalError
		return errors.Wrap(err, "failed to create SimpleFIN link")
	}

	span.Status = sentry.SpanStatusOK

	return nil
}

func (r *repositoryBase) UpdateSimpleFinLink(
	ctx context.Context,
	link *SimpleFinLink,
) error {
	span := crumbs.StartFnTrace(ctx)
	defer span.Finish()
	span.SetData("accountId", r.AccountId())
	span.SetData("simpleFinLinkId", link.SimpleFinLinkId)

	link.AccountId = r.AccountId()
	link.UpdatedAt = r.clock.Now().UTC()

	result, err := r.txn.NewUpdate().Model(link).
		// The encrypted secret is only written when the link is created or by the
		// encryption backfill. A sync can hold onto a link for a while before it
		// saves it, and we don't want it to write an old value back.
		ExcludeColumn("key_encryption_key_id", "encrypted_data").
		WherePK().
		Exec(span.Context())
	if err != nil {
		span.Status = sentry.SpanStatusInternalError
		return errors.Wrap(err, "failed to update SimpleFIN link")
	} else if affected, err := result.RowsAffected(); err != nil {
		span.Status = sentry.SpanStatusInternalError
		return errors.Wrap(err, "failed to update SimpleFIN link")
	} else if affected != 1 {
		span.Status = sentry.SpanStatusNotFound
		return errors.New("no rows updated")
	}

	span.Status = sentry.SpanStatusOK

	return nil
}

func (r *repositoryBase) RemoveSimpleFinLink(
	ctx context.Context,
	id ID[SimpleFinLink],
) error {
	span := crumbs.StartFnTrace(ctx)
	defer span.Finish()
	span.SetData("accountId", r.AccountId())
	span.SetData("simpleFinLinkId", id)

	// Update the link record to indicate that it is no longer a SimpleFIN link
	// but instead a manual one. This way some data is still preserved.
	_, err := r.txn.NewUpdate().Model(&Link{}).
		Set(`"link_type" = ?`, ManualLinkType).
		Set(`"simplefin_link_id" = NULL`).
		Where(`"link"."account_id" = ?`, r.AccountId()).
		Where(`"link"."simplefin_link_id" = ?`, id).
		Exec(span.Context())
	if err != nil {
		span.Status = sentry.SpanStatusInternalError
		return errors.Wrap(err, "failed to clean SimpleFIN link prior to removal")
	}

	// Then delete the SimpleFIN link itself, the bank accounts will cascade.
	_, err = r.txn.NewDelete().Model(&SimpleFinLink{}).
		Where(`"simplefin_link"."account_id" = ?`, r.AccountId()).
		Where(`"simplefin_link"."simplefin_link_id" = ?`, id).
		Exec(span.Context())
	if err != nil {
		span.Status = sentry.SpanStatusInternalError
		return errors.Wrap(err, "failed to delete SimpleFIN link")
	}

	span.Status = sentry.SpanStatusOK

	return nil
}

func (r *repositoryBase) GetSimpleFinLinks(
	ctx context.Context,
) ([]SimpleFinLink, error) {
	span := crumbs.StartFnTrace(ctx)
	defer span.Finish()
	span.SetData("accountId", r.AccountId())

	result := make([]SimpleFinLink, 0)
	err := r.txn.NewSelect().Model(&result).
		Where(`"simplefin_link"."account_id" = ?`, r.AccountId()).
		Where(`"simplefin_link"."deleted_at" IS NULL`).
		Order(`simplefin_link_id DESC`).
		Scan(span.Context())
	if err != nil {
		span.Status = sentry.SpanStatusInternalError
		return nil, errors.Wrap(err, "failed to retrieve SimpleFIN links")
	}

	span.Status = sentry.SpanStatusOK

	return result, nil
}

func (r *repositoryBase) GetSimpleFinLink(
	ctx context.Context,
	id ID[SimpleFinLink],
) (*SimpleFinLink, error) {
	span := crumbs.StartFnTrace(ctx)
	defer span.Finish()
	span.SetData("accountId", r.AccountId())
	span.SetData("simpleFinLinkId", id)

	var result SimpleFinLink
	err := r.txn.NewSelect().Model(&result).
		Where(`"simplefin_link"."account_id" = ?`, r.AccountId()).
		Where(`"simplefin_link"."simplefin_link_id" = ?`, id).
		Limit(1).
		Scan(span.Context())
	if err != nil {
		span.Status = sentry.SpanStatusInternalError
		return nil, errors.Wrap(err, "failed to retrieve SimpleFIN link")
	}

	span.Status = sentry.SpanStatusOK

	return &result, nil
}
