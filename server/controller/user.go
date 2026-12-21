package controller

import (
	"net/http"
	"strings"
	"time"

	"github.com/labstack/echo/v5"
	"github.com/monetr/monetr/server/communication"
	"github.com/monetr/monetr/server/consts"
	"github.com/monetr/monetr/server/currency"
	"github.com/monetr/monetr/server/models"
	"github.com/monetr/monetr/server/repository"
	"github.com/monetr/monetr/server/schemas"
	"github.com/monetr/monetr/server/security"
	"github.com/pkg/errors"
)

func (c *Controller) getMe(ctx *echo.Context) error {
	repo, err := c.getAuthenticatedRepository(ctx)
	if err != nil {
		return c.wrapAndReturnError(
			ctx,
			err,
			http.StatusUnauthorized,
			"cannot retrieve user details",
		)
	}

	user, err := repo.GetMe(c.getContext(ctx))
	if err != nil {
		// Remove the cookie if this happens, it means that somehow the user may have gotten a token for a user that
		// doesn't exist?
		c.removeCookieIfPresent(ctx)
		return c.wrapAndReturnError(
			ctx,
			err,
			http.StatusInternalServerError,
			"cannot retrieve user details",
		)
	}

	isSetup, err := repo.GetIsSetup(c.getContext(ctx))
	if err != nil {
		return c.wrapAndReturnError(
			ctx,
			err,
			http.StatusInternalServerError,
			"could not determine if account is setup",
		)
	}

	claims := c.mustGetClaims(ctx)

	me := map[string]any{
		"user":            user,
		"mfaPending":      false,
		"isSetup":         isSetup,
		"isActive":        true,
		"isTrialing":      false,
		"activeUntil":     nil,
		"trialingUntil":   nil,
		"hasSubscription": false,
		"defaultCurrency": consts.DefaultCurrencyCode,
	}

	// Include the default currency for the user's locale.
	if code, err := currency.GetCurrencyForLocale(
		user.Account.Locale,
	); err == nil {
		me["defaultCurrency"] = code
	}

	// If the "me" endpoint was called after they authenticated, but they still
	// need to provide MFA, then direct them to that page regardless of their
	// subscription status.
	if claims.Scope == security.MultiFactorScope {
		me["mfaPending"] = true
		me["nextUrl"] = "/login/multifactor"
	}

	if !c.Configuration.Stripe.IsBillingEnabled() {
		// When billing is not enabled we will always return the user state such that they are seen as active forever and
		// not trialing.
		return ctx.JSON(http.StatusOK, me)
	}

	// But when billing is enabled we need to handle what is basically three states.
	// - They have an active subscription (active until is in the future, or trial ends at is in the future)
	// - They have no subscription at all, or their trial has expired and they need to start one.
	// - They have a subscription but it has lapsed or has been cancelled.
	hasSubscrption := user.Account.HasSubscription()
	subscriptionIsActive := user.Account.IsSubscriptionActive(c.Clock.Now())
	subscriptionIsTrial := user.Account.IsTrialing(c.Clock.Now())

	// If billing is enabled then we want to populate these fields with real
	// values.
	me["isActive"] = subscriptionIsActive
	me["isTrialing"] = subscriptionIsTrial
	me["activeUntil"] = user.Account.SubscriptionActiveUntil
	me["trialingUntil"] = user.Account.TrialEndsAt
	me["hasSubscription"] = hasSubscrption

	if claims.Scope != security.MultiFactorScope && !subscriptionIsActive {
		// But if they are not currently required to provide MFA AND their
		// subscription is not active. Then redirect them to the account subscribe
		// endpoint.
		// TODO Make sure to implement this logic in the MFA endpoint as well!
		me["nextUrl"] = "/account/subscribe"
	}

	return ctx.JSON(http.StatusOK, me)
}

func (c *Controller) changePassword(ctx *echo.Context) error {
	var changePasswordRequest struct {
		CurrentPassword string `json:"currentPassword"`
		NewPassword     string `json:"newPassword"`
	}
	if err := ctx.Bind(&changePasswordRequest); err != nil {
		return c.invalidJson(ctx)
	}

	changePasswordRequest.CurrentPassword = strings.TrimSpace(
		changePasswordRequest.CurrentPassword,
	)
	changePasswordRequest.NewPassword = strings.TrimSpace(
		changePasswordRequest.NewPassword,
	)

	if len(changePasswordRequest.NewPassword) < 8 {
		return c.badRequest(ctx, "new password is not valid")
	}

	if changePasswordRequest.NewPassword == changePasswordRequest.CurrentPassword {
		return c.badRequest(
			ctx,
			"new password must be different from the current password",
		)
	}

	user, err := c.mustGetAuthenticatedRepository(ctx).GetMe(c.getContext(ctx))
	if err != nil {
		return c.wrapAndReturnError(
			ctx,
			err,
			http.StatusInternalServerError,
			"failed to retrieve current user details",
		)
	}

	secureRepo := c.mustGetSecurityRepository(ctx)
	err = secureRepo.ChangePassword(
		c.getContext(ctx),
		user.LoginId,
		changePasswordRequest.CurrentPassword,
		changePasswordRequest.NewPassword,
	)
	switch errors.Cause(err) {
	case repository.ErrInvalidCredentials:
		return c.returnError(
			ctx,
			http.StatusUnauthorized,
			"current password provided is not correct",
		)
	case nil:
		// c.Email is nil when email is not enabled, so only send the notification
		// when it is.
		if c.Configuration.Email.Enabled {
			if err := c.Email.SendEmail(
				c.getContext(ctx),
				communication.PasswordChangedParams{
					BaseURL:      c.Configuration.Server.GetBaseURL().String(),
					Email:        user.Login.Email,
					FirstName:    user.Login.FirstName,
					LastName:     user.Login.LastName,
					SupportEmail: "support@monetr.app",
				},
			); err != nil {
				return c.wrapAndReturnError(
					ctx,
					err,
					http.StatusInternalServerError,
					"Failed to send password changed notification",
				)
			}
		}

		// Changing the password logs out every other session, so give the current
		// session a new token that was issued after the change.
		if err := c.setSessionsNotBefore(
			ctx,
			user.LoginId,
			c.Clock.Now(),
		); err != nil {
			return c.wrapAndReturnError(
				ctx,
				err,
				http.StatusInternalServerError,
				"Failed to change password",
			)
		}

		token, err := c.ClientTokens.Create(
			14*24*time.Hour,
			c.mustGetClaims(ctx),
		)
		if err != nil {
			return c.wrapAndReturnError(
				ctx,
				err,
				http.StatusInternalServerError,
				"Could not generate token",
			)
		}

		c.updateAuthenticationCookie(ctx, token)

		return ctx.NoContent(http.StatusOK)
	default:
		return c.wrapAndReturnError(
			ctx,
			err,
			http.StatusInternalServerError,
			"failed to change password",
		)
	}
}

func (c *Controller) postSetupTOTP(ctx *echo.Context) error {
	secureRepo := c.mustGetSecurityRepository(ctx)
	// Try to actually setup TOTP for the current login. This will return an error
	// if they already have it setup.
	uri, recoveryCodes, err := secureRepo.SetupTOTP(
		c.getContext(ctx),
		c.mustGetLoginId(ctx),
	)
	if err != nil {
		return c.wrapAndReturnError(
			ctx,
			err,
			http.StatusInternalServerError,
			"Failed to setup TOTP",
		)
	}

	return ctx.JSON(http.StatusOK, map[string]any{
		"uri":           uri,
		"recoveryCodes": recoveryCodes,
	})
}

func (c *Controller) postConfirmTOTP(ctx *echo.Context) error {
	var request struct {
		TOTP string `json:"totp"`
	}
	secureRepo := c.mustGetSecurityRepository(ctx)
	if err := ctx.Bind(&request); err != nil {
		return c.invalidJson(ctx)
	}

	request.TOTP = strings.TrimSpace(request.TOTP)
	if request.TOTP == "" {
		return c.badRequest(ctx, "TOTP code is required")
	}

	repo := c.mustGetAuthenticatedRepository(ctx)
	me, err := repo.GetMe(c.getContext(ctx))
	if err != nil {
		return c.wrapAndReturnError(
			ctx,
			err,
			http.StatusInternalServerError,
			"Unable to retrieve current user",
		)
	}

	err = secureRepo.EnableTOTP(c.getContext(ctx), me.LoginId, request.TOTP)
	if err != nil {
		switch errors.Cause(err) {
		case models.ErrTOTPNotValid:
			return c.badRequestError(
				ctx,
				err,
				"Failed to enable TOTP, invalid code provided",
			)
		default:
			return c.badRequestError(ctx, err, "Failed to enable TOTP")
		}
	}

	// Enabling MFA logs out every other session, so give the current session a
	// new token that was issued after it was enabled.
	if err := c.setSessionsNotBefore(
		ctx,
		me.LoginId,
		c.Clock.Now(),
	); err != nil {
		return c.wrapAndReturnError(
			ctx,
			err,
			http.StatusInternalServerError,
			"Failed to enable TOTP",
		)
	}

	token, err := c.ClientTokens.Create(14*24*time.Hour, c.mustGetClaims(ctx))
	if err != nil {
		return c.wrapAndReturnError(
			ctx,
			err,
			http.StatusInternalServerError,
			"Could not generate token",
		)
	}

	c.updateAuthenticationCookie(ctx, token)

	totpEnabled.Inc()

	return ctx.NoContent(http.StatusOK)
}

func (c *Controller) getUserById(ctx *echo.Context) error {
	userId, err := models.ParseID[models.User](ctx.Param("userId"))
	if err != nil || userId.IsZero() {
		return c.badRequest(ctx, "must specify a valid user Id")
	}

	repo := c.mustGetAuthenticatedRepository(ctx)

	user, err := repo.GetUserById(c.getContext(ctx), userId)
	if err != nil {
		return c.wrapPgError(ctx, err, "could not retrieve user")
	}

	return ctx.JSON(http.StatusOK, user)
}

func (c *Controller) patchUser(ctx *echo.Context) error {
	userId, err := models.ParseID[models.User](ctx.Param("userId"))
	if err != nil || userId.IsZero() {
		return c.badRequest(ctx, "must specify a valid user Id")
	}

	if userId != c.mustGetUserId(ctx) {
		return c.forbidden(ctx, "Cannot patch other users")
	}

	repo := c.mustGetAuthenticatedRepository(ctx)

	existingUser, err := repo.GetUserById(c.getContext(ctx), userId)
	if err != nil {
		return c.wrapPgError(ctx, err, "could not retrieve user")
	}

	updatedUser, err := parse(
		c,
		ctx,
		existingUser,
		schemas.PatchUserSchema,
	)
	if err != nil {
		return err
	}

	if err := repo.UpdateUser(c.getContext(ctx), updatedUser); err != nil {
		return c.wrapPgError(ctx, err, "failed to update user")
	}

	return ctx.JSON(http.StatusOK, updatedUser)
}
