package funding_jobs_test

import (
	"errors"
	"testing"
	"time"

	"github.com/benbjohnson/clock"
	"github.com/monetr/monetr/server/funding/funding_jobs"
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

func TestProcessFundingSchedulesCron(t *testing.T) {
	t.Parallel()

	t.Run("no funding schedules to process", func(t *testing.T) {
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

			err := funding_jobs.ProcessFundingSchedulesCron(
				mockqueue.NewMockContext(context),
			)
			assert.NoError(t, err)
		}
	})

	t.Run("enqueues funding schedules that are due", func(t *testing.T) {
		t.Parallel()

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

		// Move time forward past the next recurrence so the funding schedule is
		// due for processing.
		clock.Add(32 * 24 * time.Hour)

		enqueuer := mockgen.NewMockProcessor(ctrl)
		enqueuer.EXPECT().
			BulkEnqueueAt(
				gomock.Any(),
				mockqueue.EqQueue(funding_jobs.ProcessFundingSchedule),
				gomock.Any(),
				gomock.InAnyOrder([]any{
					funding_jobs.ProcessFundingScheduleArguments{
						AccountId:     bankAccount.AccountId,
						BankAccountId: bankAccount.BankAccountId,
						FundingScheduleIds: []models.ID[models.FundingSchedule]{
							fundingSchedule.FundingScheduleId,
						},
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

			err := funding_jobs.ProcessFundingSchedulesCron(
				mockqueue.NewMockContext(context),
			)
			assert.NoError(t, err)
		}
	})

	t.Run("returns an error when the enqueue fails", func(t *testing.T) {
		t.Parallel()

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

		timezone := testutils.MustEz(t, user.Account.GetTimezone)
		fundingRule := testutils.RuleToSet(
			t,
			timezone,
			"FREQ=MONTHLY;INTERVAL=1;BYMONTHDAY=15,-1",
			clock.Now(),
		)
		testutils.MustInsert(t, models.FundingSchedule{
			AccountId:              bankAccount.AccountId,
			BankAccountId:          bankAccount.BankAccountId,
			Name:                   "Payday",
			Description:            "Payday",
			RuleSet:                fundingRule,
			NextRecurrence:         fundingRule.After(clock.Now(), false),
			NextRecurrenceOriginal: fundingRule.After(clock.Now(), false),
		})

		// Move time forward so the funding schedule is due.
		clock.Add(32 * 24 * time.Hour)

		enqueuer := mockgen.NewMockProcessor(ctrl)
		enqueuer.EXPECT().
			BulkEnqueueAt(
				gomock.Any(),
				mockqueue.EqQueue(funding_jobs.ProcessFundingSchedule),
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

			err := funding_jobs.ProcessFundingSchedulesCron(
				mockqueue.NewMockContext(context),
			)
			assert.EqualError(t, err, "database is on fire")
		}
	})
}

func TestProcessFundingSchedule(t *testing.T) {
	t.Parallel()

	t.Run("happy path with spending", func(t *testing.T) {
		t.Parallel()

		clock := clock.NewMock()
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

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
			"FREQ=MONTHLY;INTERVAL=1;BYMONTHDAY=1",
			clock.Now(),
		)
		spending := testutils.MustInsert(t, models.Spending{
			AccountId:              bankAccount.AccountId,
			BankAccountId:          bankAccount.BankAccountId,
			FundingScheduleId:      fundingSchedule.FundingScheduleId,
			SpendingType:           models.SpendingTypeExpense,
			Name:                   "Test Expense",
			TargetAmount:           10000,
			CurrentAmount:          0,
			NextContributionAmount: 5000,
			RuleSet:                spendingRule,
			NextRecurrence:         spendingRule.After(clock.Now(), false),
			CreatedAt:              clock.Now(),
		})

		// Move time forward past the funding schedule's next recurrence so it is
		// due for processing.
		clock.Add(32 * 24 * time.Hour)

		{
			context := mockgen.NewMockContext(ctrl)
			context.EXPECT().Clock().Return(clock).AnyTimes()
			context.EXPECT().DB().Return(db).AnyTimes()
			context.EXPECT().Log().Return(log).AnyTimes()
			context.EXPECT().
				RunInTransaction(gomock.Any(), gomock.Any()).
				Times(1)

			err := funding_jobs.ProcessFundingSchedule(
				mockqueue.NewMockContext(context),
				funding_jobs.ProcessFundingScheduleArguments{
					AccountId:     bankAccount.AccountId,
					BankAccountId: bankAccount.BankAccountId,
					FundingScheduleIds: []models.ID[models.FundingSchedule]{
						fundingSchedule.FundingScheduleId,
					},
				},
			)
			assert.NoError(
				t,
				err,
				"should process funding schedule successfully",
			)
		}

		// Verify the spending was updated with the contribution.
		updatedSpending := testutils.MustRetrieve(t, spending)
		assert.EqualValues(t, int64(5000), updatedSpending.CurrentAmount,
			"current amount should reflect the contribution")

		// Verify the funding schedule's next recurrence was updated.
		updatedFundingSchedule := testutils.MustRetrieve(t, fundingSchedule)
		assert.Greater(
			t,
			updatedFundingSchedule.NextRecurrence,
			fundingSchedule.NextRecurrence,
			"next recurrence should have been advanced",
		)
	})

	t.Run("no spending objects for funding schedule", func(t *testing.T) {
		t.Parallel()

		clock := clock.NewMock()
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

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

		// Move time forward past the funding schedule's next recurrence.
		clock.Add(32 * 24 * time.Hour)

		{
			context := mockgen.NewMockContext(ctrl)
			context.EXPECT().Clock().Return(clock).AnyTimes()
			context.EXPECT().DB().Return(db).AnyTimes()
			context.EXPECT().Log().Return(log).AnyTimes()
			context.EXPECT().
				RunInTransaction(gomock.Any(), gomock.Any()).
				Times(1)

			err := funding_jobs.ProcessFundingSchedule(
				mockqueue.NewMockContext(context),
				funding_jobs.ProcessFundingScheduleArguments{
					AccountId:     bankAccount.AccountId,
					BankAccountId: bankAccount.BankAccountId,
					FundingScheduleIds: []models.ID[models.FundingSchedule]{
						fundingSchedule.FundingScheduleId,
					},
				},
			)
			assert.NoError(
				t,
				err,
				"should succeed even with no spending objects",
			)
		}

		// Verify the funding schedule's next recurrence was still updated.
		updatedFundingSchedule := testutils.MustRetrieve(t, fundingSchedule)
		assert.Greater(
			t,
			updatedFundingSchedule.NextRecurrence,
			fundingSchedule.NextRecurrence,
			"next recurrence should have been advanced",
		)
	})

	t.Run("paused spending is skipped", func(t *testing.T) {
		t.Parallel()

		clock := clock.NewMock()
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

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
			"FREQ=MONTHLY;INTERVAL=1;BYMONTHDAY=1",
			clock.Now(),
		)
		spending := testutils.MustInsert(t, models.Spending{
			AccountId:              bankAccount.AccountId,
			BankAccountId:          bankAccount.BankAccountId,
			FundingScheduleId:      fundingSchedule.FundingScheduleId,
			SpendingType:           models.SpendingTypeExpense,
			Name:                   "Paused Expense",
			TargetAmount:           10000,
			CurrentAmount:          0,
			NextContributionAmount: 5000,
			IsPaused:               true,
			RuleSet:                spendingRule,
			NextRecurrence:         spendingRule.After(clock.Now(), false),
			CreatedAt:              clock.Now(),
		})

		// Move time forward past the funding schedule's next recurrence.
		clock.Add(32 * 24 * time.Hour)

		{
			context := mockgen.NewMockContext(ctrl)
			context.EXPECT().Clock().Return(clock).AnyTimes()
			context.EXPECT().DB().Return(db).AnyTimes()
			context.EXPECT().Log().Return(log).AnyTimes()
			context.EXPECT().
				RunInTransaction(gomock.Any(), gomock.Any()).
				Times(1)

			err := funding_jobs.ProcessFundingSchedule(
				mockqueue.NewMockContext(context),
				funding_jobs.ProcessFundingScheduleArguments{
					AccountId:     bankAccount.AccountId,
					BankAccountId: bankAccount.BankAccountId,
					FundingScheduleIds: []models.ID[models.FundingSchedule]{
						fundingSchedule.FundingScheduleId,
					},
				},
			)
			assert.NoError(t, err, "should succeed with paused spending")
		}

		// Verify the spending was NOT updated because it is paused.
		updatedSpending := testutils.MustRetrieve(t, spending)
		assert.EqualValues(t, int64(0), updatedSpending.CurrentAmount,
			"current amount should not change for paused spending")

		// Verify the funding schedule's next recurrence was still advanced even
		// though the spending was paused.
		updatedFundingSchedule := testutils.MustRetrieve(t, fundingSchedule)
		assert.Greater(
			t,
			updatedFundingSchedule.NextRecurrence,
			fundingSchedule.NextRecurrence,
			"next recurrence should have been advanced",
		)
	})

	t.Run("spending already at target amount is skipped", func(t *testing.T) {
		t.Parallel()

		clock := clock.NewMock()
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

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
			"FREQ=MONTHLY;INTERVAL=1;BYMONTHDAY=1",
			clock.Now(),
		)
		spending := testutils.MustInsert(t, models.Spending{
			AccountId:              bankAccount.AccountId,
			BankAccountId:          bankAccount.BankAccountId,
			FundingScheduleId:      fundingSchedule.FundingScheduleId,
			SpendingType:           models.SpendingTypeExpense,
			Name:                   "Fully Funded Expense",
			TargetAmount:           10000,
			CurrentAmount:          10000,
			NextContributionAmount: 0,
			RuleSet:                spendingRule,
			NextRecurrence:         spendingRule.After(clock.Now(), false),
			CreatedAt:              clock.Now(),
		})

		// Move time forward past the funding schedule's next recurrence.
		clock.Add(32 * 24 * time.Hour)

		{
			context := mockgen.NewMockContext(ctrl)
			context.EXPECT().Clock().Return(clock).AnyTimes()
			context.EXPECT().DB().Return(db).AnyTimes()
			context.EXPECT().Log().Return(log).AnyTimes()
			context.EXPECT().
				RunInTransaction(gomock.Any(), gomock.Any()).
				Times(1)

			err := funding_jobs.ProcessFundingSchedule(
				mockqueue.NewMockContext(context),
				funding_jobs.ProcessFundingScheduleArguments{
					AccountId:     bankAccount.AccountId,
					BankAccountId: bankAccount.BankAccountId,
					FundingScheduleIds: []models.ID[models.FundingSchedule]{
						fundingSchedule.FundingScheduleId,
					},
				},
			)
			assert.NoError(t, err, "should succeed with fully funded spending")
		}

		// Verify the spending current amount was not modified.
		updatedSpending := testutils.MustRetrieve(t, spending)
		assert.EqualValues(t, int64(10000), updatedSpending.CurrentAmount,
			"current amount should not change for already funded spending")

		// Verify the funding schedule's next recurrence was still advanced even
		// though no spending was updated.
		updatedFundingSchedule := testutils.MustRetrieve(t, fundingSchedule)
		assert.Greater(
			t,
			updatedFundingSchedule.NextRecurrence,
			fundingSchedule.NextRecurrence,
			"next recurrence should have been advanced",
		)
	})

	t.Run(
		"late expense at target amount still receives contribution",
		func(t *testing.T) {
			t.Parallel()

			clock := clock.NewMock()
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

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
			// Rent was due on the 1st, but it's the 3rd and it hasn't come in yet. The
			// money for October is still sitting in the expense. September was spent
			// from on time though, so we know October is just late.
			clock.Set(time.Date(2022, 10, 3, 12, 0, 0, 0, timezone))
			spentFrom := time.Date(2022, 9, 1, 0, 0, 0, 0, timezone)

			fundingRule := testutils.NewRuleSet(
				t,
				2022,
				1,
				15,
				timezone,
				"FREQ=MONTHLY;INTERVAL=1;BYMONTHDAY=15,-1",
			)
			// The rule's DTSTART is stored in UTC, so evaluate it in the account's
			// timezone or the 15th can land on the 16th for timezones ahead of UTC.
			nextFunding := fundingRule.InTimezone(timezone).
				After(clock.Now(), false)
			fundingSchedule := testutils.MustInsert(t, models.FundingSchedule{
				AccountId:              bankAccount.AccountId,
				BankAccountId:          bankAccount.BankAccountId,
				Name:                   "Payday",
				Description:            "Payday",
				RuleSet:                fundingRule,
				NextRecurrence:         nextFunding,
				NextRecurrenceOriginal: nextFunding,
			})

			spendingRule := testutils.NewRuleSet(
				t,
				2022,
				1,
				1,
				timezone,
				"FREQ=MONTHLY;INTERVAL=1;BYMONTHDAY=1",
			)
			spending := testutils.MustInsert(t, models.Spending{
				AccountId:              bankAccount.AccountId,
				BankAccountId:          bankAccount.BankAccountId,
				FundingScheduleId:      fundingSchedule.FundingScheduleId,
				SpendingType:           models.SpendingTypeExpense,
				Name:                   "Rent",
				TargetAmount:           100000,
				CurrentAmount:          100000,
				NextContributionAmount: 0,
				RuleSet:                spendingRule,
				NextRecurrence: time.Date(
					2022,
					10,
					1,
					0,
					0,
					0,
					0,
					timezone,
				),
				LastSpentFrom: &spentFrom,
				CreatedAt:     clock.Now(),
			})

			// Rent is stale now that the 1st has passed, so ProcessSpending picks it up
			// and recalculates the contribution knowing that October is late.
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
				assert.NoError(t, err, "should process spending successfully")
			}

			updatedSpending := testutils.MustRetrieve(t, spending)
			assert.EqualValues(t, int64(100000), updatedSpending.CurrentAmount,
				"current amount should still be holding October's rent")
			assert.EqualValues(
				t,
				int64(50000),
				updatedSpending.NextContributionAmount,
				"should be saving for November over two contributions",
			)

			// Move time forward to the 15th, the funding schedule is now due.
			clock.Add(12 * 24 * time.Hour)

			{
				context := mockgen.NewMockContext(ctrl)
				context.EXPECT().Clock().Return(clock).AnyTimes()
				context.EXPECT().DB().Return(db).AnyTimes()
				context.EXPECT().Log().Return(log).AnyTimes()
				context.EXPECT().
					RunInTransaction(gomock.Any(), gomock.Any()).
					Times(1)

				err := funding_jobs.ProcessFundingSchedule(
					mockqueue.NewMockContext(context),
					funding_jobs.ProcessFundingScheduleArguments{
						AccountId:     bankAccount.AccountId,
						BankAccountId: bankAccount.BankAccountId,
						FundingScheduleIds: []models.ID[models.FundingSchedule]{
							fundingSchedule.FundingScheduleId,
						},
					},
				)
				assert.NoError(
					t,
					err,
					"should process funding schedule successfully",
				)
			}

			// Even though rent was already at its target amount, it still needed the
			// contribution for November. Without it the end of the month would have to
			// cover all of November's rent instead of half.
			updatedSpending = testutils.MustRetrieve(t, spending)
			assert.EqualValues(
				t,
				int64(150000),
				updatedSpending.CurrentAmount,
				"late expense at its target amount should still receive its contribution",
			)
			assert.EqualValues(
				t,
				int64(50000),
				updatedSpending.NextContributionAmount,
				"the end of the month should only need the other half of November",
			)
		},
	)

	t.Run("funding schedule not yet due is skipped", func(t *testing.T) {
		t.Parallel()

		clock := clock.NewMock()
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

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
			"FREQ=MONTHLY;INTERVAL=1;BYMONTHDAY=1",
			clock.Now(),
		)
		spending := testutils.MustInsert(t, models.Spending{
			AccountId:              bankAccount.AccountId,
			BankAccountId:          bankAccount.BankAccountId,
			FundingScheduleId:      fundingSchedule.FundingScheduleId,
			SpendingType:           models.SpendingTypeExpense,
			Name:                   "Test Expense",
			TargetAmount:           10000,
			CurrentAmount:          0,
			NextContributionAmount: 5000,
			RuleSet:                spendingRule,
			NextRecurrence:         spendingRule.After(clock.Now(), false),
			CreatedAt:              clock.Now(),
		})

		// Do NOT move the clock forward. The funding schedule's next recurrence
		// is still in the future, so CalculateNextOccurrence should return false
		// and the schedule should be skipped entirely.

		{
			context := mockgen.NewMockContext(ctrl)
			context.EXPECT().Clock().Return(clock).AnyTimes()
			context.EXPECT().DB().Return(db).AnyTimes()
			context.EXPECT().Log().Return(log).AnyTimes()
			context.EXPECT().
				RunInTransaction(gomock.Any(), gomock.Any()).
				Times(1)

			err := funding_jobs.ProcessFundingSchedule(
				mockqueue.NewMockContext(context),
				funding_jobs.ProcessFundingScheduleArguments{
					AccountId:     bankAccount.AccountId,
					BankAccountId: bankAccount.BankAccountId,
					FundingScheduleIds: []models.ID[models.FundingSchedule]{
						fundingSchedule.FundingScheduleId,
					},
				},
			)
			assert.NoError(
				t,
				err,
				"should succeed even when funding schedule is not yet due",
			)
		}

		// Verify the spending was not touched.
		updatedSpending := testutils.MustRetrieve(t, spending)
		assert.EqualValues(t, int64(0), updatedSpending.CurrentAmount,
			"current amount should remain unchanged")

		// Verify the funding schedule's next recurrence was NOT changed since it
		// was not due yet.
		updatedFundingSchedule := testutils.MustRetrieve(t, fundingSchedule)
		assert.Equal(
			t,
			fundingSchedule.NextRecurrence,
			updatedFundingSchedule.NextRecurrence,
			"next recurrence should not have changed",
		)
	})

	t.Run("goal spending type uses progress amount", func(t *testing.T) {
		t.Parallel()

		clock := clock.NewMock()
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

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

		// Create a goal where CurrentAmount + UsedAmount already meets the
		// target. For goals, GetProgressAmount returns CurrentAmount + UsedAmount,
		// so with CurrentAmount=3000 and UsedAmount=7000 the progress is 10000
		// which equals the target. This spending should be skipped.
		spendingRule := testutils.RuleToSet(
			t,
			timezone,
			"FREQ=YEARLY;INTERVAL=1;BYMONTH=12;BYMONTHDAY=25",
			clock.Now(),
		)
		spending := testutils.MustInsert(t, models.Spending{
			AccountId:              bankAccount.AccountId,
			BankAccountId:          bankAccount.BankAccountId,
			FundingScheduleId:      fundingSchedule.FundingScheduleId,
			SpendingType:           models.SpendingTypeGoal,
			Name:                   "Savings Goal",
			TargetAmount:           10000,
			CurrentAmount:          3000,
			UsedAmount:             7000,
			NextContributionAmount: 0,
			RuleSet:                spendingRule,
			NextRecurrence:         spendingRule.After(clock.Now(), false),
			CreatedAt:              clock.Now(),
		})

		// Move time forward past the funding schedule's next recurrence.
		clock.Add(32 * 24 * time.Hour)

		{
			context := mockgen.NewMockContext(ctrl)
			context.EXPECT().Clock().Return(clock).AnyTimes()
			context.EXPECT().DB().Return(db).AnyTimes()
			context.EXPECT().Log().Return(log).AnyTimes()
			context.EXPECT().
				RunInTransaction(gomock.Any(), gomock.Any()).
				Times(1)

			err := funding_jobs.ProcessFundingSchedule(
				mockqueue.NewMockContext(context),
				funding_jobs.ProcessFundingScheduleArguments{
					AccountId:     bankAccount.AccountId,
					BankAccountId: bankAccount.BankAccountId,
					FundingScheduleIds: []models.ID[models.FundingSchedule]{
						fundingSchedule.FundingScheduleId,
					},
				},
			)
			assert.NoError(
				t,
				err,
				"should succeed with goal at target via used amount",
			)
		}

		// Verify the spending was not funded further since the goal's progress
		// (CurrentAmount + UsedAmount) already meets the target.
		updatedSpending := testutils.MustRetrieve(t, spending)
		assert.EqualValues(t, int64(3000), updatedSpending.CurrentAmount,
			"current amount should not change for goal already at target")
	})

	t.Run("goal spending type receives contribution", func(t *testing.T) {
		t.Parallel()

		clock := clock.NewMock()
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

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

		// Create a goal that still needs funding. CurrentAmount=2000,
		// UsedAmount=3000, so progress is 5000 which is less than the target of
		// 10000.
		spendingRule := testutils.RuleToSet(
			t,
			timezone,
			"FREQ=YEARLY;INTERVAL=1;BYMONTH=12;BYMONTHDAY=25",
			clock.Now(),
		)
		spending := testutils.MustInsert(t, models.Spending{
			AccountId:              bankAccount.AccountId,
			BankAccountId:          bankAccount.BankAccountId,
			FundingScheduleId:      fundingSchedule.FundingScheduleId,
			SpendingType:           models.SpendingTypeGoal,
			Name:                   "Savings Goal",
			TargetAmount:           10000,
			CurrentAmount:          2000,
			UsedAmount:             3000,
			NextContributionAmount: 1000,
			RuleSet:                spendingRule,
			NextRecurrence:         spendingRule.After(clock.Now(), false),
			CreatedAt:              clock.Now(),
		})

		// Move time forward past the funding schedule's next recurrence.
		clock.Add(32 * 24 * time.Hour)

		{
			context := mockgen.NewMockContext(ctrl)
			context.EXPECT().Clock().Return(clock).AnyTimes()
			context.EXPECT().DB().Return(db).AnyTimes()
			context.EXPECT().Log().Return(log).AnyTimes()
			context.EXPECT().
				RunInTransaction(gomock.Any(), gomock.Any()).
				Times(1)

			err := funding_jobs.ProcessFundingSchedule(
				mockqueue.NewMockContext(context),
				funding_jobs.ProcessFundingScheduleArguments{
					AccountId:     bankAccount.AccountId,
					BankAccountId: bankAccount.BankAccountId,
					FundingScheduleIds: []models.ID[models.FundingSchedule]{
						fundingSchedule.FundingScheduleId,
					},
				},
			)
			assert.NoError(t, err, "should process goal spending successfully")
		}

		// Verify the goal received its contribution.
		updatedSpending := testutils.MustRetrieve(t, spending)
		assert.EqualValues(t, int64(3000), updatedSpending.CurrentAmount,
			"current amount should have increased by the contribution amount")
	})

	t.Run("past due goal still receives contribution", func(t *testing.T) {
		t.Parallel()

		clock := clock.NewMock()
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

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

		// An underfunded goal whose target date will have passed by the time the
		// funding schedule is processed. Goals are not touched by the stale
		// spending job, so funding is the only thing that keeps their contribution
		// up to date once they are past due.
		spending := testutils.MustInsert(t, models.Spending{
			AccountId:              bankAccount.AccountId,
			BankAccountId:          bankAccount.BankAccountId,
			FundingScheduleId:      fundingSchedule.FundingScheduleId,
			SpendingType:           models.SpendingTypeGoal,
			Name:                   "Past Due Goal",
			TargetAmount:           10000,
			CurrentAmount:          2000,
			NextContributionAmount: 1000,
			NextRecurrence:         clock.Now().Add(24 * time.Hour),
			CreatedAt:              clock.Now(),
		})

		// Move time forward past both the goal's target date and the funding
		// schedule's next recurrence.
		clock.Add(32 * 24 * time.Hour)

		{
			context := mockgen.NewMockContext(ctrl)
			context.EXPECT().Clock().Return(clock).AnyTimes()
			context.EXPECT().DB().Return(db).AnyTimes()
			context.EXPECT().Log().Return(log).AnyTimes()
			context.EXPECT().
				RunInTransaction(gomock.Any(), gomock.Any()).
				Times(1)

			err := funding_jobs.ProcessFundingSchedule(
				mockqueue.NewMockContext(context),
				funding_jobs.ProcessFundingScheduleArguments{
					AccountId:     bankAccount.AccountId,
					BankAccountId: bankAccount.BankAccountId,
					FundingScheduleIds: []models.ID[models.FundingSchedule]{
						fundingSchedule.FundingScheduleId,
					},
				},
			)
			assert.NoError(t, err, "should process past due goal successfully")
		}

		updatedSpending := testutils.MustRetrieve(t, spending)
		assert.EqualValues(t, int64(3000), updatedSpending.CurrentAmount,
			"current amount should have increased by the contribution amount")
		assert.EqualValues(
			t,
			int64(7000),
			updatedSpending.NextContributionAmount,
			"with the target date passed the whole remaining amount should be needed at the next funding",
		)
	})

	t.Run(
		"multiple funding schedules for same bank account",
		func(t *testing.T) {
			t.Parallel()

			clock := clock.NewMock()
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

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

			fundingRule1 := testutils.RuleToSet(
				t,
				timezone,
				"FREQ=MONTHLY;INTERVAL=1;BYMONTHDAY=15",
				clock.Now(),
			)
			fundingSchedule1 := testutils.MustInsert(t, models.FundingSchedule{
				AccountId:              bankAccount.AccountId,
				BankAccountId:          bankAccount.BankAccountId,
				Name:                   "Payday 1",
				Description:            "First payday",
				RuleSet:                fundingRule1,
				NextRecurrence:         fundingRule1.After(clock.Now(), false),
				NextRecurrenceOriginal: fundingRule1.After(clock.Now(), false),
			})

			fundingRule2 := testutils.RuleToSet(
				t,
				timezone,
				"FREQ=MONTHLY;INTERVAL=1;BYMONTHDAY=-1",
				clock.Now(),
			)
			fundingSchedule2 := testutils.MustInsert(t, models.FundingSchedule{
				AccountId:              bankAccount.AccountId,
				BankAccountId:          bankAccount.BankAccountId,
				Name:                   "Payday 2",
				Description:            "Second payday",
				RuleSet:                fundingRule2,
				NextRecurrence:         fundingRule2.After(clock.Now(), false),
				NextRecurrenceOriginal: fundingRule2.After(clock.Now(), false),
			})

			spendingRule := testutils.RuleToSet(
				t,
				timezone,
				"FREQ=MONTHLY;INTERVAL=1;BYMONTHDAY=1",
				clock.Now(),
			)
			spending1 := testutils.MustInsert(t, models.Spending{
				AccountId:              bankAccount.AccountId,
				BankAccountId:          bankAccount.BankAccountId,
				FundingScheduleId:      fundingSchedule1.FundingScheduleId,
				SpendingType:           models.SpendingTypeExpense,
				Name:                   "Expense for Schedule 1",
				TargetAmount:           10000,
				CurrentAmount:          0,
				NextContributionAmount: 5000,
				RuleSet:                spendingRule,
				NextRecurrence:         spendingRule.After(clock.Now(), false),
				CreatedAt:              clock.Now(),
			})

			spendingRule2 := testutils.RuleToSet(
				t,
				timezone,
				"FREQ=MONTHLY;INTERVAL=1;BYMONTHDAY=1",
				clock.Now(),
			)
			spending2 := testutils.MustInsert(t, models.Spending{
				AccountId:              bankAccount.AccountId,
				BankAccountId:          bankAccount.BankAccountId,
				FundingScheduleId:      fundingSchedule2.FundingScheduleId,
				SpendingType:           models.SpendingTypeExpense,
				Name:                   "Expense for Schedule 2",
				TargetAmount:           8000,
				CurrentAmount:          0,
				NextContributionAmount: 4000,
				RuleSet:                spendingRule2,
				NextRecurrence:         spendingRule2.After(clock.Now(), false),
				CreatedAt:              clock.Now(),
			})

			// Move time forward past both funding schedules' next recurrences.
			clock.Add(32 * 24 * time.Hour)

			{
				context := mockgen.NewMockContext(ctrl)
				context.EXPECT().Clock().Return(clock).AnyTimes()
				context.EXPECT().DB().Return(db).AnyTimes()
				context.EXPECT().Log().Return(log).AnyTimes()
				context.EXPECT().
					RunInTransaction(gomock.Any(), gomock.Any()).
					Times(1)

				err := funding_jobs.ProcessFundingSchedule(
					mockqueue.NewMockContext(context),
					funding_jobs.ProcessFundingScheduleArguments{
						AccountId:     bankAccount.AccountId,
						BankAccountId: bankAccount.BankAccountId,
						FundingScheduleIds: []models.ID[models.FundingSchedule]{
							fundingSchedule1.FundingScheduleId,
							fundingSchedule2.FundingScheduleId,
						},
					},
				)
				assert.NoError(
					t,
					err,
					"should process multiple funding schedules successfully",
				)
			}

			// Verify both spending objects were updated.
			updatedSpending1 := testutils.MustRetrieve(t, spending1)
			assert.EqualValues(t, int64(5000), updatedSpending1.CurrentAmount,
				"first spending current amount should reflect its contribution")

			updatedSpending2 := testutils.MustRetrieve(t, spending2)
			assert.EqualValues(
				t,
				int64(4000),
				updatedSpending2.CurrentAmount,
				"second spending current amount should reflect its contribution",
			)

			// Verify both funding schedules were advanced.
			updatedFundingSchedule1 := testutils.MustRetrieve(
				t,
				fundingSchedule1,
			)
			assert.Greater(
				t,
				updatedFundingSchedule1.NextRecurrence,
				fundingSchedule1.NextRecurrence,
				"first funding schedule next recurrence should have been advanced",
			)

			updatedFundingSchedule2 := testutils.MustRetrieve(
				t,
				fundingSchedule2,
			)
			assert.Greater(
				t,
				updatedFundingSchedule2.NextRecurrence,
				fundingSchedule2.NextRecurrence,
				"second funding schedule next recurrence should have been advanced",
			)
		},
	)

	t.Run(
		"auto creates deposit transaction on manual link",
		func(t *testing.T) {
			t.Parallel()

			clock := clock.NewMock()
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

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
			estimatedDeposit := int64(100000)
			expectedFundingDate := fundingRule.After(clock.Now(), false)
			fundingSchedule := testutils.MustInsert(t, models.FundingSchedule{
				AccountId:              bankAccount.AccountId,
				BankAccountId:          bankAccount.BankAccountId,
				Name:                   "Payday",
				Description:            "Payday",
				RuleSet:                fundingRule,
				NextRecurrence:         expectedFundingDate,
				NextRecurrenceOriginal: expectedFundingDate,
				EstimatedDeposit:       &estimatedDeposit,
				AutoCreateTransaction:  true,
			})

			// Move time forward past the funding schedule's next recurrence.
			clock.Add(32 * 24 * time.Hour)

			{
				context := mockgen.NewMockContext(ctrl)
				context.EXPECT().Clock().Return(clock).AnyTimes()
				context.EXPECT().DB().Return(db).AnyTimes()
				context.EXPECT().Log().Return(log).AnyTimes()
				context.EXPECT().
					RunInTransaction(gomock.Any(), gomock.Any()).
					Times(1)

				err := funding_jobs.ProcessFundingSchedule(
					mockqueue.NewMockContext(context),
					funding_jobs.ProcessFundingScheduleArguments{
						AccountId:     bankAccount.AccountId,
						BankAccountId: bankAccount.BankAccountId,
						FundingScheduleIds: []models.ID[models.FundingSchedule]{
							fundingSchedule.FundingScheduleId,
						},
					},
				)
				assert.NoError(
					t,
					err,
					"should process funding schedule successfully",
				)
			}

			// Verify the bank account balance was incremented by the deposit.
			updatedBankAccount := testutils.MustRetrieve(t, bankAccount)
			assert.EqualValues(
				t,
				bankAccount.AvailableBalance+estimatedDeposit,
				updatedBankAccount.AvailableBalance,
				"available balance should have been incremented by the deposit",
			)
			assert.EqualValues(
				t,
				bankAccount.CurrentBalance+estimatedDeposit,
				updatedBankAccount.CurrentBalance,
				"current balance should have been incremented by the deposit",
			)

			// Verify a deposit transaction was created.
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
				"exactly one deposit transaction should have been created",
			)
			assert.EqualValues(
				t,
				-estimatedDeposit,
				transactions[0].Amount,
				"deposit amount should be negative",
			)
			assert.Equal(
				t,
				models.TransactionSourceManual,
				transactions[0].Source,
				"transaction source should be manual",
			)
			assert.Equal(
				t,
				fundingSchedule.Name,
				transactions[0].Name,
				"transaction name should match the funding schedule name",
			)
			assert.Nil(
				t,
				transactions[0].SpendingId,
				"deposit should not be allocated to a spending",
			)
			assert.True(
				t,
				transactions[0].Date.Equal(expectedFundingDate),
				"transaction date should match the funding date",
			)
		},
	)

	t.Run(
		"does not auto create deposit on non-manual link",
		func(t *testing.T) {
			t.Parallel()

			clock := clock.NewMock()
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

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
			estimatedDeposit := int64(100000)
			fundingSchedule := testutils.MustInsert(t, models.FundingSchedule{
				AccountId:              bankAccount.AccountId,
				BankAccountId:          bankAccount.BankAccountId,
				Name:                   "Payday",
				Description:            "Payday",
				RuleSet:                fundingRule,
				NextRecurrence:         fundingRule.After(clock.Now(), false),
				NextRecurrenceOriginal: fundingRule.After(clock.Now(), false),
				EstimatedDeposit:       &estimatedDeposit,
				AutoCreateTransaction:  true,
			})

			clock.Add(32 * 24 * time.Hour)

			{
				context := mockgen.NewMockContext(ctrl)
				context.EXPECT().Clock().Return(clock).AnyTimes()
				context.EXPECT().DB().Return(db).AnyTimes()
				context.EXPECT().Log().Return(log).AnyTimes()
				context.EXPECT().
					RunInTransaction(gomock.Any(), gomock.Any()).
					Times(1)

				err := funding_jobs.ProcessFundingSchedule(
					mockqueue.NewMockContext(context),
					funding_jobs.ProcessFundingScheduleArguments{
						AccountId:     bankAccount.AccountId,
						BankAccountId: bankAccount.BankAccountId,
						FundingScheduleIds: []models.ID[models.FundingSchedule]{
							fundingSchedule.FundingScheduleId,
						},
					},
				)
				assert.NoError(
					t,
					err,
					"should process funding schedule successfully",
				)
			}

			// Verify the bank account balance did not change on a non-manual link.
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

	t.Run(
		"does not auto create deposit when estimated deposit is nil",
		func(t *testing.T) {
			t.Parallel()

			clock := clock.NewMock()
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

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
				EstimatedDeposit:       nil,
				AutoCreateTransaction:  true,
			})

			clock.Add(32 * 24 * time.Hour)

			{
				context := mockgen.NewMockContext(ctrl)
				context.EXPECT().Clock().Return(clock).AnyTimes()
				context.EXPECT().DB().Return(db).AnyTimes()
				context.EXPECT().Log().Return(log).AnyTimes()
				context.EXPECT().
					RunInTransaction(gomock.Any(), gomock.Any()).
					Times(1)

				err := funding_jobs.ProcessFundingSchedule(
					mockqueue.NewMockContext(context),
					funding_jobs.ProcessFundingScheduleArguments{
						AccountId:     bankAccount.AccountId,
						BankAccountId: bankAccount.BankAccountId,
						FundingScheduleIds: []models.ID[models.FundingSchedule]{
							fundingSchedule.FundingScheduleId,
						},
					},
				)
				assert.NoError(
					t,
					err,
					"should process funding schedule successfully",
				)
			}

			// Verify the bank account balance did not change without an estimated deposit.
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
				"no transactions should have been created without an estimated deposit",
			)
		},
	)

	t.Run("does not auto create deposit when flag is off", func(t *testing.T) {
		t.Parallel()

		clock := clock.NewMock()
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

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
		estimatedDeposit := int64(100000)
		fundingSchedule := testutils.MustInsert(t, models.FundingSchedule{
			AccountId:              bankAccount.AccountId,
			BankAccountId:          bankAccount.BankAccountId,
			Name:                   "Payday",
			Description:            "Payday",
			RuleSet:                fundingRule,
			NextRecurrence:         fundingRule.After(clock.Now(), false),
			NextRecurrenceOriginal: fundingRule.After(clock.Now(), false),
			EstimatedDeposit:       &estimatedDeposit,
			AutoCreateTransaction:  false,
		})

		clock.Add(32 * 24 * time.Hour)

		{
			context := mockgen.NewMockContext(ctrl)
			context.EXPECT().Clock().Return(clock).AnyTimes()
			context.EXPECT().DB().Return(db).AnyTimes()
			context.EXPECT().Log().Return(log).AnyTimes()
			context.EXPECT().
				RunInTransaction(gomock.Any(), gomock.Any()).
				Times(1)

			err := funding_jobs.ProcessFundingSchedule(
				mockqueue.NewMockContext(context),
				funding_jobs.ProcessFundingScheduleArguments{
					AccountId:     bankAccount.AccountId,
					BankAccountId: bankAccount.BankAccountId,
					FundingScheduleIds: []models.ID[models.FundingSchedule]{
						fundingSchedule.FundingScheduleId,
					},
				},
			)
			assert.NoError(
				t,
				err,
				"should process funding schedule successfully",
			)
		}

		// Verify the bank account balance did not change when the flag is off.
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
			"no transactions should have been created when the flag is off",
		)
	})

	t.Run(
		"auto creates expense transaction on manual link",
		func(t *testing.T) {
			t.Parallel()

			clock := clock.NewMock()
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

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

			// The expense recurs on the same day as the funding schedule. Without the
			// fix, ProcessFundingSchedule would bump the expense's NextRecurrence
			// forward and ProcessSpending would later skip it as no longer stale, so no
			// auto-transaction would be created for this due date. The fix makes
			// ProcessFundingSchedule create the transaction inline. Capture the due
			// date before CalculateNextContribution advances it so we can assert the
			// transaction is dated correctly.
			spendingRule := testutils.RuleToSet(
				t,
				timezone,
				"FREQ=MONTHLY;INTERVAL=1;BYMONTHDAY=15",
				clock.Now(),
			)
			expectedDueDate := spendingRule.After(clock.Now(), false)
			spending := testutils.MustInsert(t, models.Spending{
				AccountId:              bankAccount.AccountId,
				BankAccountId:          bankAccount.BankAccountId,
				FundingScheduleId:      fundingSchedule.FundingScheduleId,
				SpendingType:           models.SpendingTypeExpense,
				Name:                   "Auto Expense",
				TargetAmount:           5000,
				CurrentAmount:          0,
				NextContributionAmount: 5000,
				RuleSet:                spendingRule,
				NextRecurrence:         expectedDueDate,
				AutoCreateTransaction:  true,
				CreatedAt:              clock.Now(),
			})

			// Move time forward past the funding schedule's next recurrence so it is
			// due for processing. The expense's NextRecurrence is now also in the past.
			clock.Add(32 * 24 * time.Hour)

			{
				context := mockgen.NewMockContext(ctrl)
				context.EXPECT().Clock().Return(clock).AnyTimes()
				context.EXPECT().DB().Return(db).AnyTimes()
				context.EXPECT().Log().Return(log).AnyTimes()
				context.EXPECT().
					RunInTransaction(gomock.Any(), gomock.Any()).
					Times(1)

				err := funding_jobs.ProcessFundingSchedule(
					mockqueue.NewMockContext(context),
					funding_jobs.ProcessFundingScheduleArguments{
						AccountId:     bankAccount.AccountId,
						BankAccountId: bankAccount.BankAccountId,
						FundingScheduleIds: []models.ID[models.FundingSchedule]{
							fundingSchedule.FundingScheduleId,
						},
					},
				)
				assert.NoError(
					t,
					err,
					"should process funding schedule successfully",
				)
			}

			// Verify the expense received its contribution (+5000) and then had the
			// full target allocated to the auto-created transaction (-5000), netting
			// back to zero.
			updatedSpending := testutils.MustRetrieve(t, spending)
			assert.EqualValues(
				t,
				int64(0),
				updatedSpending.CurrentAmount,
				"current amount should have received the contribution and then been allocated to the transaction",
			)

			// Verify the bank account balance was decremented by the expense amount.
			updatedBankAccount := testutils.MustRetrieve(t, bankAccount)
			assert.EqualValues(
				t,
				bankAccount.AvailableBalance-5000,
				updatedBankAccount.AvailableBalance,
				"available balance should have been decremented by the expense target amount",
			)
			assert.EqualValues(
				t,
				bankAccount.CurrentBalance-5000,
				updatedBankAccount.CurrentBalance,
				"current balance should have been decremented by the expense target amount",
			)

			// Verify an expense transaction was created at the original due date.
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
				"exactly one expense transaction should have been created",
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
				"transaction date should match the expense's original due date",
			)
		},
	)

	t.Run(
		"does not auto create expense transaction before its due date",
		func(t *testing.T) {
			t.Parallel()

			clock := clock.NewMock()
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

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

			// The expense is due on the 25th, well after the funding schedule fires on
			// the 15th. When the funding schedule is processed the expense should only
			// receive its contribution; the transaction must not be created until the
			// due date actually passes, otherwise it would show up early and then be
			// duplicated by ProcessSpending once the expense goes stale.
			spendingRule := testutils.RuleToSet(
				t,
				timezone,
				"FREQ=MONTHLY;INTERVAL=1;BYMONTHDAY=25",
				clock.Now(),
			)
			expectedDueDate := spendingRule.After(clock.Now(), false)
			spending := testutils.MustInsert(t, models.Spending{
				AccountId:              bankAccount.AccountId,
				BankAccountId:          bankAccount.BankAccountId,
				FundingScheduleId:      fundingSchedule.FundingScheduleId,
				SpendingType:           models.SpendingTypeExpense,
				Name:                   "Auto Expense",
				TargetAmount:           5000,
				CurrentAmount:          0,
				NextContributionAmount: 5000,
				RuleSet:                spendingRule,
				NextRecurrence:         expectedDueDate,
				AutoCreateTransaction:  true,
				CreatedAt:              clock.Now(),
			})

			// Move time forward past the funding schedule's next recurrence, but not
			// past the expense's due date.
			clock.Add(18 * 24 * time.Hour)

			{
				context := mockgen.NewMockContext(ctrl)
				context.EXPECT().Clock().Return(clock).AnyTimes()
				context.EXPECT().DB().Return(db).AnyTimes()
				context.EXPECT().Log().Return(log).AnyTimes()
				context.EXPECT().
					RunInTransaction(gomock.Any(), gomock.Any()).
					Times(1)

				err := funding_jobs.ProcessFundingSchedule(
					mockqueue.NewMockContext(context),
					funding_jobs.ProcessFundingScheduleArguments{
						AccountId:     bankAccount.AccountId,
						BankAccountId: bankAccount.BankAccountId,
						FundingScheduleIds: []models.ID[models.FundingSchedule]{
							fundingSchedule.FundingScheduleId,
						},
					},
				)
				assert.NoError(
					t,
					err,
					"should process funding schedule successfully",
				)
			}

			// Verify the expense received its contribution but was not spent from.
			updatedSpending := testutils.MustRetrieve(t, spending)
			assert.EqualValues(
				t,
				int64(5000),
				updatedSpending.CurrentAmount,
				"current amount should have received the contribution and not been allocated to a transaction",
			)
			assert.True(
				t,
				updatedSpending.NextRecurrence.Equal(expectedDueDate),
				"next recurrence should not change, the expense is not due yet",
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

			// Verify no transactions were created, the expense is not due yet.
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
				"no transactions should have been created before the expense's due date",
			)

			// Now move time forward past the expense's due date, ProcessSpending should
			// pick up the stale expense and create the transaction for it. Exactly one
			// transaction should exist afterwards; before the fix this flow produced
			// two, one created early by the funding job and one by ProcessSpending.
			clock.Add(10 * 24 * time.Hour)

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
				assert.NoError(t, err, "should process spending successfully")
			}

			// Verify the contribution was allocated to the auto-created transaction.
			updatedSpending = testutils.MustRetrieve(t, spending)
			assert.EqualValues(
				t,
				int64(0),
				updatedSpending.CurrentAmount,
				"current amount should have been allocated to the transaction",
			)

			// Verify the bank account balance was decremented by the expense amount.
			updatedBankAccount = testutils.MustRetrieve(t, bankAccount)
			assert.EqualValues(
				t,
				bankAccount.AvailableBalance-5000,
				updatedBankAccount.AvailableBalance,
				"available balance should have been decremented by the expense target amount",
			)
			assert.EqualValues(
				t,
				bankAccount.CurrentBalance-5000,
				updatedBankAccount.CurrentBalance,
				"current balance should have been decremented by the expense target amount",
			)

			// Verify exactly one expense transaction was created at the due date.
			transactions, err = repo.GetTransactions(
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
				"exactly one expense transaction should have been created",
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
				"transaction date should match the expense's due date",
			)
		},
	)
}
