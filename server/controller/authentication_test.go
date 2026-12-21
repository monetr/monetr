package controller_test

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"math/bits"
	"net/http"
	"testing"
	"time"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/gavv/httpexpect/v2"
	"github.com/monetr/monetr/server/config"
	"github.com/monetr/monetr/server/internal/fixtures"
	"github.com/monetr/monetr/server/internal/mock_stripe"
	"github.com/monetr/monetr/server/internal/myownsanity"
	"github.com/monetr/monetr/server/internal/testutils"
	"github.com/monetr/monetr/server/repository"
	"github.com/monetr/monetr/server/security"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// powZeroBits is an independent implementation of the proof of work hash used
// by the production challenger and the frontend solver, see the wire format
// vectors in server/powchallenge for how the three are kept in sync. It returns
// the number of leading zero bits for a token and nonce.
func powZeroBits(token string, nonce uint64) int {
	h := sha256.New()
	h.Write([]byte("monetr-pow-v1:"))
	h.Write([]byte(token))
	h.Write([]byte(":"))
	var nonceBytes [8]byte
	binary.BigEndian.PutUint64(nonceBytes[:], nonce)
	h.Write(nonceBytes[:])
	digest := h.Sum(nil)

	var zeros int
	for _, b := range digest {
		if b == 0 {
			zeros += 8
			continue
		}
		zeros += bits.LeadingZeros8(b)
		break
	}
	return zeros
}

// solveTestChallenge brute forces a valid solution. We keep the difficulty low
// (8) in tests so this stays fast.
func solveTestChallenge(t *testing.T, token string, difficulty int) uint64 {
	for nonce := uint64(0); nonce < 1<<32; nonce++ {
		if powZeroBits(token, nonce) >= difficulty {
			return nonce
		}
	}
	t.Fatalf(
		"failed to solve proof of work challenge at difficulty %d",
		difficulty,
	)
	return 0
}

// insufficientNonce finds a nonce whose proof does NOT meet the difficulty, so
// the insufficient-proof rejection can be exercised deterministically.
func insufficientNonce(token string, difficulty int) uint64 {
	for nonce := uint64(0); nonce < 1<<32; nonce++ {
		if powZeroBits(token, nonce) < difficulty {
			return nonce
		}
	}
	return 0
}

// getChallenge asks the API for a challenge for the purpose and returns its
// token and difficulty.
func getChallenge(
	_ *testing.T,
	e *httpexpect.Expect,
	purpose string,
) (string, int) {
	response := e.POST("/api/authentication/challenge").
		WithJSON(map[string]any{
			"purpose": purpose,
		}).
		Expect()
	response.Status(http.StatusOK)
	token := response.JSON().Path("$.challenge").String().NotEmpty().Raw()
	difficulty := int(response.JSON().Path("$.difficulty").Number().Raw())
	return token, difficulty
}

// getAndSolveChallenge fetches a challenge for the purpose and solves it,
// returning the token and nonce ready to attach to an auth request.
func getAndSolveChallenge(
	t *testing.T,
	e *httpexpect.Expect,
	purpose string,
) (string, uint64) {
	token, difficulty := getChallenge(t, e, purpose)
	return token, solveTestChallenge(t, token, difficulty)
}

// powEnabledConfig returns a test config with proof of work turned on at the
// low test difficulty.
func powEnabledConfig(t *testing.T) config.Configuration {
	conf := NewTestApplicationConfig(t)
	conf.ProofOfWork.Enabled = true
	conf.ProofOfWork.Difficulty = 8
	conf.ProofOfWork.Lifetime = 5 * time.Minute
	return conf
}

// validRegisterBody builds a fresh, valid registration request body with a
// unique email each time.
func validRegisterBody(t *testing.T) map[string]any {
	return map[string]any{
		"email":     testutils.GetUniqueEmail(t),
		"password":  gofakeit.Password(true, true, true, true, false, 32),
		"firstName": gofakeit.FirstName(),
		"lastName":  gofakeit.LastName(),
		"locale":    "en_US",
		"timezone":  "America/Chicago",
	}
}

func TestLogin(t *testing.T) {
	t.Parallel()

	t.Run("simple", func(t *testing.T) {
		t.Parallel()

		_, e := NewTestApplication(t)
		email, password := GivenIHaveLogin(t, e)

		response := e.POST("/api/authentication/login").
			WithJSON(map[string]any{
				"email":    email,
				"password": password,
			}).
			Expect()

		response.Status(http.StatusOK)
		AssertSetTokenCookie(t, response)
	})

	t.Run("subpath cookie", func(t *testing.T) {
		t.Parallel()

		configuration := NewTestApplicationConfig(t)
		configuration.Server.ExternalURL = "http://homelab.local/monetr"
		_, e := NewTestApplicationWithConfig(t, configuration)
		email, password := GivenIHaveLogin(t, e)

		response := e.POST("/api/authentication/login").
			WithJSON(map[string]any{
				"email":    email,
				"password": password,
			}).
			Expect()

		response.Status(http.StatusOK)
		{ // Validate the cookie was set in the correct way for an odd external url
			cookie := response.Cookie(TestCookieName)
			require.NotNil(
				t,
				cookie,
				"auth cookie must not be nil if they were authenticated",
			)
			cookie.Path().IsEqual("/monetr")
			cookie.Domain().IsEqual("homelab.local")
			raw := cookie.Raw()
			require.NotNil(
				t,
				raw,
				"raw cookie must not be nil if authentication was successful, or you werent authenticated",
			)
			assert.False(
				t,
				raw.Secure,
				"cookie should not be secure for not https external url",
			)
			assert.True(t, raw.HttpOnly, "cookie should always be http only")
		}
	})

	t.Run("cannot login without TOTP when enabled", func(t *testing.T) {
		t.Parallel()

		// When a login has TOTP enabled and they attempt to login, they will get a
		// precondition required return status, but we will provide a cookie that is
		// short lived in order to allow them to provide their TOTP or other
		// multifactor code.
		app, e := NewTestApplication(t)
		user, password := fixtures.GivenIHaveABasicAccount(t, app.Clock)
		// Then configure the login fixture with TOTP.
		fixtures.GivenIHaveTOTPForLogin(t, app.Clock, user.Login)

		response := e.POST("/api/authentication/login").
			WithJSON(map[string]any{
				"email":    user.Login.Email,
				"password": password,
			}).
			Expect()

		response.Status(http.StatusPreconditionRequired)
		response.JSON().Path("$.error").String().IsEqual("login requires MFA")
		response.JSON().Path("$.code").String().IsEqual("MFA_REQUIRED")
		AssertSetTokenCookie(t, response)
	})

	t.Run("bad cookie name", func(t *testing.T) {
		t.Parallel()

		conf := NewTestApplicationConfig(t)
		conf.Server.Cookies.Name = ""
		app, e := NewTestApplicationWithConfig(t, conf)

		// We need to provision the login directly, because the token should fail
		// otherwise.
		login, password := fixtures.GivenIHaveLogin(t, app.Clock)
		fixtures.GivenIHaveAnAccount(t, app.Clock, login)

		response := e.POST("/api/authentication/login").
			WithJSON(map[string]any{
				"email":    login.Email,
				"password": password,
			}).
			Expect()

		response.Status(http.StatusInternalServerError)
		response.JSON().
			Path("$.error").
			String().
			IsEqual("An internal error occurred.")
		response.Cookies().IsEmpty()
	})

	t.Run("no users", func(t *testing.T) {
		t.Parallel()

		app, e := NewTestApplication(t)
		// Creating the login fixture directly prevents it from also creating a user and an account.
		login, password := fixtures.GivenIHaveLogin(t, app.Clock)

		response := e.POST("/api/authentication/login").
			WithJSON(map[string]any{
				"email":    login.Email,
				"password": password,
			}).
			Expect()

		response.Status(http.StatusInternalServerError)
		response.JSON().Path("$.error").String().IsEqual("User has no accounts")
		response.JSON().Object().NotContainsKey("token")
	})

	t.Run("multiple users not implemented", func(t *testing.T) {
		t.Parallel()

		app, e := NewTestApplication(t)
		// Creating the login fixture directly prevents it from also creating a user and an account.
		login, password := fixtures.GivenIHaveLogin(t, app.Clock)

		user1 := fixtures.GivenIHaveAnAccount(t, app.Clock, login)
		assert.Equal(
			t,
			login.LoginId,
			user1.LoginId,
			"user should have the given login",
		)
		user2 := fixtures.GivenIHaveAnAccount(t, app.Clock, login)
		assert.Equal(
			t,
			login.LoginId,
			user2.LoginId,
			"user should have the given login",
		)

		response := e.POST("/api/authentication/login").
			WithJSON(map[string]any{
				"email":    login.Email,
				"password": password,
			}).
			Expect()

		response.Status(http.StatusBadRequest)
	})

	t.Run("invalid email", func(t *testing.T) {
		t.Parallel()

		_, e := NewTestApplication(t)

		response := e.POST("/api/authentication/login").
			WithJSON(map[string]any{
				"email":    "notan.email",
				"password": "atLeastThisIsAPassword",
			}).
			Expect()

		response.Status(http.StatusBadRequest)
		response.JSON().Path("$.error").String().IsEqual("Invalid request")
		response.JSON().
			Path("$.problems.email").
			String().
			IsEqual("Email address is not valid")
		response.JSON().Object().NotContainsKey("token")
	})

	t.Run("invalid email weird parser", func(t *testing.T) {
		t.Parallel()

		_, e := NewTestApplication(t)

		response := e.POST("/api/authentication/login").
			WithJSON(map[string]any{
				"email":    "Barry Gibbs <bg@example.com>",
				"password": "atLeastThisIsAPassword",
			}).
			Expect()

		response.Status(http.StatusBadRequest)
		response.JSON().Path("$.error").String().IsEqual("Invalid request")
		response.JSON().
			Path("$.problems.email").
			String().
			IsEqual("Email address is not valid")
		response.JSON().Object().NotContainsKey("token")
	})

	t.Run("password to short", func(t *testing.T) {
		t.Parallel()

		_, e := NewTestApplication(t)

		response := e.POST("/api/authentication/login").
			WithJSON(map[string]any{
				"email":    "example@example.com",
				"password": "short",
			}).
			Expect()

		response.Status(http.StatusBadRequest)
		response.JSON().Path("$.error").String().IsEqual("Invalid request")
		response.JSON().
			Path("$.problems.password").
			String().
			IsEqual("Password must be between 8 and 72 characters")
		response.JSON().Object().NotContainsKey("token")
	})

	t.Run("trialing login", func(t *testing.T) {
		t.Parallel()

		config := NewTestApplicationConfig(t)
		config.Stripe.Enabled = true
		// Force the trial to be expired immediately.
		config.Stripe.FreeTrialDays = 4
		_, e := NewTestApplicationWithConfig(t, config)

		email, password := GivenIHaveLogin(t, e)

		response := e.POST("/api/authentication/login").
			WithJSON(map[string]any{
				"email":    email,
				"password": password,
			}).
			Expect()

		response.Status(http.StatusOK)
		AssertSetTokenCookie(t, response)
		response.JSON().Object().NotContainsKey("nextUrl")
	})

	t.Run("inactive subscription", func(t *testing.T) {
		t.Parallel()

		config := NewTestApplicationConfig(t)
		config.Stripe.Enabled = true
		// Force the trial to be expired immediately.
		config.Stripe.FreeTrialDays = -1
		_, e := NewTestApplicationWithConfig(t, config)

		email, password := GivenIHaveLogin(t, e)

		response := e.POST("/api/authentication/login").
			WithJSON(map[string]any{
				"email":    email,
				"password": password,
			}).
			Expect()

		response.Status(http.StatusOK)
		AssertSetTokenCookie(t, response)
		response.JSON().Path("$.nextUrl").String().IsEqual("/account/subscribe")
	})

	t.Run("bad password", func(t *testing.T) {
		t.Parallel()

		_, e := NewTestApplication(t)

		response := e.POST("/api/authentication/login").
			WithJSON(map[string]any{
				"email":    gofakeit.Email(),
				"password": "badPassword",
			}).
			Expect()

		response.Status(http.StatusUnauthorized)
		response.JSON().Path("$.error").IsEqual("Invalid email and password")
		response.JSON().Object().NotContainsKey("token")
	})

	t.Run("malformed json", func(t *testing.T) {
		t.Parallel()

		_, e := NewTestApplication(t)

		response := e.POST("/api/authentication/login").
			WithBytes([]byte("{bad json}")).
			Expect()

		response.Status(http.StatusBadRequest)
		response.JSON().
			Path("$.error").
			IsEqual("failed to parse request")
		response.JSON().Object().NotContainsKey("token")
	})

	t.Run("with unverified email", func(t *testing.T) {
		t.Parallel()

		config := NewTestApplicationConfig(t)
		config.Email.Enabled = true
		config.Email.Verification.Enabled = true
		config.Email.Verification.TokenLifetime = 5 * time.Second
		config.Email.Domain = "monetr.mini"
		app, e := NewTestApplicationWithConfig(t, config)

		MustSendVerificationEmail(t, app, 1)
		email, password := GivenIHaveLogin(t, e)

		response := e.POST("/api/authentication/login").
			WithJSON(map[string]any{
				"email":    email,
				"password": password,
			}).
			Expect()

		response.Status(http.StatusPreconditionRequired)
		response.JSON().
			Path("$.error").
			String().
			IsEqual("email address is not verified")
		response.JSON().Path("$.code").String().IsEqual("EMAIL_NOT_VERIFIED")
		response.JSON().Object().NotContainsKey("token")
	})
}

func TestLogout(t *testing.T) {
	t.Parallel()

	t.Run("simple", func(t *testing.T) {
		t.Parallel()

		_, e := NewTestApplication(t)
		email, password := GivenIHaveLogin(t, e)

		var token string
		{ // Login to monetr and retrieve our token cookie.
			response := e.POST("/api/authentication/login").
				WithJSON(map[string]any{
					"email":    email,
					"password": password,
				}).
				Expect()

			response.Status(http.StatusOK)
			token = AssertSetTokenCookie(t, response)
		}

		{ // Then logout and make sure it removes the cookie.
			response := e.GET("/api/authentication/logout").
				WithCookie(TestCookieName, token).
				Expect()

			response.Status(http.StatusOK)
			response.Headers().ContainsKey("Set-Cookie")
			cookies := response.Raw().Cookies()
			assert.Len(t, cookies, 1, "must contain only one cookie")
			cookie := cookies[0]
			assert.Empty(
				t,
				cookie.Value,
				"value should be blank to unset the cookie",
			)
		}
	})

	t.Run("no cookie", func(t *testing.T) {
		t.Parallel()

		_, e := NewTestApplication(t)

		response := e.GET("/api/authentication/logout").
			Expect()

		response.Status(http.StatusOK)
		response.Body().IsEmpty()
	})
}

func TestMultifactor(t *testing.T) {
	t.Parallel()

	t.Run("simple multifactor", func(t *testing.T) {
		t.Parallel()

		app, e := NewTestApplication(t)
		user, password := fixtures.GivenIHaveABasicAccount(t, app.Clock)
		totp := fixtures.GivenIHaveTOTPForLogin(t, app.Clock, user.Login)

		var token string
		{ // Login, this should return an MFA required error.
			response := e.POST("/api/authentication/login").
				WithJSON(map[string]any{
					"email":    user.Login.Email,
					"password": password,
				}).
				Expect()

			response.Status(http.StatusPreconditionRequired)
			response.JSON().
				Path("$.error").
				String().
				IsEqual("login requires MFA")
			response.JSON().Path("$.code").String().IsEqual("MFA_REQUIRED")
			response.JSON().Path("$.nextUrl").IsEqual("/login/multifactor")
			token = AssertSetTokenCookie(t, response)
		}

		{ // Parse the token we received to make sure it's correct.
			claims, err := app.Tokens.Parse(token)
			assert.NoError(
				t,
				err,
				"must be able to parse the token returned from login",
			)
			assert.Equal(
				t,
				security.MultiFactorScope,
				claims.Scope,
				"token must have the multifactor authentication scope",
			)
		}

		{ // Then retrieve "me". This will need to happen for the frontend.
			response := e.GET(`/api/users/me`).
				WithCookie(TestCookieName, token).
				Expect()

			response.Status(http.StatusOK)
			response.JSON().Path("$.user").Object().NotEmpty()
			response.JSON().Path("$.user.userId").String().IsASCII()
			response.JSON().Path("$.isActive").Boolean().IsTrue()
			response.JSON().Path("$.hasSubscription").Boolean().IsFalse()
			response.JSON().Path("$.isTrialing").Boolean().IsFalse()
			response.JSON().Path("$.trialingUntil").IsNull()
			response.JSON().Path("$.mfaPending").Boolean().IsTrue()
			response.JSON().Path("$.nextUrl").IsEqual("/login/multifactor")
		}

		{ // Now actually provide the MFA token
			response := e.POST("/api/authentication/multifactor").
				WithCookie(TestCookieName, token).
				WithJSON(map[string]any{
					"totp": totp.AtTime(app.Clock.Now()),
				}).
				Expect()

			response.Status(http.StatusOK)
			response.JSON().Path("$.isActive").Boolean().IsTrue()
			finalToken := AssertSetTokenCookie(t, response)

			claims, err := app.Tokens.Parse(finalToken)
			assert.NoError(
				t,
				err,
				"must be able to parse the token returned from multifactor",
			)
			assert.Equal(
				t,
				security.AuthenticatedScope,
				claims.Scope,
				"token must have the authenticated scope",
			)
		}
	})

	t.Run("multifactor token should expire", func(t *testing.T) {
		t.Parallel()

		app, e := NewTestApplication(t)
		user, password := fixtures.GivenIHaveABasicAccount(t, app.Clock)
		fixtures.GivenIHaveTOTPForLogin(t, app.Clock, user.Login)

		var token string
		{ // Login, this should return an MFA required error.
			response := e.POST("/api/authentication/login").
				WithJSON(map[string]any{
					"email":    user.Login.Email,
					"password": password,
				}).
				Expect()

			response.Status(http.StatusPreconditionRequired)
			response.JSON().
				Path("$.error").
				String().
				IsEqual("login requires MFA")
			response.JSON().Path("$.code").String().IsEqual("MFA_REQUIRED")
			token = AssertSetTokenCookie(t, response)
		}

		{ // Parse the token we received to make sure it's correct.
			claims, err := app.Tokens.Parse(token)
			assert.NoError(
				t,
				err,
				"must be able to parse the token returned from login",
			)
			assert.Equal(
				t,
				security.MultiFactorScope,
				claims.Scope,
				"token must have the multifactor authentication scope",
			)
		}

		app.Clock.Add(6 * time.Minute)

		{ // Parse the token we received to make sure it's correct.
			claims, err := app.Tokens.Parse(token)
			assert.EqualError(
				t,
				err,
				"failed to parse token: this token has expired",
			)
			assert.Nil(t, claims, "claims should be nil if there is an error")
		}

		{ // Then try to retrieve me using the expired token.
			response := e.GET(`/api/users/me`).
				WithCookie(TestCookieName, token).
				Expect()

			response.Status(http.StatusUnauthorized)
		}
	})

	t.Run("login doesnt have MFA enabled", func(t *testing.T) {
		t.Parallel()

		app, e := NewTestApplication(t)
		email, password := GivenIHaveLogin(t, e)

		var token string
		{ // Login, this should not return an MFA required error.
			response := e.POST("/api/authentication/login").
				WithJSON(map[string]any{
					"email":    email,
					"password": password,
				}).
				Expect()

			response.Status(http.StatusOK)
			token = AssertSetTokenCookie(t, response)
		}

		{ // Parse the token we received to make sure it's correct.
			claims, err := app.Tokens.Parse(token)
			assert.NoError(
				t,
				err,
				"must be able to parse the token returned from login",
			)
			assert.Equal(
				t,
				security.AuthenticatedScope,
				claims.Scope,
				"token must have the multifactor authentication scope",
			)
		}

		{ // Then retrieve "me". This will need to happen for the frontend.
			response := e.GET(`/api/users/me`).
				WithCookie(TestCookieName, token).
				Expect()

			response.Status(http.StatusOK)
			response.JSON().Path("$.user").Object().NotEmpty()
			response.JSON().Path("$.user.userId").String().IsASCII()
			response.JSON().Path("$.isActive").Boolean().IsTrue()
			response.JSON().Path("$.hasSubscription").Boolean().IsFalse()
			response.JSON().Path("$.isTrialing").Boolean().IsFalse()
			response.JSON().Path("$.trialingUntil").IsNull()
			response.JSON().Path("$.mfaPending").Boolean().IsFalse()
		}

		{ // Provide an MFA token that is old
			response := e.POST("/api/authentication/multifactor").
				WithCookie(TestCookieName, token).
				WithJSON(map[string]any{
					// Generate a code with the old timestamp, this will be considered
					// wrong by the server.
					"totp": "123456",
				}).
				Expect()

			response.Status(http.StatusUnauthorized)
			response.JSON().Path("$.error").String().IsEqual("unauthorized")
		}
	})

	t.Run("mfa is wrong by time", func(t *testing.T) {
		t.Parallel()

		app, e := NewTestApplication(t)
		user, password := fixtures.GivenIHaveABasicAccount(t, app.Clock)
		totp := fixtures.GivenIHaveTOTPForLogin(t, app.Clock, user.Login)

		var token string
		{ // Login, this should return an MFA required error.
			response := e.POST("/api/authentication/login").
				WithJSON(map[string]any{
					"email":    user.Login.Email,
					"password": password,
				}).
				Expect()

			response.Status(http.StatusPreconditionRequired)
			response.JSON().
				Path("$.error").
				String().
				IsEqual("login requires MFA")
			response.JSON().Path("$.code").String().IsEqual("MFA_REQUIRED")
			token = AssertSetTokenCookie(t, response)
		}

		{ // Parse the token we received to make sure it's correct.
			claims, err := app.Tokens.Parse(token)
			assert.NoError(
				t,
				err,
				"must be able to parse the token returned from login",
			)
			assert.Equal(
				t,
				security.MultiFactorScope,
				claims.Scope,
				"token must have the multifactor authentication scope",
			)
		}

		{ // Then retrieve "me". This will need to happen for the frontend.
			response := e.GET(`/api/users/me`).
				WithCookie(TestCookieName, token).
				Expect()

			response.Status(http.StatusOK)
			response.JSON().Path("$.user").Object().NotEmpty()
			response.JSON().Path("$.user.userId").String().IsASCII()
			response.JSON().Path("$.isActive").Boolean().IsTrue()
			response.JSON().Path("$.hasSubscription").Boolean().IsFalse()
			response.JSON().Path("$.isTrialing").Boolean().IsFalse()
			response.JSON().Path("$.trialingUntil").IsNull()
			response.JSON().Path("$.nextUrl").IsEqual("/login/multifactor")
		}

		{ // Provide an MFA token that is old
			// Grab a timestamp
			timestamp := app.Clock.Now()
			// Progress the application's clock by 1 minute, making our timestamp old.
			app.Clock.Add(1 * time.Minute)
			response := e.POST("/api/authentication/multifactor").
				WithCookie(TestCookieName, token).
				WithJSON(map[string]any{
					// Generate a code with the old timestamp, this will be considered
					// wrong by the server.
					"totp": totp.AtTime(timestamp),
				}).
				Expect()

			response.Status(http.StatusUnauthorized)
			response.JSON().
				Path("$.error").
				String().
				IsEqual("Invalid TOTP code")
			response.Cookies().IsEmpty()
		}
	})

	t.Run("mfa is valid within a small margin of error", func(t *testing.T) {
		t.Parallel()

		app, e := NewTestApplication(t)
		user, password := fixtures.GivenIHaveABasicAccount(t, app.Clock)
		totp := fixtures.GivenIHaveTOTPForLogin(t, app.Clock, user.Login)

		var token string
		{ // Login, this should return an MFA required error.
			response := e.POST("/api/authentication/login").
				WithJSON(map[string]any{
					"email":    user.Login.Email,
					"password": password,
				}).
				Expect()

			response.Status(http.StatusPreconditionRequired)
			response.JSON().
				Path("$.error").
				String().
				IsEqual("login requires MFA")
			response.JSON().Path("$.code").String().IsEqual("MFA_REQUIRED")
			token = AssertSetTokenCookie(t, response)
		}

		{ // Parse the token we received to make sure it's correct.
			claims, err := app.Tokens.Parse(token)
			assert.NoError(
				t,
				err,
				"must be able to parse the token returned from login",
			)
			assert.Equal(
				t,
				security.MultiFactorScope,
				claims.Scope,
				"token must have the multifactor authentication scope",
			)
		}

		{ // Then retrieve "me". This will need to happen for the frontend.
			response := e.GET(`/api/users/me`).
				WithCookie(TestCookieName, token).
				Expect()

			response.Status(http.StatusOK)
			response.JSON().Path("$.user").Object().NotEmpty()
			response.JSON().Path("$.user.userId").String().IsASCII()
			response.JSON().Path("$.isActive").Boolean().IsTrue()
			response.JSON().Path("$.hasSubscription").Boolean().IsFalse()
			response.JSON().Path("$.isTrialing").Boolean().IsFalse()
			response.JSON().Path("$.trialingUntil").IsNull()
			response.JSON().Path("$.nextUrl").IsEqual("/login/multifactor")
		}

		{ // Provide a slightly skewed TOTP code
			// Grab a timestamp to begin with
			timestamp := app.Clock.Now()

			// Generate a TOTP code for the initial timestamp
			firstTotpCode := totp.AtTime(timestamp)

			// Then walk the clock forward at most 30 seconds until we have a new TOTP
			// code. This way the old TOTP code should still be valid based on the
			// server time. Because even if we move the clock forward 30 seconds, we
			// are at most 1 second into the new code. So the new timestamp minus the
			// error margin (of 5 seconds) should still produce the old code.
			for i := 0; i < 30; i++ {
				app.Clock.Add(1 * time.Second)
				timestamp = app.Clock.Now()
				newTotpCode := totp.AtTime(timestamp)
				if newTotpCode != firstTotpCode {
					break
				}
			}

			// Progress the application's clock by 1 minute, making our timestamp old.
			response := e.POST("/api/authentication/multifactor").
				WithCookie(TestCookieName, token).
				WithJSON(map[string]any{
					// Generate a code with the old timestamp, this will be considered
					// wrong by the server.
					"totp": firstTotpCode,
				}).
				Expect()

			response.Status(http.StatusOK)
			response.JSON().Path("$.isActive").Boolean().IsTrue()
			finalToken := AssertSetTokenCookie(t, response)

			claims, err := app.Tokens.Parse(finalToken)
			assert.NoError(
				t,
				err,
				"must be able to parse the token returned from multifactor",
			)
			assert.Equal(
				t,
				security.AuthenticatedScope,
				claims.Scope,
				"token must have the authenticated scope",
			)
		}
	})

	t.Run("too many attempts", func(t *testing.T) {
		app, e := NewTestApplication(t)
		user, password := fixtures.GivenIHaveABasicAccount(t, app.Clock)
		totp := fixtures.GivenIHaveTOTPForLogin(t, app.Clock, user.Login)

		var token string
		{ // Login, this should return an MFA required error.
			response := e.POST("/api/authentication/login").
				WithJSON(map[string]any{
					"email":    user.Login.Email,
					"password": password,
				}).
				Expect()

			response.Status(http.StatusPreconditionRequired)
			token = AssertSetTokenCookie(t, response)
		}

		{ // Use up all of the attempts with a wrong code
			for range 10 {
				response := e.POST("/api/authentication/multifactor").
					WithCookie(TestCookieName, token).
					WithJSON(map[string]any{
						"totp": "123456",
					}).
					Expect()

				response.Status(http.StatusUnauthorized)
				response.JSON().
					Path("$.error").
					String().
					IsEqual("Invalid TOTP code")
			}
		}

		{ // Even the correct code should be rejected now
			response := e.POST("/api/authentication/multifactor").
				WithCookie(TestCookieName, token).
				WithJSON(map[string]any{
					"totp": totp.AtTime(app.Clock.Now()),
				}).
				Expect()

			response.Status(http.StatusTooManyRequests)
			response.JSON().
				Path("$.error").
				String().
				IsEqual("Too many failed attempts, please try again later")
			response.Cookies().IsEmpty()
		}

		// Move into the next window. The MFA token will have expired by then so we
		// need to login again too.
		app.Clock.Add(10 * time.Minute)

		{ // Login again
			response := e.POST("/api/authentication/login").
				WithJSON(map[string]any{
					"email":    user.Login.Email,
					"password": password,
				}).
				Expect()

			response.Status(http.StatusPreconditionRequired)
			token = AssertSetTokenCookie(t, response)
		}

		{ // Now the correct code should work
			response := e.POST("/api/authentication/multifactor").
				WithCookie(TestCookieName, token).
				WithJSON(map[string]any{
					"totp": totp.AtTime(app.Clock.Now()),
				}).
				Expect()

			response.Status(http.StatusOK)
			response.JSON().Path("$.isActive").Boolean().IsTrue()
		}
	})

	t.Run("too many attempts in an hour", func(t *testing.T) {
		app, e := NewTestApplication(t)
		user, password := fixtures.GivenIHaveABasicAccount(t, app.Clock)
		totp := fixtures.GivenIHaveTOTPForLogin(t, app.Clock, user.Login)

		// The test clock does not start on the hour, move it to the start of the
		// next hour so all of the windows below land in the same hour.
		app.Clock.Set(app.Clock.Now().Truncate(time.Hour).Add(time.Hour))

		var token string
		// Spread 30 wrong codes over 3 windows, this way the 10 minute limit is
		// never hit but the hourly one is.
		for range 3 {
			{ // Login, the MFA token from the last window will have expired
				response := e.POST("/api/authentication/login").
					WithJSON(map[string]any{
						"email":    user.Login.Email,
						"password": password,
					}).
					Expect()

				response.Status(http.StatusPreconditionRequired)
				token = AssertSetTokenCookie(t, response)
			}

			for range 10 {
				response := e.POST("/api/authentication/multifactor").
					WithCookie(TestCookieName, token).
					WithJSON(map[string]any{
						"totp": "123456",
					}).
					Expect()

				response.Status(http.StatusUnauthorized)
				response.JSON().
					Path("$.error").
					String().
					IsEqual("Invalid TOTP code")
			}

			app.Clock.Add(10 * time.Minute)
		}

		{ // Login again in a fresh window
			response := e.POST("/api/authentication/login").
				WithJSON(map[string]any{
					"email":    user.Login.Email,
					"password": password,
				}).
				Expect()

			response.Status(http.StatusPreconditionRequired)
			token = AssertSetTokenCookie(t, response)
		}

		{ // This is the first attempt in this window, but the hourly limit is used up
			response := e.POST("/api/authentication/multifactor").
				WithCookie(TestCookieName, token).
				WithJSON(map[string]any{
					"totp": totp.AtTime(app.Clock.Now()),
				}).
				Expect()

			response.Status(http.StatusTooManyRequests)
			response.JSON().
				Path("$.error").
				String().
				IsEqual("Too many failed attempts, please try again later")
		}
	})

	t.Run("does not accept an api key", func(t *testing.T) {
		t.Parallel()

		_, e := NewTestApplication(t)
		token := GivenIHaveToken(t, e)
		apiKeyId, apiKeySecret := GivenIHaveAnApiKey(t, e, token)

		// The multifactor endpoint requires a token scoped for MFA, a valid API
		// key must not be accepted as authentication for it.
		e.POST("/api/authentication/multifactor").
			WithBasicAuth(apiKeyId, apiKeySecret).
			WithJSON(map[string]any{
				"totp": "123456",
			}).
			Expect().
			Status(http.StatusUnauthorized)
	})
}

func TestRegister(t *testing.T) {
	t.Parallel()

	t.Run("simple", func(t *testing.T) {
		t.Parallel()

		_, e := NewTestApplication(t)

		var registerRequest struct {
			Email     string `json:"email"`
			Password  string `json:"password"`
			FirstName string `json:"firstName"`
			LastName  string `json:"lastName"`
			Locale    string `json:"locale"`
			Timezone  string `json:"timezone"`
		}
		registerRequest.Email = testutils.GetUniqueEmail(t)
		registerRequest.Password = gofakeit.Password(
			true,
			true,
			true,
			true,
			false,
			32,
		)
		registerRequest.FirstName = gofakeit.FirstName()
		registerRequest.LastName = gofakeit.LastName()
		registerRequest.Locale = "en_US"
		registerRequest.Timezone = "America/Chicago"

		{ // Register a new user.
			response := e.POST(`/api/authentication/register`).
				WithJSON(registerRequest).
				Expect()

			response.Status(http.StatusOK)
			AssertSetTokenCookie(t, response)

			response.JSON().Path("$.nextUrl").String().IsEqual("/setup")
			response.JSON().Path("$.requireVerification").Boolean().IsFalse()
		}

		token := GivenILogin(
			t,
			e,
			registerRequest.Email,
			registerRequest.Password,
		)
		{ // Get the current user to see what the state of the account is.
			response := e.GET(`/api/users/me`).
				WithCookie(TestCookieName, token).
				Expect()

			response.Status(http.StatusOK)
			response.JSON().Path("$.user").Object().NotEmpty()
			response.JSON().Path("$.user.userId").String().IsASCII()
			response.JSON().Path("$.isActive").Boolean().IsTrue()
			response.JSON().Path("$.hasSubscription").Boolean().IsFalse()
			response.JSON().Path("$.isTrialing").Boolean().IsFalse()
			response.JSON().Path("$.trialingUntil").IsNull()
		}
	})

	t.Run("password too long", func(t *testing.T) {
		t.Parallel()

		_, e := NewTestApplication(t)

		var registerRequest struct {
			Email     string `json:"email"`
			Password  string `json:"password"`
			FirstName string `json:"firstName"`
			LastName  string `json:"lastName"`
			Locale    string `json:"locale"`
			Timezone  string `json:"timezone"`
		}
		registerRequest.Email = testutils.GetUniqueEmail(t)
		registerRequest.Password = gofakeit.Password(
			true,
			true,
			true,
			true,
			false,
			100,
		)
		registerRequest.FirstName = gofakeit.FirstName()
		registerRequest.LastName = gofakeit.LastName()
		registerRequest.Locale = "en_US"
		registerRequest.Timezone = "America/Chicago"

		{ // Register a new user.
			response := e.POST(`/api/authentication/register`).
				WithJSON(registerRequest).
				Expect()

			response.Status(http.StatusBadRequest)
			response.JSON().
				Path("$.error").
				String().
				IsEqual("Password must be less than 72 characters")
		}
	})

	t.Run("beta code not provided", func(t *testing.T) {
		t.Parallel()

		config := NewTestApplicationConfig(t)
		config.Beta.EnableBetaCodes = true
		_, e := NewTestApplicationWithConfig(t, config)

		var registerRequest struct {
			Email     string `json:"email"`
			Password  string `json:"password"`
			FirstName string `json:"firstName"`
			LastName  string `json:"lastName"`
			Locale    string `json:"locale"`
			Timezone  string `json:"timezone"`
		}
		registerRequest.Email = testutils.GetUniqueEmail(t)
		registerRequest.Password = gofakeit.Password(
			true,
			true,
			true,
			true,
			false,
			32,
		)
		registerRequest.FirstName = gofakeit.FirstName()
		registerRequest.LastName = gofakeit.LastName()
		registerRequest.Locale = "en_US"
		registerRequest.Timezone = "America/Chicago"

		response := e.POST(`/api/authentication/register`).
			WithJSON(registerRequest).
			Expect()

		response.Status(http.StatusBadRequest)
		response.JSON().
			Path("$.error").
			String().
			IsEqual("beta code required for registration")
	})

	t.Run("invalid beta code", func(t *testing.T) {
		t.Parallel()

		config := NewTestApplicationConfig(t)
		config.Beta.EnableBetaCodes = true
		_, e := NewTestApplicationWithConfig(t, config)

		var registerRequest struct {
			Email     string `json:"email"`
			Password  string `json:"password"`
			FirstName string `json:"firstName"`
			LastName  string `json:"lastName"`
			BetaCode  string `json:"betaCode"`
			Locale    string `json:"locale"`
			Timezone  string `json:"timezone"`
		}
		registerRequest.Email = testutils.GetUniqueEmail(t)
		registerRequest.Password = gofakeit.Password(
			true,
			true,
			true,
			true,
			false,
			32,
		)
		registerRequest.FirstName = gofakeit.FirstName()
		registerRequest.LastName = gofakeit.LastName()
		registerRequest.BetaCode = "123456"
		registerRequest.Locale = "en_US"
		registerRequest.Timezone = "America/Chicago"

		response := e.POST(`/api/authentication/register`).
			WithJSON(registerRequest).
			Expect()

		response.Status(http.StatusNotFound)
		response.JSON().
			Path("$.error").
			String().
			IsEqual("could not verify beta code: record does not exist")
	})

	t.Run("bad password", func(t *testing.T) {
		t.Parallel()

		_, e := NewTestApplication(t)
		var registerRequest struct {
			Email     string `json:"email"`
			Password  string `json:"password"`
			FirstName string `json:"firstName"`
			LastName  string `json:"lastName"`
			Locale    string `json:"locale"`
			Timezone  string `json:"timezone"`
		}
		registerRequest.Email = testutils.GetUniqueEmail(t)
		registerRequest.Password = gofakeit.Password(
			true,
			true,
			true,
			true,
			false,
			4,
		)
		registerRequest.FirstName = gofakeit.FirstName()
		registerRequest.LastName = gofakeit.LastName()
		registerRequest.Locale = "en_US"
		registerRequest.Timezone = "America/Chicago"

		response := e.POST(`/api/authentication/register`).
			WithJSON(registerRequest).
			Expect()

		response.Status(http.StatusBadRequest)
		response.JSON().
			Path("$.error").
			IsEqual("Password must be at least 8 characters")
	})

	t.Run("bad timezone", func(t *testing.T) {
		t.Parallel()

		_, e := NewTestApplication(t)
		var registerRequest struct {
			Email     string `json:"email"`
			Password  string `json:"password"`
			FirstName string `json:"firstName"`
			LastName  string `json:"lastName"`
			Locale    string `json:"locale"`
			Timezone  string `json:"timezone"`
		}
		registerRequest.Email = testutils.GetUniqueEmail(t)
		registerRequest.Password = gofakeit.Password(
			true,
			true,
			true,
			true,
			false,
			10,
		)
		registerRequest.FirstName = gofakeit.FirstName()
		registerRequest.LastName = gofakeit.LastName()
		registerRequest.Locale = "en_US"
		registerRequest.Timezone = "going for broke"

		response := e.POST(`/api/authentication/register`).
			WithJSON(registerRequest).
			Expect()

		response.Status(http.StatusBadRequest)
		response.JSON().Path("$.error").IsEqual("failed to parse timezone")
	})

	t.Run("invalid json", func(t *testing.T) {
		t.Parallel()

		_, e := NewTestApplication(t)
		response := e.POST(`/api/authentication/register`).
			WithBytes([]byte("I am not a valid json body")).
			Expect()

		response.Status(http.StatusBadRequest)
		response.JSON().Path("$.error").IsEqual("invalid JSON body")
	})

	t.Run("email already exists", func(t *testing.T) {
		t.Parallel()

		_, e := NewTestApplication(t)
		var registerRequest struct {
			Email     string `json:"email"`
			Password  string `json:"password"`
			FirstName string `json:"firstName"`
			LastName  string `json:"lastName"`
			Locale    string `json:"locale"`
			Timezone  string `json:"timezone"`
		}
		registerRequest.Email = testutils.GetUniqueEmail(t)
		registerRequest.Password = gofakeit.Password(
			true,
			true,
			true,
			true,
			false,
			32,
		)
		registerRequest.FirstName = gofakeit.FirstName()
		registerRequest.LastName = gofakeit.LastName()
		registerRequest.Locale = "en_US"
		registerRequest.Timezone = "America/Chicago"

		{
			response := e.POST(`/api/authentication/register`).
				WithJSON(registerRequest).
				Expect()

			response.Status(http.StatusOK)
			AssertSetTokenCookie(t, response)
		}

		{ // Send the same register request again, this time it should result in an error.
			response := e.POST(`/api/authentication/register`).
				WithJSON(registerRequest).
				Expect()

			response.Status(http.StatusBadRequest)
			response.JSON().Path("$.code").IsEqual("EMAIL_IN_USE")
			response.JSON().Path("$.error").IsEqual("email already in use")
		}
	})

	t.Run("with billing", func(t *testing.T) {
		t.Parallel()

		conf := NewTestApplicationConfig(t)
		conf.Stripe.Enabled = true
		conf.Stripe.APIKey = gofakeit.UUID()
		conf.Stripe.FreeTrialDays = 30
		conf.Stripe.InitialPlan = &config.Plan{
			StripePriceId: mock_stripe.FakeStripePriceId(t),
		}

		app, e := NewTestApplicationWithConfig(t, conf)

		var registerRequest struct {
			Email     string `json:"email"`
			Password  string `json:"password"`
			FirstName string `json:"firstName"`
			LastName  string `json:"lastName"`
			Locale    string `json:"locale"`
			Timezone  string `json:"timezone"`
		}
		{ // Register for a new account
			registerRequest.Email = testutils.GetUniqueEmail(t)
			registerRequest.Password = gofakeit.Password(
				true,
				true,
				true,
				true,
				false,
				32,
			)
			registerRequest.FirstName = gofakeit.FirstName()
			registerRequest.LastName = gofakeit.LastName()
			registerRequest.Locale = "en_US"
			registerRequest.Timezone = "America/Chicago"

			response := e.POST(`/api/authentication/register`).
				WithJSON(registerRequest).
				Expect()

			response.Status(http.StatusOK)
			AssertSetTokenCookie(t, response)
			response.JSON().Path("$.nextUrl").String().IsEqual("/setup")
			response.JSON().Path("$.requireVerification").Boolean().IsFalse()
		}

		token := GivenILogin(
			t,
			e,
			registerRequest.Email,
			registerRequest.Password,
		)
		{ // Get the current user to see what the state of the account is.
			response := e.GET(`/api/users/me`).
				WithCookie(TestCookieName, token).
				Expect()

			response.Status(http.StatusOK)
			response.JSON().Path("$.user").Object().NotEmpty()
			response.JSON().Path("$.user.userId").String().IsASCII()
			response.JSON().Path("$.isActive").Boolean().IsTrue()
			response.JSON().Path("$.hasSubscription").Boolean().IsFalse()
			response.JSON().Path("$.isTrialing").Boolean().IsTrue()
			response.JSON().Path("$.trialingUntil").String().AsDateTime().
				Gt(app.Clock.Now().AddDate(0, 0, 29)).
				Lt(app.Clock.Now().AddDate(0, 0, 31))
		}
	})

	t.Run("requires email verification", func(t *testing.T) {
		t.Parallel()

		config := NewTestApplicationConfig(t)
		config.Email.Enabled = true
		config.Email.Verification.Enabled = true
		config.Email.Verification.TokenLifetime = 5 * time.Second
		config.Email.Domain = "monetr.mini"
		app, e := NewTestApplicationWithConfig(t, config)

		var registerRequest struct {
			Email     string `json:"email"`
			Password  string `json:"password"`
			FirstName string `json:"firstName"`
			LastName  string `json:"lastName"`
			Locale    string `json:"locale"`
			Timezone  string `json:"timezone"`
		}
		registerRequest.Email = testutils.GetUniqueEmail(t)
		registerRequest.Password = gofakeit.Password(
			true,
			true,
			true,
			true,
			false,
			32,
		)
		registerRequest.FirstName = gofakeit.FirstName()
		registerRequest.LastName = gofakeit.LastName()
		registerRequest.Locale = "en_US"
		registerRequest.Timezone = "America/Chicago"

		MustSendVerificationEmail(t, app, 1)

		response := e.POST(`/api/authentication/register`).
			WithJSON(registerRequest).
			Expect()

		response.Status(http.StatusOK)
		response.JSON().
			Path("$.message").
			String().
			IsEqual("A verification email has been sent to your email address, please verify your email.")
		response.JSON().Object().NotContainsKey("token")
	})

	t.Run("no locale", func(t *testing.T) {
		t.Parallel()

		_, e := NewTestApplication(t)
		var registerRequest struct {
			Email     string `json:"email"`
			Password  string `json:"password"`
			FirstName string `json:"firstName"`
			LastName  string `json:"lastName"`
			Timezone  string `json:"timezone"`
		}
		registerRequest.Email = testutils.GetUniqueEmail(t)
		registerRequest.Password = gofakeit.Password(
			true,
			true,
			true,
			true,
			false,
			12,
		)
		registerRequest.FirstName = gofakeit.FirstName()
		registerRequest.LastName = gofakeit.LastName()
		registerRequest.Timezone = "America/Chicago"

		response := e.POST(`/api/authentication/register`).
			WithJSON(registerRequest).
			Expect()

		response.Status(http.StatusBadRequest)
		response.JSON().
			Path("$.error").
			IsEqual("Locale must be specified to register")
	})

	t.Run("invalid locale", func(t *testing.T) {
		t.Parallel()

		_, e := NewTestApplication(t)
		var registerRequest struct {
			Email     string `json:"email"`
			Password  string `json:"password"`
			FirstName string `json:"firstName"`
			LastName  string `json:"lastName"`
			Locale    string `json:"locale"`
			Timezone  string `json:"timezone"`
		}
		registerRequest.Email = testutils.GetUniqueEmail(t)
		registerRequest.Password = gofakeit.Password(
			true,
			true,
			true,
			true,
			false,
			12,
		)
		registerRequest.FirstName = gofakeit.FirstName()
		registerRequest.LastName = gofakeit.LastName()
		registerRequest.Locale = "uh-UH"
		registerRequest.Timezone = "America/Chicago"

		{ // Register the user
			response := e.POST(`/api/authentication/register`).
				WithJSON(registerRequest).
				Expect()

			response.Status(http.StatusOK)
			response.Status(http.StatusOK)
			AssertSetTokenCookie(t, response)
			response.JSON().Path("$.nextUrl").String().IsEqual("/setup")
			response.JSON().Path("$.requireVerification").Boolean().IsFalse()
		}

		token := GivenILogin(
			t,
			e,
			registerRequest.Email,
			registerRequest.Password,
		)
		{ // Get the current user to see what the state of the account is.
			response := e.GET(`/api/users/me`).
				WithCookie(TestCookieName, token).
				Expect()

			response.Status(http.StatusOK)
			response.JSON().Path("$.user").Object().NotEmpty()
			response.JSON().Path("$.user.userId").String().IsASCII()
			response.JSON().
				Path("$.user.account.locale").
				String().
				IsEqual("en_US")
		}
	})

	t.Run(
		"a blocked domain is rejected as if the email already exists",
		func(t *testing.T) {
			t.Parallel()

			conf := NewTestApplicationConfig(t)
			// Every generated email in the tests uses the monetr.mini domain, so by
			// blocking it we can prove that sign up gets rejected.
			conf.Email.BlockedDomains = myownsanity.NewSet("monetr.mini")
			_, e := NewTestApplicationWithConfig(t, conf)

			// The email from validRegisterBody is unique, so it definitely does not
			// already exist. The ONLY reason this can come back as EMAIL_IN_USE is
			// because the domain is blocked, which is exactly the indistinguishable
			// response we want a would be abuser to see.
			response := e.POST(`/api/authentication/register`).
				WithJSON(validRegisterBody(t)).
				Expect()

			response.Status(http.StatusBadRequest)
			response.JSON().Path("$.code").IsEqual("EMAIL_IN_USE")
			response.JSON().Path("$.error").IsEqual("email already in use")
		},
	)

	t.Run(
		"can still sign up with a domain that is not blocked",
		func(t *testing.T) {
			t.Parallel()

			conf := NewTestApplicationConfig(t)
			conf.Email.BlockedDomains = myownsanity.NewSet("mailinator.com")
			_, e := NewTestApplicationWithConfig(t, conf)

			// validRegisterBody uses a monetr.mini email which is not on the blocklist,
			// so registration should succeed like normal.
			response := e.POST(`/api/authentication/register`).
				WithJSON(validRegisterBody(t)).
				Expect()

			response.Status(http.StatusOK)
			AssertSetTokenCookie(t, response)
		},
	)

	t.Run(
		"blocking a domain does not stop an existing user from signing in",
		func(t *testing.T) {
			t.Parallel()

			// This is the whole point of the feature, the blocklist must only gate sign
			// up. Seed a full account through the repository (NOT the register
			// endpoint) so it behaves like an account that already existed before the
			// domain was blocked. GivenIHaveABasicAccount creates the login on the
			// monetr.mini domain.
			conf := NewTestApplicationConfig(t)
			conf.Email.BlockedDomains = myownsanity.NewSet("monetr.mini")
			app, e := NewTestApplicationWithConfig(t, conf)

			user, password := fixtures.GivenIHaveABasicAccount(t, app.Clock)

			response := e.POST(`/api/authentication/login`).
				WithJSON(map[string]any{
					"email":    user.Login.Email,
					"password": password,
				}).
				Expect()

			response.Status(http.StatusOK)
			AssertSetTokenCookie(t, response)
		},
	)
}

func TestVerifyEmail(t *testing.T) {
	t.Parallel()

	config := NewTestApplicationConfig(t)
	config.Email.Enabled = true
	config.Email.Verification.Enabled = true
	config.Email.Verification.TokenLifetime = 5 * time.Second
	config.Email.Domain = "monetr.mini"

	t.Run("happy path", func(t *testing.T) {
		t.Parallel()

		app, e := NewTestApplicationWithConfig(t, config)

		var registerRequest struct {
			Email     string `json:"email"`
			Password  string `json:"password"`
			FirstName string `json:"firstName"`
			LastName  string `json:"lastName"`
			Locale    string `json:"locale"`
			Timezone  string `json:"timezone"`
		}
		registerRequest.Email = testutils.GetUniqueEmail(t)
		registerRequest.Password = gofakeit.Password(
			true,
			true,
			true,
			true,
			false,
			32,
		)
		registerRequest.FirstName = gofakeit.FirstName()
		registerRequest.LastName = gofakeit.LastName()
		registerRequest.Locale = "en_US"
		registerRequest.Timezone = "America/Chicago"

		MustSendVerificationEmail(t, app, 1)

		{
			response := e.POST(`/api/authentication/register`).
				WithJSON(registerRequest).
				Expect()

			response.Status(http.StatusOK)
			response.JSON().
				Path("$.message").
				String().
				IsEqual("A verification email has been sent to your email address, please verify your email.")
			response.JSON().Object().NotContainsKey("token")
		}

		{ // Now that we have registered using this email. Try to login without verifying.
			response := e.POST("/api/authentication/login").
				WithJSON(map[string]any{
					"email":    registerRequest.Email,
					"password": registerRequest.Password,
				}).
				Expect()

			response.Status(http.StatusPreconditionRequired)
			response.JSON().
				Path("$.error").
				String().
				IsEqual("email address is not verified")
		}

		{ // Then generate a verification token and try to use it.
			verificationToken, err := app.Tokens.Create(
				5*time.Minute,
				security.Claims{
					Scope:        security.VerifyEmailScope,
					EmailAddress: registerRequest.Email,
					UserId:       "",
					AccountId:    "",
					LoginId:      "",
				},
			)
			assert.NoError(t, err, "must generate verification token")
			assert.NotEmpty(
				t,
				verificationToken,
				"verification token must not be empty",
			)

			response := e.POST("/api/authentication/verify").
				WithJSON(map[string]any{
					"token": verificationToken,
				}).
				Expect()

			response.Status(http.StatusOK)
			response.JSON().Path("$.nextUrl").String().IsEqual("/login")
			response.JSON().
				Path("$.message").
				String().
				IsEqual("Your email is now verified. Please login.")
		}

		{ // Now try to login AFTER we have verified the email address.
			response := e.POST("/api/authentication/login").
				WithJSON(map[string]any{
					"email":    registerRequest.Email,
					"password": registerRequest.Password,
				}).
				Expect()

			response.Status(http.StatusOK)
			AssertSetTokenCookie(t, response)
		}
	})

	t.Run("bad verification token", func(t *testing.T) {
		t.Parallel()

		log := testutils.GetLog(t)
		app, e := NewTestApplicationWithConfig(t, config)

		// Create a token generator with a different secret so it will always generate invalid tokens.
		_, privateKey, err := ed25519.GenerateKey(rand.Reader)
		assert.NoError(t, err, "must be able to generate keys")

		tokenGenerator, err := security.NewPasetoClientTokens(
			log,
			app.Clock,
			"monetr.local",
			privateKey,
		)
		assert.NoError(
			t,
			err,
			"must be able to init the client tokens interface",
		)

		var registerRequest struct {
			Email     string `json:"email"`
			Password  string `json:"password"`
			FirstName string `json:"firstName"`
			LastName  string `json:"lastName"`
			Locale    string `json:"locale"`
			Timezone  string `json:"timezone"`
		}
		registerRequest.Email = testutils.GetUniqueEmail(t)
		registerRequest.Password = gofakeit.Password(
			true,
			true,
			true,
			true,
			false,
			32,
		)
		registerRequest.FirstName = gofakeit.FirstName()
		registerRequest.LastName = gofakeit.LastName()
		registerRequest.Locale = "en_US"
		registerRequest.Timezone = "America/Chicago"

		MustSendVerificationEmail(t, app, 1)

		{
			response := e.POST(`/api/authentication/register`).
				WithJSON(registerRequest).
				Expect()

			response.Status(http.StatusOK)
			response.JSON().
				Path("$.message").
				String().
				IsEqual("A verification email has been sent to your email address, please verify your email.")
			response.JSON().Object().NotContainsKey("token")
		}

		{ // Then generate a verification token and try to use it.
			verificationToken, err := tokenGenerator.Create(
				5*time.Minute,
				security.Claims{
					Scope:        security.VerifyEmailScope,
					EmailAddress: registerRequest.Email,
					UserId:       "",
					AccountId:    "",
					LoginId:      "",
				},
			)
			assert.NoError(t, err, "must generate verification token")
			assert.NotEmpty(
				t,
				verificationToken,
				"verification token must not be empty",
			)

			response := e.POST("/api/authentication/verify").
				WithJSON(map[string]any{
					"token": verificationToken,
				}).
				Expect()

			response.Status(http.StatusBadRequest)
			response.JSON().
				Path("$.error").
				String().
				IsEqual("Invalid email verification")
		}

		{ // Make sure that even when the verify endpoint fails, that our login is still not verified.
			response := e.POST("/api/authentication/login").
				WithJSON(map[string]any{
					"email":    registerRequest.Email,
					"password": registerRequest.Password,
				}).
				Expect()

			response.Status(http.StatusPreconditionRequired)
			response.JSON().
				Path("$.error").
				String().
				IsEqual("email address is not verified")
		}
	})

	t.Run("expired verification code", func(t *testing.T) {
		t.Parallel()

		app, e := NewTestApplicationWithConfig(t, config)

		var registerRequest struct {
			Email     string `json:"email"`
			Password  string `json:"password"`
			FirstName string `json:"firstName"`
			LastName  string `json:"lastName"`
			Locale    string `json:"locale"`
			Timezone  string `json:"timezone"`
		}
		registerRequest.Email = testutils.GetUniqueEmail(t)
		registerRequest.Password = gofakeit.Password(
			true,
			true,
			true,
			true,
			false,
			32,
		)
		registerRequest.FirstName = gofakeit.FirstName()
		registerRequest.LastName = gofakeit.LastName()
		registerRequest.Locale = "en_US"
		registerRequest.Timezone = "America/Chicago"

		MustSendVerificationEmail(t, app, 1)

		{
			response := e.POST(`/api/authentication/register`).
				WithJSON(registerRequest).
				Expect()

			response.Status(http.StatusOK)
			response.JSON().
				Path("$.message").
				String().
				IsEqual("A verification email has been sent to your email address, please verify your email.")
			response.JSON().Object().NotContainsKey("token")
		}

		{ // Then generate a verification token and try to use it.
			verificationToken, err := app.Tokens.Create(
				5*time.Minute,
				security.Claims{
					Scope:        security.VerifyEmailScope,
					EmailAddress: registerRequest.Email,
					UserId:       "",
					AccountId:    "",
					LoginId:      "",
				},
			)
			assert.NoError(t, err, "must generate verification token")
			assert.NotEmpty(
				t,
				verificationToken,
				"verification token must not be empty",
			)

			app.Clock.Add(10 * time.Minute) // Make the code expire

			response := e.POST("/api/authentication/verify").
				WithJSON(map[string]any{
					"token": verificationToken,
				}).
				Expect()

			response.Status(http.StatusBadRequest)
			response.JSON().
				Path("$.error").
				String().
				IsEqual("Invalid email verification")
		}

		{ // Make sure that even when the verify endpoint fails, that our login is still not verified.
			response := e.POST("/api/authentication/login").
				WithJSON(map[string]any{
					"email":    registerRequest.Email,
					"password": registerRequest.Password,
				}).
				Expect()

			response.Status(http.StatusPreconditionRequired)
			response.JSON().
				Path("$.error").
				String().
				IsEqual("email address is not verified")
		}
	})

	t.Run("blank verification code", func(t *testing.T) {
		t.Parallel()

		_, e := NewTestApplicationWithConfig(t, config)

		response := e.POST("/api/authentication/verify").
			WithJSON(map[string]any{
				"token": "",
			}).
			Expect()

		response.Status(http.StatusBadRequest)
		response.JSON().
			Path("$.error").
			String().
			IsEqual("Token cannot be blank")
	})

	t.Run("malformed json", func(t *testing.T) {
		t.Parallel()

		_, e := NewTestApplicationWithConfig(t, config)

		response := e.POST("/api/authentication/verify").
			WithBytes([]byte("{bad json}")).
			Expect()

		response.Status(http.StatusBadRequest)
		response.JSON().
			Path("$.error").
			String().
			IsEqual("invalid JSON body")
	})
}

func TestResendVerificationEmail(t *testing.T) {
	t.Parallel()

	config := NewTestApplicationConfig(t)
	config.Email.Enabled = true
	config.Email.Verification.Enabled = true
	config.Email.Verification.TokenLifetime = 2 * time.Second
	config.Email.Domain = "monetr.local"

	t.Run("happy path", func(t *testing.T) {
		t.Parallel()

		app, e := NewTestApplicationWithConfig(t, config)

		var registerRequest struct {
			Email     string `json:"email"`
			Password  string `json:"password"`
			FirstName string `json:"firstName"`
			LastName  string `json:"lastName"`
			Locale    string `json:"locale"`
			Timezone  string `json:"timezone"`
		}
		registerRequest.Email = testutils.GetUniqueEmail(t)
		registerRequest.Password = gofakeit.Password(
			true,
			true,
			true,
			true,
			false,
			32,
		)
		registerRequest.FirstName = gofakeit.FirstName()
		registerRequest.LastName = gofakeit.LastName()
		registerRequest.Locale = "en_US"
		registerRequest.Timezone = "America/Chicago"

		MustSendVerificationEmail(t, app, 2)

		{ // Sign up for monetr, should send 1 verification email
			response := e.POST(`/api/authentication/register`).
				WithJSON(registerRequest).
				Expect()

			response.Status(http.StatusOK)
			response.JSON().
				Path("$.message").
				String().
				IsEqual("A verification email has been sent to your email address, please verify your email.")
			response.JSON().Object().NotContainsKey("token")
		}

		{ // Now try to resend the verification email.
			response := e.POST("/api/authentication/verify/resend").
				WithJSON(map[string]any{
					"email": registerRequest.Email,
				}).
				Expect()

			response.Status(http.StatusOK)
			response.Body().
				IsEmpty()
			// This endpoint should not return anything if it succeeds.
		}
	})

	t.Run("non-existent email", func(t *testing.T) {
		t.Parallel()

		app, e := NewTestApplicationWithConfig(t, config)

		// Set n to 0, there should not be any emails sent.
		MustSendVerificationEmail(t, app, 0)

		response := e.POST("/api/authentication/verify/resend").
			WithJSON(map[string]any{
				"email": testutils.GetUniqueEmail(t),
			}).
			Expect()

		response.Status(http.StatusOK)
		response.Body().
			IsEmpty()
		// Even if the email provided does not exist, don't indicate anything to the client.
	})

	t.Run("already verified email", func(t *testing.T) {
		t.Parallel()

		app, e := NewTestApplicationWithConfig(t, config)

		login, _ := fixtures.GivenIHaveLogin(t, app.Clock)
		repo := repository.NewUnauthenticatedRepository(
			app.Clock,
			testutils.GetPgDatabase(t),
		)
		require.NoError(
			t,
			repo.SetEmailVerified(t.Context(), login.Email),
			"must mark the login as verified",
		)

		// The login is already verified, so no email should be sent.
		MustSendVerificationEmail(t, app, 0)

		response := e.POST("/api/authentication/verify/resend").
			WithJSON(map[string]any{
				"email": login.Email,
			}).
			Expect()

		// Same response as a successful resend so this can't be used to tell
		// which emails are verified.
		response.Status(http.StatusOK)
		response.Body().IsEmpty()
	})

	t.Run("blank email", func(t *testing.T) {
		t.Parallel()

		app, e := NewTestApplicationWithConfig(t, config)

		// Set n to 0, there should not be any emails sent.
		MustSendVerificationEmail(t, app, 0)

		response := e.POST("/api/authentication/verify/resend").
			WithJSON(map[string]any{
				"email": "",
			}).
			Expect()

		response.Status(http.StatusBadRequest)
		response.JSON().
			Path("$.error").
			String().
			IsEqual("email must be provided to resend verification link")
	})
}

func TestSendForgotPassword(t *testing.T) {
	t.Parallel()

	conf := NewTestApplicationConfig(t)
	conf.Email.Enabled = true
	conf.Email.ForgotPassword.Enabled = true
	conf.Email.ForgotPassword.TokenLifetime = 5 * time.Second
	conf.Email.Domain = "monetr.mini"

	t.Run("sends email for real login", func(t *testing.T) {
		t.Parallel()

		app, e := NewTestApplicationWithConfig(t, conf)

		email, _ := GivenIHaveLogin(t, e)

		var resetPasswordRequest struct {
			Email string `json:"email"`
		}
		resetPasswordRequest.Email = email

		MustSendPasswordResetEmail(t, app, 1, email)

		{ // Initiate the password reset email
			response := e.POST(`/api/authentication/forgot`).
				WithJSON(resetPasswordRequest).
				Expect()

			response.Status(http.StatusOK)
			response.Body().IsEmpty()
		}
	})

	t.Run("success for non-existent email", func(t *testing.T) {
		t.Parallel()

		app, e := NewTestApplicationWithConfig(t, conf)

		var resetPasswordRequest struct {
			Email string `json:"email"`
		}
		resetPasswordRequest.Email = testutils.GetUniqueEmail(t)

		// Because the email does not exist, there should not be any email sent.
		MustSendPasswordResetEmail(t, app, 0)

		{
			response := e.POST(`/api/authentication/forgot`).
				WithJSON(resetPasswordRequest).
				Expect()

			response.Status(http.StatusOK)
			response.Body().IsEmpty()
		}
	})

	t.Run("with unverified email", func(t *testing.T) {
		t.Parallel()

		verificationConf := conf
		verificationConf.Email.Verification.Enabled = true
		verificationConf.Email.Verification.TokenLifetime = time.Second * 10
		app, e := NewTestApplicationWithConfig(t, verificationConf)

		// There should be one email sent for verification
		MustSendVerificationEmail(t, app, 1)

		email, _ := GivenIHaveLogin(t, e)

		var resetPasswordRequest struct {
			Email string `json:"email"`
		}
		resetPasswordRequest.Email = email

		// Because they have not verified their email, they should not be able to send a forgot password request. There
		// should be no password reset emails.
		MustSendPasswordResetEmail(t, app, 0)

		{
			response := e.POST(`/api/authentication/forgot`).
				WithJSON(resetPasswordRequest).
				Expect()

			response.Status(http.StatusOK)
			response.Body().IsEmpty()
		}
	})

	t.Run("with verified email", func(t *testing.T) {
		t.Parallel()

		verificationConf := conf
		verificationConf.Email.Verification.Enabled = true
		verificationConf.Email.Verification.TokenLifetime = time.Second * 10
		app, e := NewTestApplicationWithConfig(t, verificationConf)

		MustSendVerificationEmail(t, app, 1)

		email, _ := GivenIHaveLogin(t, e)

		var resetPasswordRequest struct {
			Email string `json:"email"`
		}
		resetPasswordRequest.Email = email

		{ // Then generate a verification token and try to use it.
			verificationToken, err := app.Tokens.Create(
				5*time.Minute,
				security.Claims{
					Scope:        security.VerifyEmailScope,
					EmailAddress: email,
					UserId:       "",
					AccountId:    "",
					// TODO At some point this will break because the login Id will be required.
					LoginId: "",
				},
			)
			assert.NoError(t, err, "must generate verification token")
			assert.NotEmpty(
				t,
				verificationToken,
				"verification token must not be empty",
			)

			response := e.POST("/api/authentication/verify").
				WithJSON(map[string]any{
					"token": verificationToken,
				}).
				Expect()

			response.Status(http.StatusOK)
			response.JSON().Path("$.nextUrl").String().IsEqual("/login")
			response.JSON().
				Path("$.message").
				String().
				IsEqual("Your email is now verified. Please login.")
		}

		// This time since their email is verified, they should receive a forgot password email.
		MustSendPasswordResetEmail(t, app, 1, email)

		{
			response := e.POST(`/api/authentication/forgot`).
				WithJSON(resetPasswordRequest).
				Expect()

			response.Status(http.StatusOK)
			response.Body().IsEmpty()
		}
	})

	t.Run("with bad json body", func(t *testing.T) {
		t.Parallel()

		app, e := NewTestApplicationWithConfig(t, conf)

		// Since it's not a valid request, we should never send an email.
		MustSendPasswordResetEmail(t, app, 0)

		{ // Send a request with invalid json body.
			response := e.POST(`/api/authentication/forgot`).
				WithBytes([]byte("not json")).
				Expect()

			response.Status(http.StatusBadRequest)
			response.JSON().
				Path("$.error").
				String().
				IsEqual("invalid JSON body")
		}
	})

	t.Run("with blank email", func(t *testing.T) {
		t.Parallel()

		app, e := NewTestApplicationWithConfig(t, conf)

		// Since it's not a valid request, we should never send an email.
		MustSendPasswordResetEmail(t, app, 0)

		{ // Send a request with invalid json body.
			response := e.POST(`/api/authentication/forgot`).
				WithJSON(map[string]any{
					"email": "",
				}).
				Expect()

			response.Status(http.StatusBadRequest)
			response.JSON().
				Path("$.error").
				String().
				IsEqual("Must provide an email address.")
		}
	})
}

func TestResetPassword(t *testing.T) {
	t.Parallel()

	conf := NewTestApplicationConfig(t)
	conf.Email.Enabled = true
	conf.Email.ForgotPassword.Enabled = true
	conf.Email.ForgotPassword.TokenLifetime = 5 * time.Second
	conf.Email.Domain = "monetr.mini"

	t.Run("happy path", func(t *testing.T) {
		t.Parallel()

		app, e := NewTestApplicationWithConfig(t, conf)
		user, password := fixtures.GivenIHaveABasicAccount(t, app.Clock)

		{ // Make sure we can log in with the current password.
			response := e.POST(`/api/authentication/login`).
				WithJSON(map[string]any{
					"email":    user.Login.Email,
					"password": password,
				}).
				Expect()

			response.Status(http.StatusOK)
			AssertSetTokenCookie(t, response)
		}

		// Generate a new password to reset to.
		newPassword := gofakeit.Lexify("????????")
		assert.NotEqual(
			t,
			password,
			newPassword,
			"make sure the new password does not match the old one",
		)

		{ // Reset the password.
			token, err := app.Tokens.Create(
				5*time.Minute,
				security.Claims{
					Scope:        security.ResetPasswordScope,
					EmailAddress: user.Login.Email,
					UserId:       "",
					AccountId:    "",
					LoginId:      user.LoginId.String(),
				},
			)
			assert.NoError(
				t,
				err,
				"must be able to generate a password reset token",
			)

			MustSendPasswordChangedEmail(t, app, 1, user.Login.Email)

			response := e.POST(`/api/authentication/reset`).
				WithJSON(map[string]any{
					"password": newPassword,
					"token":    token,
				}).
				Expect()

			response.Status(http.StatusOK)
			response.Body().IsEmpty()
		}

		{ // Try to log in with the old password.
			response := e.POST(`/api/authentication/login`).
				WithJSON(map[string]any{
					"email":    user.Login.Email,
					"password": password,
				}).
				Expect()

			response.Status(http.StatusUnauthorized)
			response.JSON().
				Path("$.error").
				String().
				IsEqual("Invalid email and password")
			response.Cookies().IsEmpty()
		}

		{ // Try to log in with the new password.
			response := e.POST(`/api/authentication/login`).
				WithJSON(map[string]any{
					"email":    user.Login.Email,
					"password": newPassword,
				}).
				Expect()

			response.Status(http.StatusOK)
			AssertSetTokenCookie(t, response)
		}
	})

	t.Run("invalidates multiple tokens after reset", func(t *testing.T) {
		t.Parallel()

		app, e := NewTestApplicationWithConfig(t, conf)
		user, _ := fixtures.GivenIHaveABasicAccount(t, app.Clock)

		firstToken, err := app.Tokens.Create(
			5*time.Minute,
			security.Claims{
				Scope:        security.ResetPasswordScope,
				EmailAddress: user.Login.Email,
				UserId:       "",
				AccountId:    "",
				LoginId:      user.LoginId.String(),
			},
		)
		assert.NoError(
			t,
			err,
			"must be able to generate a password reset token",
		)

		app.Clock.Add(1 * time.Second)

		secondToken, err := app.Tokens.Create(
			5*time.Minute,
			security.Claims{
				Scope:        security.ResetPasswordScope,
				EmailAddress: user.Login.Email,
				UserId:       "",
				AccountId:    "",
				LoginId:      user.LoginId.String(),
			},
		)
		assert.NoError(
			t,
			err,
			"must be able to generate a password reset token",
		)

		// Make sure the issued_at on the tokens are definitely in the past.
		app.Clock.Add(1 * time.Second)

		// Generate a new password to reset to.
		newPassword := gofakeit.Lexify("????????")

		MustSendPasswordChangedEmail(t, app, 1, user.Login.Email)

		{ // Reset the password using the first token.
			response := e.POST(`/api/authentication/reset`).
				WithJSON(map[string]any{
					"password": newPassword,
					"token":    firstToken,
				}).
				Expect()

			response.Status(http.StatusOK)
			response.Body().IsEmpty()
		}

		{ // Try to reset the password with the second token, it should fail.
			response := e.POST(`/api/authentication/reset`).
				WithJSON(map[string]any{
					"password": "aDifferentPassword",
					"token":    secondToken,
				}).
				Expect()

			response.Status(http.StatusBadRequest)
			response.JSON().
				Path("$.error").
				String().
				IsEqual("Password has already been reset, you must request another password reset link.")
		}
	})

	t.Run("token cannot be used twice", func(t *testing.T) {
		t.Parallel()

		app, e := NewTestApplicationWithConfig(t, conf)
		user, _ := fixtures.GivenIHaveABasicAccount(t, app.Clock)

		token, err := app.Tokens.Create(
			5*time.Second,
			security.Claims{
				Scope:        security.ResetPasswordScope,
				EmailAddress: user.Login.Email,
				UserId:       "",
				AccountId:    "",
				LoginId:      user.LoginId.String(),
			},
		)
		assert.NoError(
			t,
			err,
			"must be able to generate a password reset token",
		)

		// Generate a new password to reset to.
		newPassword := gofakeit.Lexify("????????")

		MustSendPasswordChangedEmail(t, app, 1, user.Login.Email)

		{ // Reset the password using the first token.
			response := e.POST(`/api/authentication/reset`).
				WithJSON(map[string]any{
					"password": newPassword,
					"token":    token,
				}).
				Expect()

			response.Status(http.StatusOK)
			response.Body().IsEmpty()
		}

		{ // Try to reset the password with the second token, it should fail.
			response := e.POST(`/api/authentication/reset`).
				WithJSON(map[string]any{
					"password": "aDifferentPassword",
					"token":    token,
				}).
				Expect()

			response.Status(http.StatusBadRequest)
			response.JSON().
				Path("$.error").
				String().
				IsEqual("Password has already been reset, you must request another password reset link.")
		}
	})

	t.Run("token must not be expired", func(t *testing.T) {
		t.Parallel()

		app, e := NewTestApplicationWithConfig(t, conf)
		user, _ := fixtures.GivenIHaveABasicAccount(t, app.Clock)

		token, err := app.Tokens.Create(
			5*time.Second,
			security.Claims{
				Scope:        security.ResetPasswordScope,
				EmailAddress: user.Login.Email,
				UserId:       "",
				AccountId:    "",
				LoginId:      user.LoginId.String(),
			},
		)
		assert.NoError(
			t,
			err,
			"must be able to generate a password reset token",
		)

		// Wait for the token to expire.
		app.Clock.Add(30 * time.Second)

		// Generate a new password to reset to.
		newPassword := gofakeit.Lexify("????????")

		MustSendPasswordChangedEmail(t, app, 0)

		{ // Try to reset the password using the expired token.
			response := e.POST(`/api/authentication/reset`).
				WithJSON(map[string]any{
					"password": newPassword,
					"token":    token,
				}).
				Expect()

			response.Status(http.StatusBadRequest)
			response.JSON().
				Path("$.error").
				String().
				IsEqual("Failed to validate password reset token")
		}
	})

	t.Run("reset password login does not exist", func(t *testing.T) {
		t.Parallel()

		app, e := NewTestApplicationWithConfig(t, conf)
		email := testutils.GetUniqueEmail(t)
		token, err := app.Tokens.Create(
			5*time.Second,
			security.Claims{
				Scope:        security.ResetPasswordScope,
				EmailAddress: email,
				UserId:       "",
				AccountId:    "",
				LoginId:      "lgn_bogus",
			},
		)
		assert.NoError(
			t,
			err,
			"must be able to generate a password reset token",
		)

		MustSendPasswordChangedEmail(t, app, 0)

		response := e.POST(`/api/authentication/reset`).
			WithJSON(map[string]any{
				"password": "doesn'tEvenMatter",
				"token":    token,
			}).
			Expect()

		response.Status(http.StatusNotFound)
		response.JSON().
			Path("$.error").
			String().
			IsEqual("Failed to verify login for email address: record does not exist")
	})

	t.Run("invalid json", func(t *testing.T) {
		t.Parallel()

		app, e := NewTestApplicationWithConfig(t, conf)

		MustSendPasswordChangedEmail(t, app, 0)

		response := e.POST(`/api/authentication/reset`).
			WithBytes([]byte("I am not json")).
			Expect()

		response.Status(http.StatusBadRequest)
		response.JSON().
			Path("$.error").
			String().
			IsEqual("invalid JSON body")
	})

	t.Run("token is empty", func(t *testing.T) {
		t.Parallel()

		app, e := NewTestApplicationWithConfig(t, conf)

		MustSendPasswordChangedEmail(t, app, 0)

		response := e.POST(`/api/authentication/reset`).
			WithJSON(map[string]any{
				"password": "doesn'tEvenMatter",
				"token":    "",
			}).
			Expect()

		response.Status(http.StatusBadRequest)
		response.JSON().
			Path("$.error").
			String().
			IsEqual("Token must be provided to reset password.")
	})

	t.Run("password too short", func(t *testing.T) {
		t.Parallel()

		app, e := NewTestApplicationWithConfig(t, conf)
		email := testutils.GetUniqueEmail(t)
		token, err := app.Tokens.Create(
			5*time.Second,
			security.Claims{
				Scope:        security.ResetPasswordScope,
				EmailAddress: email,
				UserId:       "user_bogus",
				AccountId:    "acct_bogus",
				LoginId:      "lgn_bogus",
			},
		)
		assert.NoError(
			t,
			err,
			"must be able to generate a password reset token",
		)

		MustSendPasswordChangedEmail(t, app, 0)

		response := e.POST(`/api/authentication/reset`).
			WithJSON(map[string]any{
				"password": "short",
				"token":    token,
			}).
			Expect()

		response.Status(http.StatusBadRequest)
		response.JSON().
			Path("$.error").
			String().
			IsEqual("Password must be at least 8 characters long.")
	})

	t.Run("invalid token", func(t *testing.T) {
		t.Parallel()

		app, e := NewTestApplicationWithConfig(t, conf)

		MustSendPasswordChangedEmail(t, app, 0)

		response := e.POST(`/api/authentication/reset`).
			WithJSON(map[string]any{
				"password": "thisIsAPasswordForSure",
				"token":    "notAToken",
			}).
			Expect()

		response.Status(http.StatusBadRequest)
		response.JSON().
			Path("$.error").
			String().
			IsEqual("Failed to validate password reset token")
	})
}

func TestPostProofOfWorkChallenge(t *testing.T) {
	t.Parallel()

	t.Run("issues a challenge for each purpose", func(t *testing.T) {
		t.Parallel()

		conf := powEnabledConfig(t)
		_, e := NewTestApplicationWithConfig(t, conf)

		// Every purpose the UI might ask for should get a challenge back at the
		// configured difficulty.
		for _, purpose := range []string{"register", "login", "forgot", "resend", "create_api_key", "delete_api_key"} {
			response := e.POST("/api/authentication/challenge").
				WithJSON(map[string]any{
					"purpose": purpose,
				}).
				Expect()
			response.Status(http.StatusOK)
			response.JSON().Path("$.challenge").String().NotEmpty()
			response.JSON().Path("$.difficulty").Number().IsEqual(8)
		}
	})

	t.Run("rejects an unknown purpose", func(t *testing.T) {
		t.Parallel()

		conf := powEnabledConfig(t)
		_, e := NewTestApplicationWithConfig(t, conf)

		// An unknown purpose is now caught by the schema's In rule before we ever
		// reach the controller's switch, so it comes back as a validation problem.
		response := e.POST("/api/authentication/challenge").
			WithJSON(map[string]any{
				"purpose": "something-made-up",
			}).
			Expect()
		response.Status(http.StatusBadRequest)
		response.JSON().Path("$.error").String().IsEqual("Invalid request")
		response.JSON().
			Path("$.problems.purpose").
			String().
			IsEqual("must be a valid value")
	})

	t.Run("rejects a missing purpose", func(t *testing.T) {
		t.Parallel()

		conf := powEnabledConfig(t)
		_, e := NewTestApplicationWithConfig(t, conf)

		// The schema requires the purpose key to be present at all.
		response := e.POST("/api/authentication/challenge").
			WithJSON(map[string]any{}).
			Expect()
		response.Status(http.StatusBadRequest)
		response.JSON().Path("$.error").String().IsEqual("Invalid request")
		response.JSON().
			Path("$.problems.purpose").
			String().
			IsEqual("required key is missing")
	})

	t.Run("rejects a blank purpose", func(t *testing.T) {
		t.Parallel()

		conf := powEnabledConfig(t)
		_, e := NewTestApplicationWithConfig(t, conf)

		// The key is present but empty, so Required fires rather than the In rule.
		response := e.POST("/api/authentication/challenge").
			WithJSON(map[string]any{
				"purpose": "",
			}).
			Expect()
		response.Status(http.StatusBadRequest)
		response.JSON().Path("$.error").String().IsEqual("Invalid request")
		response.JSON().
			Path("$.problems.purpose").
			String().
			IsEqual("cannot be blank")
	})

	t.Run("rejects a purpose with the wrong casing", func(t *testing.T) {
		t.Parallel()

		conf := powEnabledConfig(t)
		_, e := NewTestApplicationWithConfig(t, conf)

		// The controller lower cases the purpose before its switch, but the schema
		// runs first and is case sensitive. So an upper case purpose never even
		// makes it to the controller, it gets rejected by the In rule. This is
		// mostly here to document that the schema is the thing doing the gate
		// keeping now.
		response := e.POST("/api/authentication/challenge").
			WithJSON(map[string]any{
				"purpose": "Register",
			}).
			Expect()
		response.Status(http.StatusBadRequest)
		response.JSON().Path("$.error").String().IsEqual("Invalid request")
		response.JSON().
			Path("$.problems.purpose").
			String().
			IsEqual("must be a valid value")
	})

	t.Run(
		"returns not found when proof of work is disabled",
		func(t *testing.T) {
			t.Parallel()

			// The default test config has proof of work disabled, so the endpoint
			// should behave as if it does not exist.
			_, e := NewTestApplication(t)

			response := e.POST("/api/authentication/challenge").
				WithJSON(map[string]any{
					"purpose": "register",
				}).
				Expect()
			response.Status(http.StatusNotFound)
		},
	)
}

func TestPostRegister_ProofOfWork(t *testing.T) {
	t.Parallel()

	t.Run(
		"proof of work disabled does not require a challenge",
		func(t *testing.T) {
			t.Parallel()

			// With proof of work disabled (the default) a registration with no
			// challenge at all should still go through.
			_, e := NewTestApplication(t)

			response := e.POST("/api/authentication/register").
				WithJSON(validRegisterBody(t)).
				Expect()
			response.Status(http.StatusOK)
		},
	)

	t.Run("a missing challenge is rejected when enabled", func(t *testing.T) {
		t.Parallel()

		conf := powEnabledConfig(t)
		_, e := NewTestApplicationWithConfig(t, conf)

		response := e.POST("/api/authentication/register").
			WithJSON(validRegisterBody(t)).
			Expect()
		response.Status(http.StatusBadRequest)
		response.JSON().
			Path("$.error").
			String().
			IsEqual("invalid proof of work")
	})

	t.Run("an insufficient solution is rejected", func(t *testing.T) {
		t.Parallel()

		conf := powEnabledConfig(t)
		_, e := NewTestApplicationWithConfig(t, conf)

		// A real challenge, but submitted with a nonce that does not meet the
		// difficulty.
		token, difficulty := getChallenge(t, e, "register")
		body := validRegisterBody(t)
		body["challenge"] = token
		body["nonce"] = insufficientNonce(token, difficulty)

		response := e.POST("/api/authentication/register").
			WithJSON(body).
			Expect()
		response.Status(http.StatusBadRequest)
		response.JSON().
			Path("$.error").
			String().
			IsEqual("invalid proof of work")
	})

	t.Run("a valid challenge passes through", func(t *testing.T) {
		t.Parallel()

		conf := powEnabledConfig(t)
		_, e := NewTestApplicationWithConfig(t, conf)

		token, nonce := getAndSolveChallenge(t, e, "register")
		body := validRegisterBody(t)
		body["challenge"] = token
		body["nonce"] = nonce

		response := e.POST("/api/authentication/register").
			WithJSON(body).
			Expect()
		response.Status(http.StatusOK)
	})

	t.Run("a replayed challenge is rejected", func(t *testing.T) {
		t.Parallel()

		conf := powEnabledConfig(t)
		_, e := NewTestApplicationWithConfig(t, conf)

		token, nonce := getAndSolveChallenge(t, e, "register")

		{ // The first registration consumes the challenge.
			body := validRegisterBody(t)
			body["challenge"] = token
			body["nonce"] = nonce
			e.POST("/api/authentication/register").
				WithJSON(body).
				Expect().
				Status(http.StatusOK)
		}

		{ // Re-using the same challenge (even with a fresh email) must be rejected.
			body := validRegisterBody(t)
			body["challenge"] = token
			body["nonce"] = nonce
			response := e.POST("/api/authentication/register").
				WithJSON(body).
				Expect()
			response.Status(http.StatusBadRequest)
			response.JSON().
				Path("$.error").
				String().
				IsEqual("challenge already used")
		}
	})

	t.Run("an expired challenge is rejected", func(t *testing.T) {
		t.Parallel()

		conf := powEnabledConfig(t)
		app, e := NewTestApplicationWithConfig(t, conf)

		token, nonce := getAndSolveChallenge(t, e, "register")
		// Move past the challenge lifetime so it looks expired.
		app.Clock.Add(6 * time.Minute)

		body := validRegisterBody(t)
		body["challenge"] = token
		body["nonce"] = nonce

		response := e.POST("/api/authentication/register").
			WithJSON(body).
			Expect()
		response.Status(http.StatusBadRequest)
		response.JSON().
			Path("$.error").
			String().
			IsEqual("challenge expired, please retry")
	})

	t.Run("a challenge for another purpose is rejected", func(t *testing.T) {
		t.Parallel()

		conf := powEnabledConfig(t)
		_, e := NewTestApplicationWithConfig(t, conf)

		// Get a login challenge but try to use it on register.
		token, nonce := getAndSolveChallenge(t, e, "login")
		body := validRegisterBody(t)
		body["challenge"] = token
		body["nonce"] = nonce

		response := e.POST("/api/authentication/register").
			WithJSON(body).
			Expect()
		response.Status(http.StatusBadRequest)
		response.JSON().
			Path("$.error").
			String().
			IsEqual("invalid proof of work")
	})
}

func TestPostLogin_ProofOfWork(t *testing.T) {
	t.Parallel()

	t.Run(
		"proof of work disabled does not require a challenge",
		func(t *testing.T) {
			t.Parallel()

			app, e := NewTestApplication(t)
			user, password := fixtures.GivenIHaveABasicAccount(t, app.Clock)

			response := e.POST("/api/authentication/login").
				WithJSON(map[string]any{
					"email":    user.Login.Email,
					"password": password,
				}).
				Expect()
			response.Status(http.StatusOK)
			AssertSetTokenCookie(t, response)
		},
	)

	t.Run("a missing challenge is rejected when enabled", func(t *testing.T) {
		t.Parallel()

		conf := powEnabledConfig(t)
		app, e := NewTestApplicationWithConfig(t, conf)
		user, password := fixtures.GivenIHaveABasicAccount(t, app.Clock)

		response := e.POST("/api/authentication/login").
			WithJSON(map[string]any{
				"email":    user.Login.Email,
				"password": password,
			}).
			Expect()
		response.Status(http.StatusBadRequest)
		// With proof of work enabled the challenge schema requires both fields, so a
		// missing challenge now gets caught at validation before we even try to
		// verify the solution.
		response.JSON().Path("$.error").String().IsEqual("Invalid request")
		response.JSON().
			Path("$.problems.challenge").
			String().
			IsEqual("required key is missing")
		response.JSON().
			Path("$.problems.nonce").
			String().
			IsEqual("required key is missing")
	})

	t.Run("an insufficient solution is rejected", func(t *testing.T) {
		t.Parallel()

		conf := powEnabledConfig(t)
		app, e := NewTestApplicationWithConfig(t, conf)
		user, password := fixtures.GivenIHaveABasicAccount(t, app.Clock)

		token, difficulty := getChallenge(t, e, "login")
		response := e.POST("/api/authentication/login").
			WithJSON(map[string]any{
				"email":     user.Login.Email,
				"password":  password,
				"challenge": token,
				"nonce":     insufficientNonce(token, difficulty),
			}).
			Expect()
		response.Status(http.StatusBadRequest)
		response.JSON().
			Path("$.error").
			String().
			IsEqual("invalid proof of work")
	})

	t.Run("a valid challenge passes through", func(t *testing.T) {
		t.Parallel()

		conf := powEnabledConfig(t)
		app, e := NewTestApplicationWithConfig(t, conf)
		user, password := fixtures.GivenIHaveABasicAccount(t, app.Clock)

		token, nonce := getAndSolveChallenge(t, e, "login")
		response := e.POST("/api/authentication/login").
			WithJSON(map[string]any{
				"email":     user.Login.Email,
				"password":  password,
				"challenge": token,
				"nonce":     nonce,
			}).
			Expect()
		response.Status(http.StatusOK)
		AssertSetTokenCookie(t, response)
	})

	t.Run("a replayed challenge is rejected", func(t *testing.T) {
		t.Parallel()

		conf := powEnabledConfig(t)
		app, e := NewTestApplicationWithConfig(t, conf)
		user, password := fixtures.GivenIHaveABasicAccount(t, app.Clock)

		token, nonce := getAndSolveChallenge(t, e, "login")

		// The first login consumes the challenge.
		e.POST("/api/authentication/login").
			WithJSON(map[string]any{
				"email":     user.Login.Email,
				"password":  password,
				"challenge": token,
				"nonce":     nonce,
			}).
			Expect().
			Status(http.StatusOK)

		// Re-using the same challenge must be rejected. This is exactly the
		// retry-after-bad-password case the frontend has to handle by pulling a
		// fresh challenge.
		response := e.POST("/api/authentication/login").
			WithJSON(map[string]any{
				"email":     user.Login.Email,
				"password":  password,
				"challenge": token,
				"nonce":     nonce,
			}).
			Expect()
		response.Status(http.StatusBadRequest)
		response.JSON().
			Path("$.error").
			String().
			IsEqual("challenge already used")
	})

	t.Run("an expired challenge is rejected", func(t *testing.T) {
		t.Parallel()

		conf := powEnabledConfig(t)
		app, e := NewTestApplicationWithConfig(t, conf)
		user, password := fixtures.GivenIHaveABasicAccount(t, app.Clock)

		token, nonce := getAndSolveChallenge(t, e, "login")
		app.Clock.Add(6 * time.Minute)

		response := e.POST("/api/authentication/login").
			WithJSON(map[string]any{
				"email":     user.Login.Email,
				"password":  password,
				"challenge": token,
				"nonce":     nonce,
			}).
			Expect()
		response.Status(http.StatusBadRequest)
		response.JSON().
			Path("$.error").
			String().
			IsEqual("challenge expired, please retry")
	})

	t.Run("a challenge for another purpose is rejected", func(t *testing.T) {
		t.Parallel()

		conf := powEnabledConfig(t)
		app, e := NewTestApplicationWithConfig(t, conf)
		user, password := fixtures.GivenIHaveABasicAccount(t, app.Clock)

		// A register challenge should not be usable for login.
		token, nonce := getAndSolveChallenge(t, e, "register")
		response := e.POST("/api/authentication/login").
			WithJSON(map[string]any{
				"email":     user.Login.Email,
				"password":  password,
				"challenge": token,
				"nonce":     nonce,
			}).
			Expect()
		response.Status(http.StatusBadRequest)
		response.JSON().
			Path("$.error").
			String().
			IsEqual("invalid proof of work")
	})
}

func TestPostForgotPassword_ProofOfWork(t *testing.T) {
	t.Parallel()

	// Forgot password is gated on the email subsystem being enabled, so these
	// tests turn it on. We use a non-existent email everywhere so that, once proof
	// of work passes, the endpoint returns a 200 without actually sending anything
	// (it never leaks whether an email exists). That 200 is our signal that proof
	// of work was accepted.
	newForgotConfig := func(t *testing.T, powEnabled bool) config.Configuration {
		conf := NewTestApplicationConfig(t)
		conf.Email.Enabled = true
		conf.Email.ForgotPassword.Enabled = true
		conf.ProofOfWork.Enabled = powEnabled
		conf.ProofOfWork.Difficulty = 8
		conf.ProofOfWork.Lifetime = 5 * time.Minute
		return conf
	}

	t.Run(
		"proof of work disabled does not require a challenge",
		func(t *testing.T) {
			t.Parallel()

			conf := newForgotConfig(t, false)
			_, e := NewTestApplicationWithConfig(t, conf)

			response := e.POST("/api/authentication/forgot").
				WithJSON(map[string]any{
					"email": testutils.GetUniqueEmail(t),
				}).
				Expect()
			response.Status(http.StatusOK)
		},
	)

	t.Run("a missing challenge is rejected when enabled", func(t *testing.T) {
		t.Parallel()

		conf := newForgotConfig(t, true)
		_, e := NewTestApplicationWithConfig(t, conf)

		response := e.POST("/api/authentication/forgot").
			WithJSON(map[string]any{
				"email": testutils.GetUniqueEmail(t),
			}).
			Expect()
		response.Status(http.StatusBadRequest)
		response.JSON().
			Path("$.error").
			String().
			IsEqual("invalid proof of work")
	})

	t.Run("an insufficient solution is rejected", func(t *testing.T) {
		t.Parallel()

		conf := newForgotConfig(t, true)
		_, e := NewTestApplicationWithConfig(t, conf)

		token, difficulty := getChallenge(t, e, "forgot")
		response := e.POST("/api/authentication/forgot").
			WithJSON(map[string]any{
				"email":     testutils.GetUniqueEmail(t),
				"challenge": token,
				"nonce":     insufficientNonce(token, difficulty),
			}).
			Expect()
		response.Status(http.StatusBadRequest)
		response.JSON().
			Path("$.error").
			String().
			IsEqual("invalid proof of work")
	})

	t.Run("a valid challenge passes through", func(t *testing.T) {
		t.Parallel()

		conf := newForgotConfig(t, true)
		_, e := NewTestApplicationWithConfig(t, conf)

		token, nonce := getAndSolveChallenge(t, e, "forgot")
		response := e.POST("/api/authentication/forgot").
			WithJSON(map[string]any{
				"email":     testutils.GetUniqueEmail(t),
				"challenge": token,
				"nonce":     nonce,
			}).
			Expect()
		response.Status(http.StatusOK)
	})

	t.Run("a replayed challenge is rejected", func(t *testing.T) {
		t.Parallel()

		conf := newForgotConfig(t, true)
		_, e := NewTestApplicationWithConfig(t, conf)

		token, nonce := getAndSolveChallenge(t, e, "forgot")
		email := testutils.GetUniqueEmail(t)

		e.POST("/api/authentication/forgot").
			WithJSON(map[string]any{
				"email":     email,
				"challenge": token,
				"nonce":     nonce,
			}).
			Expect().
			Status(http.StatusOK)

		response := e.POST("/api/authentication/forgot").
			WithJSON(map[string]any{
				"email":     email,
				"challenge": token,
				"nonce":     nonce,
			}).
			Expect()
		response.Status(http.StatusBadRequest)
		response.JSON().
			Path("$.error").
			String().
			IsEqual("challenge already used")
	})

	t.Run("an expired challenge is rejected", func(t *testing.T) {
		t.Parallel()

		conf := newForgotConfig(t, true)
		app, e := NewTestApplicationWithConfig(t, conf)

		token, nonce := getAndSolveChallenge(t, e, "forgot")
		app.Clock.Add(6 * time.Minute)

		response := e.POST("/api/authentication/forgot").
			WithJSON(map[string]any{
				"email":     testutils.GetUniqueEmail(t),
				"challenge": token,
				"nonce":     nonce,
			}).
			Expect()
		response.Status(http.StatusBadRequest)
		response.JSON().
			Path("$.error").
			String().
			IsEqual("challenge expired, please retry")
	})

	t.Run("a challenge for another purpose is rejected", func(t *testing.T) {
		t.Parallel()

		conf := newForgotConfig(t, true)
		_, e := NewTestApplicationWithConfig(t, conf)

		// A login challenge should not be usable for forgot password.
		token, nonce := getAndSolveChallenge(t, e, "login")
		response := e.POST("/api/authentication/forgot").
			WithJSON(map[string]any{
				"email":     testutils.GetUniqueEmail(t),
				"challenge": token,
				"nonce":     nonce,
			}).
			Expect()
		response.Status(http.StatusBadRequest)
		response.JSON().
			Path("$.error").
			String().
			IsEqual("invalid proof of work")
	})
}

func TestPostResendVerification_ProofOfWork(t *testing.T) {
	t.Parallel()

	// Resend verification only exists when email verification is enabled. We use a
	// non-existent email so that, once proof of work passes, the endpoint returns
	// a 200 without sending anything (it never leaks whether an email exists).
	newResendConfig := func(t *testing.T, powEnabled bool) config.Configuration {
		conf := NewTestApplicationConfig(t)
		conf.Email.Enabled = true
		conf.Email.Verification.Enabled = true
		conf.ProofOfWork.Enabled = powEnabled
		conf.ProofOfWork.Difficulty = 8
		conf.ProofOfWork.Lifetime = 5 * time.Minute
		return conf
	}

	t.Run(
		"proof of work disabled does not require a challenge",
		func(t *testing.T) {
			t.Parallel()

			conf := newResendConfig(t, false)
			_, e := NewTestApplicationWithConfig(t, conf)

			response := e.POST("/api/authentication/verify/resend").
				WithJSON(map[string]any{
					"email": testutils.GetUniqueEmail(t),
				}).
				Expect()
			response.Status(http.StatusOK)
		},
	)

	t.Run("a missing challenge is rejected when enabled", func(t *testing.T) {
		t.Parallel()

		conf := newResendConfig(t, true)
		_, e := NewTestApplicationWithConfig(t, conf)

		response := e.POST("/api/authentication/verify/resend").
			WithJSON(map[string]any{
				"email": testutils.GetUniqueEmail(t),
			}).
			Expect()
		response.Status(http.StatusBadRequest)
		response.JSON().
			Path("$.error").
			String().
			IsEqual("invalid proof of work")
	})

	t.Run("an insufficient solution is rejected", func(t *testing.T) {
		t.Parallel()

		conf := newResendConfig(t, true)
		_, e := NewTestApplicationWithConfig(t, conf)

		token, difficulty := getChallenge(t, e, "resend")
		response := e.POST("/api/authentication/verify/resend").
			WithJSON(map[string]any{
				"email":     testutils.GetUniqueEmail(t),
				"challenge": token,
				"nonce":     insufficientNonce(token, difficulty),
			}).
			Expect()
		response.Status(http.StatusBadRequest)
		response.JSON().
			Path("$.error").
			String().
			IsEqual("invalid proof of work")
	})

	t.Run("a valid challenge passes through", func(t *testing.T) {
		t.Parallel()

		conf := newResendConfig(t, true)
		_, e := NewTestApplicationWithConfig(t, conf)

		token, nonce := getAndSolveChallenge(t, e, "resend")
		response := e.POST("/api/authentication/verify/resend").
			WithJSON(map[string]any{
				"email":     testutils.GetUniqueEmail(t),
				"challenge": token,
				"nonce":     nonce,
			}).
			Expect()
		response.Status(http.StatusOK)
	})

	t.Run("a replayed challenge is rejected", func(t *testing.T) {
		t.Parallel()

		conf := newResendConfig(t, true)
		_, e := NewTestApplicationWithConfig(t, conf)

		token, nonce := getAndSolveChallenge(t, e, "resend")
		email := testutils.GetUniqueEmail(t)

		e.POST("/api/authentication/verify/resend").
			WithJSON(map[string]any{
				"email":     email,
				"challenge": token,
				"nonce":     nonce,
			}).
			Expect().
			Status(http.StatusOK)

		response := e.POST("/api/authentication/verify/resend").
			WithJSON(map[string]any{
				"email":     email,
				"challenge": token,
				"nonce":     nonce,
			}).
			Expect()
		response.Status(http.StatusBadRequest)
		response.JSON().
			Path("$.error").
			String().
			IsEqual("challenge already used")
	})

	t.Run("an expired challenge is rejected", func(t *testing.T) {
		t.Parallel()

		conf := newResendConfig(t, true)
		app, e := NewTestApplicationWithConfig(t, conf)

		token, nonce := getAndSolveChallenge(t, e, "resend")
		app.Clock.Add(6 * time.Minute)

		response := e.POST("/api/authentication/verify/resend").
			WithJSON(map[string]any{
				"email":     testutils.GetUniqueEmail(t),
				"challenge": token,
				"nonce":     nonce,
			}).
			Expect()
		response.Status(http.StatusBadRequest)
		response.JSON().
			Path("$.error").
			String().
			IsEqual("challenge expired, please retry")
	})

	t.Run("a challenge for another purpose is rejected", func(t *testing.T) {
		t.Parallel()

		conf := newResendConfig(t, true)
		_, e := NewTestApplicationWithConfig(t, conf)

		// A login challenge should not be usable to resend verification.
		token, nonce := getAndSolveChallenge(t, e, "login")
		response := e.POST("/api/authentication/verify/resend").
			WithJSON(map[string]any{
				"email":     testutils.GetUniqueEmail(t),
				"challenge": token,
				"nonce":     nonce,
			}).
			Expect()
		response.Status(http.StatusBadRequest)
		response.JSON().
			Path("$.error").
			String().
			IsEqual("invalid proof of work")
	})
}
