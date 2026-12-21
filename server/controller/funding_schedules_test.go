package controller_test

import (
	"math"
	"net/http"
	"testing"
	"time"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/monetr/monetr/server/internal/fixtures"
	"github.com/monetr/monetr/server/internal/testutils"
	"github.com/monetr/monetr/server/models"
	"github.com/stretchr/testify/assert"
)

func TestPostFundingSchedules(t *testing.T) {
	t.Parallel()

	t.Run("create a basic funding schedule", func(t *testing.T) {
		t.Parallel()

		app, e := NewTestApplication(t)
		user, password := fixtures.GivenIHaveABasicAccount(t, app.Clock)
		link := fixtures.GivenIHaveAManualLink(t, app.Clock, user)
		bank := fixtures.GivenIHaveABankAccount(
			t,
			app.Clock,
			&link,
			models.DepositoryBankAccountType,
			models.CheckingBankAccountSubType,
		)
		token := GivenILogin(t, e, user.Login.Email, password)

		response := e.POST("/api/bank_accounts/{bankAccountId}/funding_schedules").
			WithPath("bankAccountId", bank.BankAccountId).
			WithCookie(TestCookieName, token).
			WithJSON(map[string]any{
				"name":        "Payday",
				"description": "15th and the Last day of every month",
				"ruleset":     FifthteenthAndLastDayOfEveryMonth,
			}).
			Expect()

		response.Status(http.StatusOK)
		response.JSON().Path("$.fundingScheduleId").String().NotEmpty()
		response.JSON().Path("$.bankAccountId").IsEqual(bank.BankAccountId)
		response.JSON().
			Path("$.nextRecurrence").
			String().
			AsDateTime(time.RFC3339).
			Gt(app.Clock.Now())
		response.JSON().Path("$.excludeWeekends").Boolean().IsFalse()
	})

	t.Run(
		"create a funding schedule with an explicit null description",
		func(t *testing.T) {
			t.Parallel()

			// The UI sends description as an explicit null when there isnt one, so make
			// sure the validation accepts that and does not require us to wrap the
			// description rule in a OneOf(Nil, ...) just to allow it.
			app, e := NewTestApplication(t)
			user, password := fixtures.GivenIHaveABasicAccount(t, app.Clock)
			link := fixtures.GivenIHaveAManualLink(t, app.Clock, user)
			bank := fixtures.GivenIHaveABankAccount(
				t,
				app.Clock,
				&link,
				models.DepositoryBankAccountType,
				models.CheckingBankAccountSubType,
			)
			token := GivenILogin(t, e, user.Login.Email, password)

			response := e.POST("/api/bank_accounts/{bankAccountId}/funding_schedules").
				WithPath("bankAccountId", bank.BankAccountId).
				WithCookie(TestCookieName, token).
				WithJSON(map[string]any{
					"name":        "Payday",
					"description": nil,
					"ruleset":     FifthteenthAndLastDayOfEveryMonth,
				}).
				Expect()

			response.Status(http.StatusOK)
			response.JSON().Path("$.fundingScheduleId").String().NotEmpty()
		},
	)

	t.Run("name is too long", func(t *testing.T) {
		t.Parallel()

		app, e := NewTestApplication(t)
		user, password := fixtures.GivenIHaveABasicAccount(t, app.Clock)
		link := fixtures.GivenIHaveAManualLink(t, app.Clock, user)
		bank := fixtures.GivenIHaveABankAccount(
			t,
			app.Clock,
			&link,
			models.DepositoryBankAccountType,
			models.CheckingBankAccountSubType,
		)
		token := GivenILogin(t, e, user.Login.Email, password)

		response := e.POST("/api/bank_accounts/{bankAccountId}/funding_schedules").
			WithPath("bankAccountId", bank.BankAccountId).
			WithCookie(TestCookieName, token).
			WithJSON(map[string]any{
				"name":        gofakeit.LoremIpsumSentence(250),
				"description": "15th and the Last day of every month",
				"ruleset":     FifthteenthAndLastDayOfEveryMonth,
			}).
			Expect()

		response.Status(http.StatusBadRequest)
		response.JSON().Path("$.error").String().IsEqual("Invalid request")
		response.JSON().
			Path("$.problems.name").
			String().
			IsEqual("Name must be between 1 and 300 characters")
	})

	t.Run("description is too long", func(t *testing.T) {
		t.Parallel()

		app, e := NewTestApplication(t)
		user, password := fixtures.GivenIHaveABasicAccount(t, app.Clock)
		link := fixtures.GivenIHaveAManualLink(t, app.Clock, user)
		bank := fixtures.GivenIHaveABankAccount(
			t,
			app.Clock,
			&link,
			models.DepositoryBankAccountType,
			models.CheckingBankAccountSubType,
		)
		token := GivenILogin(t, e, user.Login.Email, password)

		response := e.POST("/api/bank_accounts/{bankAccountId}/funding_schedules").
			WithPath("bankAccountId", bank.BankAccountId).
			WithCookie(TestCookieName, token).
			WithJSON(map[string]any{
				"name":        "Testing description",
				"description": gofakeit.LoremIpsumSentence(250),
				"ruleset":     FifthteenthAndLastDayOfEveryMonth,
			}).
			Expect()

		response.Status(http.StatusBadRequest)
		response.JSON().Path("$.error").String().IsEqual("Invalid request")
		response.JSON().
			Path("$.problems.description").
			String().
			IsEqual("Must be between 1 and 300 characters")
	})

	t.Run(
		"create a funding schedule with excluded weekends",
		func(t *testing.T) {
			t.Parallel()

			app, e := NewTestApplication(t)
			user, password := fixtures.GivenIHaveABasicAccount(t, app.Clock)
			link := fixtures.GivenIHaveAManualLink(t, app.Clock, user)
			bank := fixtures.GivenIHaveABankAccount(
				t,
				app.Clock,
				&link,
				models.DepositoryBankAccountType,
				models.CheckingBankAccountSubType,
			)
			token := GivenILogin(t, e, user.Login.Email, password)

			response := e.POST("/api/bank_accounts/{bankAccountId}/funding_schedules").
				WithPath("bankAccountId", bank.BankAccountId).
				WithCookie(TestCookieName, token).
				WithJSON(map[string]any{
					"name":            "Payday",
					"description":     "15th and the Last day of every month",
					"ruleset":         FifthteenthAndLastDayOfEveryMonth,
					"excludeWeekends": true,
				}).
				Expect()

			response.Status(http.StatusOK)
			response.JSON().Path("$.fundingScheduleId").String().NotEmpty()
			response.JSON().Path("$.bankAccountId").IsEqual(bank.BankAccountId)
			response.JSON().
				Path("$.nextRecurrence").
				String().
				AsDateTime(time.RFC3339).
				Gt(app.Clock.Now())
			response.JSON().Path("$.excludeWeekends").Boolean().IsTrue()
		},
	)

	t.Run(
		"create a funding schedule that respects the provided next occurrence",
		func(t *testing.T) {
			t.Parallel()

			app, e := NewTestApplication(t)
			user, password := fixtures.GivenIHaveABasicAccount(t, app.Clock)
			link := fixtures.GivenIHaveAManualLink(t, app.Clock, user)
			bank := fixtures.GivenIHaveABankAccount(
				t,
				app.Clock,
				&link,
				models.DepositoryBankAccountType,
				models.CheckingBankAccountSubType,
			)
			token := GivenILogin(t, e, user.Login.Email, password)

			timezone := testutils.MustEz(t, user.Account.GetTimezone)
			rule := testutils.NewRuleSet(
				t,
				2022,
				1,
				15,
				timezone,
				"FREQ=WEEKLY;BYDAY=FR",
			)
			nextFriday := rule.After(time.Now(), false)
			assert.Greater(
				t,
				nextFriday,
				app.Clock.Now(),
				"next friday should be in the future relative to now",
			)

			ruleset := testutils.NewRuleSet(
				t,
				nextFriday.Year(),
				int(nextFriday.Month()),
				nextFriday.Day(),
				timezone,
				"FREQ=WEEKLY;INTERVAL=2;BYDAY=FR",
			)

			response := e.POST("/api/bank_accounts/{bankAccountId}/funding_schedules").
				WithPath("bankAccountId", bank.BankAccountId).
				WithCookie(TestCookieName, token).
				WithJSON(map[string]any{
					"name":           "Payday",
					"description":    "Every other friday",
					"ruleset":        ruleset,
					"nextRecurrence": nextFriday,
				}).
				Expect()

			response.Status(http.StatusOK)
			response.JSON().Path("$.fundingScheduleId").String().NotEmpty()
			response.JSON().Path("$.bankAccountId").IsEqual(bank.BankAccountId)
			response.JSON().
				Path("$.nextRecurrence").
				String().
				AsDateTime(time.RFC3339).
				Gt(app.Clock.Now())
			response.JSON().
				Path("$.nextRecurrence").
				String().
				AsDateTime(time.RFC3339).
				IsEqual(nextFriday)
			response.JSON().Path("$.excludeWeekends").Boolean().IsFalse()
		},
	)

	t.Run("cannot create a duplicate name", func(t *testing.T) {
		t.Parallel()

		app, e := NewTestApplication(t)
		user, password := fixtures.GivenIHaveABasicAccount(t, app.Clock)
		link := fixtures.GivenIHaveAManualLink(t, app.Clock, user)
		bank := fixtures.GivenIHaveABankAccount(
			t,
			app.Clock,
			&link,
			models.DepositoryBankAccountType,
			models.CheckingBankAccountSubType,
		)
		token := GivenILogin(t, e, user.Login.Email, password)

		{ // Create the initial funding schedule.
			response := e.POST("/api/bank_accounts/{bankAccountId}/funding_schedules").
				WithPath("bankAccountId", bank.BankAccountId).
				WithCookie(TestCookieName, token).
				WithJSON(map[string]any{
					"name":        "Payday",
					"description": "15th and the Last day of every month",
					"ruleset":     FifthteenthAndLastDayOfEveryMonth,
				}).
				Expect()

			response.Status(http.StatusOK)
			response.JSON().Path("$.fundingScheduleId").String().NotEmpty()
			response.JSON().Path("$.bankAccountId").IsEqual(bank.BankAccountId)
			response.JSON().
				Path("$.nextRecurrence").
				String().
				AsDateTime(time.RFC3339).
				Gt(app.Clock.Now())
			response.JSON().Path("$.excludeWeekends").Boolean().IsFalse()
		}

		{ // Then try to create another one with the same name.
			response := e.POST("/api/bank_accounts/{bankAccountId}/funding_schedules").
				WithPath("bankAccountId", bank.BankAccountId).
				WithCookie(TestCookieName, token).
				WithJSON(map[string]any{
					"name":        "Payday",
					"description": "First Day Of Every Month",
					"ruleset":     FirstDayOfEveryMonth,
				}).
				Expect()

			response.Status(http.StatusBadRequest)
			response.JSON().
				Path("$.error").
				IsEqual("failed to create funding schedule: a similar object already exists")
		}
	})

	t.Run("requires a name", func(t *testing.T) {
		t.Parallel()

		app, e := NewTestApplication(t)
		user, password := fixtures.GivenIHaveABasicAccount(t, app.Clock)
		link := fixtures.GivenIHaveAManualLink(t, app.Clock, user)
		bank := fixtures.GivenIHaveABankAccount(
			t,
			app.Clock,
			&link,
			models.DepositoryBankAccountType,
			models.CheckingBankAccountSubType,
		)
		token := GivenILogin(t, e, user.Login.Email, password)

		response := e.POST("/api/bank_accounts/{bankAccountId}/funding_schedules").
			WithPath("bankAccountId", bank.BankAccountId).
			WithCookie(TestCookieName, token).
			WithJSON(map[string]any{
				"ruleset": FifthteenthAndLastDayOfEveryMonth,
			}).
			Expect()

		response.Status(http.StatusBadRequest)
		response.JSON().Path("$.error").IsEqual("Invalid request")
		response.JSON().
			Path("$.problems.name").
			IsEqual("required key is missing")
	})

	t.Run("rejects a ruleset more often than daily", func(t *testing.T) {
		t.Parallel()

		// rrule-go walks every occurrence from DTSTART, so a secondly rule from 1900
		// would pin a CPU calculating the next occurrence.
		app, e := NewTestApplication(t)
		user, password := fixtures.GivenIHaveABasicAccount(t, app.Clock)
		link := fixtures.GivenIHaveAManualLink(t, app.Clock, user)
		bank := fixtures.GivenIHaveABankAccount(
			t,
			app.Clock,
			&link,
			models.DepositoryBankAccountType,
			models.CheckingBankAccountSubType,
		)
		token := GivenILogin(t, e, user.Login.Email, password)

		response := e.POST("/api/bank_accounts/{bankAccountId}/funding_schedules").
			WithPath("bankAccountId", bank.BankAccountId).
			WithCookie(TestCookieName, token).
			WithJSON(map[string]any{
				"name":    "Payday",
				"ruleset": "DTSTART:19000101T000000Z\nRRULE:FREQ=SECONDLY",
			}).
			Expect()

		response.Status(http.StatusBadRequest)
		response.JSON().Path("$.error").IsEqual("Invalid request")
		response.JSON().
			Path("$.problems.ruleset").
			IsEqual("Ruleset must be valid")
	})

	t.Run("requires a valid bank account Id", func(t *testing.T) {
		t.Parallel()

		app, e := NewTestApplication(t)
		user, password := fixtures.GivenIHaveABasicAccount(t, app.Clock)
		token := GivenILogin(t, e, user.Login.Email, password)

		response := e.POST("/api/bank_accounts/0/funding_schedules").
			WithCookie(TestCookieName, token).
			WithJSON(map[string]any{
				"name":        "Payday",
				"description": "15th and the Last day of every month",
				"ruleset":     FifthteenthAndLastDayOfEveryMonth,
			}).
			Expect()

		response.Status(http.StatusBadRequest)
		response.JSON().
			Path("$.error").
			IsEqual("must specify a valid bank account Id")
	})

	t.Run("invalid json", func(t *testing.T) {
		t.Parallel()

		app, e := NewTestApplication(t)
		user, password := fixtures.GivenIHaveABasicAccount(t, app.Clock)
		link := fixtures.GivenIHaveAManualLink(t, app.Clock, user)
		bank := fixtures.GivenIHaveABankAccount(
			t,
			app.Clock,
			&link,
			models.DepositoryBankAccountType,
			models.CheckingBankAccountSubType,
		)
		token := GivenILogin(t, e, user.Login.Email, password)

		response := e.POST("/api/bank_accounts/{bankAccountId}/funding_schedules").
			WithPath("bankAccountId", bank.BankAccountId).
			WithCookie(TestCookieName, token).
			WithBytes([]byte("not json")).
			Expect()

		response.Status(http.StatusBadRequest)
		response.JSON().Path("$.error").IsEqual("failed to parse request")
	})

	t.Run(
		"cant create funding schedule for someone elses bank account",
		func(t *testing.T) {
			t.Parallel()

			app, e := NewTestApplication(t)
			var token string
			var bank models.BankAccount

			{ // Create a bank account under one user
				user, _ := fixtures.GivenIHaveABasicAccount(t, app.Clock)
				link := fixtures.GivenIHaveAManualLink(t, app.Clock, user)
				bank = fixtures.GivenIHaveABankAccount(
					t,
					app.Clock,
					&link,
					models.DepositoryBankAccountType,
					models.CheckingBankAccountSubType,
				)
			}

			{ // Create another user
				user, password := fixtures.GivenIHaveABasicAccount(t, app.Clock)
				token = GivenILogin(t, e, user.Login.Email, password)
			}

			{ // Try to create a funding schedule under the other user's bank account
				response := e.POST("/api/bank_accounts/{bankAccountId}/funding_schedules").
					WithPath("bankAccountId", bank.BankAccountId).
					WithCookie(TestCookieName, token).
					WithJSON(map[string]any{
						"name":    "Payday",
						"ruleset": FifthteenthAndLastDayOfEveryMonth,
					}).
					Expect()

				response.Status(http.StatusNotFound)
				response.JSON().
					Path("$.error").
					String().
					IsEqual("failed to retrieve bank account: record does not exist")
			}
		},
	)

	t.Run(
		"rejects auto create transaction without an estimated deposit",
		func(t *testing.T) {
			t.Parallel()

			app, e := NewTestApplication(t)
			user, password := fixtures.GivenIHaveABasicAccount(t, app.Clock)
			link := fixtures.GivenIHaveAManualLink(t, app.Clock, user)
			bank := fixtures.GivenIHaveABankAccount(
				t,
				app.Clock,
				&link,
				models.DepositoryBankAccountType,
				models.CheckingBankAccountSubType,
			)
			token := GivenILogin(t, e, user.Login.Email, password)

			response := e.POST("/api/bank_accounts/{bankAccountId}/funding_schedules").
				WithPath("bankAccountId", bank.BankAccountId).
				WithCookie(TestCookieName, token).
				WithJSON(map[string]any{
					"name":                  "Payday",
					"description":           "15th and the Last day of every month",
					"ruleset":               FifthteenthAndLastDayOfEveryMonth,
					"autoCreateTransaction": true,
				}).
				Expect()

			response.Status(http.StatusBadRequest)
			response.JSON().
				Path("$.error").
				String().
				IsEqual("Auto create transaction requires a non-zero estimated deposit")
		},
	)

	t.Run("rejects auto create transaction on plaid link", func(t *testing.T) {
		t.Parallel()

		app, e := NewTestApplication(t)
		user, password := fixtures.GivenIHaveABasicAccount(t, app.Clock)
		link := fixtures.GivenIHaveAPlaidLink(t, app.Clock, user)
		bank := fixtures.GivenIHaveABankAccount(
			t,
			app.Clock,
			&link,
			models.DepositoryBankAccountType,
			models.CheckingBankAccountSubType,
		)
		token := GivenILogin(t, e, user.Login.Email, password)

		response := e.POST("/api/bank_accounts/{bankAccountId}/funding_schedules").
			WithPath("bankAccountId", bank.BankAccountId).
			WithCookie(TestCookieName, token).
			WithJSON(map[string]any{
				"name":                  "Payday",
				"description":           "15th and the Last day of every month",
				"ruleset":               FifthteenthAndLastDayOfEveryMonth,
				"estimatedDeposit":      100000,
				"autoCreateTransaction": true,
			}).
			Expect()

		response.Status(http.StatusBadRequest)
		response.JSON().
			Path("$.error").
			String().
			IsEqual("Auto create transaction is only supported for manual links")
	})

	t.Run(
		"creates funding schedule with auto create transaction enabled",
		func(t *testing.T) {
			t.Parallel()

			app, e := NewTestApplication(t)
			user, password := fixtures.GivenIHaveABasicAccount(t, app.Clock)
			link := fixtures.GivenIHaveAManualLink(t, app.Clock, user)
			bank := fixtures.GivenIHaveABankAccount(
				t,
				app.Clock,
				&link,
				models.DepositoryBankAccountType,
				models.CheckingBankAccountSubType,
			)
			token := GivenILogin(t, e, user.Login.Email, password)

			response := e.POST("/api/bank_accounts/{bankAccountId}/funding_schedules").
				WithPath("bankAccountId", bank.BankAccountId).
				WithCookie(TestCookieName, token).
				WithJSON(map[string]any{
					"name":                  "Payday",
					"description":           "15th and the Last day of every month",
					"ruleset":               FifthteenthAndLastDayOfEveryMonth,
					"estimatedDeposit":      100000,
					"autoCreateTransaction": true,
				}).
				Expect()

			response.Status(http.StatusOK)
			response.JSON().Path("$.autoCreateTransaction").Boolean().IsTrue()
			response.JSON().Path("$.estimatedDeposit").Number().IsEqual(100000)
		},
	)

	t.Run("create a funding schedule with a valid api key", func(t *testing.T) {
		t.Parallel()

		app, e := NewTestApplication(t)
		user, password := fixtures.GivenIHaveABasicAccount(t, app.Clock)
		link := fixtures.GivenIHaveAManualLink(t, app.Clock, user)
		bank := fixtures.GivenIHaveABankAccount(
			t,
			app.Clock,
			&link,
			models.DepositoryBankAccountType,
			models.CheckingBankAccountSubType,
		)
		token := GivenILogin(t, e, user.Login.Email, password)
		// The API key must belong to the same account that seeded the bank
		// account, so create it with the same token used above.
		apiKeyId, apiKeySecret := GivenIHaveAnApiKey(t, e, token)

		response := e.POST("/api/bank_accounts/{bankAccountId}/funding_schedules").
			WithPath("bankAccountId", bank.BankAccountId).
			WithBasicAuth(apiKeyId, apiKeySecret).
			WithJSON(map[string]any{
				"name":        "Payday",
				"description": "15th and the Last day of every month",
				"ruleset":     FifthteenthAndLastDayOfEveryMonth,
			}).
			Expect()

		response.Status(http.StatusOK)
		response.JSON().Path("$.fundingScheduleId").String().NotEmpty()
		response.JSON().Path("$.bankAccountId").IsEqual(bank.BankAccountId)
		response.JSON().
			Path("$.nextRecurrence").
			String().
			AsDateTime(time.RFC3339).
			Gt(app.Clock.Now())
		response.JSON().Path("$.excludeWeekends").Boolean().IsFalse()
	})

	t.Run(
		"cannot create a funding schedule with an invalid api key",
		func(t *testing.T) {
			t.Parallel()

			_, e := NewTestApplication(t)

			response := e.POST("/api/bank_accounts/{bankAccountId}/funding_schedules").
				WithPath("bankAccountId", "bac_fake").
				WithBasicAuth("key_"+gofakeit.UUID(), gofakeit.UUID()).
				WithJSON(map[string]any{
					"name":        "Payday",
					"description": "15th and the Last day of every month",
					"ruleset":     FifthteenthAndLastDayOfEveryMonth,
				}).
				Expect()

			response.Status(http.StatusUnauthorized)
		},
	)

	t.Run("cant set recurring transaction", func(t *testing.T) {
		t.Parallel()

		// Funding schedules are linked to a recurring transaction by patching the
		// recurring transaction, not by creating the funding schedule with its Id.
		app, e := NewTestApplication(t)
		user, password := fixtures.GivenIHaveABasicAccount(t, app.Clock)
		link := fixtures.GivenIHaveAManualLink(t, app.Clock, user)
		bank := fixtures.GivenIHaveABankAccount(
			t,
			app.Clock,
			&link,
			models.DepositoryBankAccountType,
			models.CheckingBankAccountSubType,
		)
		recurring := GivenIHaveATransactionRecurring(t, bank)
		recurring.Direction = models.CreditDirection
		testutils.MustDBUpdate(t, &recurring)
		token := GivenILogin(t, e, user.Login.Email, password)

		response := e.POST("/api/bank_accounts/{bankAccountId}/funding_schedules").
			WithPath("bankAccountId", bank.BankAccountId).
			WithCookie(TestCookieName, token).
			WithJSON(map[string]any{
				"name":                   "Payday",
				"ruleset":                FifthteenthAndLastDayOfEveryMonth,
				"transactionRecurringId": recurring.TransactionRecurringId,
			}).
			Expect()

		response.Status(http.StatusBadRequest)
		response.JSON().Path("$.error").String().IsEqual("Invalid request")
	})
}

func TestPatchFundingSchedule(t *testing.T) {
	t.Parallel()

	t.Run("happy path", func(t *testing.T) {
		t.Parallel()

		app, e := NewTestApplication(t)
		// Hack to fix the mock clock thing for now.
		app.Clock.Add(time.Since(app.Clock.Now()))
		user, password := fixtures.GivenIHaveABasicAccount(t, app.Clock)
		link := fixtures.GivenIHaveAManualLink(t, app.Clock, user)
		bank := fixtures.GivenIHaveABankAccount(
			t,
			app.Clock,
			&link,
			models.DepositoryBankAccountType,
			models.CheckingBankAccountSubType,
		)
		fundingSchedule := fixtures.GivenIHaveAFundingSchedule(
			t,
			app.Clock,
			&bank,
			"FREQ=MONTHLY;INTERVAL=1;BYMONTHDAY=15,-1",
			false,
		)
		token := GivenILogin(t, e, user.Login.Email, password)

		fundingSchedule.Name = "This is an updated name"

		response := e.PATCH("/api/bank_accounts/{bankAccountId}/funding_schedules/{fundingScheduleId}").
			WithPath("bankAccountId", fundingSchedule.BankAccountId).
			WithPath("fundingScheduleId", fundingSchedule.FundingScheduleId).
			WithJSON(map[string]any{
				"name":             fundingSchedule.Name,
				"description":      fundingSchedule.Description,
				"ruleset":          fundingSchedule.RuleSet,
				"excludeWeekends":  fundingSchedule.ExcludeWeekends,
				"estimatedDeposit": fundingSchedule.EstimatedDeposit,
				"nextRecurrence":   fundingSchedule.NextRecurrence,
			}).
			WithCookie(TestCookieName, token).
			Expect()

		response.Status(http.StatusOK)
		response.JSON().
			Path("$.fundingSchedule.name").
			String().
			IsEqual(fundingSchedule.Name)
		response.JSON().Path("$.spending").IsArray()
		response.JSON().Path("$.spending").Array().IsEmpty()
	})

	t.Run("updates a spending object", func(t *testing.T) {
		t.Parallel()

		app, e := NewTestApplication(t)
		// Hack to fix the mock clock thing for now.
		app.Clock.Add(time.Since(app.Clock.Now()))
		now := app.Clock.Now()
		user, password := fixtures.GivenIHaveABasicAccount(t, app.Clock)
		link := fixtures.GivenIHaveAManualLink(t, app.Clock, user)
		bank := fixtures.GivenIHaveABankAccount(
			t,
			app.Clock,
			&link,
			models.DepositoryBankAccountType,
			models.CheckingBankAccountSubType,
		)
		token := GivenILogin(t, e, user.Login.Email, password)
		timezone := testutils.MustEz(t, user.Account.GetTimezone)

		var fundingScheduleId models.ID[models.FundingSchedule]
		{ // Create the funding schedule
			fundingRule := testutils.RuleSetInTimezone(
				t,
				timezone,
				FifthteenthAndLastDayOfEveryMonth,
			)
			next := fundingRule.After(now, false)
			response := e.POST("/api/bank_accounts/{bankAccountId}/funding_schedules").
				WithPath("bankAccountId", bank.BankAccountId).
				WithCookie(TestCookieName, token).
				WithJSON(map[string]any{
					"name":            "Payday",
					"description":     "15th and the Last day of every month",
					"ruleset":         fundingRule,
					"excludeWeekends": true,
					"nextRecurrence":  next,
				}).
				Expect()

			response.Status(http.StatusOK)
			response.JSON().Path("$.bankAccountId").IsEqual(bank.BankAccountId)
			response.JSON().Path("$.fundingScheduleId").String().NotEmpty()
			fundingScheduleId = models.ID[models.FundingSchedule](
				response.JSON().Path("$.fundingScheduleId").String().Raw(),
			)
			assert.NotZero(
				t,
				fundingScheduleId,
				"must be able to extract the funding schedule ID",
			)
		}

		var spendingId models.ID[models.Spending]
		{ // Create an expense
			ruleset := testutils.RuleSetInTimezone(
				t,
				timezone,
				FirstDayOfEveryMonth,
			)
			nextRecurrence := ruleset.After(now, false)
			assert.Greater(
				t,
				nextRecurrence,
				now,
				"first of the next month should be relative to now",
			)

			response := e.POST("/api/bank_accounts/{bankAccountId}/spending").
				WithPath("bankAccountId", bank.BankAccountId).
				WithCookie(TestCookieName, token).
				WithJSON(map[string]any{
					"name":              "Some Monthly Expense",
					"ruleset":           ruleset,
					"fundingScheduleId": fundingScheduleId,
					"targetAmount":      1000,
					"spendingType":      models.SpendingTypeExpense,
					"nextRecurrence":    nextRecurrence,
				}).
				Expect()

			response.Status(http.StatusOK)
			response.JSON().Path("$.spendingId").String().IsASCII()
			response.JSON().Path("$.bankAccountId").IsEqual(bank.BankAccountId)
			response.JSON().
				Path("$.fundingScheduleId").
				IsEqual(fundingScheduleId)
			response.JSON().
				Path("$.nextRecurrence").
				String().
				AsDateTime(time.RFC3339).
				IsEqual(nextRecurrence)
			spendingId = models.ID[models.Spending](
				response.JSON().Path("$.spendingId").String().Raw(),
			)
			assert.NotZero(
				t,
				spendingId,
				"must be able to extract the spending ID",
			)
		}

		{ // Now update the rule on the funding schedule and the next occurrence
			newFundingRule := testutils.RuleSetInTimezone(
				t,
				timezone,
				EveryFriday,
			)
			next := newFundingRule.After(now, false)
			response := e.PATCH("/api/bank_accounts/{bankAccountId}/funding_schedules/{fundingScheduleId}").
				WithPath("bankAccountId", bank.BankAccountId).
				WithPath("fundingScheduleId", fundingScheduleId).
				WithJSON(map[string]any{
					"ruleset":         newFundingRule,
					"excludeWeekends": false,
					"nextRecurrence":  next,
				}).
				WithCookie(TestCookieName, token).
				Expect()

			response.Status(http.StatusOK)
			response.JSON().
				Path("$.fundingSchedule.name").
				String().
				IsEqual("Payday")
			response.JSON().
				Path("$.fundingSchedule.nextRecurrence").
				String().
				AsDateTime(time.RFC3339).
				IsEqual(next)
			response.JSON().Path("$.spending").IsArray()
			response.JSON().Path("$.spending").Array().Length().IsEqual(1)
			response.JSON().Path("$.spending[0].spendingId").IsEqual(spendingId)
		}
	})

	t.Run("update spending with exclude weekends", func(t *testing.T) {
		t.Parallel()

		app, e := NewTestApplication(t)
		// Hack to fix the mock clock thing for now.
		app.Clock.Add(time.Since(app.Clock.Now()))
		now := app.Clock.Now()
		user, password := fixtures.GivenIHaveABasicAccount(t, app.Clock)
		link := fixtures.GivenIHaveAManualLink(t, app.Clock, user)
		bank := fixtures.GivenIHaveABankAccount(
			t,
			app.Clock,
			&link,
			models.DepositoryBankAccountType,
			models.CheckingBankAccountSubType,
		)
		token := GivenILogin(t, e, user.Login.Email, password)
		timezone := testutils.MustEz(t, user.Account.GetTimezone)

		var fundingScheduleId models.ID[models.FundingSchedule]
		{ // Create the funding schedule
			fundingRule := testutils.RuleSetInTimezone(
				t,
				timezone,
				FifthteenthAndLastDayOfEveryMonth,
			)
			response := e.POST("/api/bank_accounts/{bankAccountId}/funding_schedules").
				WithPath("bankAccountId", bank.BankAccountId).
				WithCookie(TestCookieName, token).
				WithJSON(map[string]any{
					"name":            "Payday",
					"description":     "15th and the Last day of every month",
					"ruleset":         fundingRule,
					"excludeWeekends": true,
					"nextRecurrence":  fundingRule.After(time.Now(), false),
				}).
				Expect()

			response.Status(http.StatusOK)
			response.JSON().Path("$.bankAccountId").IsEqual(bank.BankAccountId)
			response.JSON().Path("$.fundingScheduleId").String().NotEmpty()
			fundingScheduleId = models.ID[models.FundingSchedule](
				response.JSON().Path("$.fundingScheduleId").String().Raw(),
			)
			assert.NotZero(
				t,
				fundingScheduleId,
				"must be able to extract the funding schedule ID",
			)
		}

		var spendingId models.ID[models.Spending]
		{ // Create an expense
			timezone := testutils.MustEz(t, user.Account.GetTimezone)
			ruleset := testutils.RuleSetInTimezone(
				t,
				timezone,
				FirstDayOfEveryMonth,
			)
			nextRecurrence := ruleset.After(now, false)
			assert.Greater(
				t,
				nextRecurrence,
				now,
				"first of the next month should be relative to now",
			)

			response := e.POST("/api/bank_accounts/{bankAccountId}/spending").
				WithPath("bankAccountId", bank.BankAccountId).
				WithCookie(TestCookieName, token).
				WithJSON(map[string]any{
					"name":              "Some Monthly Expense",
					"ruleset":           ruleset,
					"fundingScheduleId": fundingScheduleId,
					"targetAmount":      1000,
					"spendingType":      models.SpendingTypeExpense,
					"nextRecurrence":    nextRecurrence,
				}).
				Expect()

			response.Status(http.StatusOK)
			response.JSON().Path("$.spendingId").String().IsASCII()
			response.JSON().Path("$.bankAccountId").IsEqual(bank.BankAccountId)
			response.JSON().
				Path("$.fundingScheduleId").
				IsEqual(fundingScheduleId)
			response.JSON().
				Path("$.nextRecurrence").
				String().
				AsDateTime(time.RFC3339).
				IsEqual(nextRecurrence)
			spendingId = models.ID[models.Spending](
				response.JSON().Path("$.spendingId").String().Raw(),
			)
			assert.NotZero(
				t,
				spendingId,
				"must be able to extract the spending ID",
			)
		}

		{ // Updating only the exclude weekends should also update spending.
			response := e.PATCH("/api/bank_accounts/{bankAccountId}/funding_schedules/{fundingScheduleId}").
				WithPath("bankAccountId", bank.BankAccountId).
				WithPath("fundingScheduleId", fundingScheduleId).
				WithJSON(map[string]any{
					"excludeWeekends": false,
				}).
				WithCookie(TestCookieName, token).
				Expect()

			response.Status(http.StatusOK)
			response.JSON().
				Path("$.fundingSchedule.excludeWeekends").
				Boolean().
				IsFalse()
			response.JSON().Path("$.spending").IsArray()
			response.JSON().Path("$.spending").Array().Length().IsEqual(1)
			response.JSON().Path("$.spending[0].spendingId").IsEqual(spendingId)
		}
	})

	t.Run("updating next recurrence resets the original", func(t *testing.T) {
		t.Parallel()

		app, e := NewTestApplication(t)
		// Hack to fix the mock clock thing for now.
		app.Clock.Add(time.Since(app.Clock.Now()))
		user, password := fixtures.GivenIHaveABasicAccount(t, app.Clock)
		link := fixtures.GivenIHaveAManualLink(t, app.Clock, user)
		bank := fixtures.GivenIHaveABankAccount(
			t,
			app.Clock,
			&link,
			models.DepositoryBankAccountType,
			models.CheckingBankAccountSubType,
		)
		fundingSchedule := fixtures.GivenIHaveAFundingSchedule(
			t,
			app.Clock,
			&bank,
			"FREQ=MONTHLY;INTERVAL=1;BYMONTHDAY=15,-1",
			false,
		)
		token := GivenILogin(t, e, user.Login.Email, password)

		// Move the next recurrence forward a day, the original should follow it
		// rather than staying on the old date.
		next := fundingSchedule.NextRecurrence.AddDate(0, 0, 1)

		{ // Patch the next recurrence
			response := e.PATCH("/api/bank_accounts/{bankAccountId}/funding_schedules/{fundingScheduleId}").
				WithPath("bankAccountId", fundingSchedule.BankAccountId).
				WithPath("fundingScheduleId", fundingSchedule.FundingScheduleId).
				WithJSON(map[string]any{
					"nextRecurrence": next,
				}).
				WithCookie(TestCookieName, token).
				Expect()

			response.Status(http.StatusOK)
			response.JSON().
				Path("$.fundingSchedule.nextRecurrence").
				String().
				AsDateTime(time.RFC3339).
				IsEqual(next)
			response.JSON().
				Path("$.fundingSchedule.nextRecurrenceOriginal").
				String().
				AsDateTime(time.RFC3339).
				IsEqual(next)
		}

		{ // Make sure the original was persisted too
			response := e.GET("/api/bank_accounts/{bankAccountId}/funding_schedules/{fundingScheduleId}").
				WithPath("bankAccountId", fundingSchedule.BankAccountId).
				WithPath("fundingScheduleId", fundingSchedule.FundingScheduleId).
				WithCookie(TestCookieName, token).
				Expect()

			response.Status(http.StatusOK)
			response.JSON().
				Path("$.nextRecurrence").
				String().
				AsDateTime(time.RFC3339).
				IsEqual(next)
			response.JSON().
				Path("$.nextRecurrenceOriginal").
				String().
				AsDateTime(time.RFC3339).
				IsEqual(next)
		}
	})

	t.Run(
		"cannot update bank account ID or other invalid field",
		func(t *testing.T) {
			t.Parallel()

			app, e := NewTestApplication(t)
			// Hack to fix the mock clock thing for now.
			app.Clock.Add(time.Since(app.Clock.Now()))
			user, password := fixtures.GivenIHaveABasicAccount(t, app.Clock)
			link := fixtures.GivenIHaveAManualLink(t, app.Clock, user)
			bank := fixtures.GivenIHaveABankAccount(
				t,
				app.Clock,
				&link,
				models.DepositoryBankAccountType,
				models.CheckingBankAccountSubType,
			)
			fundingSchedule := fixtures.GivenIHaveAFundingSchedule(
				t,
				app.Clock,
				&bank,
				"FREQ=MONTHLY;INTERVAL=1;BYMONTHDAY=15,-1",
				false,
			)
			token := GivenILogin(t, e, user.Login.Email, password)

			response := e.PATCH("/api/bank_accounts/{bankAccountId}/funding_schedules/{fundingScheduleId}").
				WithPath("bankAccountId", fundingSchedule.BankAccountId).
				WithPath("fundingScheduleId", fundingSchedule.FundingScheduleId).
				WithJSON(map[string]any{
					"bankAccountId": "bank_invalid",
				}).
				WithCookie(TestCookieName, token).
				Expect()

			response.Status(http.StatusBadRequest)
			response.JSON().Path("$.error").String().IsEqual("Invalid request")
			response.JSON().
				Path("$.problems.bankAccountId").
				String().
				IsEqual("key not expected")
		},
	)

	t.Run("invalid ruleset", func(t *testing.T) {
		t.Parallel()

		app, e := NewTestApplication(t)
		// Hack to fix the mock clock thing for now.
		app.Clock.Add(time.Since(app.Clock.Now()))
		user, password := fixtures.GivenIHaveABasicAccount(t, app.Clock)
		link := fixtures.GivenIHaveAManualLink(t, app.Clock, user)
		bank := fixtures.GivenIHaveABankAccount(
			t,
			app.Clock,
			&link,
			models.DepositoryBankAccountType,
			models.CheckingBankAccountSubType,
		)
		fundingSchedule := fixtures.GivenIHaveAFundingSchedule(
			t,
			app.Clock,
			&bank,
			"FREQ=MONTHLY;INTERVAL=1;BYMONTHDAY=15,-1",
			false,
		)
		token := GivenILogin(t, e, user.Login.Email, password)

		response := e.PATCH("/api/bank_accounts/{bankAccountId}/funding_schedules/{fundingScheduleId}").
			WithPath("bankAccountId", fundingSchedule.BankAccountId).
			WithPath("fundingScheduleId", fundingSchedule.FundingScheduleId).
			WithJSON(map[string]any{
				"ruleset": "invalid",
			}).
			WithCookie(TestCookieName, token).
			Expect()

		response.Status(http.StatusBadRequest)
		response.JSON().Path("$.error").String().IsEqual("Invalid request")
		response.JSON().
			Path("$.problems.ruleset").
			String().
			IsEqual("Ruleset must be valid")
	})

	t.Run("rejects a null name", func(t *testing.T) {
		t.Parallel()

		// Name is not a nullable field on a funding schedule. The key is optional
		// in a patch so it can be left out entirely, but if the client DOES send it
		// then an explicit null should be rejected by the Required rule instead of
		// sneaking through and being silently dropped by the merge.
		app, e := NewTestApplication(t)
		// Hack to fix the mock clock thing for now.
		app.Clock.Add(time.Since(app.Clock.Now()))
		user, password := fixtures.GivenIHaveABasicAccount(t, app.Clock)
		link := fixtures.GivenIHaveAManualLink(t, app.Clock, user)
		bank := fixtures.GivenIHaveABankAccount(
			t,
			app.Clock,
			&link,
			models.DepositoryBankAccountType,
			models.CheckingBankAccountSubType,
		)
		fundingSchedule := fixtures.GivenIHaveAFundingSchedule(
			t,
			app.Clock,
			&bank,
			"FREQ=MONTHLY;INTERVAL=1;BYMONTHDAY=15,-1",
			false,
		)
		token := GivenILogin(t, e, user.Login.Email, password)

		response := e.PATCH("/api/bank_accounts/{bankAccountId}/funding_schedules/{fundingScheduleId}").
			WithPath("bankAccountId", fundingSchedule.BankAccountId).
			WithPath("fundingScheduleId", fundingSchedule.FundingScheduleId).
			WithJSON(map[string]any{
				"name": nil,
			}).
			WithCookie(TestCookieName, token).
			Expect()

		response.Status(http.StatusBadRequest)
		response.JSON().Path("$.error").String().IsEqual("Invalid request")
		response.JSON().
			Path("$.problems.name").
			String().
			IsEqual("Name is required")
	})

	t.Run("rejects an empty name", func(t *testing.T) {
		t.Parallel()

		// An empty string is not the same as the key being absent. The length rule
		// inside Name skips empty values, so without the Required rule an empty
		// name would slip through and blank out the funding schedule name. This
		// proves it does not.
		app, e := NewTestApplication(t)
		// Hack to fix the mock clock thing for now.
		app.Clock.Add(time.Since(app.Clock.Now()))
		user, password := fixtures.GivenIHaveABasicAccount(t, app.Clock)
		link := fixtures.GivenIHaveAManualLink(t, app.Clock, user)
		bank := fixtures.GivenIHaveABankAccount(
			t,
			app.Clock,
			&link,
			models.DepositoryBankAccountType,
			models.CheckingBankAccountSubType,
		)
		fundingSchedule := fixtures.GivenIHaveAFundingSchedule(
			t,
			app.Clock,
			&bank,
			"FREQ=MONTHLY;INTERVAL=1;BYMONTHDAY=15,-1",
			false,
		)
		token := GivenILogin(t, e, user.Login.Email, password)

		response := e.PATCH("/api/bank_accounts/{bankAccountId}/funding_schedules/{fundingScheduleId}").
			WithPath("bankAccountId", fundingSchedule.BankAccountId).
			WithPath("fundingScheduleId", fundingSchedule.FundingScheduleId).
			WithJSON(map[string]any{
				"name": "",
			}).
			WithCookie(TestCookieName, token).
			Expect()

		response.Status(http.StatusBadRequest)
		response.JSON().Path("$.error").String().IsEqual("Invalid request")
		response.JSON().
			Path("$.problems.name").
			String().
			IsEqual("Name is required")
	})

	t.Run("rejects a null ruleset", func(t *testing.T) {
		t.Parallel()

		// The ruleset key is optional on a patch, but a funding schedule cannot
		// exist without one. So if the client sends the key it cannot be null,
		// otherwise we would end up wiping the rule on the schedule.
		app, e := NewTestApplication(t)
		// Hack to fix the mock clock thing for now.
		app.Clock.Add(time.Since(app.Clock.Now()))
		user, password := fixtures.GivenIHaveABasicAccount(t, app.Clock)
		link := fixtures.GivenIHaveAManualLink(t, app.Clock, user)
		bank := fixtures.GivenIHaveABankAccount(
			t,
			app.Clock,
			&link,
			models.DepositoryBankAccountType,
			models.CheckingBankAccountSubType,
		)
		fundingSchedule := fixtures.GivenIHaveAFundingSchedule(
			t,
			app.Clock,
			&bank,
			"FREQ=MONTHLY;INTERVAL=1;BYMONTHDAY=15,-1",
			false,
		)
		token := GivenILogin(t, e, user.Login.Email, password)

		response := e.PATCH("/api/bank_accounts/{bankAccountId}/funding_schedules/{fundingScheduleId}").
			WithPath("bankAccountId", fundingSchedule.BankAccountId).
			WithPath("fundingScheduleId", fundingSchedule.FundingScheduleId).
			WithJSON(map[string]any{
				"ruleset": nil,
			}).
			WithCookie(TestCookieName, token).
			Expect()

		response.Status(http.StatusBadRequest)
		response.JSON().Path("$.error").String().IsEqual("Invalid request")
		response.JSON().
			Path("$.problems.ruleset").
			String().
			IsEqual("Ruleset cannot be blank when specified")
	})

	t.Run("rejects a blank ruleset", func(t *testing.T) {
		t.Parallel()

		// Same idea as the null case but with an empty string. The Ruleset rule
		// skips empty values so without the Required rule a blank ruleset would
		// slip through and clear the schedule's rule.
		app, e := NewTestApplication(t)
		// Hack to fix the mock clock thing for now.
		app.Clock.Add(time.Since(app.Clock.Now()))
		user, password := fixtures.GivenIHaveABasicAccount(t, app.Clock)
		link := fixtures.GivenIHaveAManualLink(t, app.Clock, user)
		bank := fixtures.GivenIHaveABankAccount(
			t,
			app.Clock,
			&link,
			models.DepositoryBankAccountType,
			models.CheckingBankAccountSubType,
		)
		fundingSchedule := fixtures.GivenIHaveAFundingSchedule(
			t,
			app.Clock,
			&bank,
			"FREQ=MONTHLY;INTERVAL=1;BYMONTHDAY=15,-1",
			false,
		)
		token := GivenILogin(t, e, user.Login.Email, password)

		response := e.PATCH("/api/bank_accounts/{bankAccountId}/funding_schedules/{fundingScheduleId}").
			WithPath("bankAccountId", fundingSchedule.BankAccountId).
			WithPath("fundingScheduleId", fundingSchedule.FundingScheduleId).
			WithJSON(map[string]any{
				"ruleset": "",
			}).
			WithCookie(TestCookieName, token).
			Expect()

		response.Status(http.StatusBadRequest)
		response.JSON().Path("$.error").String().IsEqual("Invalid request")
		response.JSON().
			Path("$.problems.ruleset").
			String().
			IsEqual("Ruleset cannot be blank when specified")
	})

	t.Run("rejects a null next recurrence", func(t *testing.T) {
		t.Parallel()

		// nextRecurrence is optional on a patch since we can derive it, but if the
		// client provides the key it cannot be null. Otherwise we would blank out
		// the next recurrence and the merge would silently ignore it.
		app, e := NewTestApplication(t)
		// Hack to fix the mock clock thing for now.
		app.Clock.Add(time.Since(app.Clock.Now()))
		user, password := fixtures.GivenIHaveABasicAccount(t, app.Clock)
		link := fixtures.GivenIHaveAManualLink(t, app.Clock, user)
		bank := fixtures.GivenIHaveABankAccount(
			t,
			app.Clock,
			&link,
			models.DepositoryBankAccountType,
			models.CheckingBankAccountSubType,
		)
		fundingSchedule := fixtures.GivenIHaveAFundingSchedule(
			t,
			app.Clock,
			&bank,
			"FREQ=MONTHLY;INTERVAL=1;BYMONTHDAY=15,-1",
			false,
		)
		token := GivenILogin(t, e, user.Login.Email, password)

		response := e.PATCH("/api/bank_accounts/{bankAccountId}/funding_schedules/{fundingScheduleId}").
			WithPath("bankAccountId", fundingSchedule.BankAccountId).
			WithPath("fundingScheduleId", fundingSchedule.FundingScheduleId).
			WithJSON(map[string]any{
				"nextRecurrence": nil,
			}).
			WithCookie(TestCookieName, token).
			Expect()

		response.Status(http.StatusBadRequest)
		response.JSON().Path("$.error").String().IsEqual("Invalid request")
		response.JSON().
			Path("$.problems.nextRecurrence").
			String().
			IsEqual("Next recurrence cannot be blank when specified")
	})

	t.Run("cant patch someone elses funding schedule", func(t *testing.T) {
		t.Parallel()

		app, e := NewTestApplication(t)
		var token string
		var bank models.BankAccount
		var fundingSchedule *models.FundingSchedule

		{ // Create a funding schedule under one user
			user, _ := fixtures.GivenIHaveABasicAccount(t, app.Clock)
			link := fixtures.GivenIHaveAManualLink(t, app.Clock, user)
			bank = fixtures.GivenIHaveABankAccount(
				t,
				app.Clock,
				&link,
				models.DepositoryBankAccountType,
				models.CheckingBankAccountSubType,
			)
			fundingSchedule = fixtures.GivenIHaveAFundingSchedule(
				t,
				app.Clock,
				&bank,
				"FREQ=MONTHLY;INTERVAL=1;BYMONTHDAY=15,-1",
				false,
			)
		}

		{ // Create another user
			user, password := fixtures.GivenIHaveABasicAccount(t, app.Clock)
			token = GivenILogin(t, e, user.Login.Email, password)
		}

		{ // Try to patch the funding schedule
			response := e.PATCH("/api/bank_accounts/{bankAccountId}/funding_schedules/{fundingScheduleId}").
				WithPath("bankAccountId", bank.BankAccountId).
				WithPath("fundingScheduleId", fundingSchedule.FundingScheduleId).
				WithCookie(TestCookieName, token).
				WithJSON(map[string]any{
					"name": "Updated Payday",
				}).
				Expect()

			response.Status(http.StatusNotFound)
			response.JSON().
				Path("$.error").
				String().
				IsEqual("failed to verify funding schedule exists: record does not exist")
		}
	})

	t.Run(
		"rejects auto create transaction without an estimated deposit via patch",
		func(t *testing.T) {
			t.Parallel()

			app, e := NewTestApplication(t)
			// Hack to fix the mock clock thing for now.
			app.Clock.Add(time.Since(app.Clock.Now()))
			user, password := fixtures.GivenIHaveABasicAccount(t, app.Clock)
			link := fixtures.GivenIHaveAManualLink(t, app.Clock, user)
			bank := fixtures.GivenIHaveABankAccount(
				t,
				app.Clock,
				&link,
				models.DepositoryBankAccountType,
				models.CheckingBankAccountSubType,
			)
			fundingSchedule := fixtures.GivenIHaveAFundingSchedule(
				t,
				app.Clock,
				&bank,
				"FREQ=MONTHLY;INTERVAL=1;BYMONTHDAY=15,-1",
				false,
			)
			token := GivenILogin(t, e, user.Login.Email, password)

			response := e.PATCH("/api/bank_accounts/{bankAccountId}/funding_schedules/{fundingScheduleId}").
				WithPath("bankAccountId", fundingSchedule.BankAccountId).
				WithPath("fundingScheduleId", fundingSchedule.FundingScheduleId).
				WithJSON(map[string]any{
					"autoCreateTransaction": true,
				}).
				WithCookie(TestCookieName, token).
				Expect()

			response.Status(http.StatusBadRequest)
			response.JSON().
				Path("$.error").
				String().
				IsEqual("Auto create transaction requires a non-zero estimated deposit")
		},
	)

	t.Run("rejects auto create transaction on plaid link", func(t *testing.T) {
		t.Parallel()

		app, e := NewTestApplication(t)
		// Hack to fix the mock clock thing for now.
		app.Clock.Add(time.Since(app.Clock.Now()))
		user, password := fixtures.GivenIHaveABasicAccount(t, app.Clock)
		link := fixtures.GivenIHaveAPlaidLink(t, app.Clock, user)
		bank := fixtures.GivenIHaveABankAccount(
			t,
			app.Clock,
			&link,
			models.DepositoryBankAccountType,
			models.CheckingBankAccountSubType,
		)
		fundingSchedule := fixtures.GivenIHaveAFundingSchedule(
			t,
			app.Clock,
			&bank,
			"FREQ=MONTHLY;INTERVAL=1;BYMONTHDAY=15,-1",
			false,
		)
		token := GivenILogin(t, e, user.Login.Email, password)

		response := e.PATCH("/api/bank_accounts/{bankAccountId}/funding_schedules/{fundingScheduleId}").
			WithPath("bankAccountId", fundingSchedule.BankAccountId).
			WithPath("fundingScheduleId", fundingSchedule.FundingScheduleId).
			WithJSON(map[string]any{
				"estimatedDeposit":      100000,
				"autoCreateTransaction": true,
			}).
			WithCookie(TestCookieName, token).
			Expect()

		response.Status(http.StatusBadRequest)
		response.JSON().
			Path("$.error").
			String().
			IsEqual("Auto create transaction is only supported for manual links")
	})

	t.Run(
		"can toggle auto create transaction on manual link via patch",
		func(t *testing.T) {
			t.Parallel()

			app, e := NewTestApplication(t)
			// Hack to fix the mock clock thing for now.
			app.Clock.Add(time.Since(app.Clock.Now()))
			user, password := fixtures.GivenIHaveABasicAccount(t, app.Clock)
			link := fixtures.GivenIHaveAManualLink(t, app.Clock, user)
			bank := fixtures.GivenIHaveABankAccount(
				t,
				app.Clock,
				&link,
				models.DepositoryBankAccountType,
				models.CheckingBankAccountSubType,
			)
			fundingSchedule := fixtures.GivenIHaveAFundingSchedule(
				t,
				app.Clock,
				&bank,
				"FREQ=MONTHLY;INTERVAL=1;BYMONTHDAY=15,-1",
				false,
			)
			token := GivenILogin(t, e, user.Login.Email, password)

			response := e.PATCH("/api/bank_accounts/{bankAccountId}/funding_schedules/{fundingScheduleId}").
				WithPath("bankAccountId", fundingSchedule.BankAccountId).
				WithPath("fundingScheduleId", fundingSchedule.FundingScheduleId).
				WithJSON(map[string]any{
					"estimatedDeposit":      100000,
					"autoCreateTransaction": true,
				}).
				WithCookie(TestCookieName, token).
				Expect()

			response.Status(http.StatusOK)
			response.JSON().
				Path("$.fundingSchedule.autoCreateTransaction").
				Boolean().
				IsTrue()
			response.JSON().
				Path("$.fundingSchedule.estimatedDeposit").
				Number().
				IsEqual(100000)
		},
	)

	t.Run(
		"can patch a funding schedule with a valid api key",
		func(t *testing.T) {
			t.Parallel()

			app, e := NewTestApplication(t)
			// Hack to fix the mock clock thing for now.
			app.Clock.Add(time.Since(app.Clock.Now()))
			user, password := fixtures.GivenIHaveABasicAccount(t, app.Clock)
			link := fixtures.GivenIHaveAManualLink(t, app.Clock, user)
			bank := fixtures.GivenIHaveABankAccount(
				t,
				app.Clock,
				&link,
				models.DepositoryBankAccountType,
				models.CheckingBankAccountSubType,
			)
			fundingSchedule := fixtures.GivenIHaveAFundingSchedule(
				t,
				app.Clock,
				&bank,
				"FREQ=MONTHLY;INTERVAL=1;BYMONTHDAY=15,-1",
				false,
			)
			token := GivenILogin(t, e, user.Login.Email, password)
			// The API key must belong to the same account that seeded the funding
			// schedule, so create it with the same token used above.
			apiKeyId, apiKeySecret := GivenIHaveAnApiKey(t, e, token)

			fundingSchedule.Name = "This is an updated name"

			response := e.PATCH("/api/bank_accounts/{bankAccountId}/funding_schedules/{fundingScheduleId}").
				WithPath("bankAccountId", fundingSchedule.BankAccountId).
				WithPath("fundingScheduleId", fundingSchedule.FundingScheduleId).
				WithJSON(map[string]any{
					"name":             fundingSchedule.Name,
					"description":      fundingSchedule.Description,
					"ruleset":          fundingSchedule.RuleSet,
					"excludeWeekends":  fundingSchedule.ExcludeWeekends,
					"estimatedDeposit": fundingSchedule.EstimatedDeposit,
					"nextRecurrence":   fundingSchedule.NextRecurrence,
				}).
				WithBasicAuth(apiKeyId, apiKeySecret).
				Expect()

			response.Status(http.StatusOK)
			response.JSON().
				Path("$.fundingSchedule.name").
				String().
				IsEqual(fundingSchedule.Name)
			response.JSON().Path("$.spending").IsArray()
			response.JSON().Path("$.spending").Array().IsEmpty()
		},
	)

	t.Run(
		"cannot patch a funding schedule with an invalid api key",
		func(t *testing.T) {
			t.Parallel()

			_, e := NewTestApplication(t)

			response := e.PATCH("/api/bank_accounts/{bankAccountId}/funding_schedules/{fundingScheduleId}").
				WithPath("bankAccountId", "bac_fake").
				WithPath("fundingScheduleId", "fund_fake").
				WithBasicAuth("key_"+gofakeit.UUID(), gofakeit.UUID()).
				WithJSON(map[string]any{
					"name": "This is an updated name",
				}).
				Expect()

			response.Status(http.StatusUnauthorized)
		},
	)
}

func TestDeleteFundingSchedules(t *testing.T) {
	t.Parallel()

	t.Run("happy path", func(t *testing.T) {
		t.Parallel()

		app, e := NewTestApplication(t)
		user, password := fixtures.GivenIHaveABasicAccount(t, app.Clock)
		link := fixtures.GivenIHaveAManualLink(t, app.Clock, user)
		bank := fixtures.GivenIHaveABankAccount(
			t,
			app.Clock,
			&link,
			models.DepositoryBankAccountType,
			models.CheckingBankAccountSubType,
		)
		fundingSchedule := fixtures.GivenIHaveAFundingSchedule(
			t,
			app.Clock,
			&bank,
			"FREQ=MONTHLY;INTERVAL=1;BYMONTHDAY=15,-1",
			false,
		)
		token := GivenILogin(t, e, user.Login.Email, password)

		response := e.DELETE("/api/bank_accounts/{bankAccountId}/funding_schedules/{fundingScheduleId}").
			WithPath("bankAccountId", fundingSchedule.BankAccountId).
			WithPath("fundingScheduleId", fundingSchedule.FundingScheduleId).
			WithCookie(TestCookieName, token).
			Expect()

		response.Status(http.StatusOK)
		response.Body().IsEmpty()
	})

	t.Run("funding schedule is in use", func(t *testing.T) {
		t.Parallel()

		app, e := NewTestApplication(t)
		user, password := fixtures.GivenIHaveABasicAccount(t, app.Clock)
		link := fixtures.GivenIHaveAManualLink(t, app.Clock, user)
		bank := fixtures.GivenIHaveABankAccount(t, app.Clock,
			&link,
			models.DepositoryBankAccountType,
			models.CheckingBankAccountSubType,
		)
		token := GivenILogin(t, e, user.Login.Email, password)

		var fundingScheduleId models.ID[models.FundingSchedule]
		{ // Create the funding schedule
			response := e.POST("/api/bank_accounts/{bankAccountId}/funding_schedules").
				WithPath("bankAccountId", bank.BankAccountId).
				WithCookie(TestCookieName, token).
				WithJSON(map[string]any{
					"name":            "Payday",
					"description":     "15th and the Last day of every month",
					"ruleset":         FifthteenthAndLastDayOfEveryMonth,
					"excludeWeekends": true,
				}).
				Expect()

			response.Status(http.StatusOK)
			response.JSON().Path("$.bankAccountId").IsEqual(bank.BankAccountId)
			response.JSON().Path("$.fundingScheduleId").String().IsASCII()
			fundingScheduleId = models.ID[models.FundingSchedule](
				response.JSON().Path("$.fundingScheduleId").String().Raw(),
			)
			assert.NotZero(
				t,
				fundingScheduleId,
				"must be able to extract the funding schedule ID",
			)
		}

		{ // Create an expense
			now := app.Clock.Now()
			timezone := testutils.MustEz(t, user.Account.GetTimezone)
			ruleset := testutils.RuleSetInTimezone(
				t,
				timezone,
				FirstDayOfEveryMonth,
			)
			nextRecurrence := ruleset.After(now, false)
			assert.Greater(
				t,
				nextRecurrence,
				now,
				"first of the next month should be relative to now",
			)

			response := e.POST("/api/bank_accounts/{bankAccountId}/spending").
				WithPath("bankAccountId", bank.BankAccountId).
				WithCookie(TestCookieName, token).
				WithJSON(map[string]any{
					"name":              "Some Monthly Expense",
					"ruleset":           ruleset,
					"fundingScheduleId": fundingScheduleId,
					"targetAmount":      1000,
					"spendingType":      models.SpendingTypeExpense,
					"nextRecurrence":    nextRecurrence,
				}).
				Expect()

			response.Status(http.StatusOK)
			response.JSON().Path("$.bankAccountId").IsEqual(bank.BankAccountId)
			response.JSON().
				Path("$.fundingScheduleId").
				IsEqual(fundingScheduleId)
			response.JSON().
				Path("$.nextRecurrence").
				String().
				AsDateTime(time.RFC3339).
				IsEqual(nextRecurrence)
		}

		{ // Then try to delete the funding schedule
			response := e.DELETE("/api/bank_accounts/{bankAccountId}/funding_schedules/{fundingScheduleId}").
				WithPath("bankAccountId", bank.BankAccountId).
				WithPath("fundingScheduleId", fundingScheduleId).
				WithCookie(TestCookieName, token).
				Expect()

			response.Status(http.StatusBadRequest)
			response.JSON().
				Path("$.error").
				String().
				IsEqual("Cannot delete a funding schedule with goals or expenses associated with it")
		}
	})

	t.Run("invalid funding schedule Id", func(t *testing.T) {
		t.Parallel()

		app, e := NewTestApplication(t)
		user, password := fixtures.GivenIHaveABasicAccount(t, app.Clock)
		link := fixtures.GivenIHaveAManualLink(t, app.Clock, user)
		bank := fixtures.GivenIHaveABankAccount(
			t,
			app.Clock,
			&link,
			models.DepositoryBankAccountType,
			models.CheckingBankAccountSubType,
		)
		token := GivenILogin(t, e, user.Login.Email, password)

		response := e.DELETE("/api/bank_accounts/{bankAccountId}/funding_schedules/{fundingScheduleId}").
			WithPath("bankAccountId", bank.BankAccountId).
			WithPath("fundingScheduleId", math.MaxInt64).
			WithCookie(TestCookieName, token).
			Expect()

		response.Status(http.StatusBadRequest)
		response.JSON().
			Path("$.error").
			String().
			IsEqual("must specify a valid funding schedule Id")
	})

	t.Run("funding schedule does not exist", func(t *testing.T) {
		t.Parallel()

		app, e := NewTestApplication(t)
		user, password := fixtures.GivenIHaveABasicAccount(t, app.Clock)
		link := fixtures.GivenIHaveAManualLink(t, app.Clock, user)
		bank := fixtures.GivenIHaveABankAccount(
			t,
			app.Clock,
			&link,
			models.DepositoryBankAccountType,
			models.CheckingBankAccountSubType,
		)
		token := GivenILogin(t, e, user.Login.Email, password)

		response := e.DELETE("/api/bank_accounts/{bankAccountId}/funding_schedules/{fundingScheduleId}").
			WithPath("bankAccountId", bank.BankAccountId).
			WithPath("fundingScheduleId", "fund_bogus").
			WithCookie(TestCookieName, token).
			Expect()

		response.Status(http.StatusNotFound)
		response.JSON().
			Path("$.error").
			String().
			IsEqual("cannot remove funding schedule, it does not exist")
	})

	t.Run("cant delete someone elses funding schedule", func(t *testing.T) {
		t.Parallel()

		app, e := NewTestApplication(t)
		var token string
		var bank models.BankAccount
		var fundingSchedule *models.FundingSchedule

		{ // Create a funding schedule under one user
			user, _ := fixtures.GivenIHaveABasicAccount(t, app.Clock)
			link := fixtures.GivenIHaveAManualLink(t, app.Clock, user)
			bank = fixtures.GivenIHaveABankAccount(
				t,
				app.Clock,
				&link,
				models.DepositoryBankAccountType,
				models.CheckingBankAccountSubType,
			)
			fundingSchedule = fixtures.GivenIHaveAFundingSchedule(
				t,
				app.Clock,
				&bank,
				"FREQ=MONTHLY;INTERVAL=1;BYMONTHDAY=15,-1",
				false,
			)
		}

		{ // Create another user
			user, password := fixtures.GivenIHaveABasicAccount(t, app.Clock)
			token = GivenILogin(t, e, user.Login.Email, password)
		}

		{ // Try to delete the funding schedule
			response := e.DELETE("/api/bank_accounts/{bankAccountId}/funding_schedules/{fundingScheduleId}").
				WithPath("bankAccountId", bank.BankAccountId).
				WithPath("fundingScheduleId", fundingSchedule.FundingScheduleId).
				WithCookie(TestCookieName, token).
				Expect()

			response.Status(http.StatusNotFound)
			response.JSON().
				Path("$.error").
				String().
				IsEqual("cannot remove funding schedule, it does not exist")
		}
	})

	t.Run(
		"can delete a funding schedule with a valid api key",
		func(t *testing.T) {
			t.Parallel()

			app, e := NewTestApplication(t)
			user, password := fixtures.GivenIHaveABasicAccount(t, app.Clock)
			link := fixtures.GivenIHaveAManualLink(t, app.Clock, user)
			bank := fixtures.GivenIHaveABankAccount(
				t,
				app.Clock,
				&link,
				models.DepositoryBankAccountType,
				models.CheckingBankAccountSubType,
			)
			fundingSchedule := fixtures.GivenIHaveAFundingSchedule(
				t,
				app.Clock,
				&bank,
				"FREQ=MONTHLY;INTERVAL=1;BYMONTHDAY=15,-1",
				false,
			)
			token := GivenILogin(t, e, user.Login.Email, password)
			// The API key must belong to the same account that seeded the funding
			// schedule, so create it with the same token used above.
			apiKeyId, apiKeySecret := GivenIHaveAnApiKey(t, e, token)

			response := e.DELETE("/api/bank_accounts/{bankAccountId}/funding_schedules/{fundingScheduleId}").
				WithPath("bankAccountId", fundingSchedule.BankAccountId).
				WithPath("fundingScheduleId", fundingSchedule.FundingScheduleId).
				WithBasicAuth(apiKeyId, apiKeySecret).
				Expect()

			response.Status(http.StatusOK)
			response.Body().IsEmpty()
		},
	)

	t.Run(
		"cannot delete a funding schedule with an invalid api key",
		func(t *testing.T) {
			t.Parallel()

			_, e := NewTestApplication(t)

			response := e.DELETE("/api/bank_accounts/{bankAccountId}/funding_schedules/{fundingScheduleId}").
				WithPath("bankAccountId", "bac_fake").
				WithPath("fundingScheduleId", "fund_fake").
				WithBasicAuth("key_"+gofakeit.UUID(), gofakeit.UUID()).
				Expect()

			response.Status(http.StatusUnauthorized)
		},
	)
}

func TestGetFundingSchedulesByID(t *testing.T) {
	t.Parallel()

	t.Run(
		"should be able to retrieve an owned schedule by ID",
		func(t *testing.T) {
			t.Parallel()

			app, e := NewTestApplication(t)
			user, password := fixtures.GivenIHaveABasicAccount(t, app.Clock)
			link := fixtures.GivenIHaveAManualLink(t, app.Clock, user)
			bank := fixtures.GivenIHaveABankAccount(
				t,
				app.Clock,
				&link,
				models.DepositoryBankAccountType,
				models.CheckingBankAccountSubType,
			)
			token := GivenILogin(t, e, user.Login.Email, password)

			var fundingScheduleId models.ID[models.FundingSchedule]
			{ // Create the funding schedule.
				response := e.POST("/api/bank_accounts/{bankAccountId}/funding_schedules").
					WithPath("bankAccountId", bank.BankAccountId).
					WithCookie(TestCookieName, token).
					WithJSON(map[string]any{
						"name":        "Payday",
						"description": "15th and the Last day of every month",
						"ruleset":     FifthteenthAndLastDayOfEveryMonth,
					}).
					Expect()

				response.Status(http.StatusOK)
				response.JSON().Path("$.fundingScheduleId").String().IsASCII()
				response.JSON().
					Path("$.bankAccountId").
					IsEqual(bank.BankAccountId)

				// Save the ID of the created funding schedule so we can use it below.
				fundingScheduleId = models.ID[models.FundingSchedule](
					response.JSON().Path("$.fundingScheduleId").String().Raw(),
				)
			}

			response := e.GET("/api/bank_accounts/{bankAccountId}/funding_schedules/{fundingScheduleId}").
				WithPath("bankAccountId", bank.BankAccountId).
				WithPath("fundingScheduleId", fundingScheduleId).
				WithCookie(TestCookieName, token).
				Expect()

			response.Status(http.StatusOK)
			response.JSON().
				Path("$.fundingScheduleId").
				IsEqual(fundingScheduleId)
			response.JSON().Path("$.bankAccountId").IsEqual(bank.BankAccountId)
		},
	)

	t.Run("cannot read someone else's funding schedule", func(t *testing.T) {
		t.Parallel()

		app, e := NewTestApplication(t)

		var bankAccountId models.ID[models.BankAccount]
		var fundingScheduleId models.ID[models.FundingSchedule]
		{ // Create the funding schedule under the first account.
			user, password := fixtures.GivenIHaveABasicAccount(t, app.Clock)
			link := fixtures.GivenIHaveAManualLink(t, app.Clock, user)
			bank := fixtures.GivenIHaveABankAccount(
				t,
				app.Clock,
				&link,
				models.DepositoryBankAccountType,
				models.CheckingBankAccountSubType,
			)
			token := GivenILogin(t, e, user.Login.Email, password)

			{ // Create the funding schedule.
				response := e.POST("/api/bank_accounts/{bankAccountId}/funding_schedules").
					WithPath("bankAccountId", bank.BankAccountId).
					WithCookie(TestCookieName, token).
					WithJSON(map[string]any{
						"name":        "Payday",
						"description": "15th and the Last day of every month",
						"ruleset":     FifthteenthAndLastDayOfEveryMonth,
					}).
					Expect()

				response.Status(http.StatusOK)
				response.JSON().Path("$.fundingScheduleId").String().NotEmpty()
				response.JSON().
					Path("$.bankAccountId").
					IsEqual(bank.BankAccountId)

				// Save the ID of the created funding schedule so we can use it below.
				fundingScheduleId = models.ID[models.FundingSchedule](
					response.JSON().Path("$.fundingScheduleId").String().Raw(),
				)
				bankAccountId = bank.BankAccountId
			}

			{ // Try to read it as the owning user, just to make sure it does work.
				response := e.GET("/api/bank_accounts/{bankAccountId}/funding_schedules/{fundingScheduleId}").
					WithPath("bankAccountId", bankAccountId).
					WithPath("fundingScheduleId", fundingScheduleId).
					WithCookie(TestCookieName, token).
					Expect()

				response.Status(http.StatusOK)
				response.JSON().
					Path("$.fundingScheduleId").
					IsEqual(fundingScheduleId)
				response.JSON().
					Path("$.bankAccountId").
					IsEqual(bank.BankAccountId)
			}
		}

		{ // Then try to read the funding schedule under another account.
			user, password := fixtures.GivenIHaveABasicAccount(t, app.Clock)
			token := GivenILogin(t, e, user.Login.Email, password)

			response := e.GET("/api/bank_accounts/{bankAccountId}/funding_schedules/{fundingScheduleId}").
				WithPath("bankAccountId", bankAccountId).
				WithPath("fundingScheduleId", fundingScheduleId).
				WithCookie(TestCookieName, token).
				Expect()

			response.Status(http.StatusNotFound)
			response.JSON().
				Path("$.error").
				String().
				IsEqual("failed to retrieve funding schedule: record does not exist")
		}
	})

	t.Run(
		"can retrieve a schedule by ID with a valid api key",
		func(t *testing.T) {
			t.Parallel()

			app, e := NewTestApplication(t)
			user, password := fixtures.GivenIHaveABasicAccount(t, app.Clock)
			link := fixtures.GivenIHaveAManualLink(t, app.Clock, user)
			bank := fixtures.GivenIHaveABankAccount(
				t,
				app.Clock,
				&link,
				models.DepositoryBankAccountType,
				models.CheckingBankAccountSubType,
			)
			token := GivenILogin(t, e, user.Login.Email, password)
			// The API key must belong to the same account that seeded the funding
			// schedule, so create it with the same token used below.
			apiKeyId, apiKeySecret := GivenIHaveAnApiKey(t, e, token)

			var fundingScheduleId models.ID[models.FundingSchedule]
			{ // Create the funding schedule.
				response := e.POST("/api/bank_accounts/{bankAccountId}/funding_schedules").
					WithPath("bankAccountId", bank.BankAccountId).
					WithCookie(TestCookieName, token).
					WithJSON(map[string]any{
						"name":        "Payday",
						"description": "15th and the Last day of every month",
						"ruleset":     FifthteenthAndLastDayOfEveryMonth,
					}).
					Expect()

				response.Status(http.StatusOK)
				response.JSON().Path("$.fundingScheduleId").String().IsASCII()
				response.JSON().
					Path("$.bankAccountId").
					IsEqual(bank.BankAccountId)

				// Save the ID of the created funding schedule so we can use it below.
				fundingScheduleId = models.ID[models.FundingSchedule](
					response.JSON().Path("$.fundingScheduleId").String().Raw(),
				)
			}

			response := e.GET("/api/bank_accounts/{bankAccountId}/funding_schedules/{fundingScheduleId}").
				WithPath("bankAccountId", bank.BankAccountId).
				WithPath("fundingScheduleId", fundingScheduleId).
				WithBasicAuth(apiKeyId, apiKeySecret).
				Expect()

			response.Status(http.StatusOK)
			response.JSON().
				Path("$.fundingScheduleId").
				IsEqual(fundingScheduleId)
			response.JSON().Path("$.bankAccountId").IsEqual(bank.BankAccountId)
		},
	)

	t.Run(
		"cannot retrieve a schedule by ID with an invalid api key",
		func(t *testing.T) {
			t.Parallel()

			_, e := NewTestApplication(t)

			response := e.GET("/api/bank_accounts/{bankAccountId}/funding_schedules/{fundingScheduleId}").
				WithPath("bankAccountId", "bac_fake").
				WithPath("fundingScheduleId", "fund_fake").
				WithBasicAuth("key_"+gofakeit.UUID(), gofakeit.UUID()).
				Expect()

			response.Status(http.StatusUnauthorized)
		},
	)
}

func TestGetFundingSchedules(t *testing.T) {
	t.Parallel()

	t.Run("can list schedules with a valid api key", func(t *testing.T) {
		t.Parallel()

		app, e := NewTestApplication(t)
		user, password := fixtures.GivenIHaveABasicAccount(t, app.Clock)
		link := fixtures.GivenIHaveAManualLink(t, app.Clock, user)
		bank := fixtures.GivenIHaveABankAccount(
			t,
			app.Clock,
			&link,
			models.DepositoryBankAccountType,
			models.CheckingBankAccountSubType,
		)
		fundingSchedule := fixtures.GivenIHaveAFundingSchedule(
			t,
			app.Clock,
			&bank,
			"FREQ=MONTHLY;INTERVAL=1;BYMONTHDAY=15,-1",
			false,
		)
		token := GivenILogin(t, e, user.Login.Email, password)
		// The API key must belong to the same account that seeded the funding
		// schedule, so create it with the same token used above.
		apiKeyId, apiKeySecret := GivenIHaveAnApiKey(t, e, token)

		response := e.GET("/api/bank_accounts/{bankAccountId}/funding_schedules").
			WithPath("bankAccountId", bank.BankAccountId).
			WithBasicAuth(apiKeyId, apiKeySecret).
			Expect()

		response.Status(http.StatusOK)
		response.JSON().Array().NotEmpty()
		response.JSON().
			Path("$[0].fundingScheduleId").
			IsEqual(fundingSchedule.FundingScheduleId)
		response.JSON().Path("$[0].bankAccountId").IsEqual(bank.BankAccountId)
	})

	t.Run("cannot list schedules with an invalid api key", func(t *testing.T) {
		t.Parallel()

		_, e := NewTestApplication(t)

		response := e.GET("/api/bank_accounts/{bankAccountId}/funding_schedules").
			WithPath("bankAccountId", "bac_fake").
			WithBasicAuth("key_"+gofakeit.UUID(), gofakeit.UUID()).
			Expect()

		response.Status(http.StatusUnauthorized)
	})
}
