package security_test

import (
	"crypto/ed25519"
	"crypto/rand"
	"strings"
	"testing"
	"time"

	"aidanwoods.dev/go-paseto"
	"github.com/benbjohnson/clock"
	"github.com/brianvoe/gofakeit/v7"
	"github.com/monetr/monetr/server/internal/testutils"
	"github.com/monetr/monetr/server/security"
	"github.com/stretchr/testify/assert"
)

func TestPasetoClientTokens(t *testing.T) {
	t.Parallel()

	t.Run("simple", func(t *testing.T) {
		t.Parallel()

		clock := clock.NewMock()
		log := testutils.GetLog(t)

		_, privateKey, err := ed25519.GenerateKey(rand.Reader)
		assert.NoError(t, err, "must be able to generate keys")

		clientTokens, err := security.NewPasetoClientTokens(
			log,
			clock,
			"monetr.local",
			privateKey,
		)
		assert.NoError(
			t,
			err,
			"must be able to init the client tokens interface",
		)

		token, err := clientTokens.Create(5*time.Second, security.Claims{
			Scope:        security.AuthenticatedScope,
			EmailAddress: gofakeit.Email(),
			UserId:       "user_1",
			AccountId:    "acct_2",
			LoginId:      "lgn_3",
		})
		assert.NoError(t, err, "must be able to create a token successfully")
		assert.NotEmpty(t, token, "token must not be empty")
		assert.True(
			t,
			strings.HasPrefix(token, "v4.local."),
			"token should be a v4.local token",
		)

		claims, err := clientTokens.Parse(token)
		assert.NoError(
			t,
			err,
			"should be able to parse the token it just generated",
		)
		assert.NotNil(t, claims, "parsed token should not be nil")
		assert.EqualValues(
			t,
			"user_1",
			claims.UserId,
			"user Id should match expected",
		)
		assert.EqualValues(
			t,
			"acct_2",
			claims.AccountId,
			"account Id should match expected",
		)
		assert.EqualValues(
			t,
			"lgn_3",
			claims.LoginId,
			"login Id should match expected",
		)
	})

	t.Run("token expires", func(t *testing.T) {
		t.Parallel()

		clock := clock.NewMock()
		log := testutils.GetLog(t)

		_, privateKey, err := ed25519.GenerateKey(rand.Reader)
		assert.NoError(t, err, "must be able to generate keys")

		clientTokens, err := security.NewPasetoClientTokens(
			log,
			clock,
			"monetr.local",
			privateKey,
		)
		assert.NoError(
			t,
			err,
			"must be able to init the client tokens interface",
		)

		token, err := clientTokens.Create(5*time.Second, security.Claims{
			Scope:        security.AuthenticatedScope,
			EmailAddress: gofakeit.Email(),
			UserId:       "user_1",
			AccountId:    "acct_2",
			LoginId:      "lgn_3",
		})
		assert.NoError(t, err, "must be able to create a token successfully")
		assert.NotEmpty(t, token, "token must not be empty")

		clock.Add(10 * time.Second)

		claims, err := clientTokens.Parse(token)
		assert.EqualError(
			t,
			err,
			"failed to parse token: this token has expired",
		)
		assert.Nil(t, claims, "token should be nil when expired")
	})

	t.Run("different keys", func(t *testing.T) {
		t.Parallel()

		clock := clock.NewMock()
		log := testutils.GetLog(t)

		_, privateKey1, err := ed25519.GenerateKey(rand.Reader)
		assert.NoError(t, err, "must be able to generate keys")

		_, privateKey2, err := ed25519.GenerateKey(rand.Reader)
		assert.NoError(t, err, "must be able to generate keys")

		clientTokens1, err := security.NewPasetoClientTokens(
			log,
			clock,
			"monetr.local",
			privateKey1,
		)
		assert.NoError(
			t,
			err,
			"must be able to init the client tokens interface",
		)

		clientTokens2, err := security.NewPasetoClientTokens(
			log,
			clock,
			"monetr.local",
			privateKey2,
		)
		assert.NoError(
			t,
			err,
			"must be able to init the client tokens interface",
		)

		token, err := clientTokens1.Create(5*time.Second, security.Claims{
			Scope:        security.AuthenticatedScope,
			EmailAddress: gofakeit.Email(),
			UserId:       "user_1",
			AccountId:    "acct_2",
			LoginId:      "lgn_3",
		})
		assert.NoError(t, err, "must be able to create a token successfully")
		assert.NotEmpty(t, token, "token must not be empty")

		claims, err := clientTokens2.Parse(token)
		assert.EqualError(
			t,
			err,
			"failed to parse token: bad message authentication code",
		)
		assert.Nil(t, claims, "token should be nil when it is not valid")
	})

	t.Run("same key", func(t *testing.T) {
		// Multiple instances of monetr share the same key file, they all need to
		// be able to read each other's tokens.
		clock := clock.NewMock()
		log := testutils.GetLog(t)

		_, privateKey, err := ed25519.GenerateKey(rand.Reader)
		assert.NoError(t, err, "must be able to generate keys")

		clientTokens1, err := security.NewPasetoClientTokens(
			log,
			clock,
			"monetr.local",
			privateKey,
		)
		assert.NoError(
			t,
			err,
			"must be able to init the client tokens interface",
		)

		clientTokens2, err := security.NewPasetoClientTokens(
			log,
			clock,
			"monetr.local",
			privateKey,
		)
		assert.NoError(
			t,
			err,
			"must be able to init the client tokens interface",
		)

		token, err := clientTokens1.Create(5*time.Second, security.Claims{
			Scope:        security.AuthenticatedScope,
			EmailAddress: gofakeit.Email(),
			UserId:       "user_1",
			AccountId:    "acct_2",
			LoginId:      "lgn_3",
		})
		assert.NoError(t, err, "must be able to create a token successfully")
		assert.NotEmpty(t, token, "token must not be empty")

		claims, err := clientTokens2.Parse(token)
		assert.NoError(
			t,
			err,
			"should be able to parse the token from the other instance",
		)
		assert.NotNil(t, claims, "parsed token should not be nil")
		assert.EqualValues(
			t,
			"user_1",
			claims.UserId,
			"user Id should match expected",
		)
		assert.EqualValues(
			t,
			"acct_2",
			claims.AccountId,
			"account Id should match expected",
		)
		assert.EqualValues(
			t,
			"lgn_3",
			claims.LoginId,
			"login Id should match expected",
		)
	})

	t.Run("public token", func(t *testing.T) {
		// Tokens used to be signed v4.public tokens. Those should not be accepted
		// anymore even when they are signed with the same key.
		clock := clock.NewMock()
		log := testutils.GetLog(t)

		_, privateKey, err := ed25519.GenerateKey(rand.Reader)
		assert.NoError(t, err, "must be able to generate keys")

		clientTokens, err := security.NewPasetoClientTokens(
			log,
			clock,
			"monetr.local",
			privateKey,
		)
		assert.NoError(
			t,
			err,
			"must be able to init the client tokens interface",
		)

		secretKey, err := paseto.NewV4AsymmetricSecretKeyFromEd25519(privateKey)
		assert.NoError(t, err, "must be able to create asymmetric secret key")

		publicToken := paseto.NewToken()
		publicToken.SetExpiration(clock.Now().Add(5 * time.Second))
		publicToken.SetIssuedAt(clock.Now())
		publicToken.SetNotBefore(clock.Now())
		publicToken.SetIssuer("monetr.local")
		err = publicToken.Set("claims", security.Claims{
			CreatedAt:    clock.Now(),
			Scope:        security.AuthenticatedScope,
			EmailAddress: gofakeit.Email(),
			UserId:       "user_1",
			AccountId:    "acct_2",
			LoginId:      "lgn_3",
		})
		assert.NoError(t, err, "must be able to set claims on the public token")

		claims, err := clientTokens.Parse(publicToken.V4Sign(secretKey, nil))
		assert.EqualError(
			t,
			err,
			"failed to parse token: message header `v4.public.' is not valid, expected `v4.local.'",
		)
		assert.Nil(t, claims, "token should be nil when it is not valid")
	})
}

func TestClaimsRequiredScope(t *testing.T) {
	t.Parallel()

	t.Run("simple", func(t *testing.T) {
		t.Parallel()

		clock := clock.NewMock()
		log := testutils.GetLog(t)

		_, privateKey, err := ed25519.GenerateKey(rand.Reader)
		assert.NoError(t, err, "must be able to generate keys")

		clientTokens, err := security.NewPasetoClientTokens(
			log,
			clock,
			"monetr.local",
			privateKey,
		)
		assert.NoError(
			t,
			err,
			"must be able to init the client tokens interface",
		)

		token, err := clientTokens.Create(5*time.Second, security.Claims{
			Scope:        security.AuthenticatedScope,
			EmailAddress: gofakeit.Email(),
			UserId:       "user_1",
			AccountId:    "acct_2",
			LoginId:      "lgn_3",
		})
		assert.NoError(t, err, "must be able to create a token successfully")
		assert.NotEmpty(t, token, "token must not be empty")

		claims, err := clientTokens.Parse(token)
		assert.NoError(t, err, "should be able to parse token into claims")
		assert.NoError(
			t,
			claims.RequireScope(security.AuthenticatedScope),
			"claims should have the AuthenticatedAudience scope",
		)
		assert.EqualError(
			t,
			claims.RequireScope(security.ResetPasswordScope),
			"authentication does not have required scope; has: [authenticated] required: [resetPassword]",
		)
		assert.EqualError(
			t,
			claims.RequireScope(security.VerifyEmailScope),
			"authentication does not have required scope; has: [authenticated] required: [verifyEmail]",
		)
		assert.EqualError(
			t,
			claims.RequireScope(
				security.VerifyEmailScope,
				security.ResetPasswordScope,
			),
			"authentication does not have required scope; has: [authenticated] required: [verifyEmail resetPassword]",
		)
	})
}
