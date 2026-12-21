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
	plaid "github.com/plaid/plaid-go/v51"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

//nolint:paralleltest // httpmock.Activate swaps http.DefaultTransport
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
		response.JSON().
			Path("$.error").
			String().
			IsEqual("could not retrieve details for any accounts")
	})
}

//nolint:paralleltest // httpmock.Activate swaps http.DefaultTransport
func TestPutUpdatePlaidLink(t *testing.T) {
	t.Run("successful with account select enabled", func(t *testing.T) {
		httpmock.Activate()
		defer httpmock.DeactivateAndReset()

		app, e := NewTestApplication(t)
		user, password := fixtures.GivenIHaveABasicAccount(t, app.Clock)
		link := fixtures.GivenIHaveAPlaidLink(t, app.Clock, user)
		token := GivenILogin(t, e, user.Login.Email, password)

		mock_plaid.MockCreateLinkToken(
			t,
			func(t *testing.T, request plaid.LinkTokenCreateRequest) {
				assert.NotNil(
					t,
					request.Update.AccountSelectionEnabled,
					"account selection enabled cannot be nil",
				)
				assert.True(
					t,
					*request.Update.AccountSelectionEnabled,
					"account selection enabled must be true",
				)
			},
		)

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

		mock_plaid.MockCreateLinkToken(
			t,
			func(t *testing.T, request plaid.LinkTokenCreateRequest) {
				assert.NotNil(
					t,
					request.Update.AccountSelectionEnabled,
					"account selection enabled cannot be nil",
				)
				assert.False(
					t,
					*request.Update.AccountSelectionEnabled,
					"account selection enabled must be false",
				)
			},
		)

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
		response.JSON().
			Path("$.error").
			String().
			IsEqual("cannot update a non-Plaid link")
	})

	t.Run("missing link ID", func(t *testing.T) {
		_, e := NewTestApplication(t)
		token := GivenIHaveToken(t, e)

		response := e.PUT("/api/plaid/link/update/-1").
			WithQuery("update_account_selection", "true").
			WithCookie(TestCookieName, token).
			Expect()

		response.Status(http.StatusBadRequest)
		response.JSON().
			Path("$.error").
			String().
			IsEqual("must specify a valid link Id")
	})

	t.Run("bad link ID", func(t *testing.T) {
		_, e := NewTestApplication(t)
		token := GivenIHaveToken(t, e)

		response := e.PUT("/api/plaid/link/update/0").
			WithQuery("update_account_selection", "true").
			WithCookie(TestCookieName, token).
			Expect()

		response.Status(http.StatusBadRequest)
		response.JSON().
			Path("$.error").
			String().
			IsEqual("must specify a valid link Id")
	})

	t.Run("missing link", func(t *testing.T) {
		_, e := NewTestApplication(t)
		token := GivenIHaveToken(t, e)

		response := e.PUT("/api/plaid/link/update/link_bogus").
			WithCookie(TestCookieName, token).
			Expect()

		response.Status(http.StatusNotFound)
		response.JSON().
			Path("$.error").
			String().
			IsEqual("failed to retrieve link: record does not exist")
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
			response.JSON().
				Path("$.error").
				String().
				IsEqual("link has been manually synced too recently")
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
		response.JSON().
			Path("$.error").
			String().
			IsEqual("failed to trigger manual sync")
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
		response.JSON().
			Path("$.error").
			String().
			IsEqual("failed to retrieve link: record does not exist")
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
		response.JSON().
			Path("$.error").
			String().
			IsEqual("cannot manually sync a non-Plaid link")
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
