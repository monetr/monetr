package platypus

import (
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	plaid "github.com/plaid/plaid-go/v51"
	"github.com/stretchr/testify/assert"
)

func TestNewPlaidBankAccountBalances(t *testing.T) {
	t.Parallel()

	t.Run("simple", func(t *testing.T) {
		t.Parallel()

		var available, current, limit float64
		available = 101.34
		current = 110.25
		limit = 500.13

		plaidBalances := &plaid.AccountBalance{
			Available:              &available,
			Current:                &current,
			Limit:                  &limit,
			IsoCurrencyCode:        new("USD"),
			UnofficialCurrencyCode: new("USD"),
			LastUpdatedDatetime:    nil, // Leave this be so that is has no value.
		}

		balances, err := NewPlaidBankAccountBalances(plaidBalances)
		assert.NoError(t, err, "must be able to convert balances")
		assert.NotEmpty(t, balances, "balances must not be empty")
		assert.EqualValues(
			t,
			available*100,
			balances.GetAvailable(),
			"available should be converted to cents",
		)
		assert.EqualValues(
			t,
			current*100,
			balances.GetCurrent(),
			"current should be converted to cents",
		)
		assert.EqualValues(
			t,
			limit*100,
			balances.GetLimit(),
			"limit should be converted to cents",
		)
		assert.EqualValues(
			t,
			"USD",
			balances.GetIsoCurrencyCode(),
			"ISO currency code should match USD",
		)
		assert.EqualValues(
			t,
			"USD",
			balances.GetUnofficialCurrencyCode(),
			"unofficial currency code should match USD",
		)
	})

	t.Run("missing value", func(t *testing.T) {
		t.Parallel()

		plaidBalances := &plaid.AccountBalance{
			Available:              nil,
			Current:                nil,
			Limit:                  nil,
			IsoCurrencyCode:        nil,
			UnofficialCurrencyCode: nil,
		}

		balances, err := NewPlaidBankAccountBalances(plaidBalances)
		assert.NoError(t, err, "must be able to convert balances")
		assert.EqualValues(
			t,
			0,
			balances.GetAvailable(),
			"available should be 0 when no value is present",
		)
		assert.EqualValues(
			t,
			0,
			balances.GetCurrent(),
			"current should be 0 when no value is present",
		)
		assert.EqualValues(
			t,
			0,
			balances.GetLimit(),
			"limit should be 0 when no value is present",
		)
		assert.EqualValues(
			t,
			"",
			balances.GetIsoCurrencyCode(),
			"ISO currency code should be empty if no value is present",
		)
		assert.EqualValues(
			t,
			"",
			balances.GetUnofficialCurrencyCode(),
			"unofficial currency code should be empty if no value is present",
		)
	})
}

func TestNewPlaidBankAccount(t *testing.T) {
	t.Parallel()

	t.Run("simple", func(t *testing.T) {
		t.Parallel()

		subType := plaid.AccountSubtypeChecking
		plaidBank := &plaid.AccountBase{
			AccountID:    gofakeit.UUID(),
			Balances:     &plaid.AccountBalance{},
			Mask:         new("1234"),
			Name:         "Checking Account",
			OfficialName: new("CHECKING - 1234"),
			Type:         plaid.AccountTypeDepository,
			Subtype:      &subType,
		}

		bank, err := NewPlaidBankAccount(plaidBank)
		assert.NoError(t, err, "must be able to convert bank account")
		assert.NotEmpty(t, bank, "bank account must not be empty")
		assert.EqualValues(
			t,
			plaidBank.GetAccountID(),
			bank.GetAccountId(),
			"account Id must match",
		)
		assert.EqualValues(t, "1234", bank.GetMask(), "mask must match")
		assert.EqualValues(
			t,
			"Checking Account",
			bank.GetName(),
			"name must match",
		)
		assert.EqualValues(
			t,
			"CHECKING - 1234",
			bank.GetOfficialName(),
			"official name must match",
		)
		assert.EqualValues(
			t,
			"depository",
			bank.GetType(),
			"account type must match",
		)
		assert.EqualValues(
			t,
			"checking",
			bank.GetSubType(),
			"account sub-type must match",
		)

		assert.IsType(
			t,
			PlaidBankAccountBalances{},
			bank.GetBalances(),
			"must return plaid bank account balances",
		)
	})
}
