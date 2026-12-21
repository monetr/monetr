package repository_test

import (
	"testing"
	"time"

	"github.com/benbjohnson/clock"
	"github.com/brianvoe/gofakeit/v7"
	"github.com/monetr/monetr/server/internal/fixtures"
	"github.com/monetr/monetr/server/internal/testutils"
	. "github.com/monetr/monetr/server/models"
	"github.com/monetr/monetr/server/repository"
	"github.com/stretchr/testify/assert"
)

func TestJobRepository_GetBankAccountsWithStaleSpending(t *testing.T) {
	t.Parallel()

	t.Run("simple", func(t *testing.T) {
		t.Parallel()

		clock := clock.NewMock()
		db := testutils.GetPgDatabase(t, testutils.IsolatedDatabase)

		jobRepo := repository.NewJobRepository(db, clock)
		user, _ := fixtures.GivenIHaveABasicAccount(t, clock)
		link := fixtures.GivenIHaveAPlaidLink(t, clock, user)
		bankAccount := fixtures.GivenIHaveABankAccount(
			t,
			clock,
			&link,
			DepositoryBankAccountType,
			CheckingBankAccountSubType,
		)

		timezone := testutils.MustEz(t, user.Account.GetTimezone)
		fundingRule := testutils.RuleToSet(
			t,
			timezone,
			"FREQ=MONTHLY;INTERVAL=1;BYMONTHDAY=15,-1",
			clock.Now(),
		)

		fundingSchedule := testutils.MustInsert(t, FundingSchedule{
			AccountId:              bankAccount.AccountId,
			BankAccountId:          bankAccount.BankAccountId,
			Name:                   "Payday",
			Description:            "Payday",
			RuleSet:                fundingRule,
			NextRecurrence:         fundingRule.After(clock.Now(), false),
			NextRecurrenceOriginal: fundingRule.After(clock.Now(), false),
		})

		spendingRule := testutils.RuleToSet(
			t,
			timezone,
			"FREQ=WEEKLY;INTERVAL=1;BYDAY=MO",
			clock.Now(),
		)
		spendingRule.DTStart(
			clock.Now().Add(-8 * 24 * time.Hour),
		) // Allow past times.
		spending := testutils.MustInsert(t, Spending{
			AccountId:         bankAccount.AccountId,
			BankAccountId:     bankAccount.BankAccountId,
			FundingScheduleId: fundingSchedule.FundingScheduleId,
			SpendingType:      SpendingTypeExpense,
			Name:              "Test Stale Expense",
			TargetAmount:      5000,
			CurrentAmount:     5000,
			RuleSet:           spendingRule,
			NextRecurrence: spendingRule.Before(
				clock.Now(),
				true,
			), // Make it so it recurs next in the past. (STALE)
			CreatedAt: clock.Now(),
		})

		result, err := jobRepo.GetBankAccountsWithStaleSpending(t.Context())
		assert.NoError(t, err, "must not return an error")
		assert.NotEmpty(t, result, "should return at least one expense")
		assert.Equal(t, spending.BankAccountId, result[0].BankAccountId)
	})

	t.Run("deleted bank account", func(t *testing.T) {
		t.Parallel()

		clock := clock.NewMock()
		db := testutils.GetPgDatabase(t, testutils.IsolatedDatabase)

		jobRepo := repository.NewJobRepository(db, clock)
		user, _ := fixtures.GivenIHaveABasicAccount(t, clock)
		link := fixtures.GivenIHaveAPlaidLink(t, clock, user)
		bankAccount := fixtures.GivenIHaveABankAccount(
			t,
			clock,
			&link,
			DepositoryBankAccountType,
			CheckingBankAccountSubType,
		)

		timezone := testutils.MustEz(t, user.Account.GetTimezone)
		fundingRule := testutils.RuleToSet(
			t,
			timezone,
			"FREQ=MONTHLY;INTERVAL=1;BYMONTHDAY=15,-1",
			clock.Now(),
		)

		fundingSchedule := testutils.MustInsert(t, FundingSchedule{
			AccountId:              bankAccount.AccountId,
			BankAccountId:          bankAccount.BankAccountId,
			Name:                   "Payday",
			Description:            "Payday",
			RuleSet:                fundingRule,
			NextRecurrence:         fundingRule.After(clock.Now(), false),
			NextRecurrenceOriginal: fundingRule.After(clock.Now(), false),
		})

		spendingRule := testutils.RuleToSet(
			t,
			timezone,
			"FREQ=WEEKLY;INTERVAL=1;BYDAY=MO",
			clock.Now(),
		)
		spendingRule.DTStart(
			clock.Now().Add(-8 * 24 * time.Hour),
		) // Allow past times.
		testutils.MustInsert(t, Spending{
			AccountId:         bankAccount.AccountId,
			BankAccountId:     bankAccount.BankAccountId,
			FundingScheduleId: fundingSchedule.FundingScheduleId,
			SpendingType:      SpendingTypeExpense,
			Name:              "Test Stale Expense",
			TargetAmount:      5000,
			CurrentAmount:     5000,
			RuleSet:           spendingRule,
			NextRecurrence: spendingRule.Before(
				clock.Now(),
				true,
			), // Make it so it recurs next in the past. (STALE)
			CreatedAt: clock.Now(),
		})

		{ // Before the bank account is deleted it should be picked up.
			result, err := jobRepo.GetBankAccountsWithStaleSpending(t.Context())
			assert.NoError(t, err, "must not return an error")
			assert.Len(
				t,
				result,
				1,
				"should return the bank account with the stale expense",
			)
		}

		bankAccount.DeletedAt = new(clock.Now())
		testutils.MustDBUpdate(t, &bankAccount)

		{ // Once it is deleted it should no longer be processed.
			result, err := jobRepo.GetBankAccountsWithStaleSpending(t.Context())
			assert.NoError(t, err, "must not return an error")
			assert.Empty(
				t,
				result,
				"deleted bank accounts should not be returned",
			)
		}
	})

	t.Run("past due goal", func(t *testing.T) {
		t.Parallel()

		clock := clock.NewMock()
		db := testutils.GetPgDatabase(t, testutils.IsolatedDatabase)

		jobRepo := repository.NewJobRepository(db, clock)
		user, _ := fixtures.GivenIHaveABasicAccount(t, clock)
		link := fixtures.GivenIHaveAPlaidLink(t, clock, user)
		bankAccount := fixtures.GivenIHaveABankAccount(
			t,
			clock,
			&link,
			DepositoryBankAccountType,
			CheckingBankAccountSubType,
		)

		timezone := testutils.MustEz(t, user.Account.GetTimezone)
		fundingRule := testutils.RuleToSet(
			t,
			timezone,
			"FREQ=MONTHLY;INTERVAL=1;BYMONTHDAY=15,-1",
			clock.Now(),
		)

		fundingSchedule := testutils.MustInsert(t, FundingSchedule{
			AccountId:              bankAccount.AccountId,
			BankAccountId:          bankAccount.BankAccountId,
			Name:                   "Payday",
			Description:            "Payday",
			RuleSet:                fundingRule,
			NextRecurrence:         fundingRule.After(clock.Now(), false),
			NextRecurrenceOriginal: fundingRule.After(clock.Now(), false),
		})

		// Goals have no recurrence rule, once their target date passes there is
		// nothing to bump it to. So they should never cause the bank account to be
		// processed for stale spending.
		testutils.MustInsert(t, Spending{
			AccountId:         bankAccount.AccountId,
			BankAccountId:     bankAccount.BankAccountId,
			FundingScheduleId: fundingSchedule.FundingScheduleId,
			SpendingType:      SpendingTypeGoal,
			Name:              "Past Due Goal",
			TargetAmount:      10000,
			CurrentAmount:     2000,
			NextRecurrence:    clock.Now().Add(-24 * time.Hour),
			CreatedAt:         clock.Now(),
		})

		result, err := jobRepo.GetBankAccountsWithStaleSpending(t.Context())
		assert.NoError(t, err, "must not return an error")
		assert.Empty(
			t,
			result,
			"a past due goal alone should not make the bank account stale",
		)
	})

	t.Run("past due goal with stale expense", func(t *testing.T) {
		t.Parallel()

		clock := clock.NewMock()
		db := testutils.GetPgDatabase(t, testutils.IsolatedDatabase)

		jobRepo := repository.NewJobRepository(db, clock)
		user, _ := fixtures.GivenIHaveABasicAccount(t, clock)
		link := fixtures.GivenIHaveAPlaidLink(t, clock, user)
		bankAccount := fixtures.GivenIHaveABankAccount(
			t,
			clock,
			&link,
			DepositoryBankAccountType,
			CheckingBankAccountSubType,
		)

		timezone := testutils.MustEz(t, user.Account.GetTimezone)
		fundingRule := testutils.RuleToSet(
			t,
			timezone,
			"FREQ=MONTHLY;INTERVAL=1;BYMONTHDAY=15,-1",
			clock.Now(),
		)

		fundingSchedule := testutils.MustInsert(t, FundingSchedule{
			AccountId:              bankAccount.AccountId,
			BankAccountId:          bankAccount.BankAccountId,
			Name:                   "Payday",
			Description:            "Payday",
			RuleSet:                fundingRule,
			NextRecurrence:         fundingRule.After(clock.Now(), false),
			NextRecurrenceOriginal: fundingRule.After(clock.Now(), false),
		})

		testutils.MustInsert(t, Spending{
			AccountId:         bankAccount.AccountId,
			BankAccountId:     bankAccount.BankAccountId,
			FundingScheduleId: fundingSchedule.FundingScheduleId,
			SpendingType:      SpendingTypeGoal,
			Name:              "Past Due Goal",
			TargetAmount:      10000,
			CurrentAmount:     2000,
			NextRecurrence:    clock.Now().Add(-24 * time.Hour),
			CreatedAt:         clock.Now(),
		})

		spendingRule := testutils.RuleToSet(
			t,
			timezone,
			"FREQ=WEEKLY;INTERVAL=1;BYDAY=MO",
			clock.Now(),
		)
		spendingRule.DTStart(
			clock.Now().Add(-8 * 24 * time.Hour),
		) // Allow past times.
		expense := testutils.MustInsert(t, Spending{
			AccountId:         bankAccount.AccountId,
			BankAccountId:     bankAccount.BankAccountId,
			FundingScheduleId: fundingSchedule.FundingScheduleId,
			SpendingType:      SpendingTypeExpense,
			Name:              "Test Stale Expense",
			TargetAmount:      5000,
			CurrentAmount:     5000,
			RuleSet:           spendingRule,
			NextRecurrence: spendingRule.Before(
				clock.Now(),
				true,
			), // Make it so it recurs next in the past. (STALE)
			CreatedAt: clock.Now(),
		})

		// The goal being excluded must not hide the stale expense on the same bank
		// account.
		result, err := jobRepo.GetBankAccountsWithStaleSpending(t.Context())
		assert.NoError(t, err, "must not return an error")
		assert.Len(
			t,
			result,
			1,
			"should return the bank account for the stale expense",
		)
		assert.Equal(t, expense.BankAccountId, result[0].BankAccountId)
	})
}

func TestJobRepository_GetFundingSchedulesToProcess(t *testing.T) {
	t.Parallel()

	t.Run("deleted bank account", func(t *testing.T) {
		t.Parallel()

		clock := clock.NewMock()
		db := testutils.GetPgDatabase(t, testutils.IsolatedDatabase)

		jobRepo := repository.NewJobRepository(db, clock)
		user, _ := fixtures.GivenIHaveABasicAccount(t, clock)
		link := fixtures.GivenIHaveAPlaidLink(t, clock, user)
		bankAccount := fixtures.GivenIHaveABankAccount(
			t,
			clock,
			&link,
			DepositoryBankAccountType,
			CheckingBankAccountSubType,
		)

		timezone := testutils.MustEz(t, user.Account.GetTimezone)
		fundingRule := testutils.RuleToSet(
			t,
			timezone,
			"FREQ=MONTHLY;INTERVAL=1;BYMONTHDAY=15,-1",
			clock.Now(),
		)

		fundingSchedule := testutils.MustInsert(t, FundingSchedule{
			AccountId:              bankAccount.AccountId,
			BankAccountId:          bankAccount.BankAccountId,
			Name:                   "Payday",
			Description:            "Payday",
			RuleSet:                fundingRule,
			NextRecurrence:         fundingRule.After(clock.Now(), false),
			NextRecurrenceOriginal: fundingRule.After(clock.Now(), false),
		})

		// Move past the next recurrence so the funding schedule is due.
		clock.Add(32 * 24 * time.Hour)

		{ // Before the bank account is deleted it should be picked up.
			result, err := jobRepo.GetFundingSchedulesToProcess(t.Context())
			assert.NoError(t, err, "must not return an error")
			assert.Len(
				t,
				result,
				1,
				"should return the bank account with the due funding schedule",
			)
			assert.Equal(t, bankAccount.BankAccountId, result[0].BankAccountId)
			assert.Equal(
				t,
				[]ID[FundingSchedule]{fundingSchedule.FundingScheduleId},
				result[0].FundingScheduleIds,
			)
		}

		bankAccount.DeletedAt = new(clock.Now())
		testutils.MustDBUpdate(t, &bankAccount)

		{ // Once it is deleted it should no longer be processed.
			result, err := jobRepo.GetFundingSchedulesToProcess(t.Context())
			assert.NoError(t, err, "must not return an error")
			assert.Empty(
				t,
				result,
				"deleted bank accounts should not be returned",
			)
		}
	})
}

func TestJobRepository_GetLinksForExpiredAccounts(t *testing.T) {
	t.Parallel()

	t.Run("subscribed account", func(t *testing.T) {
		t.Parallel()

		clock := clock.NewMock()
		db := testutils.GetPgDatabase(t, testutils.IsolatedDatabase)

		jobRepo := repository.NewJobRepository(db, clock)
		user, _ := fixtures.GivenIHaveABasicAccount(t, clock)
		link := fixtures.GivenIHaveAPlaidLink(t, clock, user)

		{ // Before updating the subscription
			result, err := jobRepo.GetLinksForExpiredAccounts(t.Context())
			assert.NoError(
				t,
				err,
				"should not have an error retrieving links for expired accounts",
			)
			assert.Empty(
				t,
				result,
				"there should not be any expired links at the moment",
			)
		}

		account := user.Account
		account.SubscriptionActiveUntil = new(clock.Now())
		testutils.MustDBUpdate(t, account)

		{ // After gaining a subscription, we should still not remove the account.
			result, err := jobRepo.GetLinksForExpiredAccounts(t.Context())
			assert.NoError(
				t,
				err,
				"should not have an error retrieving links for expired accounts",
			)
			assert.Empty(
				t,
				result,
				"there should not be any expired links at the moment",
			)
		}

		// But if the subscription has not been updated in 100 days, then we should.
		clock.Add(100 * 24 * time.Hour)

		{ // After updating the subscription
			result, err := jobRepo.GetLinksForExpiredAccounts(t.Context())
			assert.NoError(
				t,
				err,
				"should not have an error retrieving links for expired accounts",
			)
			assert.Len(t, result, 1, "should have one link that is expired")
			assert.EqualValues(
				t,
				link.LinkId,
				result[0].LinkId,
				"expired link should be the one created for this test",
			)
		}
	})

	t.Run("trial account", func(t *testing.T) {
		t.Parallel()

		clock := clock.NewMock()
		db := testutils.GetPgDatabase(t, testutils.IsolatedDatabase)

		jobRepo := repository.NewJobRepository(db, clock)
		user, _ := fixtures.GivenIHaveABasicAccount(t, clock)
		link := fixtures.GivenIHaveAPlaidLink(t, clock, user)

		// Update the account to be the same as it would be in a trial state.
		account := user.Account
		account.SubscriptionActiveUntil = nil
		account.SubscriptionStatus = nil
		account.StripeCustomerId = nil
		account.StripeSubscriptionId = nil
		account.TrialEndsAt = new(clock.Now().AddDate(0, 0, 30))
		testutils.MustDBUpdate(t, account)

		{ // Then check to make sure that we don't consider this an expired account.
			result, err := jobRepo.GetLinksForExpiredAccounts(t.Context())
			assert.NoError(
				t,
				err,
				"should not have an error retrieving links for expired accounts",
			)
			assert.Empty(
				t,
				result,
				"there should not be any expired links at the moment",
			)
		}

		// Move the clock forward 31 days. The trial has now expired.
		clock.Add(31 * 24 * time.Hour)
		{ // But the account is not yet eligible for removal.
			result, err := jobRepo.GetLinksForExpiredAccounts(t.Context())
			assert.NoError(
				t,
				err,
				"should not have an error retrieving links for expired accounts",
			)
			assert.Empty(
				t,
				result,
				"there should not be any expired links at the moment",
			)
		}

		// Move the clock forward 100 days, now the account should be eligible.
		clock.Add(100 * 24 * time.Hour)

		{ // 131 days after signup the account is now eligible for removal.
			result, err := jobRepo.GetLinksForExpiredAccounts(t.Context())
			assert.NoError(
				t,
				err,
				"should not have an error retrieving links for expired accounts",
			)
			assert.Len(t, result, 1, "should have one link that is expired")
			assert.EqualValues(
				t,
				link.LinkId,
				result[0].LinkId,
				"expired link should be the one created for this test",
			)
		}
	})

	t.Run("trial then subscribe", func(t *testing.T) {
		t.Parallel()

		clock := clock.NewMock()
		db := testutils.GetPgDatabase(t, testutils.IsolatedDatabase)

		jobRepo := repository.NewJobRepository(db, clock)
		user, _ := fixtures.GivenIHaveABasicAccount(t, clock)
		link := fixtures.GivenIHaveAPlaidLink(t, clock, user)

		// Update the account to be the same as it would be in a trial state.
		account := user.Account
		account.SubscriptionActiveUntil = nil
		account.SubscriptionStatus = nil
		account.StripeCustomerId = nil
		account.StripeSubscriptionId = nil
		account.TrialEndsAt = new(clock.Now().AddDate(0, 0, 30))
		testutils.MustDBUpdate(t, account)

		// When the account is first created and still trialing, we don't want to
		// delete the data.
		{ // Then check to make sure that we don't consider this an expired account.
			result, err := jobRepo.GetLinksForExpiredAccounts(t.Context())
			assert.NoError(
				t,
				err,
				"should not have an error retrieving links for expired accounts",
			)
			assert.Empty(
				t,
				result,
				"there should not be any expired links at the moment",
			)
		}

		// Move the clock forward 31 days. The trial has now expired.
		clock.Add(31 * 24 * time.Hour)
		{ // But the account is not yet eligible for removal.
			result, err := jobRepo.GetLinksForExpiredAccounts(t.Context())
			assert.NoError(
				t,
				err,
				"should not have an error retrieving links for expired accounts",
			)
			assert.Empty(
				t,
				result,
				"there should not be any expired links at the moment",
			)
		}

		// On the 31st day the account becomes a subscriber. So we push their active
		// until date out 30 days.
		account.SubscriptionActiveUntil = new(clock.Now().AddDate(0, 0, 30))

		// We are now 62 days after the account was originally created. We should
		// still not remove the account, even though their subscrition just expired
		// yesterday.
		clock.Add(31 * 24 * time.Hour)
		{ // But the account is not yet eligible for removal.
			result, err := jobRepo.GetLinksForExpiredAccounts(t.Context())
			assert.NoError(
				t,
				err,
				"should not have an error retrieving links for expired accounts",
			)
			assert.Empty(
				t,
				result,
				"there should not be any expired links at the moment",
			)
		}

		// But 100 days after the subscription expires, or 162 days after the
		// account was originally created; it is now safe to remove the link data.
		clock.Add(100 * 24 * time.Hour)
		{
			result, err := jobRepo.GetLinksForExpiredAccounts(t.Context())
			assert.NoError(
				t,
				err,
				"should not have an error retrieving links for expired accounts",
			)
			assert.Len(t, result, 1, "should have one link that is expired")
			assert.EqualValues(
				t,
				link.LinkId,
				result[0].LinkId,
				"expired link should be the one created for this test",
			)
		}
	})
}

func TestJobRepository_GetAccountsWithTooManyFiles(t *testing.T) {
	t.Parallel()

	t.Run("simple", func(t *testing.T) {
		t.Parallel()

		clock := clock.NewMock()
		db := testutils.GetPgDatabase(t, testutils.IsolatedDatabase)

		jobRepo := repository.NewJobRepository(db, clock)
		user, _ := fixtures.GivenIHaveABasicAccount(t, clock)
		link := fixtures.GivenIHaveAPlaidLink(t, clock, user)
		bankAccount := fixtures.GivenIHaveABankAccount(
			t,
			clock,
			&link,
			DepositoryBankAccountType,
			CheckingBankAccountSubType,
		)

		{
			// Check before we create the files, there shouldn't be any accounts right
			// now.
			tooMany, err := jobRepo.GetAccountsWithTooManyFiles(t.Context())
			assert.NoError(
				t,
				err,
				"should not return an error looking for too many files",
			)
			assert.Empty(
				t,
				tooMany,
				"there should not be any accounts with too many files",
			)
		}

		// Create a ton of files in a single account
		for i := 0; i < 100; i++ {
			testutils.MustDBInsert(t, &File{
				AccountId:   bankAccount.AccountId,
				Kind:        "transactions/uploads",
				Name:        gofakeit.UUID(),
				ContentType: "text/csv",
				Size:        100,
				CreatedAt:   time.Now(),
				CreatedBy:   user.UserId,
			})
		}

		{
			// Now that some files exist we check again.
			tooMany, err := jobRepo.GetAccountsWithTooManyFiles(t.Context())
			assert.NoError(
				t,
				err,
				"should not return an error looking for too many files",
			)
			assert.EqualValues(t, []repository.AccountWithTooManyFiles{
				{
					AccountId: bankAccount.AccountId,
					Count:     100,
				},
			}, tooMany, "should have 100 files now")
		}
	})
}

func TestJobRepository_GetLunchFlowAccountsToSync(t *testing.T) {
	t.Parallel()

	t.Run("simple", func(t *testing.T) {
		t.Parallel()

		clock := clock.NewMock()
		db := testutils.GetPgDatabase(t, testutils.IsolatedDatabase)

		jobRepo := repository.NewJobRepository(db, clock)
		user, _ := fixtures.GivenIHaveABasicAccount(t, clock)
		link := fixtures.GivenIHaveALunchFlowLink(t, clock, user)
		bankAccount := fixtures.GivenIHaveALunchFlowBankAccount(t, clock, &link)

		{
			result, err := jobRepo.GetLunchFlowAccountsToSync(t.Context())
			assert.NoError(t, err, "must not return an error")
			assert.Len(
				t,
				result,
				1,
				"should return one lunch flow bank account",
			)
			assert.EqualValues(
				t,
				bankAccount.BankAccountId,
				result[0].BankAccountId,
				"returned bank account must match",
			)
		}

		// Once an attempt is made recently, it should not be returned.
		link.LunchFlowLink.LastAttemptedUpdate = new(clock.Now())
		testutils.MustDBUpdate(t, link.LunchFlowLink)

		{
			result, err := jobRepo.GetLunchFlowAccountsToSync(t.Context())
			assert.NoError(t, err, "must not return an error")
			assert.Empty(
				t,
				result,
				"should not return bank accounts updated in the past 6 hours",
			)
		}

		// After 6+ hours the link should be eligible again.
		clock.Add(7 * time.Hour)

		{
			result, err := jobRepo.GetLunchFlowAccountsToSync(t.Context())
			assert.NoError(t, err, "must not return an error")
			assert.Len(
				t,
				result,
				1,
				"should return one lunch flow bank account after waiting",
			)
			assert.EqualValues(
				t,
				bankAccount.BankAccountId,
				result[0].BankAccountId,
				"returned bank account must match",
			)
		}
	})
}

func TestJobRepository_GetStaleSimpleFinLinks(t *testing.T) {
	t.Parallel()

	t.Run("pending older than a day", func(t *testing.T) {
		t.Parallel()

		clock := clock.NewMock()
		db := testutils.GetPgDatabase(t, testutils.IsolatedDatabase)

		jobRepo := repository.NewJobRepository(db, clock)
		user, _ := fixtures.GivenIHaveABasicAccount(t, clock)
		link := fixtures.GivenIHaveASimpleFinLink(t, clock, user)
		link.SimpleFinLink.Status = SimpleFinLinkStatusPending
		testutils.MustDBUpdate(t, link.SimpleFinLink)

		clock.Add(25 * time.Hour)

		result, err := jobRepo.GetStaleSimpleFinLinks(t.Context())
		assert.NoError(t, err, "must not return an error")
		assert.Len(t, result, 1, "should return the stale simplefin link")
		assert.Equal(
			t,
			*link.SimpleFinLinkId,
			result[0].SimpleFinLinkId,
			"returned simplefin link must match",
		)
	})

	t.Run("pending newer than a day", func(t *testing.T) {
		t.Parallel()

		clock := clock.NewMock()
		db := testutils.GetPgDatabase(t, testutils.IsolatedDatabase)

		jobRepo := repository.NewJobRepository(db, clock)
		user, _ := fixtures.GivenIHaveABasicAccount(t, clock)
		link := fixtures.GivenIHaveASimpleFinLink(t, clock, user)
		link.SimpleFinLink.Status = SimpleFinLinkStatusPending
		testutils.MustDBUpdate(t, link.SimpleFinLink)

		clock.Add(23 * time.Hour)

		result, err := jobRepo.GetStaleSimpleFinLinks(t.Context())
		assert.NoError(t, err, "must not return an error")
		assert.Empty(
			t,
			result,
			"should not return a pending link that is not stale yet",
		)
	})

	t.Run("active older than a day", func(t *testing.T) {
		t.Parallel()

		clock := clock.NewMock()
		db := testutils.GetPgDatabase(t, testutils.IsolatedDatabase)

		jobRepo := repository.NewJobRepository(db, clock)
		user, _ := fixtures.GivenIHaveABasicAccount(t, clock)
		fixtures.GivenIHaveASimpleFinLink(t, clock, user)

		clock.Add(25 * time.Hour)

		result, err := jobRepo.GetStaleSimpleFinLinks(t.Context())
		assert.NoError(t, err, "must not return an error")
		assert.Empty(t, result, "should not return active links")
	})
}

func TestJobRepository_GetSimpleFinLinksToSync(t *testing.T) {
	t.Parallel()

	t.Run("never attempted", func(t *testing.T) {
		t.Parallel()

		clock := clock.NewMock()
		db := testutils.GetPgDatabase(t, testutils.IsolatedDatabase)

		jobRepo := repository.NewJobRepository(db, clock)
		user, _ := fixtures.GivenIHaveABasicAccount(t, clock)
		link := fixtures.GivenIHaveASimpleFinLink(t, clock, user)
		fixtures.GivenIHaveASimpleFinBankAccount(t, clock, &link)

		result, err := jobRepo.GetSimpleFinLinksToSync(t.Context())
		assert.NoError(t, err, "must not return an error")
		assert.Len(t, result, 1, "should return the simplefin link")
		assert.EqualValues(
			t,
			link.AccountId,
			result[0].AccountId,
			"returned account must match",
		)
		assert.EqualValues(
			t,
			link.LinkId,
			result[0].LinkId,
			"returned link must match",
		)
	})

	t.Run("recently attempted", func(t *testing.T) {
		t.Parallel()

		clock := clock.NewMock()
		db := testutils.GetPgDatabase(t, testutils.IsolatedDatabase)

		jobRepo := repository.NewJobRepository(db, clock)
		user, _ := fixtures.GivenIHaveABasicAccount(t, clock)
		link := fixtures.GivenIHaveASimpleFinLink(t, clock, user)
		fixtures.GivenIHaveASimpleFinBankAccount(t, clock, &link)

		link.SimpleFinLink.LastAttemptedUpdate = new(clock.Now())
		testutils.MustDBUpdate(t, link.SimpleFinLink)

		clock.Add(1 * time.Hour)

		{
			result, err := jobRepo.GetSimpleFinLinksToSync(t.Context())
			assert.NoError(t, err, "must not return an error")
			assert.Empty(
				t,
				result,
				"should not return links attempted in the past 6 hours",
			)
		}

		// After 6+ hours the link should be eligible again.
		clock.Add(6 * time.Hour)

		{
			result, err := jobRepo.GetSimpleFinLinksToSync(t.Context())
			assert.NoError(t, err, "must not return an error")
			assert.Len(
				t,
				result,
				1,
				"should return the simplefin link after waiting",
			)
			assert.EqualValues(
				t,
				link.LinkId,
				result[0].LinkId,
				"returned link must match",
			)
		}
	})

	t.Run("links that are not active", func(t *testing.T) {
		t.Parallel()

		clock := clock.NewMock()
		db := testutils.GetPgDatabase(t, testutils.IsolatedDatabase)

		jobRepo := repository.NewJobRepository(db, clock)
		user, _ := fixtures.GivenIHaveABasicAccount(t, clock)
		link := fixtures.GivenIHaveASimpleFinLink(t, clock, user)
		fixtures.GivenIHaveASimpleFinBankAccount(t, clock, &link)

		for _, status := range []SimpleFinLinkStatus{
			SimpleFinLinkStatusError,
			SimpleFinLinkStatusPending,
			SimpleFinLinkStatusDeactivated,
		} {
			link.SimpleFinLink.Status = status
			testutils.MustDBUpdate(t, link.SimpleFinLink)

			result, err := jobRepo.GetSimpleFinLinksToSync(t.Context())
			assert.NoError(t, err, "must not return an error")
			assert.Empty(
				t,
				result,
				"should not return a link with status %s",
				status,
			)
		}
	})

	t.Run("every bank account is inactive", func(t *testing.T) {
		t.Parallel()

		clock := clock.NewMock()
		db := testutils.GetPgDatabase(t, testutils.IsolatedDatabase)

		jobRepo := repository.NewJobRepository(db, clock)
		user, _ := fixtures.GivenIHaveABasicAccount(t, clock)
		link := fixtures.GivenIHaveASimpleFinLink(t, clock, user)
		bankAccount := fixtures.GivenIHaveASimpleFinBankAccount(t, clock, &link)

		bankAccount.SimpleFinBankAccount.Status = SimpleFinBankAccountStatusInactive
		testutils.MustDBUpdate(t, bankAccount.SimpleFinBankAccount)

		result, err := jobRepo.GetSimpleFinLinksToSync(t.Context())
		assert.NoError(t, err, "must not return an error")
		assert.Empty(
			t,
			result,
			"should not return a link with no active bank accounts",
		)
	})

	t.Run(
		"one row for a link with two active bank accounts",
		func(t *testing.T) {
			t.Parallel()

			clock := clock.NewMock()
			db := testutils.GetPgDatabase(t, testutils.IsolatedDatabase)

			jobRepo := repository.NewJobRepository(db, clock)
			user, _ := fixtures.GivenIHaveABasicAccount(t, clock)
			link := fixtures.GivenIHaveASimpleFinLink(t, clock, user)
			fixtures.GivenIHaveASimpleFinBankAccount(t, clock, &link)
			fixtures.GivenIHaveASimpleFinBankAccount(t, clock, &link)

			result, err := jobRepo.GetSimpleFinLinksToSync(t.Context())
			assert.NoError(t, err, "must not return an error")
			assert.Len(t, result, 1, "should only return the link once")
			assert.EqualValues(
				t,
				link.LinkId,
				result[0].LinkId,
				"returned link must match",
			)
		},
	)

	t.Run("link converted to manual", func(t *testing.T) {
		t.Parallel()

		clock := clock.NewMock()
		db := testutils.GetPgDatabase(t, testutils.IsolatedDatabase)

		jobRepo := repository.NewJobRepository(db, clock)
		user, _ := fixtures.GivenIHaveABasicAccount(t, clock)
		link := fixtures.GivenIHaveASimpleFinLink(t, clock, user)
		fixtures.GivenIHaveASimpleFinBankAccount(t, clock, &link)

		link.LinkType = ManualLinkType
		testutils.MustDBUpdate(t, &link)

		result, err := jobRepo.GetSimpleFinLinksToSync(t.Context())
		assert.NoError(t, err, "must not return an error")
		assert.Empty(
			t,
			result,
			"should not return a link that was converted to manual",
		)
	})
}
