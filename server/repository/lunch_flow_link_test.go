package repository_test

import (
	"testing"
	"time"

	"github.com/benbjohnson/clock"
	"github.com/monetr/monetr/server/internal/fixtures"
	"github.com/monetr/monetr/server/internal/testutils"
	"github.com/monetr/monetr/server/models"
	"github.com/monetr/monetr/server/repository"
	"github.com/monetr/monetr/server/secrets"
	"github.com/stretchr/testify/assert"
)

func TestRepositoryBase_CreateLunchFlowLink(t *testing.T) {
	t.Parallel()

	t.Run("simple", func(t *testing.T) {
		t.Parallel()

		clock := clock.NewMock()
		log := testutils.GetLog(t)
		kms := secrets.NewPlaintextKMS()
		db := testutils.GetPgDatabase(t)
		user, _ := fixtures.GivenIHaveABasicAccount(t, clock)
		secretsRepo := repository.NewSecretsRepository(
			log,
			clock,
			db,
			kms,
			user.AccountId,
		)

		secret := repository.SecretData{
			Kind:  models.SecretKindLunchFlow,
			Value: "Bogus secret for Lunch Flow",
		}
		err := secretsRepo.Store(t.Context(), &secret)
		assert.NoError(
			t,
			err,
			"should be able to store the secret successfully",
		)
		assert.NotZero(t, secret.SecretId, "secret Id should now be set")

		repo := repository.NewRepositoryFromSession(
			clock,
			user.UserId,
			user.AccountId,
			db,
			log,
		)

		link := models.LunchFlowLink{
			Name:      "Testing",
			SecretId:  secret.SecretId,
			ApiUrl:    "https://example.com/",
			Status:    models.LunchFlowLinkStatusActive,
			CreatedBy: user.UserId,
		}
		err = repo.CreateLunchFlowLink(t.Context(), &link)
		assert.NoError(
			t,
			err,
			"Must be able to create a lunch flow link without error",
		)
		assert.NotEmpty(
			t,
			link.LunchFlowLinkId,
			"Must have generated a new lunch flow link ID",
		)
	})
}

func TestRepositoryBase_UpdateLunchFlowLink(t *testing.T) {
	t.Parallel()

	t.Run("simple", func(t *testing.T) {
		t.Parallel()

		clock := clock.NewMock()
		log := testutils.GetLog(t)
		kms := secrets.NewPlaintextKMS()
		db := testutils.GetPgDatabase(t)
		user, _ := fixtures.GivenIHaveABasicAccount(t, clock)
		secretsRepo := repository.NewSecretsRepository(
			log,
			clock,
			db,
			kms,
			user.AccountId,
		)

		secret := repository.SecretData{
			Kind:  models.SecretKindLunchFlow,
			Value: "Bogus secret for Lunch Flow",
		}
		err := secretsRepo.Store(t.Context(), &secret)
		assert.NoError(
			t,
			err,
			"should be able to store the secret successfully",
		)
		assert.NotZero(t, secret.SecretId, "secret Id should now be set")

		repo := repository.NewRepositoryFromSession(
			clock,
			user.UserId,
			user.AccountId,
			db,
			log,
		)

		link := models.LunchFlowLink{
			Name:      "Testing",
			SecretId:  secret.SecretId,
			ApiUrl:    "https://example.com/",
			Status:    models.LunchFlowLinkStatusActive,
			CreatedBy: user.UserId,
		}
		err = repo.CreateLunchFlowLink(t.Context(), &link)
		assert.NoError(
			t,
			err,
			"Must be able to create a lunch flow link without error",
		)
		assert.NotEmpty(
			t,
			link.LunchFlowLinkId,
			"Must have generated a new lunch flow link ID",
		)

		link.Name = "Updated name"

		err = repo.UpdateLunchFlowLink(t.Context(), &link)
		assert.NoError(
			t,
			err,
			"Must be able to create a lunch flow link without error",
		)

		readLink, err := repo.GetLunchFlowLink(
			t.Context(),
			link.LunchFlowLinkId,
		)
		assert.NoError(
			t,
			err,
			"Must be able to create a lunch flow link without error",
		)
		assert.NotEmpty(
			t,
			link.LunchFlowLinkId,
			"Must have generated a new lunch flow link ID",
		)
		// UpdatedAt is set by the model hook with the real time, not the mock
		// clock, so it won't survive the round trip exactly.
		assert.WithinDuration(
			t,
			link.UpdatedAt,
			readLink.UpdatedAt,
			time.Millisecond,
		)
		readLink.UpdatedAt = link.UpdatedAt
		assert.EqualValues(t, link, *readLink, "should match after updates")
	})
}
