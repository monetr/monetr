package lunch_flow_test

import (
	"net/http"
	"testing"

	"github.com/jarcoal/httpmock"
	"github.com/monetr/monetr/server/config"
	"github.com/monetr/monetr/server/datasources/lunch_flow"
	"github.com/monetr/monetr/server/internal/mock_http_helper"
	"github.com/monetr/monetr/server/internal/mock_lunch_flow"
	"github.com/monetr/monetr/server/internal/testutils"
	"github.com/stretchr/testify/assert"
)

//nolint:paralleltest // httpmock.Activate swaps http.DefaultTransport
func TestLunchFlowClient_GetAccounts(t *testing.T) {
	t.Run("happy path, retrieve a few accounts", func(t *testing.T) {
		httpmock.Activate()
		defer httpmock.DeactivateAndReset()

		accountOne := lunch_flow.Account{
			Id:              "1234",
			Name:            "Testing Checking",
			InstitutionName: "Lehman Brothers",
			Provider:        "Bogus",
			Currency:        "USD",
			Status:          "ACTIVE",
		}
		accountTwo := lunch_flow.Account{
			Id:              "1235",
			Name:            "Testing Savings",
			InstitutionName: "Lehman Brothers",
			Provider:        "Bogus",
			Currency:        "USD",
			Status:          "ACTIVE",
		}
		mock_lunch_flow.MockFetchAccounts(t, []lunch_flow.Account{
			accountOne,
			accountTwo,
		})

		log := testutils.GetLog(t)

		client, err := lunch_flow.NewLunchFlowClient(
			log,
			config.DefaultLunchFlowAPIURL,
			"bogus-token",
			config.LunchFlow{
				Enabled:        true,
				AllowedApiUrls: []string{config.DefaultLunchFlowAPIURL},
			},
		)
		assert.NoError(t, err, "must not return an error creating the client")
		assert.NotNil(t, client, "client must have a value")

		accounts, err := client.GetAccounts(t.Context())
		assert.NoError(t, err, "must successfully retrieve accounts")
		assert.EqualValues(t, []lunch_flow.Account{
			accountOne,
			accountTwo,
		}, accounts, "accounts response should match the expectation")

		assert.EqualValues(t, httpmock.GetCallCountInfo(), map[string]int{
			"GET https://www.lunchflow.app/api/v1/accounts": 1,
		}, "must match Lunch Flow API calls")
	})

	t.Run("fail to retrieve accounts", func(t *testing.T) {
		httpmock.Activate()
		defer httpmock.DeactivateAndReset()

		mock_lunch_flow.MockFetchAccountsError(t)

		log := testutils.GetLog(t)

		client, err := lunch_flow.NewLunchFlowClient(
			log,
			config.DefaultLunchFlowAPIURL,
			"bogus-token",
			config.LunchFlow{
				Enabled:        true,
				AllowedApiUrls: []string{config.DefaultLunchFlowAPIURL},
			},
		)
		assert.NoError(t, err, "must not return an error creating the client")
		assert.NotNil(t, client, "client must have a value")

		accounts, err := client.GetAccounts(t.Context())
		assert.Error(t, err, "must return an error if the request fails")
		assert.Empty(t, accounts)

		assert.EqualValues(t, httpmock.GetCallCountInfo(), map[string]int{
			"GET https://www.lunchflow.app/api/v1/accounts": 1,
		}, "must match Lunch Flow API calls")
	})
}

//nolint:paralleltest // httpmock.Activate swaps http.DefaultTransport
func TestLunchFlowClient_Redirects(t *testing.T) {
	t.Run("allows redirect under configured API URL", func(t *testing.T) {
		httpmock.Activate()
		defer httpmock.DeactivateAndReset()

		account := lunch_flow.Account{
			Id:              "1234",
			Name:            "Testing Checking",
			InstitutionName: "Lehman Brothers",
			Provider:        "Bogus",
			Currency:        "USD",
			Status:          "ACTIVE",
		}

		mock_http_helper.NewHttpMockJsonResponder(
			t,
			http.MethodGet,
			config.DefaultLunchFlowAPIURL+"/accounts",
			func(t *testing.T, request *http.Request) (any, int) {
				assert.Equal(t, "bogus-token", request.Header.Get("x-api-key"))
				return map[string]any{}, http.StatusFound
			},
			func(_ *testing.T, _ *http.Request, _ any, _ int) map[string][]string {
				return map[string][]string{
					"Location": {
						config.DefaultLunchFlowAPIURL + "/accounts/current",
					},
				}
			},
		)
		mock_http_helper.NewHttpMockJsonResponder(
			t,
			http.MethodGet,
			config.DefaultLunchFlowAPIURL+"/accounts/current",
			func(t *testing.T, request *http.Request) (any, int) {
				assert.Equal(t, "bogus-token", request.Header.Get("x-api-key"))
				return map[string]any{
					"accounts": []lunch_flow.Account{account},
					"total":    1,
				}, http.StatusOK
			},
			nil,
		)

		log := testutils.GetLog(t)

		client, err := lunch_flow.NewLunchFlowClient(
			log,
			config.DefaultLunchFlowAPIURL,
			"bogus-token",
			config.LunchFlow{
				Enabled:        true,
				AllowedApiUrls: []string{config.DefaultLunchFlowAPIURL},
			},
		)
		assert.NoError(t, err, "must not return an error creating the client")
		assert.NotNil(t, client, "client must have a value")

		accounts, err := client.GetAccounts(t.Context())
		assert.NoError(
			t,
			err,
			"must follow redirects that stay under the configured API URL",
		)
		assert.EqualValues(t, []lunch_flow.Account{account}, accounts)

		assert.EqualValues(t, httpmock.GetCallCountInfo(), map[string]int{
			"GET https://www.lunchflow.app/api/v1/accounts":         1,
			"GET https://www.lunchflow.app/api/v1/accounts/current": 1,
		}, "must match Lunch Flow API calls")
	})

	t.Run("rejects redirect to another host", func(t *testing.T) {
		httpmock.Activate()
		defer httpmock.DeactivateAndReset()

		redirectUrl := "https://attacker.example/api/v1/accounts"
		mock_http_helper.NewHttpMockJsonResponder(
			t,
			http.MethodGet,
			config.DefaultLunchFlowAPIURL+"/accounts",
			func(t *testing.T, request *http.Request) (any, int) {
				assert.Equal(t, "bogus-token", request.Header.Get("x-api-key"))
				return map[string]any{}, http.StatusFound
			},
			func(_ *testing.T, _ *http.Request, _ any, _ int) map[string][]string {
				return map[string][]string{
					"Location": {redirectUrl},
				}
			},
		)
		mock_http_helper.NewHttpMockJsonResponder(
			t,
			http.MethodGet,
			redirectUrl,
			func(t *testing.T, request *http.Request) (any, int) {
				assert.Empty(t, request.Header.Get("x-api-key"))
				return map[string]any{}, http.StatusNoContent
			},
			nil,
		)

		log := testutils.GetLog(t)

		client, err := lunch_flow.NewLunchFlowClient(
			log,
			config.DefaultLunchFlowAPIURL,
			"bogus-token",
			config.LunchFlow{
				Enabled:        true,
				AllowedApiUrls: []string{config.DefaultLunchFlowAPIURL},
			},
		)
		assert.NoError(t, err, "must not return an error creating the client")
		assert.NotNil(t, client, "client must have a value")

		accounts, err := client.GetAccounts(t.Context())
		assert.Error(
			t,
			err,
			"must reject redirects outside the configured API URL",
		)
		assert.Contains(t, err.Error(), "blocked Lunch Flow redirect")
		assert.Empty(t, accounts)
		assert.EqualValues(t, httpmock.GetCallCountInfo(), map[string]int{
			"GET https://attacker.example/api/v1/accounts":  0,
			"GET https://www.lunchflow.app/api/v1/accounts": 1,
		}, "redirect target must not receive a request")
	})

	t.Run("rejects redirect outside configured API path", func(t *testing.T) {
		httpmock.Activate()
		defer httpmock.DeactivateAndReset()

		redirectUrl := "https://lunchflow.app/admin"
		mock_http_helper.NewHttpMockJsonResponder(
			t,
			http.MethodGet,
			config.DefaultLunchFlowAPIURL+"/accounts",
			func(t *testing.T, request *http.Request) (any, int) {
				assert.Equal(t, "bogus-token", request.Header.Get("x-api-key"))
				return map[string]any{}, http.StatusFound
			},
			func(_ *testing.T, _ *http.Request, _ any, _ int) map[string][]string {
				return map[string][]string{
					"Location": {redirectUrl},
				}
			},
		)
		mock_http_helper.NewHttpMockJsonResponder(
			t,
			http.MethodGet,
			redirectUrl,
			func(_ *testing.T, _ *http.Request) (any, int) {
				return map[string]any{}, http.StatusNoContent
			},
			nil,
		)

		log := testutils.GetLog(t)

		client, err := lunch_flow.NewLunchFlowClient(
			log,
			config.DefaultLunchFlowAPIURL,
			"bogus-token",
			config.LunchFlow{
				Enabled:        true,
				AllowedApiUrls: []string{config.DefaultLunchFlowAPIURL},
			},
		)
		assert.NoError(t, err, "must not return an error creating the client")
		assert.NotNil(t, client, "client must have a value")

		accounts, err := client.GetAccounts(t.Context())
		assert.Error(
			t,
			err,
			"must reject redirects outside the configured API path",
		)
		assert.Contains(t, err.Error(), "blocked Lunch Flow redirect")
		assert.Empty(t, accounts)
		assert.EqualValues(t, httpmock.GetCallCountInfo(), map[string]int{
			"GET https://lunchflow.app/admin":               0,
			"GET https://www.lunchflow.app/api/v1/accounts": 1,
		}, "redirect target must not receive a request")
	})
}

func TestLunchFlowClient_Constructor(t *testing.T) {
	t.Parallel()

	t.Run("rejects URL that is not in the allowlist", func(t *testing.T) {
		t.Parallel()

		log := testutils.GetLog(t)

		client, err := lunch_flow.NewLunchFlowClient(
			log,
			"http://169.254.169.254/latest/meta-data",
			"bogus-token",
			config.LunchFlow{
				Enabled:        true,
				AllowedApiUrls: []string{config.DefaultLunchFlowAPIURL},
			},
		)
		assert.EqualError(
			t,
			err,
			"Lunch Flow API URL is not in the configured allowlist",
		)
		assert.Nil(t, client, "client must be nil on rejection")
	})

	t.Run("rejects when allowlist is empty", func(t *testing.T) {
		t.Parallel()

		log := testutils.GetLog(t)

		client, err := lunch_flow.NewLunchFlowClient(
			log,
			config.DefaultLunchFlowAPIURL,
			"bogus-token",
			config.LunchFlow{
				Enabled:        true,
				AllowedApiUrls: []string{},
			},
		)
		assert.EqualError(
			t,
			err,
			"Lunch Flow API URL is not in the configured allowlist",
		)
		assert.Nil(t, client)
	})

	t.Run("accepts URL that matches an allowlist entry", func(t *testing.T) {
		t.Parallel()

		log := testutils.GetLog(t)

		client, err := lunch_flow.NewLunchFlowClient(
			log,
			config.DefaultLunchFlowAPIURL,
			"bogus-token",
			config.LunchFlow{
				Enabled:        true,
				AllowedApiUrls: []string{config.DefaultLunchFlowAPIURL},
			},
		)
		assert.NoError(t, err, "must accept an allowlisted URL")
		assert.NotNil(t, client, "client must be created")
	})
}

//nolint:paralleltest // httpmock.Activate swaps http.DefaultTransport
func TestLunchFlowClient_GetBalance(t *testing.T) {
	t.Run("happy path read balance", func(t *testing.T) {
		httpmock.Activate()
		defer httpmock.DeactivateAndReset()

		expectedBalance := lunch_flow.Balance{
			Amount:   "1234.56",
			Currency: "USD",
		}
		mock_lunch_flow.MockFetchBalance(t, "1234", expectedBalance)

		log := testutils.GetLog(t)

		client, err := lunch_flow.NewLunchFlowClient(
			log,
			config.DefaultLunchFlowAPIURL,
			"bogus-token",
			config.LunchFlow{
				Enabled:        true,
				AllowedApiUrls: []string{config.DefaultLunchFlowAPIURL},
			},
		)
		assert.NoError(t, err, "must not return an error creating the client")
		assert.NotNil(t, client, "client must have a value")

		balance, err := client.GetBalance(t.Context(), "1234")
		assert.NoError(t, err, "must successfully retrieve accounts")
		assert.NotNil(t, balance, "balance cannot be nil here")
		assert.EqualValues(
			t,
			expectedBalance,
			*balance,
			"balance response should match expectation",
		)

		assert.EqualValues(t, httpmock.GetCallCountInfo(), map[string]int{
			"GET https://www.lunchflow.app/api/v1/accounts/1234/balance": 1,
		}, "must match Lunch Flow API calls")
	})

	t.Run("fails to read balance", func(t *testing.T) {
		httpmock.Activate()
		defer httpmock.DeactivateAndReset()

		mock_lunch_flow.MockFetchBalanceError(t, "1234")

		log := testutils.GetLog(t)

		client, err := lunch_flow.NewLunchFlowClient(
			log,
			config.DefaultLunchFlowAPIURL,
			"bogus-token",
			config.LunchFlow{
				Enabled:        true,
				AllowedApiUrls: []string{config.DefaultLunchFlowAPIURL},
			},
		)
		assert.NoError(t, err, "must not return an error creating the client")
		assert.NotNil(t, client, "client must have a value")

		balance, err := client.GetBalance(t.Context(), "1234")
		assert.Error(t, err, "must get an error if the request fails")
		assert.Nil(t, balance, "balance must be nil in an error path")

		assert.EqualValues(t, httpmock.GetCallCountInfo(), map[string]int{
			"GET https://www.lunchflow.app/api/v1/accounts/1234/balance": 1,
		}, "must match Lunch Flow API calls")
	})
}
