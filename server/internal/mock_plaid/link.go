package mock_plaid

import (
	"encoding/json"
	"net/http"
	"net/url"
	"testing"
	"time"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/monetr/monetr/server/consts"
	"github.com/monetr/monetr/server/internal/mock_http_helper"
	plaid "github.com/plaid/plaid-go/v51"
	"github.com/stretchr/testify/require"
)

func MockCreateLinkToken(
	t *testing.T,
	callbacks ...func(t *testing.T, request plaid.LinkTokenCreateRequest),
) {
	mock_http_helper.NewHttpMockJsonResponder(
		t,
		"POST", Path(t, "/link/token/create"),
		func(t *testing.T, request *http.Request) (any, int) {
			ValidatePlaidAuthentication(t, request, DoNotRequireAccessToken)
			var createLinkTokenRequest plaid.LinkTokenCreateRequest
			require.NoError(
				t,
				json.NewDecoder(request.Body).Decode(&createLinkTokenRequest),
				"must decode request",
			)

			if len(callbacks) > 0 {
				var called int
				for _, callback := range callbacks {
					callback(t, createLinkTokenRequest)
					called++
				}
				require.Equal(
					t,
					called,
					len(callbacks),
					"must have called every callback provided",
				)
			}

			require.Equal(
				t,
				consts.PlaidClientName,
				createLinkTokenRequest.ClientName,
				"client name must match the shared const",
			)
			require.NotEmpty(
				t,
				createLinkTokenRequest.Language,
				"language is required",
			)

			if createLinkTokenRequest.AccessToken != nil {
				require.Empty(
					t,
					createLinkTokenRequest.Products,
					"products array must be empty when updating a link",
				)
			}

			if createLinkTokenRequest.Webhook != nil {
				webhookUrl, err := url.Parse(*createLinkTokenRequest.Webhook)
				require.NoError(t, err, "webhook URL provided must be valid")
				require.NotEmpty(
					t,
					webhookUrl.String(),
					"webhook URL must be properly parsed",
				)
			}

			return &plaid.LinkTokenCreateResponse{
				LinkToken:  gofakeit.UUID(),
				Expiration: time.Now().Add(30 * time.Second),
				RequestID:  gofakeit.UUID(),
			}, http.StatusOK
		},
		PlaidHeaders,
	)
}

func MockCreateLinkTokenFailure(t *testing.T) {
	mock_http_helper.NewHttpMockJsonResponder(
		t,
		"POST", Path(t, "/link/token/create"),
		func(t *testing.T, request *http.Request) (any, int) {
			ValidatePlaidAuthentication(t, request, DoNotRequireAccessToken)
			var createLinkTokenRequest plaid.LinkTokenCreateRequest
			require.NoError(
				t,
				json.NewDecoder(request.Body).Decode(&createLinkTokenRequest),
				"must decode request",
			)
			require.Equal(
				t,
				consts.PlaidClientName,
				createLinkTokenRequest.ClientName,
				"client name must match the shared const",
			)
			require.NotEmpty(
				t,
				createLinkTokenRequest.Language,
				"language is required",
			)

			if createLinkTokenRequest.AccessToken != nil {
				require.Empty(
					t,
					createLinkTokenRequest.Products,
					"products array must be empty when updating a link",
				)
			}

			return &plaid.PlaidError{
				ErrorType:      "API_ERROR",
				ErrorCode:      "INTERNAL_SERVER_ERROR",
				DisplayMessage: new("Something went wrong."),
				RequestID:      new(gofakeit.UUID()),
			}, http.StatusInternalServerError
		},
		PlaidHeaders,
	)
}
