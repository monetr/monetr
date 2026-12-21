package mock_plaid

import (
	"crypto/ecdsa"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/benbjohnson/clock"
	"github.com/brianvoe/gofakeit/v7"
	"github.com/golang-jwt/jwt/v5"
	"github.com/monetr/monetr/server/internal/mock_http_helper"
	"github.com/monetr/monetr/server/internal/myownsanity"
	plaid "github.com/plaid/plaid-go/v51"
	"github.com/stretchr/testify/require"
)

func MockGetWebhookVerificationKey(
	t *testing.T,
	clk clock.Clock,
	kid string,
	publicKey *ecdsa.PublicKey,
) {
	mock_http_helper.NewHttpMockJsonResponder(t,
		"POST", Path(t, "/webhook_verification_key/get"),
		func(t *testing.T, request *http.Request) (any, int) {
			ValidatePlaidAuthentication(t, request, DoNotRequireAccessToken)
			var requestBody plaid.WebhookVerificationKeyGetRequest
			require.NoError(
				t,
				json.NewDecoder(request.Body).Decode(&requestBody),
				"must decode request",
			)
			require.Equal(
				t,
				kid,
				requestBody.KeyID,
				"key ID in request must match expected kid",
			)

			// Uncompressed point, 0x04 followed by the 32 byte x and y.
			point, err := publicKey.Bytes()
			require.NoError(t, err, "must encode public key")
			x := base64.RawURLEncoding.EncodeToString(point[1:33])
			y := base64.RawURLEncoding.EncodeToString(point[33:])

			return &plaid.WebhookVerificationKeyGetResponse{
				Key: &plaid.JwkPublicKey{
					Alg:       "ES256",
					Crv:       "P-256",
					Kid:       kid,
					Kty:       "EC",
					Use:       "sig",
					X:         x,
					Y:         y,
					CreatedAt: int(clk.Now().Unix()),
					ExpiredAt: new(int(clk.Now().Add(30 * time.Minute).Unix())),
				},
				RequestID: gofakeit.UUID(),
			}, http.StatusOK
		},
		PlaidHeaders,
	)
}

func MockGetWebhookVerificationKeyFailure(t *testing.T) {
	mock_http_helper.NewHttpMockJsonResponder(t,
		"POST", Path(t, "/webhook_verification_key/get"),
		func(t *testing.T, request *http.Request) (any, int) {
			ValidatePlaidAuthentication(t, request, DoNotRequireAccessToken)
			var requestBody plaid.WebhookVerificationKeyGetRequest
			require.NoError(
				t,
				json.NewDecoder(request.Body).Decode(&requestBody),
				"must decode request",
			)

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

func SignWebhookJWT(
	t *testing.T,
	clk clock.Clock,
	privateKey *ecdsa.PrivateKey,
	kid string,
	request any,
) string {
	var claims struct {
		jwt.RegisteredClaims
		RequestBodySHA256 string `json:"request_body_sha256"`
	}
	claims.IssuedAt = jwt.NewNumericDate(clk.Now())
	// Technically Plaid's webhooks don't have an expiration. At least not from
	// what I've observed? Instead relying entirely on the webhook verification.
	claims.ExpiresAt = jwt.NewNumericDate(clk.Now().Add(5 * time.Minute))

	body, err := json.Marshal(request)
	require.NoError(t, err, "must be able to convert request to json")
	claims.RequestBodySHA256 = myownsanity.SHA256(body)

	token := jwt.NewWithClaims(jwt.SigningMethodES256, claims)
	token.Header["kid"] = kid
	signed, err := token.SignedString(privateKey)
	require.NoError(t, err, "must sign webhook JWT")
	return signed
}
