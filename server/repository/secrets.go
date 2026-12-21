package repository

import (
	"context"
	"log/slog"

	"github.com/benbjohnson/clock"
	"github.com/getsentry/sentry-go"
	"github.com/monetr/monetr/server/crumbs"
	"github.com/monetr/monetr/server/logging"
	. "github.com/monetr/monetr/server/models"
	"github.com/monetr/monetr/server/secrets"
	"github.com/pkg/errors"
	"github.com/uptrace/bun"
)

type SecretData struct {
	SecretId ID[Secret] `json:"-"`
	Kind     SecretKind `json:"-"`
	Value    string     `json:"-"`
}

type SecretsRepository interface {
	Store(ctx context.Context, secret *SecretData) error
	Read(ctx context.Context, secretId ID[Secret]) (*SecretData, error)
	Delete(ctx context.Context, secretId ID[Secret]) error
}

type baseSecretsRepository struct {
	accountId ID[Account]
	clock     clock.Clock
	log       *slog.Logger
	db        bun.IDB
	kms       secrets.KeyManagement
}

func (b *baseSecretsRepository) AccountId() ID[Account] {
	return b.accountId
}

func NewSecretsRepository(
	log *slog.Logger,
	clock clock.Clock,
	db bun.IDB,
	kms secrets.KeyManagement,
	accountId ID[Account],
) SecretsRepository {
	return &baseSecretsRepository{
		accountId: accountId,
		clock:     clock,
		db:        db,
		kms:       kms,
		log:       log,
	}
}

// Store will take a secret that may be existing or may not be. If the ID of the
// secret is unset then a new secret will be created and an ID will be
// generated. If the ID is set, then the existing secret in the database will be
// updated.
func (b *baseSecretsRepository) Store(
	ctx context.Context,
	secret *SecretData,
) error {
	span := crumbs.StartFnTrace(ctx)
	defer span.Finish()

	log := b.log

	var item Secret
	if !secret.SecretId.IsZero() {
		log = log.With("secretId", secret.SecretId)
		err := b.db.NewSelect().
			Model(&item).
			Where(`"secret"."account_id" = ?`, b.AccountId()).
			Where(`"secret"."secret_id" = ?`, secret.SecretId).
			Limit(1).
			For(`UPDATE`).
			Scan(span.Context())
		if err != nil {
			log.ErrorContext(
				span.Context(),
				"failed to read an existing secret for update",
				"err",
				err,
			)
			return errors.Wrap(err, "failed to retrieve secretfor update")
		}
		log.Log(
			span.Context(),
			logging.LevelTrace,
			"found an existing secret to update",
		)
		item.UpdatedAt = b.clock.Now().UTC()
	} else {
		log.Log(
			span.Context(),
			logging.LevelTrace,
			"secret does not exist, a new secret will be stored",
		)
		item = Secret{
			AccountId: b.AccountId(),
			Kind:      secret.Kind,
			UpdatedAt: b.clock.Now().UTC(),
			CreatedAt: b.clock.Now().UTC(),
		}
	}

	keyId, version, encrypted, err := b.kms.Encrypt(
		span.Context(),
		secret.Value,
	)
	if err != nil {
		span.Status = sentry.SpanStatusInternalError
		return errors.Wrap(err, "failed to encrypt access token")
	}
	item.AccountId = b.AccountId()
	item.KeyID = keyId
	item.Version = version
	item.Secret = encrypted

	if item.SecretId.IsZero() {
		_, err = b.db.NewInsert().
			Model(&item).
			Returning("*").
			Exec(span.Context())
	} else {
		_, err = b.db.NewUpdate().
			Model(&item).
			WherePK().
			Returning("*").
			Exec(span.Context())
	}
	if err != nil {
		span.Status = sentry.SpanStatusInternalError
		return errors.Wrap(err, "failed to store secret")
	}

	log = log.With("secretId", item.SecretId)
	log.Log(span.Context(), logging.LevelTrace, "successfully stored secret")

	span.Status = sentry.SpanStatusOK

	secret.SecretId = item.SecretId
	return nil
}

func (b *baseSecretsRepository) Read(
	ctx context.Context,
	secretId ID[Secret],
) (*SecretData, error) {
	span := crumbs.StartFnTrace(ctx)
	defer span.Finish()

	var item Secret
	err := b.db.NewSelect().
		Model(&item).
		Where(`"secret"."account_id" = ?`, b.AccountId()).
		Where(`"secret"."secret_id" = ?`, secretId).
		Limit(1).
		Scan(span.Context())
	if err != nil {
		// TODO Add proper returning of the ErrNotFound here.
		span.Status = sentry.SpanStatusInternalError
		return nil, errors.Wrap(err, "failed to retrieve secret")
	}

	decrypted, err := b.kms.Decrypt(
		span.Context(),
		item.KeyID,
		item.Version,
		item.Secret,
	)
	if err != nil {
		span.Status = sentry.SpanStatusInternalError
		return nil, errors.Wrap(err, "failed to decrypt secret")
	}

	span.Status = sentry.SpanStatusOK

	return &SecretData{
		SecretId: secretId,
		Kind:     item.Kind,
		Value:    string(decrypted),
	}, nil
}

func (b *baseSecretsRepository) Delete(
	ctx context.Context,
	secretId ID[Secret],
) error {
	span := crumbs.StartFnTrace(ctx)
	defer span.Finish()

	_, err := b.db.NewDelete().
		Model(new(Secret)).
		Where(`"secret"."account_id" = ?`, b.AccountId()).
		Where(`"secret"."secret_id" = ?`, secretId).
		Exec(span.Context())
	return errors.Wrap(err, "failed to delete secret")
}
