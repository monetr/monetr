package spending_jobs_test

import (
	"errors"
	"testing"
	"time"

	"github.com/benbjohnson/clock"
	"github.com/monetr/monetr/server/internal/fixtures"
	"github.com/monetr/monetr/server/internal/mockgen"
	"github.com/monetr/monetr/server/internal/mockqueue"
	"github.com/monetr/monetr/server/internal/testutils"
	"github.com/monetr/monetr/server/models"
	"github.com/monetr/monetr/server/repository"
	"github.com/monetr/monetr/server/spending/spending_jobs"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

func TestProcessSpending(t *testing.T) {
	t.Parallel()

	t.Run("fix stale spending", func(t *testing.T) {
		t.Parallel()

		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		clock := clock.NewMock()
		log, hook := testutils.GetTestLog(t)
		db := testutils.GetPgDatabase(t)

		user, _ := fixtures.GivenIHaveABasicAccount(t, clock)
		link := fixtures.GivenIHaveAPlaidLink(t, clock, user)
		bankAccount := fixtures.GivenIHaveABankAccount(
			t,
			clock,
			&link,
			models.DepositoryBankAccountType,
			models.CheckingBankAccountSubType,
		)
		timezone := testutils.MustEz(t, user.Account.GetTimezone)

		fundingRule := testutils.RuleToSet(
			t,
			timezone,
			"FREQ=MONTHLY;INTERVAL=1;BYMONTHDAY=15,-1",
			clock.Now(),
		)
		fundingSchedule := testutils.MustInsert(t, models.FundingSchedule{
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
		spending := testutils.MustInsert(t, models.Spending{
			AccountId:         bankAccount.AccountId,
			BankAccountId:     bankAccount.BankAccountId,
			FundingScheduleId: fundingSchedule.FundingScheduleId,
			SpendingType:      models.SpendingTypeExpense,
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

		{
			context := mockgen.NewMockContext(ctrl)
			context.EXPECT().Clock().Return(clock).AnyTimes()
			context.EXPECT().DB().Return(db).AnyTimes()
			context.EXPECT().Log().Return(log).AnyTimes()
			context.EXPECT().
				RunInTransaction(gomock.Any(), gomock.Any()).
				Times(1)

			// First time, no notifications should be enqueued and we should not have
			// an error.
			err := spending_jobs.ProcessSpending(
				mockqueue.NewMockContext(context),
				spending_jobs.ProcessSpendingArguments{
					AccountId:     spending.AccountId,
					BankAccountId: spending.BankAccountId,
				},
			)
			assert.NoError(t, err, "should run job successfully")
		}

		testutils.MustHaveLogMessage(t, hook, "updating stale spending objects")

		updatedSpending := testutils.MustRetrieve(t, spending)
		assert.Greater(
			t,
			updatedSpending.NextRecurrence,
			spending.NextRecurrence,
			"make sure the next recurrence field was updated",
		)
	})

	t.Run(
		"auto creates transaction for stale expense on manual link",
		func(t *testing.T) {
			t.Parallel()

			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			clock := clock.NewMock()
			log := testutils.GetLog(t)
			db := testutils.GetPgDatabase(t)

			user, _ := fixtures.GivenIHaveABasicAccount(t, clock)
			link := fixtures.GivenIHaveAManualLink(t, clock, user)
			bankAccount := fixtures.GivenIHaveABankAccount(
				t,
				clock,
				&link,
				models.DepositoryBankAccountType,
				models.CheckingBankAccountSubType,
			)
			timezone := testutils.MustEz(t, user.Account.GetTimezone)

			fundingRule := testutils.RuleToSet(
				t,
				timezone,
				"FREQ=MONTHLY;INTERVAL=1;BYMONTHDAY=15,-1",
				clock.Now(),
			)
			fundingSchedule := testutils.MustInsert(t, models.FundingSchedule{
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
			expectedDueDate := spendingRule.Before(clock.Now(), true)
			spending := testutils.MustInsert(t, models.Spending{
				AccountId:             bankAccount.AccountId,
				BankAccountId:         bankAccount.BankAccountId,
				FundingScheduleId:     fundingSchedule.FundingScheduleId,
				SpendingType:          models.SpendingTypeExpense,
				Name:                  "Auto Expense",
				TargetAmount:          5000,
				CurrentAmount:         5000,
				RuleSet:               spendingRule,
				NextRecurrence:        expectedDueDate, // Make it so it recurs next in the past. (STALE)
				AutoCreateTransaction: true,
				CreatedAt:             clock.Now(),
			})

			{
				context := mockgen.NewMockContext(ctrl)
				context.EXPECT().Clock().Return(clock).AnyTimes()
				context.EXPECT().DB().Return(db).AnyTimes()
				context.EXPECT().Log().Return(log).AnyTimes()
				context.EXPECT().
					RunInTransaction(gomock.Any(), gomock.Any()).
					Times(1)

				err := spending_jobs.ProcessSpending(
					mockqueue.NewMockContext(context),
					spending_jobs.ProcessSpendingArguments{
						AccountId:     spending.AccountId,
						BankAccountId: spending.BankAccountId,
					},
				)
				assert.NoError(t, err, "should run job successfully")
			}

			// Verify the expense was allocated to the new transaction.
			updatedSpending := testutils.MustRetrieve(t, spending)
			assert.EqualValues(
				t,
				int64(0),
				updatedSpending.CurrentAmount,
				"current amount should have been deducted",
			)

			// Verify the bank account balance was decremented by the target amount.
			updatedBankAccount := testutils.MustRetrieve(t, bankAccount)
			assert.EqualValues(
				t,
				bankAccount.AvailableBalance-5000,
				updatedBankAccount.AvailableBalance,
				"available balance should have been decremented",
			)
			assert.EqualValues(
				t,
				bankAccount.CurrentBalance-5000,
				updatedBankAccount.CurrentBalance,
				"current balance should have been decremented",
			)

			// Verify a transaction was created for the expense.
			repo := repository.NewRepositoryFromSession(
				clock,
				user.UserId,
				user.AccountId,
				db,
				log,
			)
			transactions, err := repo.GetTransactions(
				t.Context(),
				bankAccount.BankAccountId,
				100,
				0,
			)
			assert.NoError(t, err, "should retrieve transactions")
			assert.Len(
				t,
				transactions,
				1,
				"exactly one transaction should have been created",
			)
			assert.EqualValues(
				t,
				int64(5000),
				transactions[0].Amount,
				"transaction amount should match the expense target",
			)
			assert.Equal(
				t,
				models.TransactionSourceManual,
				transactions[0].Source,
				"transaction source should be manual",
			)
			assert.Equal(
				t,
				spending.Name,
				transactions[0].Name,
				"transaction name should match the expense name",
			)
			assert.NotNil(
				t,
				transactions[0].SpendingId,
				"transaction should be allocated to a spending",
			)
			assert.Equal(
				t,
				spending.SpendingId,
				*transactions[0].SpendingId,
				"transaction should be allocated to the auto-create expense",
			)
			assert.True(
				t,
				transactions[0].Date.Equal(expectedDueDate),
				"transaction date should match the expense due date",
			)
		},
	)

	t.Run(
		"does not auto create transaction on non-manual link",
		func(t *testing.T) {
			t.Parallel()

			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			clock := clock.NewMock()
			log := testutils.GetLog(t)
			db := testutils.GetPgDatabase(t)

			user, _ := fixtures.GivenIHaveABasicAccount(t, clock)
			link := fixtures.GivenIHaveAPlaidLink(t, clock, user)
			bankAccount := fixtures.GivenIHaveABankAccount(
				t,
				clock,
				&link,
				models.DepositoryBankAccountType,
				models.CheckingBankAccountSubType,
			)
			timezone := testutils.MustEz(t, user.Account.GetTimezone)

			fundingRule := testutils.RuleToSet(
				t,
				timezone,
				"FREQ=MONTHLY;INTERVAL=1;BYMONTHDAY=15,-1",
				clock.Now(),
			)
			fundingSchedule := testutils.MustInsert(t, models.FundingSchedule{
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
			spendingRule.DTStart(clock.Now().Add(-8 * 24 * time.Hour))
			spending := testutils.MustInsert(t, models.Spending{
				AccountId:             bankAccount.AccountId,
				BankAccountId:         bankAccount.BankAccountId,
				FundingScheduleId:     fundingSchedule.FundingScheduleId,
				SpendingType:          models.SpendingTypeExpense,
				Name:                  "Plaid Expense",
				TargetAmount:          5000,
				CurrentAmount:         5000,
				RuleSet:               spendingRule,
				NextRecurrence:        spendingRule.Before(clock.Now(), true),
				AutoCreateTransaction: true,
				CreatedAt:             clock.Now(),
			})

			{
				context := mockgen.NewMockContext(ctrl)
				context.EXPECT().Clock().Return(clock).AnyTimes()
				context.EXPECT().DB().Return(db).AnyTimes()
				context.EXPECT().Log().Return(log).AnyTimes()
				context.EXPECT().
					RunInTransaction(gomock.Any(), gomock.Any()).
					Times(1)

				err := spending_jobs.ProcessSpending(
					mockqueue.NewMockContext(context),
					spending_jobs.ProcessSpendingArguments{
						AccountId:     spending.AccountId,
						BankAccountId: spending.BankAccountId,
					},
				)
				assert.NoError(t, err, "should run job successfully")
			}

			// Verify the expense was not deducted from on a non-manual link.
			updatedSpending := testutils.MustRetrieve(t, spending)
			assert.EqualValues(
				t,
				int64(5000),
				updatedSpending.CurrentAmount,
				"current amount should not change on a non-manual link",
			)

			// Verify the bank account balance did not change.
			updatedBankAccount := testutils.MustRetrieve(t, bankAccount)
			assert.EqualValues(
				t,
				bankAccount.AvailableBalance,
				updatedBankAccount.AvailableBalance,
				"available balance should not change",
			)
			assert.EqualValues(
				t,
				bankAccount.CurrentBalance,
				updatedBankAccount.CurrentBalance,
				"current balance should not change",
			)

			// Verify no transactions were created.
			repo := repository.NewRepositoryFromSession(
				clock,
				user.UserId,
				user.AccountId,
				db,
				log,
			)
			transactions, err := repo.GetTransactions(
				t.Context(),
				bankAccount.BankAccountId,
				100,
				0,
			)
			assert.NoError(t, err, "should retrieve transactions")
			assert.Empty(
				t,
				transactions,
				"no transactions should have been created on a non-manual link",
			)
		},
	)

	t.Run("does not auto create transaction for goal", func(t *testing.T) {
		t.Parallel()

		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		clock := clock.NewMock()
		log := testutils.GetLog(t)
		db := testutils.GetPgDatabase(t)

		user, _ := fixtures.GivenIHaveABasicAccount(t, clock)
		link := fixtures.GivenIHaveAManualLink(t, clock, user)
		bankAccount := fixtures.GivenIHaveABankAccount(
			t,
			clock,
			&link,
			models.DepositoryBankAccountType,
			models.CheckingBankAccountSubType,
		)
		timezone := testutils.MustEz(t, user.Account.GetTimezone)

		fundingRule := testutils.RuleToSet(
			t,
			timezone,
			"FREQ=MONTHLY;INTERVAL=1;BYMONTHDAY=15,-1",
			clock.Now(),
		)
		fundingSchedule := testutils.MustInsert(t, models.FundingSchedule{
			AccountId:              bankAccount.AccountId,
			BankAccountId:          bankAccount.BankAccountId,
			Name:                   "Payday",
			Description:            "Payday",
			RuleSet:                fundingRule,
			NextRecurrence:         fundingRule.After(clock.Now(), false),
			NextRecurrenceOriginal: fundingRule.After(clock.Now(), false),
		})

		// Goals do not use a recurrence rule, but they have a single NextRecurrence
		// in the past to make them stale.
		goal := testutils.MustInsert(t, models.Spending{
			AccountId:             bankAccount.AccountId,
			BankAccountId:         bankAccount.BankAccountId,
			FundingScheduleId:     fundingSchedule.FundingScheduleId,
			SpendingType:          models.SpendingTypeGoal,
			Name:                  "Auto Goal",
			TargetAmount:          5000,
			CurrentAmount:         5000,
			NextRecurrence:        clock.Now().Add(-24 * time.Hour),
			AutoCreateTransaction: true, // Defensive: jobs must skip goals even if the flag was set somehow.
			CreatedAt:             clock.Now(),
		})

		{
			context := mockgen.NewMockContext(ctrl)
			context.EXPECT().Clock().Return(clock).AnyTimes()
			context.EXPECT().DB().Return(db).AnyTimes()
			context.EXPECT().Log().Return(log).AnyTimes()
			context.EXPECT().
				RunInTransaction(gomock.Any(), gomock.Any()).
				Times(1)

			err := spending_jobs.ProcessSpending(
				mockqueue.NewMockContext(context),
				spending_jobs.ProcessSpendingArguments{
					AccountId:     goal.AccountId,
					BankAccountId: goal.BankAccountId,
				},
			)
			assert.NoError(t, err, "should run job successfully")
		}

		// Verify the goal was not deducted from.
		updatedGoal := testutils.MustRetrieve(t, goal)
		assert.EqualValues(
			t,
			int64(5000),
			updatedGoal.CurrentAmount,
			"current amount should not change for a goal",
		)

		// Verify the bank account balance did not change.
		updatedBankAccount := testutils.MustRetrieve(t, bankAccount)
		assert.EqualValues(
			t,
			bankAccount.AvailableBalance,
			updatedBankAccount.AvailableBalance,
			"available balance should not change",
		)
		assert.EqualValues(
			t,
			bankAccount.CurrentBalance,
			updatedBankAccount.CurrentBalance,
			"current balance should not change",
		)

		// Verify no transactions were created.
		repo := repository.NewRepositoryFromSession(
			clock,
			user.UserId,
			user.AccountId,
			db,
			log,
		)
		transactions, err := repo.GetTransactions(
			t.Context(),
			bankAccount.BankAccountId,
			100,
			0,
		)
		assert.NoError(t, err, "should retrieve transactions")
		assert.Empty(
			t,
			transactions,
			"no transactions should have been created for a goal",
		)
	})

	t.Run("does not touch past due goal", func(t *testing.T) {
		t.Parallel()

		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		clock := clock.NewMock()
		log := testutils.GetLog(t)
		db := testutils.GetPgDatabase(t)

		user, _ := fixtures.GivenIHaveABasicAccount(t, clock)
		link := fixtures.GivenIHaveAPlaidLink(t, clock, user)
		bankAccount := fixtures.GivenIHaveABankAccount(
			t,
			clock,
			&link,
			models.DepositoryBankAccountType,
			models.CheckingBankAccountSubType,
		)
		timezone := testutils.MustEz(t, user.Account.GetTimezone)

		fundingRule := testutils.RuleToSet(
			t,
			timezone,
			"FREQ=MONTHLY;INTERVAL=1;BYMONTHDAY=15,-1",
			clock.Now(),
		)
		fundingSchedule := testutils.MustInsert(t, models.FundingSchedule{
			AccountId:              bankAccount.AccountId,
			BankAccountId:          bankAccount.BankAccountId,
			Name:                   "Payday",
			Description:            "Payday",
			RuleSet:                fundingRule,
			NextRecurrence:         fundingRule.After(clock.Now(), false),
			NextRecurrenceOriginal: fundingRule.After(clock.Now(), false),
		})

		// Goals have no recurrence rule, once the target date passes there is
		// nothing to bump it forward to. Previously the job would rewrite the goal
		// with the same past date every run, which kept the bank account stale
		// forever.
		goal := testutils.MustInsert(t, models.Spending{
			AccountId:              bankAccount.AccountId,
			BankAccountId:          bankAccount.BankAccountId,
			FundingScheduleId:      fundingSchedule.FundingScheduleId,
			SpendingType:           models.SpendingTypeGoal,
			Name:                   "Past Due Goal",
			TargetAmount:           10000,
			CurrentAmount:          2000,
			NextContributionAmount: 1000,
			NextRecurrence:         clock.Now().Add(-24 * time.Hour),
			CreatedAt:              clock.Now(),
		})

		// A stale expense on the same bank account so the job actually has work to
		// do, the goal must be left alone while the expense is still processed.
		spendingRule := testutils.RuleToSet(
			t,
			timezone,
			"FREQ=WEEKLY;INTERVAL=1;BYDAY=MO",
			clock.Now(),
		)
		spendingRule.DTStart(
			clock.Now().Add(-8 * 24 * time.Hour),
		) // Allow past times.
		expense := testutils.MustInsert(t, models.Spending{
			AccountId:         bankAccount.AccountId,
			BankAccountId:     bankAccount.BankAccountId,
			FundingScheduleId: fundingSchedule.FundingScheduleId,
			SpendingType:      models.SpendingTypeExpense,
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

		{
			context := mockgen.NewMockContext(ctrl)
			context.EXPECT().Clock().Return(clock).AnyTimes()
			context.EXPECT().DB().Return(db).AnyTimes()
			context.EXPECT().Log().Return(log).AnyTimes()
			context.EXPECT().
				RunInTransaction(gomock.Any(), gomock.Any()).
				Times(1)

			err := spending_jobs.ProcessSpending(
				mockqueue.NewMockContext(context),
				spending_jobs.ProcessSpendingArguments{
					AccountId:     bankAccount.AccountId,
					BankAccountId: bankAccount.BankAccountId,
				},
			)
			assert.NoError(t, err, "should run job successfully")
		}

		updatedExpense := testutils.MustRetrieve(t, expense)
		assert.Greater(
			t,
			updatedExpense.NextRecurrence,
			expense.NextRecurrence,
			"stale expense should still be bumped forward",
		)

		updatedGoal := testutils.MustRetrieve(t, goal)
		assert.True(
			t,
			goal.NextRecurrence.Equal(updatedGoal.NextRecurrence),
			"goal next recurrence should not change",
		)
		assert.Nil(
			t,
			updatedGoal.LastRecurrence,
			"goal last recurrence should not be set",
		)
		assert.EqualValues(
			t,
			goal.NextContributionAmount,
			updatedGoal.NextContributionAmount,
			"goal contribution should not be recalculated",
		)
		assert.EqualValues(
			t,
			goal.CurrentAmount,
			updatedGoal.CurrentAmount,
			"goal current amount should not change",
		)
	})

	t.Run(
		"does not auto create transaction when flag is off",
		func(t *testing.T) {
			t.Parallel()

			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			clock := clock.NewMock()
			log := testutils.GetLog(t)
			db := testutils.GetPgDatabase(t)

			user, _ := fixtures.GivenIHaveABasicAccount(t, clock)
			link := fixtures.GivenIHaveAManualLink(t, clock, user)
			bankAccount := fixtures.GivenIHaveABankAccount(
				t,
				clock,
				&link,
				models.DepositoryBankAccountType,
				models.CheckingBankAccountSubType,
			)
			timezone := testutils.MustEz(t, user.Account.GetTimezone)

			fundingRule := testutils.RuleToSet(
				t,
				timezone,
				"FREQ=MONTHLY;INTERVAL=1;BYMONTHDAY=15,-1",
				clock.Now(),
			)
			fundingSchedule := testutils.MustInsert(t, models.FundingSchedule{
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
			spendingRule.DTStart(clock.Now().Add(-8 * 24 * time.Hour))
			spending := testutils.MustInsert(t, models.Spending{
				AccountId:             bankAccount.AccountId,
				BankAccountId:         bankAccount.BankAccountId,
				FundingScheduleId:     fundingSchedule.FundingScheduleId,
				SpendingType:          models.SpendingTypeExpense,
				Name:                  "Manual Expense",
				TargetAmount:          5000,
				CurrentAmount:         5000,
				RuleSet:               spendingRule,
				NextRecurrence:        spendingRule.Before(clock.Now(), true),
				AutoCreateTransaction: false,
				CreatedAt:             clock.Now(),
			})

			{
				context := mockgen.NewMockContext(ctrl)
				context.EXPECT().Clock().Return(clock).AnyTimes()
				context.EXPECT().DB().Return(db).AnyTimes()
				context.EXPECT().Log().Return(log).AnyTimes()
				context.EXPECT().
					RunInTransaction(gomock.Any(), gomock.Any()).
					Times(1)

				err := spending_jobs.ProcessSpending(
					mockqueue.NewMockContext(context),
					spending_jobs.ProcessSpendingArguments{
						AccountId:     spending.AccountId,
						BankAccountId: spending.BankAccountId,
					},
				)
				assert.NoError(t, err, "should run job successfully")
			}

			// Verify the expense was not deducted from.
			updatedSpending := testutils.MustRetrieve(t, spending)
			assert.EqualValues(
				t,
				int64(5000),
				updatedSpending.CurrentAmount,
				"current amount should not change when flag is off",
			)

			// Verify the bank account balance did not change.
			updatedBankAccount := testutils.MustRetrieve(t, bankAccount)
			assert.EqualValues(
				t,
				bankAccount.AvailableBalance,
				updatedBankAccount.AvailableBalance,
				"available balance should not change",
			)
			assert.EqualValues(
				t,
				bankAccount.CurrentBalance,
				updatedBankAccount.CurrentBalance,
				"current balance should not change",
			)

			// Verify no transactions were created.
			repo := repository.NewRepositoryFromSession(
				clock,
				user.UserId,
				user.AccountId,
				db,
				log,
			)
			transactions, err := repo.GetTransactions(
				t.Context(),
				bankAccount.BankAccountId,
				100,
				0,
			)
			assert.NoError(t, err, "should retrieve transactions")
			assert.Empty(
				t,
				transactions,
				"no transactions should have been created when flag is off",
			)
		},
	)
}

func TestProcessSpendingCron(t *testing.T) {
	t.Parallel()

	givenStaleSpending := func(
		t *testing.T,
		clock *clock.Mock,
		user models.User,
		bankAccount models.BankAccount,
		name string,
	) {
		timezone := testutils.MustEz(t, user.Account.GetTimezone)
		fundingRule := testutils.RuleToSet(
			t,
			timezone,
			"FREQ=MONTHLY;INTERVAL=1;BYMONTHDAY=15,-1",
			clock.Now(),
		)
		fundingSchedule := testutils.MustInsert(t, models.FundingSchedule{
			AccountId:              bankAccount.AccountId,
			BankAccountId:          bankAccount.BankAccountId,
			Name:                   name,
			Description:            name,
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
		testutils.MustInsert(t, models.Spending{
			AccountId:         bankAccount.AccountId,
			BankAccountId:     bankAccount.BankAccountId,
			FundingScheduleId: fundingSchedule.FundingScheduleId,
			SpendingType:      models.SpendingTypeExpense,
			Name:              name,
			TargetAmount:      5000,
			CurrentAmount:     5000,
			RuleSet:           spendingRule,
			NextRecurrence: spendingRule.Before(
				clock.Now(),
				true,
			), // Make it so it recurs next in the past. (STALE)
			CreatedAt: clock.Now(),
		})
	}

	t.Run("no stale spending", func(t *testing.T) {
		t.Parallel()

		clock := clock.NewMock()
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		log := testutils.GetLog(t)
		db := testutils.GetPgDatabase(t, testutils.IsolatedDatabase)

		enqueuer := mockgen.NewMockProcessor(ctrl)
		enqueuer.EXPECT().
			BulkEnqueueAt(
				gomock.Any(),
				gomock.Any(),
				gomock.Any(),
				gomock.Any(),
			).
			Return(nil).
			Times(0)

		{
			context := mockgen.NewMockContext(ctrl)
			context.EXPECT().Clock().Return(clock).AnyTimes()
			context.EXPECT().DB().Return(db).AnyTimes()
			context.EXPECT().Enqueuer().Return(enqueuer).Times(0)
			context.EXPECT().Log().Return(log).AnyTimes()

			err := spending_jobs.ProcessSpendingCron(
				mockqueue.NewMockContext(context),
			)
			assert.NoError(t, err)
		}
	})

	t.Run(
		"enqueues one job per bank account with stale spending",
		func(t *testing.T) {
			clock := clock.NewMock()
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			log := testutils.GetLog(t)
			db := testutils.GetPgDatabase(t, testutils.IsolatedDatabase)

			user, _ := fixtures.GivenIHaveABasicAccount(t, clock)
			link := fixtures.GivenIHaveAPlaidLink(t, clock, user)
			checking := fixtures.GivenIHaveABankAccount(
				t,
				clock,
				&link,
				models.DepositoryBankAccountType,
				models.CheckingBankAccountSubType,
			)
			savings := fixtures.GivenIHaveABankAccount(
				t,
				clock,
				&link,
				models.DepositoryBankAccountType,
				models.SavingsBankAccountSubType,
			)

			// Two stale on checking, should still only be one job for it.
			givenStaleSpending(t, clock, user, checking, "Rent")
			givenStaleSpending(t, clock, user, checking, "Power")
			givenStaleSpending(t, clock, user, savings, "Rent")

			enqueuer := mockgen.NewMockProcessor(ctrl)
			enqueuer.EXPECT().
				BulkEnqueueAt(
					gomock.Any(),
					mockqueue.EqQueue(spending_jobs.ProcessSpending),
					gomock.Any(),
					gomock.InAnyOrder([]any{
						spending_jobs.ProcessSpendingArguments{
							AccountId:     checking.AccountId,
							BankAccountId: checking.BankAccountId,
						},
						spending_jobs.ProcessSpendingArguments{
							AccountId:     savings.AccountId,
							BankAccountId: savings.BankAccountId,
						},
					}),
				).
				Return(nil).
				Times(1)

			{
				context := mockgen.NewMockContext(ctrl)
				context.EXPECT().Clock().Return(clock).AnyTimes()
				context.EXPECT().DB().Return(db).AnyTimes()
				context.EXPECT().Enqueuer().Return(enqueuer).AnyTimes()
				context.EXPECT().Log().Return(log).AnyTimes()

				err := spending_jobs.ProcessSpendingCron(
					mockqueue.NewMockContext(context),
				)
				assert.NoError(t, err)
			}
		},
	)

	t.Run("returns an error when the enqueue fails", func(t *testing.T) {
		clock := clock.NewMock()
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		log := testutils.GetLog(t)
		db := testutils.GetPgDatabase(t, testutils.IsolatedDatabase)

		user, _ := fixtures.GivenIHaveABasicAccount(t, clock)
		link := fixtures.GivenIHaveAPlaidLink(t, clock, user)
		bankAccount := fixtures.GivenIHaveABankAccount(
			t,
			clock,
			&link,
			models.DepositoryBankAccountType,
			models.CheckingBankAccountSubType,
		)
		givenStaleSpending(t, clock, user, bankAccount, "Rent")

		enqueuer := mockgen.NewMockProcessor(ctrl)
		enqueuer.EXPECT().
			BulkEnqueueAt(
				gomock.Any(),
				mockqueue.EqQueue(spending_jobs.ProcessSpending),
				gomock.Any(),
				gomock.Any(),
			).
			Return(errors.New("database is on fire")).
			Times(1)

		{
			context := mockgen.NewMockContext(ctrl)
			context.EXPECT().Clock().Return(clock).AnyTimes()
			context.EXPECT().DB().Return(db).AnyTimes()
			context.EXPECT().Enqueuer().Return(enqueuer).AnyTimes()
			context.EXPECT().Log().Return(log).AnyTimes()

			err := spending_jobs.ProcessSpendingCron(
				mockqueue.NewMockContext(context),
			)
			assert.EqualError(t, err, "database is on fire")
		}
	})
}
