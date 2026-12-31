package encryption_jobs

import (
	"github.com/monetr/monetr/server/internal/myownsanity"
	"github.com/monetr/monetr/server/models"
	"github.com/monetr/monetr/server/queue"
	"github.com/monetr/monetr/server/repository"
	"github.com/pkg/errors"
)

const backfillBatchSize = 100

// BackfillEncryptionCron will store an encrypted copy of every secret that was
// created before encryption was set up. Each row is only updated if it still
// does not have an encrypted copy, that way the backfill can never write over a
// newer value like a Plaid re-auth. Rows that fail are skipped and will be
// tried again on the next run.
func BackfillEncryptionCron(ctx queue.Context) error {
	// Encryption has not been set up on this install yet, nothing to backfill.
	if ctx.Encryption() == nil {
		return nil
	}

	return myownsanity.FirstError(
		backfillPlaidLinks(ctx),
		backfillLunchFlowLinks(ctx),
		backfillSimpleFinLinks(ctx),
		backfillLogins(ctx),
	)
}

func backfillPlaidLinks(ctx queue.Context) error {
	var after models.ID[models.PlaidLink]
	for {
		var links []models.PlaidLink
		if err := ctx.DB().NewSelect().
			Model(&links).
			Where(`"plaid_link"."key_encryption_key_id" IS NULL`).
			Where(`"plaid_link"."plaid_link_id" > ?`, after).
			Order(`plaid_link.plaid_link_id`).
			Limit(backfillBatchSize).
			Scan(ctx); err != nil {
			return errors.Wrap(err, "failed to retrieve Plaid links to encrypt")
		}

		for i := range links {
			link := &links[i]
			after = link.PlaidLinkId
			log := ctx.Log().With(
				"accountId", link.AccountId,
				"plaidLinkId", link.PlaidLinkId,
			)

			secret, err := repository.NewSecretsRepository(
				log,
				ctx.Clock(),
				ctx.DB(),
				ctx.KMS(),
				link.AccountId,
			).Read(ctx, link.SecretId)
			if err != nil {
				log.WarnContext(ctx, "failed to read Plaid link secret to encrypt", "err", err)
				continue
			}

			encrypted, err := encrypt(ctx, link, models.PlaidLinkSecret{
				AccessToken: secret.Value,
			})
			if err != nil {
				log.WarnContext(ctx, "failed to encrypt Plaid link secret", "err", err)
				continue
			}

			if _, err := ctx.DB().NewUpdate().
				Model(&models.PlaidLink{}).
				Set(`"key_encryption_key_id" = ?`, encrypted.KeyEncryptionKeyId).
				Set(`"encrypted_data" = ?`, encrypted.EncryptedData).
				Where(`"plaid_link"."account_id" = ?`, link.AccountId).
				Where(`"plaid_link"."plaid_link_id" = ?`, link.PlaidLinkId).
				Where(`"plaid_link"."key_encryption_key_id" IS NULL`).
				Exec(ctx); err != nil {
				log.WarnContext(ctx, "failed to store encrypted Plaid link secret", "err", err)
			}
		}

		if len(links) < backfillBatchSize {
			return nil
		}
	}
}

func backfillLunchFlowLinks(ctx queue.Context) error {
	var after models.ID[models.LunchFlowLink]
	for {
		var links []models.LunchFlowLink
		if err := ctx.DB().NewSelect().
			Model(&links).
			Where(`"lunch_flow_link"."key_encryption_key_id" IS NULL`).
			Where(`"lunch_flow_link"."lunch_flow_link_id" > ?`, after).
			Order(`lunch_flow_link.lunch_flow_link_id`).
			Limit(backfillBatchSize).
			Scan(ctx); err != nil {
			return errors.Wrap(err, "failed to retrieve Lunch Flow links to encrypt")
		}

		for i := range links {
			link := &links[i]
			after = link.LunchFlowLinkId
			log := ctx.Log().With(
				"accountId", link.AccountId,
				"lunchFlowLinkId", link.LunchFlowLinkId,
			)

			secret, err := repository.NewSecretsRepository(
				log,
				ctx.Clock(),
				ctx.DB(),
				ctx.KMS(),
				link.AccountId,
			).Read(ctx, link.SecretId)
			if err != nil {
				log.WarnContext(ctx, "failed to read Lunch Flow link secret to encrypt", "err", err)
				continue
			}

			encrypted, err := encrypt(ctx, link, models.LunchFlowLinkSecret{
				APIKey: secret.Value,
			})
			if err != nil {
				log.WarnContext(ctx, "failed to encrypt Lunch Flow link secret", "err", err)
				continue
			}

			if _, err := ctx.DB().NewUpdate().
				Model(&models.LunchFlowLink{}).
				Set(`"key_encryption_key_id" = ?`, encrypted.KeyEncryptionKeyId).
				Set(`"encrypted_data" = ?`, encrypted.EncryptedData).
				Where(`"lunch_flow_link"."account_id" = ?`, link.AccountId).
				Where(`"lunch_flow_link"."lunch_flow_link_id" = ?`, link.LunchFlowLinkId).
				Where(`"lunch_flow_link"."key_encryption_key_id" IS NULL`).
				Exec(ctx); err != nil {
				log.WarnContext(ctx, "failed to store encrypted Lunch Flow link secret", "err", err)
			}
		}

		if len(links) < backfillBatchSize {
			return nil
		}
	}
}

func backfillSimpleFinLinks(ctx queue.Context) error {
	var after models.ID[models.SimpleFinLink]
	for {
		var links []models.SimpleFinLink
		if err := ctx.DB().NewSelect().
			Model(&links).
			Where(`"simplefin_link"."key_encryption_key_id" IS NULL`).
			Where(`"simplefin_link"."simplefin_link_id" > ?`, after).
			Order(`simplefin_link.simplefin_link_id`).
			Limit(backfillBatchSize).
			Scan(ctx); err != nil {
			return errors.Wrap(err, "failed to retrieve SimpleFIN links to encrypt")
		}

		for i := range links {
			link := &links[i]
			after = link.SimpleFinLinkId
			log := ctx.Log().With(
				"accountId", link.AccountId,
				"simpleFinLinkId", link.SimpleFinLinkId,
			)

			secret, err := repository.NewSecretsRepository(
				log,
				ctx.Clock(),
				ctx.DB(),
				ctx.KMS(),
				link.AccountId,
			).Read(ctx, link.SecretId)
			if err != nil {
				log.WarnContext(ctx, "failed to read SimpleFIN link secret to encrypt", "err", err)
				continue
			}

			encrypted, err := encrypt(ctx, link, models.SimpleFinLinkSecret{
				Secret: secret.Value,
			})
			if err != nil {
				log.WarnContext(ctx, "failed to encrypt SimpleFIN link secret", "err", err)
				continue
			}

			if _, err := ctx.DB().NewUpdate().
				Model(&models.SimpleFinLink{}).
				Set(`"key_encryption_key_id" = ?`, encrypted.KeyEncryptionKeyId).
				Set(`"encrypted_data" = ?`, encrypted.EncryptedData).
				Where(`"simplefin_link"."account_id" = ?`, link.AccountId).
				Where(`"simplefin_link"."simplefin_link_id" = ?`, link.SimpleFinLinkId).
				Where(`"simplefin_link"."key_encryption_key_id" IS NULL`).
				Exec(ctx); err != nil {
				log.WarnContext(ctx, "failed to store encrypted SimpleFIN link secret", "err", err)
			}
		}

		if len(links) < backfillBatchSize {
			return nil
		}
	}
}

func backfillLogins(ctx queue.Context) error {
	var after models.ID[models.Login]
	for {
		var logins []models.Login
		if err := ctx.DB().NewSelect().
			Model(&logins).
			Where(`"login"."totp" IS NOT NULL`).
			Where(`"login"."key_encryption_key_id" IS NULL`).
			Where(`"login"."login_id" > ?`, after).
			Order(`login.login_id`).
			Limit(backfillBatchSize).
			Scan(ctx); err != nil {
			return errors.Wrap(err, "failed to retrieve logins to encrypt")
		}

		for i := range logins {
			login := &logins[i]
			after = login.LoginId
			log := ctx.Log().With(
				"loginId", login.LoginId,
			)

			encrypted, err := encrypt(ctx, login, models.LoginMFASecret{
				TOTP:              login.TOTP,
				TOTPRecoveryCodes: login.TOTPRecoveryCodes,
			})
			if err != nil {
				log.WarnContext(ctx, "failed to encrypt login TOTP settings", "err", err)
				continue
			}

			if _, err := ctx.DB().NewUpdate().
				Model(&models.Login{}).
				Set(`"key_encryption_key_id" = ?`, encrypted.KeyEncryptionKeyId).
				Set(`"encrypted_data" = ?`, encrypted.EncryptedData).
				Where(`"login"."login_id" = ?`, login.LoginId).
				Where(`"login"."key_encryption_key_id" IS NULL`).
				Exec(ctx); err != nil {
				log.WarnContext(ctx, "failed to store encrypted login TOTP settings", "err", err)
			}
		}

		if len(logins) < backfillBatchSize {
			return nil
		}
	}
}

func encrypt[M any, T any](
	ctx queue.Context,
	model *M,
	value T,
) (*models.Encrypted[T], error) {
	aad, err := models.EncryptionAAD(model)
	if err != nil {
		return nil, err
	}

	var encrypted models.Encrypted[T]
	if err := encrypted.Encrypt(ctx, ctx.Encryption(), aad, value); err != nil {
		return nil, err
	}
	return &encrypted, nil
}
