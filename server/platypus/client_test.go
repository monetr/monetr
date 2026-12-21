package platypus

import (
	"testing"
	"time"

	"github.com/benbjohnson/clock"
	"github.com/brianvoe/gofakeit/v7"
	"github.com/jarcoal/httpmock"
	"github.com/monetr/monetr/server/config"
	"github.com/monetr/monetr/server/internal/fixtures"
	"github.com/monetr/monetr/server/internal/mock_plaid"
	"github.com/monetr/monetr/server/internal/testutils"
	"github.com/monetr/monetr/server/models"
	"github.com/monetr/monetr/server/repository"
	"github.com/monetr/monetr/server/secrets"
	plaid "github.com/plaid/plaid-go/v51"
	"github.com/stretchr/testify/assert"
)

//nolint:paralleltest // httpmock.Activate swaps http.DefaultTransport
func TestPlaidClient_GetAccount(t *testing.T) {
	t.Run("simple", func(t *testing.T) {
		clock := clock.New()

		httpmock.Activate()
		defer httpmock.DeactivateAndReset()

		log := testutils.GetLog(t)
		kms := secrets.NewPlaintextKMS()
		db := testutils.GetPgDatabase(t)
		user, _ := fixtures.GivenIHaveABasicAccount(t, clock)
		plaidLink := fixtures.GivenIHaveAPlaidLink(t, clock, user)

		secret, err := repository.NewSecretsRepository(
			log,
			clock,
			db,
			kms,
			plaidLink.AccountId,
		).Read(t.Context(), plaidLink.PlaidLink.SecretId)
		assert.NoError(t, err, "must be able to read the secret")

		account := mock_plaid.BankAccountFixture(t)

		mock_plaid.MockGetAccounts(t, []*plaid.AccountBase{
			account,
		})

		client := NewPlaid(
			log,
			clock,
			secrets.NewPlaintextKMS(),
			nil,
			config.Plaid{
				ClientID:     gofakeit.UUID(),
				ClientSecret: gofakeit.UUID(),
				Environment:  plaid.Environments.Sandbox,
			},
		)

		link := &models.Link{
			LinkId:    "link_foo",
			AccountId: user.AccountId,
		}

		platypus, err := client.NewClient(
			t.Context(),
			link,
			secret.Value,
			gofakeit.UUID(),
		)
		assert.NoError(t, err, "should create platypus")
		assert.NotNil(t, platypus, "should not be nil")

		accounts, err := platypus.GetAccounts(
			t.Context(),
			account.GetAccountID(),
		)
		assert.NoError(t, err, "should not return an error retrieving accounts")
		assert.NotEmpty(t, accounts, "should return some accounts")
	})
}

//nolint:paralleltest // httpmock.Activate swaps http.DefaultTransport
func TestPlaidClient_GetAccountsRaw(t *testing.T) {
	t.Run("simple", func(t *testing.T) {
		clock := clock.New()

		httpmock.Activate()
		defer httpmock.DeactivateAndReset()

		log := testutils.GetLog(t)
		kms := secrets.NewPlaintextKMS()
		db := testutils.GetPgDatabase(t)
		user, _ := fixtures.GivenIHaveABasicAccount(t, clock)
		plaidLink := fixtures.GivenIHaveAPlaidLink(t, clock, user)

		secret, err := repository.NewSecretsRepository(
			log,
			clock,
			db,
			kms,
			plaidLink.AccountId,
		).Read(t.Context(), plaidLink.PlaidLink.SecretId)
		assert.NoError(t, err, "must be able to read the secret")

		account := mock_plaid.BankAccountFixture(t)

		mock_plaid.MockGetAccounts(t, []*plaid.AccountBase{
			account,
		})

		client := NewPlaid(
			log,
			clock,
			secrets.NewPlaintextKMS(),
			nil,
			config.Plaid{
				ClientID:     gofakeit.UUID(),
				ClientSecret: gofakeit.UUID(),
				Environment:  plaid.Environments.Sandbox,
			},
		)

		link := &models.Link{
			LinkId:    "link_foo",
			AccountId: user.AccountId,
		}

		platypus, err := client.NewClient(
			t.Context(),
			link,
			secret.Value,
			gofakeit.UUID(),
		)
		assert.NoError(t, err, "should create platypus")
		assert.NotNil(t, platypus, "should not be nil")

		result, err := platypus.GetAccountsRaw(t.Context())
		assert.NoError(t, err, "should not return an error retrieving accounts")
		assert.NotNil(t, result, "should return a response")
		assert.Len(t, result.Accounts, 1, "should return the one account")
		assert.Equal(
			t,
			account.GetAccountID(),
			result.Accounts[0].GetAccountID(),
			"should return the same account",
		)
	})
}

//nolint:paralleltest // httpmock.Activate swaps http.DefaultTransport
func TestPlaidClient_GetAllTransactions(t *testing.T) {
	t.Run("simple", func(t *testing.T) {
		clock := clock.New()

		httpmock.Activate()
		defer httpmock.DeactivateAndReset()

		log := testutils.GetLog(t)
		kms := secrets.NewPlaintextKMS()
		db := testutils.GetPgDatabase(t)
		user, _ := fixtures.GivenIHaveABasicAccount(t, clock)
		plaidLink := fixtures.GivenIHaveAPlaidLink(t, clock, user)

		secret, err := repository.NewSecretsRepository(
			log,
			clock,
			db,
			kms,
			plaidLink.AccountId,
		).Read(t.Context(), plaidLink.PlaidLink.SecretId)
		assert.NoError(t, err, "must be able to read the secret")

		account := mock_plaid.BankAccountFixture(t)

		end := time.Now()
		start := end.Add(-7 * 24 * time.Hour)
		mock_plaid.MockGetRandomTransactions(t, start, end, 5000, []string{
			account.GetAccountID(),
		})

		platypus := NewPlaid(log, clock, kms, db, config.Plaid{
			ClientID:     gofakeit.UUID(),
			ClientSecret: gofakeit.UUID(),
			Environment:  plaid.Environments.Sandbox,
		})

		link := &models.Link{
			LinkId:    "link_foo",
			AccountId: user.AccountId,
		}

		client, err := platypus.NewClient(
			t.Context(),
			link,
			secret.Value,
			gofakeit.UUID(),
		)
		assert.NoError(t, err, "should create platypus")
		assert.NotNil(t, client, "should not be nil")

		transactions, err := client.GetAllTransactions(
			t.Context(),
			start,
			end,
			[]string{
				account.GetAccountID(),
			},
		)
		assert.NoError(t, err, "should not return an error")
		assert.NotEmpty(t, transactions, "should return a few transactions")
		assert.Equal(t, map[string]int{
			"POST https://sandbox.plaid.com/transactions/get": 11,
		}, httpmock.GetCallCountInfo(), "API calls should match")
	})
}

//nolint:paralleltest // httpmock.Activate swaps http.DefaultTransport
func TestPlaidClient_UpdateItem(t *testing.T) {
	t.Run("simple", func(t *testing.T) {
		clock := clock.New()

		httpmock.Activate()
		defer httpmock.DeactivateAndReset()

		log := testutils.GetLog(t)
		kms := secrets.NewPlaintextKMS()
		db := testutils.GetPgDatabase(t)
		user, _ := fixtures.GivenIHaveABasicAccount(t, clock)
		plaidLink := fixtures.GivenIHaveAPlaidLink(t, clock, user)

		secret, err := repository.NewSecretsRepository(
			log,
			clock,
			db,
			kms,
			plaidLink.AccountId,
		).Read(t.Context(), plaidLink.PlaidLink.SecretId)
		assert.NoError(t, err, "must be able to read the secret")

		mock_plaid.MockCreateLinkToken(t)

		platypus := NewPlaid(log, clock, kms, db, config.Plaid{
			ClientID:     gofakeit.UUID(),
			ClientSecret: gofakeit.UUID(),
			Environment:  plaid.Environments.Sandbox,
			OAuthDomain:  "localhost",
		})

		link := &models.Link{
			LinkId:    "link_foo",
			AccountId: user.AccountId,
		}

		client, err := platypus.NewClient(
			t.Context(),
			link,
			secret.Value,
			gofakeit.UUID(),
		)
		assert.NoError(t, err, "should create client")
		assert.NotNil(t, client, "should not be nil")

		linkToken, err := client.UpdateItem(t.Context(), false)
		assert.NoError(
			t,
			err,
			"should not return an error creating an update link token",
		)
		assert.NotEmpty(t, linkToken.Token(), "must not be empty")
	})
}
