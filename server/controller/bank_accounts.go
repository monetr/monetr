package controller

import (
	"database/sql"
	"net/http"

	"github.com/labstack/echo/v5"
	"github.com/monetr/monetr/server/consts"
	"github.com/monetr/monetr/server/currency"
	. "github.com/monetr/monetr/server/models"
	"github.com/monetr/monetr/server/schemas"
	"github.com/pkg/errors"
)

func (c *Controller) getBankAccounts(ctx *echo.Context) error {
	repo := c.mustGetAuthenticatedRepository(ctx)
	var err error
	var bankAccounts []BankAccount

	// If the client is filtering by Link ID then use this query instead. As it
	// will not exclude deleted bank accounts which is important for the link
	// details view.
	if linkId := ctx.QueryParam("link_id"); linkId != "" {
		bankAccounts, err = repo.GetBankAccountsByLinkId(
			c.getContext(ctx),
			ID[Link](linkId),
		)
	} else {
		bankAccounts, err = repo.GetBankAccounts(c.getContext(ctx))
	}

	if err != nil {
		return c.wrapPgError(ctx, err, "failed to retrieve bank accounts")
	}

	return ctx.JSON(http.StatusOK, bankAccounts)
}

func (c *Controller) getBankAccount(ctx *echo.Context) error {
	bankAccountId, err := ParseID[BankAccount](ctx.Param("bankAccountId"))
	if err != nil || bankAccountId.IsZero() {
		return c.badRequest(ctx, "must specify a valid bank account Id")
	}

	repo := c.mustGetAuthenticatedRepository(ctx)
	bankAccount, err := repo.GetBankAccount(c.getContext(ctx), bankAccountId)
	if err != nil {
		return c.wrapPgError(ctx, err, "failed to retrieve bank account")
	}

	return ctx.JSON(http.StatusOK, bankAccount)
}

func (c *Controller) getBalances(ctx *echo.Context) error {
	bankAccountId, err := ParseID[BankAccount](ctx.Param("bankAccountId"))
	if err != nil || bankAccountId.IsZero() {
		return c.badRequest(ctx, "must specify a valid bank account Id")
	}

	repo := c.mustGetAuthenticatedRepository(ctx)

	balances, err := repo.GetBalances(c.getContext(ctx), bankAccountId)
	if err != nil {
		return c.wrapPgError(ctx, err, "failed to retrieve balances")
	}

	return ctx.JSON(http.StatusOK, balances)
}

func (c *Controller) postBankAccounts(ctx *echo.Context) error {
	log := c.getLog(ctx)
	repo := c.mustGetAuthenticatedRepository(ctx)

	account, err := c.Accounts.GetAccount(
		c.getContext(ctx),
		c.mustGetAccountId(ctx),
	)
	if err != nil {
		return c.wrapPgError(ctx, err, "Failed to read account details")
	}

	// If we cannot determine what currencyCode we should default to based on the
	// locale, then fallback to monetr's global default.
	currencyCode := consts.DefaultCurrencyCode
	// Try to figure out the currency from the user's locale
	if code, err := currency.GetCurrencyForLocale(account.Locale); err != nil {
		log.WarnContext(
			c.getContext(ctx),
			"failed to get currency information for account's locale, application default currency will be used",
			"locale",
			account.Locale,
			"err",
			err,
		)
	} else {
		currencyCode = code
	}

	// Pre-set the default values for these fields.
	bankAccount := &BankAccount{
		Status:         BankAccountStatusActive,
		AccountType:    DepositoryBankAccountType,
		AccountSubType: CheckingBankAccountSubType,
		Currency:       currencyCode,
	}
	bankAccount, err = parse(
		c, ctx,
		bankAccount,
		schemas.CreateBankAccount,
	)
	if err != nil {
		return err
	}

	// Some fields cannot be overwritten, so we set those after we parse the
	// request.
	bankAccount.LastUpdated = c.Clock.Now().UTC()

	// Bank accounts can only be created via the API on manual links or on Lunch
	// Flow, SimpleFIN or other simple integration links. Validate this before
	// proceeding.
	link, err := repo.GetLink(c.getContext(ctx), bankAccount.LinkId)
	if err != nil {
		return c.wrapPgError(
			ctx,
			err,
			"Could not validate link allows bank account creation",
		)
	}

	// If we are a lunch flow link then we can only create lunch flow bank
	// accounts!
	switch link.LinkType {
	case LunchFlowLinkType:
		if bankAccount.LunchFlowBankAccountId == nil ||
			bankAccount.LunchFlowBankAccountId.IsZero() {
			return c.badRequest(
				ctx,
				"Lunch Flow Bank Account ID required to create a bank account for this link",
			)
		}

		if link.LunchFlowLinkId == nil || link.LunchFlowLinkId.IsZero() {
			return c.badRequest(
				ctx,
				"Link ID does not reference a valid Lunch Flow link",
			)
		}

		lunchFlowBankAccount, err := repo.GetLunchFlowBankAccountForLunchFlowLink(
			c.getContext(ctx),
			*link.LunchFlowLinkId,
			*bankAccount.LunchFlowBankAccountId,
		)
		if err != nil {
			if errors.Cause(err) == sql.ErrNoRows {
				return c.badRequest(
					ctx,
					"Lunch Flow Bank Account ID must belong to the specified link",
				)
			}
			return c.wrapPgError(
				ctx,
				err,
				"Failed to retrieve Lunch Flow bank account",
			)
		}
		bankAccount.OriginalName = lunchFlowBankAccount.Name
		lunchFlowBankAccount.Status = LunchFlowBankAccountStatusActive
		if err := repo.UpdateLunchFlowBankAccount(
			c.getContext(ctx),
			lunchFlowBankAccount,
		); err != nil {
			return c.wrapPgError(
				ctx,
				err,
				"Failed to update Lunch Flow bank account",
			)
		}
	case SimpleFinLinkType:
		if bankAccount.SimpleFinBankAccountId == nil ||
			bankAccount.SimpleFinBankAccountId.IsZero() {
			return c.badRequest(
				ctx,
				"SimpleFIN Bank Account ID required to create a bank account for this link",
			)
		}

		if link.SimpleFinLinkId == nil || link.SimpleFinLinkId.IsZero() {
			return c.badRequest(
				ctx,
				"Link ID does not reference a valid SimpleFIN link",
			)
		}

		simpleFinBankAccount, err := repo.GetSimpleFinBankAccountForSimpleFinLink(
			c.getContext(ctx),
			*link.SimpleFinLinkId,
			*bankAccount.SimpleFinBankAccountId,
		)
		if err != nil {
			if errors.Cause(err) == sql.ErrNoRows {
				return c.badRequest(
					ctx,
					"SimpleFIN Bank Account ID must belong to the specified link",
				)
			}
			return c.wrapPgError(
				ctx,
				err,
				"Failed to retrieve SimpleFIN bank account",
			)
		}
		bankAccount.OriginalName = simpleFinBankAccount.Name
		simpleFinBankAccount.Status = SimpleFinBankAccountStatusActive
		if err := repo.UpdateSimpleFinBankAccount(
			c.getContext(ctx),
			simpleFinBankAccount,
		); err != nil {
			return c.wrapPgError(
				ctx,
				err,
				"Failed to update SimpleFIN bank account",
			)
		}
	case ManualLinkType:
	default:
		// Otherwise if we are not a manual link then we simply don't allow bank
		// accounts to be created.
		return c.badRequest(
			ctx,
			"Cannot create a bank account for a non-manual link, specify a manual Link ID",
		)
	}

	if err := repo.CreateBankAccounts(
		c.getContext(ctx),
		bankAccount,
	); err != nil {
		return c.wrapPgError(ctx, err, "Could not create bank account")
	}

	return ctx.JSON(http.StatusOK, bankAccount)
}

func (c *Controller) patchBankAccount(ctx *echo.Context) error {
	bankAccountId, err := ParseID[BankAccount](ctx.Param("bankAccountId"))
	if err != nil || bankAccountId.IsZero() {
		return c.badRequest(ctx, "must specify a valid bank account Id")
	}

	repo := c.mustGetAuthenticatedRepository(ctx)

	isManual, err := repo.GetLinkIsManualByBankAccountId(
		c.getContext(ctx),
		bankAccountId,
	)
	if err != nil {
		return c.wrapPgError(
			ctx,
			err,
			"failed to determine if account is manual",
		)
	}

	existingBankAccount, err := repo.GetBankAccount(
		c.getContext(ctx),
		bankAccountId,
	)
	if err != nil {
		return c.wrapPgError(ctx, err, "failed to retrieve bank account")
	}

	schema := schemas.PatchBankAccount
	// SimpleFIN doesn't tell us the account type either, so the same rules as
	// Lunch Flow apply
	if existingBankAccount.LunchFlowBankAccountId != nil ||
		existingBankAccount.SimpleFinBankAccountId != nil {
		schema = schemas.PatchLunchFlowBankAccount
	} else if isManual {
		schema = schemas.PatchManualBankAccount
	}

	bankAccount, err := parse(
		c,
		ctx,
		existingBankAccount,
		schema,
	)
	if err != nil {
		return err
	}

	if err = repo.UpdateBankAccount(
		c.getContext(ctx),
		bankAccount,
	); err != nil {
		return c.wrapPgError(ctx, err, "failed to update bank account")
	}

	return ctx.JSON(http.StatusOK, bankAccount)
}

func (c *Controller) deleteBankAccount(ctx *echo.Context) error {
	bankAccountId, err := ParseID[BankAccount](ctx.Param("bankAccountId"))
	if err != nil || bankAccountId.IsZero() {
		return c.badRequest(ctx, "Must specify a valid bank account Id")
	}

	repo := c.mustGetAuthenticatedRepository(ctx)
	existingBankAccount, err := repo.GetBankAccount(
		c.getContext(ctx),
		bankAccountId,
	)
	if err != nil {
		return c.wrapPgError(ctx, err, "Failed to retrieve bank account")
	}

	// Plaid accounts can only be archived once Plaid stops giving them to us,
	// otherwise the user should update their account selection in Plaid instead.
	if existingBankAccount.PlaidBankAccount != nil &&
		existingBankAccount.Status != BankAccountStatusInactive {
		return c.badRequest(
			ctx,
			"Plaid bank account cannot be removed this way",
		)
	} else if existingBankAccount.LunchFlowBankAccountId != nil {
		// This is kind of like soft-deleting the lunch flow bank account. Basically
		// we keep it around until the link itself is removed. This might change in
		// the future but this seems fine for now since we have this same behavior
		// for manual links.
		existingBankAccount.LunchFlowBankAccount.Status = LunchFlowBankAccountStatusInactive
		existingBankAccount.LunchFlowBankAccount.DeletedAt = new(c.Clock.Now())
		if err := repo.UpdateLunchFlowBankAccount(
			c.getContext(ctx),
			existingBankAccount.LunchFlowBankAccount,
		); err != nil {
			return c.wrapPgError(
				ctx,
				err,
				"Failed to update Lunch Flow bank account",
			)
		}
	} else if existingBankAccount.SimpleFinBankAccountId != nil {
		// Same as Lunch Flow, keep it around until the link itself is removed
		existingBankAccount.SimpleFinBankAccount.Status = SimpleFinBankAccountStatusInactive
		existingBankAccount.SimpleFinBankAccount.DeletedAt = new(c.Clock.Now())
		if err := repo.UpdateSimpleFinBankAccount(
			c.getContext(ctx),
			existingBankAccount.SimpleFinBankAccount,
		); err != nil {
			return c.wrapPgError(
				ctx,
				err,
				"Failed to update SimpleFIN bank account",
			)
		}
	}

	existingBankAccount.Status = BankAccountStatusInactive
	existingBankAccount.DeletedAt = new(c.Clock.Now())
	if err = repo.UpdateBankAccount(
		c.getContext(ctx),
		existingBankAccount,
	); err != nil {
		return c.wrapPgError(ctx, err, "failed to update bank account")
	}

	return ctx.NoContent(http.StatusOK)
}
