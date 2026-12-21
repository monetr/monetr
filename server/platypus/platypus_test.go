package platypus

import (
	"testing"

	"github.com/benbjohnson/clock"
	"github.com/brianvoe/gofakeit/v7"
	"github.com/jarcoal/httpmock"
	"github.com/monetr/monetr/server/config"
	"github.com/monetr/monetr/server/internal/mock_plaid"
	"github.com/monetr/monetr/server/internal/testutils"
	"github.com/monetr/monetr/server/secrets"
	plaid "github.com/plaid/plaid-go/v51"
	"github.com/stretchr/testify/assert"
)

//nolint:paralleltest // httpmock.Activate swaps http.DefaultTransport
func TestPlaid_CreateLinkToken(t *testing.T) {
	t.Run("simple", func(t *testing.T) {
		clock := clock.New()

		httpmock.Activate()
		defer httpmock.DeactivateAndReset()

		log := testutils.GetLog(t)
		kms := secrets.NewPlaintextKMS()
		db := testutils.GetPgDatabase(t)

		mock_plaid.MockCreateLinkToken(t)

		platypus := NewPlaid(log, clock, kms, db, config.Plaid{
			ClientID:     gofakeit.UUID(),
			ClientSecret: gofakeit.UUID(),
			Environment:  plaid.Environments.Sandbox,
			OAuthDomain:  "localhost",
		})

		linkToken, err := platypus.CreateLinkToken(
			t.Context(),
			LinkTokenOptions{
				ClientUserID:             "1234",
				LegalName:                gofakeit.Name(),
				PhoneNumber:              nil,
				PhoneNumberVerifiedTime:  nil,
				EmailAddress:             gofakeit.Email(),
				EmailAddressVerifiedTime: nil,
				UpdateMode:               false,
			},
		)
		assert.NoError(
			t,
			err,
			"should not return an error creating a link token",
		)
		assert.NotEmpty(t, linkToken.Token(), "must not be empty")
		assert.Equal(t, map[string]int{
			"POST https://sandbox.plaid.com/link/token/create": 1,
		}, httpmock.GetCallCountInfo(), "API calls should match expected")
	})

	t.Run("with webhook", func(t *testing.T) {
		clock := clock.New()

		httpmock.Activate()
		defer httpmock.DeactivateAndReset()

		log := testutils.GetLog(t)
		kms := secrets.NewPlaintextKMS()
		db := testutils.GetPgDatabase(t)

		mock_plaid.MockCreateLinkToken(t)

		platypus := NewPlaid(log, clock, kms, db, config.Plaid{
			ClientID:        gofakeit.UUID(),
			ClientSecret:    gofakeit.UUID(),
			Environment:     plaid.Environments.Sandbox,
			OAuthDomain:     "localhost",
			WebhooksEnabled: true,
			WebhooksDomain:  "monetr.mini",
		})

		linkToken, err := platypus.CreateLinkToken(
			t.Context(),
			LinkTokenOptions{
				ClientUserID:             "1234",
				LegalName:                gofakeit.Name(),
				PhoneNumber:              nil,
				PhoneNumberVerifiedTime:  nil,
				EmailAddress:             gofakeit.Email(),
				EmailAddressVerifiedTime: nil,
				UpdateMode:               false,
			},
		)
		assert.NoError(
			t,
			err,
			"should not return an error creating a link token",
		)
		assert.NotEmpty(t, linkToken.Token(), "must not be empty")
		assert.Equal(t, map[string]int{
			"POST https://sandbox.plaid.com/link/token/create": 1,
		}, httpmock.GetCallCountInfo(), "API calls should match expected")
	})

	t.Run("failure", func(t *testing.T) {
		clock := clock.New()

		httpmock.Activate()
		defer httpmock.DeactivateAndReset()

		log := testutils.GetLog(t)
		kms := secrets.NewPlaintextKMS()
		db := testutils.GetPgDatabase(t)

		mock_plaid.MockCreateLinkTokenFailure(t)

		platypus := NewPlaid(log, clock, kms, db, config.Plaid{
			ClientID:     gofakeit.UUID(),
			ClientSecret: gofakeit.UUID(),
			Environment:  plaid.Environments.Sandbox,
			OAuthDomain:  "localhost",
		})

		linkToken, err := platypus.CreateLinkToken(
			t.Context(),
			LinkTokenOptions{
				ClientUserID:             "1234",
				LegalName:                gofakeit.Name(),
				PhoneNumber:              nil,
				PhoneNumberVerifiedTime:  nil,
				EmailAddress:             gofakeit.Email(),
				EmailAddressVerifiedTime: nil,
				UpdateMode:               false,
			},
		)
		assert.EqualError(
			t,
			err,
			"failed to create link token: plaid API call failed with [API_ERROR - INTERNAL_SERVER_ERROR]",
		)
		assert.Nil(
			t,
			linkToken,
			"link token should be nil in the event of an error",
		)
		assert.Equal(t, map[string]int{
			"POST https://sandbox.plaid.com/link/token/create": 1,
		}, httpmock.GetCallCountInfo(), "API calls should match expected")
	})
}
