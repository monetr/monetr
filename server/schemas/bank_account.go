package schemas

import (
	"github.com/monetr/monetr/server/models"
	"github.com/monetr/monetr/server/validators"
	"github.com/monetr/validation"
	"github.com/monetr/validation/is"
)

var (
	// CreateBankAccount is a union of manual, Lunch Flow and SimpleFIN bank
	// accounts. A key is forbidden in a variant by leaving it out, so you can
	// send at most one of the upstream bank account Ids and never both. Whether
	// that Id matches the type of the link is checked by the controller, since
	// the schema doesn't know what kind of link it is.
	CreateBankAccount = validation.OneOf(
		// Manual bank account schema
		createBankAccount(),
		// Lunch Flow bank account schema
		createBankAccount(
			validation.Key(
				"lunchFlowBankAccountId",
				ValidID[models.LunchFlowBankAccount](),
				validation.Required,
			).Required(Require),
		),
		// SimpleFIN bank account schema
		createBankAccount(
			validation.Key(
				"simpleFinBankAccountId",
				ValidID[models.SimpleFinBankAccount](),
				validation.Required,
			).Required(Require),
		),
	)

	PatchLunchFlowBankAccount = validation.Map(
		validation.Key(
			"name",
			validation.Required.Error("Name is required"),
			Name(),
		).Required(Optional),
		validation.Key(
			"mask",
			validation.OneOf(
				validation.Nil,
				Mask(),
			),
		).Required(Optional),
		validation.Key(
			"currency",
			validation.Required.Error("Currency is required"),
			// This one doesn't handle nil because IF the field is specified then it
			// needs to be valid.
			CurrencyCode(),
		).Required(Optional), // Optional because we default to USD.
		// Lunch Flow doesn't tell us what kind of account it is, so the user can
		// reclassify it. The sync never touches these.
		validation.Key(
			"accountType",
			validation.Required.Error("Account type is required"),
			BankAccountAccountType(),
		).Required(Optional),
		validation.Key(
			"accountSubType",
			validation.Required.Error("Account sub type is required"),
			BankAccountAccountSubType(),
		).Required(Optional),
		validation.Key(
			"deletedAt",
			DeletedAt(),
		).Required(Optional),
	)

	PatchManualBankAccount = validation.Map(
		// NOTE Every key here is optional so it can be left out of a patch
		// entirely. But if a client DOES send one it cannot be blanked out. The way
		// we enforce that depends on the field:
		//   - Non-nullable strings (name, currency, accountType, accountSubType)
		//     use Required, which rejects BOTH an explicit null and an empty
		//     string. Otherwise an empty string would skip the length/format rules
		//     (those rules skip empty values) and quietly wipe the field. This
		//     matches how CreateBankAccount already guards the name.
		//   - Non-nullable integers (currentBalance, availableBalance) use NotNil,
		//     which rejects an explicit null but still allows a legitimate zero.
		//   - Genuinely nullable fields (mask, limitBalance) use a one of null
		//     rule.
		validation.Key(
			"name",
			validation.Required.Error("Name is required"),
			Name(),
		).Required(Optional),
		validation.Key(
			"mask",
			validation.OneOf(
				validation.Nil,
				Mask(),
			),
		).Required(Optional),
		validation.Key(
			"currency",
			validation.Required.Error("Currency is required"),
			// This one doesn't handle nil because IF the field is specified then it
			// needs to be valid.
			CurrencyCode(),
		).Required(Optional), // Optional because we default to USD.

		// Manual bank accounts have user managed balances, nothing syncs them like
		// Plaid does, so the client is allowed to set them directly here.
		validation.Key(
			"limitBalance",
			validation.OneOf(
				validation.Nil,
				validation.AllOf(
					is.Integer,
					validation.Min(float64(0)).
						Error("Limit balance cannot be negative"),
				),
			),
		).Required(Optional),
		validation.Key(
			"currentBalance",
			validation.NotNil,
			is.Integer,
		).Required(Optional),
		validation.Key(
			"availableBalance",
			validation.NotNil,
			is.Integer,
		).Required(Optional),

		// The account type and sub type can be reclassified on a manual account,
		// but the status is intentionally left out, monetr owns that.
		validation.Key(
			"accountType",
			validation.Required.Error("Account type is required"),
			BankAccountAccountType(),
		).Required(Optional),
		validation.Key(
			"accountSubType",
			validation.Required.Error("Account sub type is required"),
			BankAccountAccountSubType(),
		).Required(Optional),
		validation.Key(
			"deletedAt",
			DeletedAt(),
		).Required(Optional),
	)

	PatchBankAccount = validation.Map(
		validation.Key(
			"name",
			validation.Required.Error("Name is required"),
			Name(),
		).Required(Optional),
		validation.Key(
			"deletedAt",
			DeletedAt(),
		).Required(Optional),
	)
)

// createBankAccount returns the create bank account schema with the keys every
// kind of bank account shares, plus whatever keys are specific to that kind.
func createBankAccount(
	keys ...*validation.KeyRules[string],
) validation.MapRule[string] {
	return validation.Map(append(
		[]*validation.KeyRules[string]{
			validation.Key(
				"name",
				validation.Required.Error("Name is required"),
				Name(),
			).Required(Require),
			validation.Key(
				"mask",
				validation.OneOf(
					validation.Nil,
					Mask(),
				),
			).Required(Optional),
			validation.Key(
				"originalName",
				is.String,
				is.PrintableUnicode,
				validation.Length(1, 300).
					Error("Original name must be between 1 and 300 characters"),
			).Required(validators.Optional),
			validation.Key(
				"linkId",
				validation.Required.Error("Link ID must be provided"),
				ValidID[models.Link](),
			).Required(Require),
			validation.Key(
				"currency",
				// This one doesn't handle nil because IF the field is specified then it
				// needs to be valid.
				CurrencyCode(),
			).Required(Optional), // Optional because we default to USD.

			// Balances
			validation.Key(
				"limitBalance",
				// Balance is optional, so we should also handle if the field is
				// provided with a strict nil value.
				validation.OneOf(
					validation.Nil,
					validation.AllOf(
						is.Integer,
						// Limit balance cannot be negative!
						validation.Min(float64(0)).
							Error("Limit balance cannot be negative"),
					),
				),
			).Required(Optional),
			// Current and available only enforce is integer because they allow both
			// negative and positive values.
			validation.Key(
				"currentBalance",
				is.Integer,
			).Required(Optional),
			validation.Key(
				"availableBalance",
				is.Integer,
			).Required(Optional),

			// Enums
			validation.Key(
				"status",
				BankAccountStatus(),
			).Required(validators.Optional),
			validation.Key(
				"accountType",
				BankAccountAccountType(),
			).Required(validators.Optional),
			validation.Key(
				"accountSubType",
				BankAccountAccountSubType(),
			).Required(validators.Optional),
		},
		keys...,
	)...)
}

func BankAccountStatus() validation.Rule {
	return validation.In(
		string(models.BankAccountStatusActive),
		string(models.BankAccountStatusInactive),
		string(models.BankAccountStatusUnknown),
	).Error("Invalid bank account status")
}

func BankAccountAccountType() validation.Rule {
	return validation.In(
		string(models.DepositoryBankAccountType),
		string(models.CreditBankAccountType),
		string(models.LoanBankAccountType),
		string(models.InvestmentBankAccountType),
		string(models.OtherBankAccountType),
	).Error("Invalid bank account type")
}

func BankAccountAccountSubType() validation.Rule {
	return validation.In(
		string(models.CheckingBankAccountSubType),
		string(models.SavingsBankAccountSubType),
		string(models.HSABankAccountSubType),
		string(models.CDBankAccountSubType),
		string(models.MoneyMarketBankAccountSubType),
		string(models.PayPalBankAccountSubType),
		string(models.PrepaidBankAccountSubType),
		string(models.CashManagementBankAccountSubType),
		string(models.EBTBankAccountSubType),
		string(models.CreditCardBankAccountSubType),
		string(models.AutoBankAccountSubType),
		string(models.OtherBankAccountSubType),
	).Error("Invalid bank account sub type")
}
