package controller_test

import (
	"errors"
	"net/http"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/jarcoal/httpmock"
	"github.com/monetr/monetr/server/datasources/plaid/plaid_jobs"
	"github.com/monetr/monetr/server/internal/fixtures"
	"github.com/monetr/monetr/server/internal/mock_plaid"
	"github.com/monetr/monetr/server/internal/mockqueue"
	"github.com/monetr/monetr/server/internal/testutils"
	"github.com/monetr/monetr/server/models"
	"github.com/monetr/monetr/server/repository"
	"github.com/monetr/monetr/server/secrets"
	plaid "github.com/plaid/plaid-go/v51"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func TestPostTokenCallback(t *testing.T) {
	t.Run("cant retrieve accounts", func(t *testing.T) {
		httpmock.Activate()
		defer httpmock.DeactivateAndReset()

		_, e := NewTestApplication(t)
		token := GivenIHaveToken(t, e)

		publicToken := mock_plaid.MockExchangePublicToken(t)
		mock_plaid.MockGetAccounts(t, nil)

		response := e.POST("/api/plaid/link/token/callback").
			WithCookie(TestCookieName, token).
			WithJSON(map[string]any{
				"publicToken":     publicToken,
				"institutionId":   "123",
				"institutionName": gofakeit.Company(),
				"accountIds": []string{
					gofakeit.UUID(),
				},
			}).
			Expect()

		response.Status(http.StatusInternalServerError)
		response.JSON().Path("$.error").String().IsEqual("could not retrieve details for any accounts")
	})

	t.Run("without encryption", func(t *testing.T) {
		// Installs that haven't set up encryption yet must still be able to link,
		// with the access token only in the secrets table.
		httpmock.Activate()
		defer httpmock.DeactivateAndReset()

		app, e := NewTestApplication(t)
		token := GivenIHaveToken(t, e)

		publicToken := mock_plaid.MockExchangePublicToken(t)
		mock_plaid.MockGetAccounts(t, []*plaid.AccountBase{
			mock_plaid.BankAccountFixture(t),
		})

		app.Queue.EXPECT().
			WithTransaction(
				gomock.Any(),
			).
			Return(app.Queue)
		app.Queue.EXPECT().
			EnqueueAt(
				gomock.Any(),
				mockqueue.EqQueue(plaid_jobs.SyncPlaid),
				gomock.Any(),
				gomock.Any(),
			).
			MaxTimes(1).
			Return(nil)

		var linkId models.ID[models.Link]
		{ // Create the Plaid link
			response := e.POST("/api/plaid/link/token/callback").
				WithCookie(TestCookieName, token).
				WithJSON(map[string]any{
					"publicToken":     publicToken,
					"institutionId":   "123",
					"institutionName": gofakeit.Company(),
					"accountIds": []string{
						gofakeit.UUID(),
					},
				}).
				Expect()

			response.Status(http.StatusOK)
			linkId = models.ID[models.Link](response.JSON().Path("$.linkId").String().Raw())
			assert.NotZero(t, linkId, "must be able to extract the link ID")
		}

		db := testutils.GetPgDatabase(t)
		var link models.Link
		err := db.NewSelect().
			Model(&link).
			Relation("PlaidLink").
			Where(`"link"."link_id" = ?`, linkId).
			Scan(t.Context())
		require.NoError(t, err, "must be able to read the Plaid link")
		require.NotNil(t, link.PlaidLink, "must have a Plaid link")
		assert.False(t, link.PlaidLink.IsEncrypted(), "should not store an encrypted access token without encryption")

		secret, err := repository.NewSecretsRepository(
			testutils.GetLog(t),
			app.Clock,
			db,
			secrets.NewPlaintextKMS(),
			link.AccountId,
		).Read(t.Context(), link.PlaidLink.SecretId)
		require.NoError(t, err, "must be able to read the access token from the secrets table")
		assert.NotEmpty(t, secret.Value, "access token should be stored in the secrets table")
	})

	t.Run("with encryption", func(t *testing.T) {
		httpmock.Activate()
		defer httpmock.DeactivateAndReset()

		app, e := NewTestApplicationWithEncryption(t)
		token := GivenIHaveToken(t, e)

		publicToken := mock_plaid.MockExchangePublicToken(t)
		mock_plaid.MockGetAccounts(t, []*plaid.AccountBase{
			mock_plaid.BankAccountFixture(t),
		})

		app.Queue.EXPECT().
			WithTransaction(
				gomock.Any(),
			).
			Return(app.Queue)
		app.Queue.EXPECT().
			EnqueueAt(
				gomock.Any(),
				mockqueue.EqQueue(plaid_jobs.SyncPlaid),
				gomock.Any(),
				gomock.Any(),
			).
			MaxTimes(1).
			Return(nil)

		var linkId models.ID[models.Link]
		{ // Create the Plaid link
			response := e.POST("/api/plaid/link/token/callback").
				WithCookie(TestCookieName, token).
				WithJSON(map[string]any{
					"publicToken":     publicToken,
					"institutionId":   "123",
					"institutionName": gofakeit.Company(),
					"accountIds": []string{
						gofakeit.UUID(),
					},
				}).
				Expect()

			response.Status(http.StatusOK)
			linkId = models.ID[models.Link](response.JSON().Path("$.linkId").String().Raw())
			assert.NotZero(t, linkId, "must be able to extract the link ID")
		}

		db := testutils.GetPgDatabase(t)
		var link models.Link
		err := db.NewSelect().
			Model(&link).
			Relation("PlaidLink").
			Where(`"link"."link_id" = ?`, linkId).
			Scan(t.Context())
		assert.NoError(t, err, "must be able to read the Plaid link")
		require.NotNil(t, link.PlaidLink, "must have a Plaid link")
		assert.True(t, link.PlaidLink.IsEncrypted(), "should store the encrypted access token on the link")

		aad, err := models.EncryptionAAD(link.PlaidLink)
		assert.NoError(t, err, "must be able to build the link AAD")
		result, err := link.PlaidLink.Decrypt(t.Context(), app.Encryption, aad)
		assert.NoError(t, err, "should decrypt the access token")

		// Both copies of the access token have to match until the secrets table is
		// removed.
		secret, err := repository.NewSecretsRepository(
			testutils.GetLog(t),
			app.Clock,
			db,
			secrets.NewPlaintextKMS(),
			link.AccountId,
		).Read(t.Context(), link.PlaidLink.SecretId)
		require.NoError(t, err, "must be able to read the access token from the secrets table")
		assert.NotEmpty(t, result.AccessToken, "decrypted access token should not be empty")
		assert.Equal(t, secret.Value, result.AccessToken, "decrypted access token should match the secrets table")
	})
}

func TestUpdatePlaidTokenCallback(t *testing.T) {
	t.Run("with encryption", func(t *testing.T) {
		httpmock.Activate()
		defer httpmock.DeactivateAndReset()

		app, e := NewTestApplicationWithEncryption(t)
		token := GivenIHaveToken(t, e)

		// Every exchange of this public token returns a new access token, so the
		// update below gets a different token than the create did.
		publicToken := mock_plaid.MockExchangePublicToken(t)
		mock_plaid.MockGetAccounts(t, []*plaid.AccountBase{
			mock_plaid.BankAccountFixture(t),
		})

		app.Queue.EXPECT().
			WithTransaction(
				gomock.Any(),
			).
			Times(2).
			Return(app.Queue)
		app.Queue.EXPECT().
			EnqueueAt(
				gomock.Any(),
				mockqueue.EqQueue(plaid_jobs.SyncPlaid),
				gomock.Any(),
				gomock.Any(),
			).
			Times(2).
			Return(nil)

		var linkId models.ID[models.Link]
		{ // Create the Plaid link
			response := e.POST("/api/plaid/link/token/callback").
				WithCookie(TestCookieName, token).
				WithJSON(map[string]any{
					"publicToken":     publicToken,
					"institutionId":   "123",
					"institutionName": gofakeit.Company(),
					"accountIds": []string{
						gofakeit.UUID(),
					},
				}).
				Expect()

			response.Status(http.StatusOK)
			linkId = models.ID[models.Link](response.JSON().Path("$.linkId").String().Raw())
			assert.NotZero(t, linkId, "must be able to extract the link ID")
		}

		db := testutils.GetPgDatabase(t)
		readAccessTokens := func() (encrypted, secret string) {
			var link models.Link
			err := db.NewSelect().
				Model(&link).
				Relation("PlaidLink").
				Where(`"link"."link_id" = ?`, linkId).
				Scan(t.Context())
			require.NoError(t, err, "must be able to read the Plaid link")
			require.NotNil(t, link.PlaidLink, "must have a Plaid link")
			require.True(t, link.PlaidLink.IsEncrypted(), "should store the encrypted access token on the link")

			aad, err := models.EncryptionAAD(link.PlaidLink)
			require.NoError(t, err, "must be able to build the link AAD")
			result, err := link.PlaidLink.Decrypt(t.Context(), app.Encryption, aad)
			require.NoError(t, err, "should decrypt the access token")

			stored, err := repository.NewSecretsRepository(
				testutils.GetLog(t),
				app.Clock,
				db,
				secrets.NewPlaintextKMS(),
				link.AccountId,
			).Read(t.Context(), link.PlaidLink.SecretId)
			require.NoError(t, err, "must be able to read the access token from the secrets table")
			return result.AccessToken, stored.Value
		}

		originalToken, _ := readAccessTokens()

		{ // Update the Plaid link, this exchanges for a new access token
			response := e.POST("/api/plaid/link/update/callback").
				WithCookie(TestCookieName, token).
				WithJSON(map[string]any{
					"linkId":      linkId,
					"publicToken": publicToken,
					"accountIds":  []string{},
				}).
				Expect()

			response.Status(http.StatusOK)
		}

		encryptedToken, secretToken := readAccessTokens()
		assert.NotEqual(t, originalToken, encryptedToken, "encrypted access token should have been replaced")
		assert.Equal(t, secretToken, encryptedToken, "decrypted access token should match the secrets table")
	})
}

func TestPutUpdatePlaidLink(t *testing.T) {
	t.Run("successful with account select enabled", func(t *testing.T) {
		httpmock.Activate()
		defer httpmock.DeactivateAndReset()

		app, e := NewTestApplication(t)
		user, password := fixtures.GivenIHaveABasicAccount(t, app.Clock)
		link := fixtures.GivenIHaveAPlaidLink(t, app.Clock, user)
		token := GivenILogin(t, e, user.Login.Email, password)

		mock_plaid.MockCreateLinkToken(t, func(t *testing.T, request plaid.LinkTokenCreateRequest) {
			assert.NotNil(t, request.Update.AccountSelectionEnabled, "account selection enabled cannot be nil")
			assert.True(t, *request.Update.AccountSelectionEnabled, "account selection enabled must be true")
		})

		response := e.PUT("/api/plaid/link/update/{linkId}").
			WithPath("linkId", link.LinkId).
			WithQuery("update_account_selection", "true").
			WithCookie(TestCookieName, token).
			Expect()

		response.Status(http.StatusOK)
		response.JSON().Path("$.linkToken").String().NotEmpty()
		assert.EqualValues(t, httpmock.GetCallCountInfo(), map[string]int{
			"POST https://sandbox.plaid.com/link/token/create": 1,
		}, "must match expected Plaid API calls")
	})

	t.Run("successful with account select disabled", func(t *testing.T) {
		httpmock.Activate()
		defer httpmock.DeactivateAndReset()

		app, e := NewTestApplication(t)
		user, password := fixtures.GivenIHaveABasicAccount(t, app.Clock)
		link := fixtures.GivenIHaveAPlaidLink(t, app.Clock, user)
		token := GivenILogin(t, e, user.Login.Email, password)

		mock_plaid.MockCreateLinkToken(t, func(t *testing.T, request plaid.LinkTokenCreateRequest) {
			assert.NotNil(t, request.Update.AccountSelectionEnabled, "account selection enabled cannot be nil")
			assert.False(t, *request.Update.AccountSelectionEnabled, "account selection enabled must be false")
		})

		response := e.PUT("/api/plaid/link/update/{linkId}").
			WithPath("linkId", link.LinkId).
			WithCookie(TestCookieName, token).
			Expect()

		response.Status(http.StatusOK)
		response.JSON().Path("$.linkToken").String().NotEmpty()
		assert.EqualValues(t, httpmock.GetCallCountInfo(), map[string]int{
			"POST https://sandbox.plaid.com/link/token/create": 1,
		}, "must match expected Plaid API calls")
	})

	t.Run("manual link", func(t *testing.T) {
		app, e := NewTestApplication(t)
		user, password := fixtures.GivenIHaveABasicAccount(t, app.Clock)
		link := fixtures.GivenIHaveAManualLink(t, app.Clock, user)
		token := GivenILogin(t, e, user.Login.Email, password)

		response := e.PUT("/api/plaid/link/update/{linkId}").
			WithPath("linkId", link.LinkId).
			WithQuery("update_account_selection", "true").
			WithCookie(TestCookieName, token).
			Expect()

		response.Status(http.StatusBadRequest)
		response.JSON().Path("$.error").String().IsEqual("cannot update a non-Plaid link")
	})

	t.Run("missing link ID", func(t *testing.T) {
		_, e := NewTestApplication(t)
		token := GivenIHaveToken(t, e)

		response := e.PUT("/api/plaid/link/update/-1").
			WithQuery("update_account_selection", "true").
			WithCookie(TestCookieName, token).
			Expect()

		response.Status(http.StatusBadRequest)
		response.JSON().Path("$.error").String().IsEqual("must specify a valid link Id")
	})

	t.Run("bad link ID", func(t *testing.T) {
		_, e := NewTestApplication(t)
		token := GivenIHaveToken(t, e)

		response := e.PUT("/api/plaid/link/update/0").
			WithQuery("update_account_selection", "true").
			WithCookie(TestCookieName, token).
			Expect()

		response.Status(http.StatusBadRequest)
		response.JSON().Path("$.error").String().IsEqual("must specify a valid link Id")
	})

	t.Run("missing link", func(t *testing.T) {
		_, e := NewTestApplication(t)
		token := GivenIHaveToken(t, e)

		response := e.PUT("/api/plaid/link/update/link_bogus").
			WithCookie(TestCookieName, token).
			Expect()

		response.Status(http.StatusNotFound)
		response.JSON().Path("$.error").String().IsEqual("failed to retrieve link: record does not exist")
	})
}

func TestPostSyncPlaidManually(t *testing.T) {
	t.Parallel()

	t.Run("successful with account select enabled", func(t *testing.T) {
		t.Parallel()

		app, e := NewTestApplication(t)

		user, password := fixtures.GivenIHaveABasicAccount(t, app.Clock)
		link := fixtures.GivenIHaveAPlaidLink(t, app.Clock, user)
		token := GivenILogin(t, e, user.Login.Email, password)

		app.Queue.EXPECT().
			WithTransaction(
				gomock.Any(),
			).
			Return(app.Queue)
		app.Queue.EXPECT().
			EnqueueAt(
				gomock.Any(),
				mockqueue.EqQueue(plaid_jobs.SyncPlaid),
				gomock.Any(),
				gomock.Eq(plaid_jobs.SyncPlaidArguments{
					AccountId: link.AccountId,
					LinkId:    link.LinkId,
					Trigger:   "manual",
				}),
			).
			MaxTimes(1).
			Return(nil)

		response := e.POST("/api/plaid/link/sync").
			WithJSON(map[string]any{
				"linkId": link.LinkId,
			}).
			WithCookie(TestCookieName, token).
			Expect()

		response.Status(http.StatusAccepted)
	})

	t.Run("fails on subsequent attempt", func(t *testing.T) {
		t.Parallel()

		app, e := NewTestApplication(t)

		user, password := fixtures.GivenIHaveABasicAccount(t, app.Clock)
		link := fixtures.GivenIHaveAPlaidLink(t, app.Clock, user)
		token := GivenILogin(t, e, user.Login.Email, password)

		app.Queue.EXPECT().
			WithTransaction(
				gomock.Any(),
			).
			Return(app.Queue)
		app.Queue.EXPECT().
			EnqueueAt(
				gomock.Any(),
				mockqueue.EqQueue(plaid_jobs.SyncPlaid),
				gomock.Any(),
				gomock.Eq(plaid_jobs.SyncPlaidArguments{
					AccountId: link.AccountId,
					LinkId:    link.LinkId,
					Trigger:   "manual",
				}),
			).
			Times(1).
			Return(nil)

		{ // First request should succeed.
			response := e.POST("/api/plaid/link/sync").
				WithJSON(map[string]any{
					"linkId": link.LinkId,
				}).
				WithCookie(TestCookieName, token).
				Expect()

			response.Status(http.StatusAccepted)
		}

		{ // Second request should fail, its too soon.
			response := e.POST("/api/plaid/link/sync").
				WithJSON(map[string]any{
					"linkId": link.LinkId,
				}).
				WithCookie(TestCookieName, token).
				Expect()

			response.Status(http.StatusTooEarly)
			response.JSON().Path("$.error").String().IsEqual("link has been manually synced too recently")
		}
	})

	t.Run("failed to enqueue job", func(t *testing.T) {
		t.Parallel()

		app, e := NewTestApplication(t)

		user, password := fixtures.GivenIHaveABasicAccount(t, app.Clock)
		link := fixtures.GivenIHaveAPlaidLink(t, app.Clock, user)
		token := GivenILogin(t, e, user.Login.Email, password)

		app.Queue.EXPECT().
			WithTransaction(
				gomock.Any(),
			).
			Return(app.Queue)
		app.Queue.EXPECT().
			EnqueueAt(
				gomock.Any(),
				mockqueue.EqQueue(plaid_jobs.SyncPlaid),
				gomock.Any(),
				gomock.Eq(plaid_jobs.SyncPlaidArguments{
					AccountId: link.AccountId,
					LinkId:    link.LinkId,
					Trigger:   "manual",
				}),
			).
			Times(1).
			Return(errors.New("queue is offline"))

		response := e.POST("/api/plaid/link/sync").
			WithJSON(map[string]any{
				"linkId": link.LinkId,
			}).
			WithCookie(TestCookieName, token).
			Expect()

		response.Status(http.StatusInternalServerError)
		response.JSON().Path("$.error").String().IsEqual("failed to trigger manual sync")
	})

	t.Run("invalid link ID", func(t *testing.T) {
		t.Parallel()

		app, e := NewTestApplication(t)

		user, password := fixtures.GivenIHaveABasicAccount(t, app.Clock)
		token := GivenILogin(t, e, user.Login.Email, password)

		response := e.POST("/api/plaid/link/sync").
			WithJSON(map[string]any{
				"linkId": "link_bogus",
			}).
			WithCookie(TestCookieName, token).
			Expect()

		response.Status(http.StatusNotFound)
		response.JSON().Path("$.error").String().IsEqual("failed to retrieve link: record does not exist")
	})

	t.Run("manual link", func(t *testing.T) {
		t.Parallel()

		app, e := NewTestApplication(t)

		user, password := fixtures.GivenIHaveABasicAccount(t, app.Clock)
		link := fixtures.GivenIHaveAManualLink(t, app.Clock, user)
		token := GivenILogin(t, e, user.Login.Email, password)

		app.Queue.EXPECT().
			EnqueueAt(
				gomock.Any(),
				mockqueue.EqQueue(plaid_jobs.SyncPlaid),
				gomock.Any(),
				gomock.Any(),
			).
			Times(0).
			Return(nil)

		response := e.POST("/api/plaid/link/sync").
			WithJSON(map[string]any{
				"linkId": link.LinkId,
			}).
			WithCookie(TestCookieName, token).
			Expect()

		response.Status(http.StatusBadRequest)
		response.JSON().Path("$.error").String().IsEqual("cannot manually sync a non-Plaid link")
	})
}

// TestPlaidEndpointsRejectApiKeys makes sure that none of the Plaid endpoints
// can be authenticated with an API key. They are intentionally token only
// because allowing API keys to drive Plaid would create a spam vector against
// Plaid. Each endpoint must reject a valid API key with a 401.
func TestPlaidEndpointsRejectApiKeys(t *testing.T) {
	t.Parallel()

	t.Run("update plaid link", func(t *testing.T) {
		t.Parallel()

		_, e := NewTestApplication(t)
		token := GivenIHaveToken(t, e)
		apiKeyId, apiKeySecret := GivenIHaveAnApiKey(t, e, token)

		e.PUT("/api/plaid/link/update/{linkId}").
			WithPath("linkId", "lnk_bogus").
			WithBasicAuth(apiKeyId, apiKeySecret).
			Expect().
			Status(http.StatusUnauthorized)
	})

	t.Run("update plaid token callback", func(t *testing.T) {
		t.Parallel()

		_, e := NewTestApplication(t)
		token := GivenIHaveToken(t, e)
		apiKeyId, apiKeySecret := GivenIHaveAnApiKey(t, e, token)

		e.POST("/api/plaid/link/update/callback").
			WithBasicAuth(apiKeyId, apiKeySecret).
			Expect().
			Status(http.StatusUnauthorized)
	})

	t.Run("new plaid token", func(t *testing.T) {
		t.Parallel()

		_, e := NewTestApplication(t)
		token := GivenIHaveToken(t, e)
		apiKeyId, apiKeySecret := GivenIHaveAnApiKey(t, e, token)

		e.GET("/api/plaid/link/token/new").
			WithBasicAuth(apiKeyId, apiKeySecret).
			Expect().
			Status(http.StatusUnauthorized)
	})

	t.Run("plaid token callback", func(t *testing.T) {
		t.Parallel()

		_, e := NewTestApplication(t)
		token := GivenIHaveToken(t, e)
		apiKeyId, apiKeySecret := GivenIHaveAnApiKey(t, e, token)

		e.POST("/api/plaid/link/token/callback").
			WithBasicAuth(apiKeyId, apiKeySecret).
			Expect().
			Status(http.StatusUnauthorized)
	})

	t.Run("wait for plaid", func(t *testing.T) {
		t.Parallel()

		_, e := NewTestApplication(t)
		token := GivenIHaveToken(t, e)
		apiKeyId, apiKeySecret := GivenIHaveAnApiKey(t, e, token)

		e.GET("/api/plaid/link/setup/wait/{linkId}").
			WithPath("linkId", "lnk_bogus").
			WithBasicAuth(apiKeyId, apiKeySecret).
			Expect().
			Status(http.StatusUnauthorized)
	})

	t.Run("plaid link sync", func(t *testing.T) {
		t.Parallel()

		_, e := NewTestApplication(t)
		token := GivenIHaveToken(t, e)
		apiKeyId, apiKeySecret := GivenIHaveAnApiKey(t, e, token)

		e.POST("/api/plaid/link/sync").
			WithBasicAuth(apiKeyId, apiKeySecret).
			Expect().
			Status(http.StatusUnauthorized)
	})
}
