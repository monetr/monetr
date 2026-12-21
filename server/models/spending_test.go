package models_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/monetr/monetr/server/internal/testutils"
	. "github.com/monetr/monetr/server/models"
	"github.com/monetr/monetr/server/util"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/teambition/rrule-go"
)

func TestSpending_GetProgressAmount(t *testing.T) {
	t.Parallel()

	t.Run("expense", func(t *testing.T) {
		t.Parallel()

		expense := Spending{
			SpendingType:  SpendingTypeExpense,
			TargetAmount:  10000,
			CurrentAmount: 5000,
		}

		progress := expense.GetProgressAmount()
		assert.EqualValues(t, 5000, progress, "progress should be 5000")
	})

	t.Run("goal normal", func(t *testing.T) {
		t.Parallel()

		goal := Spending{
			SpendingType:  SpendingTypeGoal,
			TargetAmount:  10000,
			CurrentAmount: 5000,
			UsedAmount:    0,
		}

		progress := goal.GetProgressAmount()
		assert.EqualValues(t, 5000, progress, "progress should be 5000")
	})

	t.Run("goal with used", func(t *testing.T) {
		t.Parallel()

		goal := Spending{
			SpendingType:  SpendingTypeGoal,
			TargetAmount:  10000,
			CurrentAmount: 4000,
			UsedAmount:    1000,
		}

		progress := goal.GetProgressAmount()
		assert.EqualValues(t, 5000, progress, "progress should be 5000")
	})
}

// Same as testutils.NewRuleSet because of cyclical imports.
func RuleToSet(
	t *testing.T,
	timezone *time.Location,
	ruleString string,
	potentialNow ...time.Time,
) *RuleSet {
	rule, err := rrule.StrToRRule(ruleString)
	require.NoError(t, err, "must be able to parse rule string")

	var now time.Time
	if len(potentialNow) == 1 {
		now = potentialNow[0]
	} else if len(potentialNow) > 1 {
		panic("can only provide a single now")
	} else {
		now = time.Now()
	}
	rule.DTStart(now)

	after := rule.After(now, false)
	dtstart := util.Midnight(after, timezone)

	ruleSetString := fmt.Sprintf(
		"DTSTART:%s\nRRULE:%s",
		dtstart.UTC().Format("20060102T150405Z"),
		ruleString,
	)

	set, err := NewRuleSet(ruleSetString)
	require.NoError(
		t,
		err,
		"must be able to parse rule and start into ruleset: %s",
		ruleSetString,
	)

	return set
}

func GiveMeAFundingSchedule(
	nextContributionDate time.Time,
	ruleset *RuleSet,
) *FundingSchedule {
	return &FundingSchedule{
		FundingScheduleId: "fund_bogus",
		Name:              "Bogus Funding Schedule",
		Description:       "Bogus",
		RuleSet:           ruleset,
		NextRecurrence:    nextContributionDate,
	}
}

func TestSpending_CalculateNextContribution(t *testing.T) {
	t.Parallel()

	t.Run("next funding in the past updated", func(t *testing.T) {
		t.Parallel()

		today := util.Midnight(time.Now(), time.UTC)
		dayAfterTomorrow := util.Midnight(today.Add(48*time.Hour), time.UTC)
		dayAfterDayAfterTomorrow := util.Midnight(
			time.Now().Add(72*time.Hour),
			time.UTC,
		)
		assert.True(
			t,
			dayAfterDayAfterTomorrow.After(today),
			"dayAfterDayAfterTomorrow timestamp must come after today's",
		)

		ruleset := RuleToSet(
			t,
			time.UTC,
			"FREQ=WEEKLY;INTERVAL=2;BYDAY=FR",
			today,
		)
		spending := Spending{
			SpendingType:   SpendingTypeGoal,
			TargetAmount:   100,
			CurrentAmount:  0,
			NextRecurrence: dayAfterDayAfterTomorrow,
		}

		spending.CalculateNextContribution(
			t.Context(),
			time.UTC,
			GiveMeAFundingSchedule(dayAfterTomorrow, ruleset),
			time.Now(),
			testutils.GetLog(t),
		)
		assert.False(
			t,
			spending.IsBehind,
			"should not be behind because it will be funded before it is spent",
		)
		assert.EqualValues(
			t,
			spending.TargetAmount,
			spending.NextContributionAmount,
			"next contribution should be the entire amount",
		)
	})

	// This might eventually become obsolete, but it covers a bug scenario I discovered while working on institutions.

	t.Run("next funding in the past is behind", func(t *testing.T) {
		t.Parallel()

		today := util.Midnight(time.Now(), time.UTC)
		dayAfterTomorrow := util.Midnight(
			time.Now().Add(48*time.Hour),
			time.UTC,
		)
		assert.True(
			t,
			dayAfterTomorrow.After(today),
			"dayAfterTomorrow timestamp must come after today's",
		)
		ruleset := RuleToSet(
			t,
			time.UTC,
			"FREQ=WEEKLY;INTERVAL=2;BYDAY=FR",
			today,
		)

		spending := Spending{
			SpendingType:   SpendingTypeGoal,
			TargetAmount:   100,
			CurrentAmount:  0,
			NextRecurrence: dayAfterTomorrow,
		}

		spending.CalculateNextContribution(
			t.Context(),
			time.UTC,
			GiveMeAFundingSchedule(dayAfterTomorrow.Add(25*time.Hour), ruleset),
			time.Now(),
			testutils.GetLog(t),
		)
		assert.EqualValues(
			t,
			spending.TargetAmount,
			spending.NextContributionAmount,
			"next contribution should be the entire amount",
		)
		assert.True(
			t,
			spending.IsBehind,
			"spending should be behind since it will not be funded until after it is needed",
		)
	})

	t.Run("timezone near midnight", func(t *testing.T) {
		t.Parallel()

		// This test is here to prove a fix for https://github.com/monetr/monetr/issues/937
		// Basically, we want to make sure that if the user is close to their
		// funding schedule such that the server is already on the next day; that we
		// still calculate everything correctly. This was not happening, this test
		// accompanies a fix to remedy that situation.
		central, err := time.LoadLocation("America/Chicago")
		require.NoError(t, err, "must be able to load timezone")
		now := time.Date(2022, 06, 14, 22, 37, 43, 0, central)
		nextFunding := time.Date(2022, 06, 15, 0, 0, 0, 0, central)
		nextRecurrence := time.Date(2022, 7, 8, 0, 0, 0, 0, central)

		fundingRule := RuleToSet(
			t,
			central,
			"FREQ=MONTHLY;INTERVAL=1;BYMONTHDAY=15,-1",
			now,
		)
		spendingRule := RuleToSet(
			t,
			central,
			"FREQ=MONTHLY;INTERVAL=1;BYMONTHDAY=8",
			now,
		)

		spending := Spending{
			SpendingType:   SpendingTypeExpense,
			TargetAmount:   25000,
			CurrentAmount:  6960,
			RuleSet:        spendingRule,
			NextRecurrence: nextRecurrence.UTC(),
		}

		spending.CalculateNextContribution(
			t.Context(),
			central,
			GiveMeAFundingSchedule(nextFunding.UTC(), fundingRule),
			now,
			testutils.GetLog(t),
		)
		assert.EqualValues(
			t,
			9020,
			spending.NextContributionAmount,
			"next contribution amount should be half of the total needed to reach the target",
		)
	})

	t.Run("spend from a day early falls behind", func(t *testing.T) {
		t.Parallel()

		// This test is a placeholder for now. Recurring expenses are not always
		// consistent about the day they come in. If we try to process an expense
		// early then it can sometimes misrepresent that expense for the next cycle.
		// In this example, the expense was processed on April 9th, whereas it is
		// due on the 10th. Because the expense is funded on the 15th and last day
		// of each month, the contribution code believes that this expense has
		// fallen behind, when in fact it has not. This test simply proves this
		// behavior for now, until I find a way to fix it.
		now := time.Date(2022, 4, 9, 12, 0, 0, 0, time.UTC)
		nextDueDate := time.Date(2022, 4, 10, 0, 0, 0, 0, time.UTC)

		// This is spent every month on the 10th.
		spendingRule := RuleToSet(
			t,
			time.UTC,
			"FREQ=MONTHLY;INTERVAL=1;BYMONTHDAY=10",
			now,
		)

		// Contribute to the spending object on the 15th and last day of every month.
		fundingRule := RuleToSet(
			t,
			time.UTC,
			"FREQ=MONTHLY;INTERVAL=1;BYMONTHDAY=15,-1",
			now,
		)

		spending := Spending{
			SpendingType:   SpendingTypeExpense,
			TargetAmount:   1500,
			CurrentAmount:  0,
			NextRecurrence: nextDueDate,
			RuleSet:        spendingRule,
		}

		spending.CalculateNextContribution(
			t.Context(),
			time.UTC,
			GiveMeAFundingSchedule(fundingRule.After(now, false), fundingRule),
			now,
			testutils.GetLog(t),
		)
		assert.True(t, spending.IsBehind, "should be behind")
		assert.EqualValues(
			t,
			1500,
			spending.NextContributionAmount,
			"should try to contribute the entire amount",
		)
	})

	t.Run("spent the day after properly recalculates", func(t *testing.T) {
		t.Parallel()

		// This test is similar to the one above, but makes sure that if the
		// spending is calculated the day after it is due, that it will recalculate
		// properly.
		now := time.Date(2022, 4, 11, 12, 0, 0, 0, time.UTC)
		nextDueDate := time.Date(2022, 4, 10, 0, 0, 0, 0, time.UTC)
		subsequentDueDate := time.Date(2022, 5, 10, 0, 0, 0, 0, time.UTC)

		// This is spent every month on the 10th.
		spendingRule := RuleToSet(
			t,
			time.UTC,
			"FREQ=MONTHLY;INTERVAL=1;BYMONTHDAY=10",
			now,
		)

		// Contribute to the spending object on the 15th and last day of every month.
		fundingRule := RuleToSet(
			t,
			time.UTC,
			"FREQ=MONTHLY;INTERVAL=1;BYMONTHDAY=15,-1",
			now,
		)

		spending := Spending{
			SpendingType:   SpendingTypeExpense,
			TargetAmount:   1500,
			CurrentAmount:  0,
			NextRecurrence: nextDueDate,
			RuleSet:        spendingRule,
		}

		spending.CalculateNextContribution(
			t.Context(),
			time.UTC,
			GiveMeAFundingSchedule(fundingRule.After(now, false), fundingRule),
			now,
			testutils.GetLog(t),
		)
		assert.False(t, spending.IsBehind, "should not be behind")
		assert.Equal(
			t,
			subsequentDueDate,
			spending.NextRecurrence,
			"subsequent due date should be a month in the future",
		)
		assert.EqualValues(
			t,
			750,
			spending.NextContributionAmount,
			"next contribution should be half",
		)
	})

	t.Run("spend from a day early with last spent from", func(t *testing.T) {
		t.Parallel()

		// This is the same as the "spend from a day early falls behind" test above.
		// But now we know that the expense was spent from on the 9th, which is
		// closest to the occurrence on the 10th. So the 10th has already been
		// paid and it should not be counted again.
		now := time.Date(2022, 4, 9, 12, 0, 0, 0, time.UTC)
		nextDueDate := time.Date(2022, 4, 10, 0, 0, 0, 0, time.UTC)
		spentFrom := time.Date(2022, 4, 9, 0, 0, 0, 0, time.UTC)

		spendingRule := testutils.NewRuleSet(
			t,
			2022,
			1,
			10,
			time.UTC,
			"FREQ=MONTHLY;INTERVAL=1;BYMONTHDAY=10",
		)
		fundingRule := testutils.NewRuleSet(
			t,
			2022,
			1,
			15,
			time.UTC,
			"FREQ=MONTHLY;INTERVAL=1;BYMONTHDAY=15,-1",
		)

		spending := Spending{
			SpendingType:   SpendingTypeExpense,
			TargetAmount:   1500,
			CurrentAmount:  0,
			NextRecurrence: nextDueDate,
			LastSpentFrom:  &spentFrom,
			RuleSet:        spendingRule,
		}

		spending.CalculateNextContribution(
			t.Context(),
			time.UTC,
			GiveMeAFundingSchedule(fundingRule.After(now, false), fundingRule),
			now,
			testutils.GetLog(t),
		)
		assert.False(
			t,
			spending.IsBehind,
			"should not be behind since the 10th was already paid",
		)
		assert.Equal(
			t,
			nextDueDate,
			spending.NextRecurrence,
			"next recurrence should not change",
		)
		assert.EqualValues(
			t,
			750,
			spending.NextContributionAmount,
			"should be saving for May 10th over two contributions",
		)
	})

	t.Run(
		"spent from early before a funding is not funded again",
		func(t *testing.T) {
			t.Parallel()

			timezone := testutils.Must(t, time.LoadLocation, "America/Chicago")
			// Rent is due on the 1st but was paid on the 28th. Funding happens on the
			// 31st, which is before rent is due. Without knowing it was already paid
			// we would try to fund the entire amount again on the 31st.
			now := time.Date(2022, 10, 28, 12, 0, 0, 0, timezone)
			nextDueDate := time.Date(2022, 11, 1, 0, 0, 0, 0, timezone)
			spentFrom := time.Date(2022, 10, 28, 0, 0, 0, 0, timezone)

			spendingRule := testutils.NewRuleSet(
				t,
				2022,
				1,
				1,
				timezone,
				"FREQ=MONTHLY;INTERVAL=1;BYMONTHDAY=1",
			)
			fundingRule := testutils.NewRuleSet(
				t,
				2022,
				1,
				15,
				timezone,
				"FREQ=MONTHLY;INTERVAL=1;BYMONTHDAY=15,-1",
			)

			spending := Spending{
				SpendingType:   SpendingTypeExpense,
				TargetAmount:   100000,
				CurrentAmount:  0,
				NextRecurrence: nextDueDate,
				LastSpentFrom:  &spentFrom,
				RuleSet:        spendingRule,
			}
			withoutSpentFrom := spending
			withoutSpentFrom.LastSpentFrom = nil

			spending.CalculateNextContribution(
				t.Context(),
				timezone,
				GiveMeAFundingSchedule(
					fundingRule.After(now, false),
					fundingRule,
				),
				now,
				testutils.GetLog(t),
			)
			withoutSpentFrom.CalculateNextContribution(
				t.Context(),
				timezone,
				GiveMeAFundingSchedule(
					fundingRule.After(now, false),
					fundingRule,
				),
				now,
				testutils.GetLog(t),
			)

			assert.False(t, withoutSpentFrom.IsBehind, "should not be behind")
			assert.EqualValues(
				t,
				100000,
				withoutSpentFrom.NextContributionAmount,
				"without last spent from we would fund November 1st again",
			)

			assert.False(t, spending.IsBehind, "should not be behind")
			assert.Equal(
				t,
				nextDueDate,
				spending.NextRecurrence,
				"next recurrence should not change",
			)
			assert.EqualValues(
				t,
				33333,
				spending.NextContributionAmount,
				"should be saving for December 1st over three contributions",
			)
		},
	)

	t.Run("late expense keeps its allocation", func(t *testing.T) {
		t.Parallel()

		timezone := testutils.Must(t, time.LoadLocation, "America/Chicago")
		// Rent was due on the 1st, but it's the 3rd and it hasn't come in yet. The
		// money for it is still sitting in the expense. September was spent from
		// on time though, so we know October is just late.
		now := time.Date(2022, 10, 3, 12, 0, 0, 0, timezone)
		spentFrom := time.Date(2022, 9, 1, 0, 0, 0, 0, timezone)

		spendingRule := testutils.NewRuleSet(
			t,
			2022,
			1,
			1,
			timezone,
			"FREQ=MONTHLY;INTERVAL=1;BYMONTHDAY=1",
		)
		fundingRule := testutils.NewRuleSet(
			t,
			2022,
			1,
			15,
			timezone,
			"FREQ=MONTHLY;INTERVAL=1;BYMONTHDAY=15,-1",
		)

		spending := Spending{
			SpendingType:   SpendingTypeExpense,
			TargetAmount:   100000,
			CurrentAmount:  100000,
			NextRecurrence: time.Date(2022, 10, 1, 0, 0, 0, 0, timezone),
			LastSpentFrom:  &spentFrom,
			RuleSet:        spendingRule,
		}
		withoutSpentFrom := spending
		withoutSpentFrom.LastSpentFrom = nil

		spending.CalculateNextContribution(
			t.Context(),
			timezone,
			GiveMeAFundingSchedule(fundingRule.After(now, false), fundingRule),
			now,
			testutils.GetLog(t),
		)
		withoutSpentFrom.CalculateNextContribution(
			t.Context(),
			timezone,
			GiveMeAFundingSchedule(fundingRule.After(now, false), fundingRule),
			now,
			testutils.GetLog(t),
		)

		assert.False(t, withoutSpentFrom.IsBehind, "should not be behind")
		assert.EqualValues(
			t,
			0,
			withoutSpentFrom.NextContributionAmount,
			"without last spent from we think October's money is for November",
		)

		assert.False(
			t,
			spending.IsBehind,
			"should not be behind, there is enough for October",
		)
		assert.Equal(
			t,
			time.Date(2022, 11, 1, 0, 0, 0, 0, timezone),
			spending.NextRecurrence,
			"next recurrence should move to November",
		)
		assert.EqualValues(
			t,
			50000,
			spending.NextContributionAmount,
			"should be saving for November over two contributions",
		)
	})

	t.Run("late expense without enough is behind", func(t *testing.T) {
		t.Parallel()

		timezone := testutils.Must(t, time.LoadLocation, "America/Chicago")
		now := time.Date(2022, 10, 3, 12, 0, 0, 0, timezone)
		spentFrom := time.Date(2022, 9, 1, 0, 0, 0, 0, timezone)

		spendingRule := testutils.NewRuleSet(
			t,
			2022,
			1,
			1,
			timezone,
			"FREQ=MONTHLY;INTERVAL=1;BYMONTHDAY=1",
		)
		fundingRule := testutils.NewRuleSet(
			t,
			2022,
			1,
			15,
			timezone,
			"FREQ=MONTHLY;INTERVAL=1;BYMONTHDAY=15,-1",
		)

		spending := Spending{
			SpendingType:   SpendingTypeExpense,
			TargetAmount:   100000,
			CurrentAmount:  40000,
			NextRecurrence: time.Date(2022, 10, 1, 0, 0, 0, 0, timezone),
			LastSpentFrom:  &spentFrom,
			RuleSet:        spendingRule,
		}

		spending.CalculateNextContribution(
			t.Context(),
			timezone,
			GiveMeAFundingSchedule(fundingRule.After(now, false), fundingRule),
			now,
			testutils.GetLog(t),
		)
		assert.True(
			t,
			spending.IsBehind,
			"should be behind, there isn't enough for October",
		)
		assert.EqualValues(
			t,
			50000,
			spending.NextContributionAmount,
			"the 40000 will go to October so November needs all of it",
		)
	})

	t.Run(
		"late expense past the halfway point is not late",
		func(t *testing.T) {
			t.Parallel()

			timezone := testutils.Must(t, time.LoadLocation, "America/Chicago")
			// It's the 20th, which is closer to November 1st than October 1st. So if
			// October hasn't been spent from by now we stop holding money for it.
			now := time.Date(2022, 10, 20, 12, 0, 0, 0, timezone)
			spentFrom := time.Date(2022, 9, 1, 0, 0, 0, 0, timezone)

			spendingRule := testutils.NewRuleSet(
				t,
				2022,
				1,
				1,
				timezone,
				"FREQ=MONTHLY;INTERVAL=1;BYMONTHDAY=1",
			)
			fundingRule := testutils.NewRuleSet(
				t,
				2022,
				1,
				15,
				timezone,
				"FREQ=MONTHLY;INTERVAL=1;BYMONTHDAY=15,-1",
			)

			spending := Spending{
				SpendingType:   SpendingTypeExpense,
				TargetAmount:   100000,
				CurrentAmount:  100000,
				NextRecurrence: time.Date(2022, 11, 1, 0, 0, 0, 0, timezone),
				LastSpentFrom:  &spentFrom,
				RuleSet:        spendingRule,
			}
			withoutSpentFrom := spending
			withoutSpentFrom.LastSpentFrom = nil

			spending.CalculateNextContribution(
				t.Context(),
				timezone,
				GiveMeAFundingSchedule(
					fundingRule.After(now, false),
					fundingRule,
				),
				now,
				testutils.GetLog(t),
			)
			withoutSpentFrom.CalculateNextContribution(
				t.Context(),
				timezone,
				GiveMeAFundingSchedule(
					fundingRule.After(now, false),
					fundingRule,
				),
				now,
				testutils.GetLog(t),
			)
			assert.Equal(
				t,
				withoutSpentFrom.IsBehind,
				spending.IsBehind,
				"should be the same as without last spent from",
			)
			assert.Equal(
				t,
				withoutSpentFrom.NextContributionAmount,
				spending.NextContributionAmount,
				"should be the same as without last spent from",
			)
			assert.False(t, spending.IsBehind, "should not be behind")
			assert.EqualValues(
				t,
				0,
				spending.NextContributionAmount,
				"already have enough for November",
			)
		},
	)

	t.Run("stale last spent from is ignored", func(t *testing.T) {
		t.Parallel()

		timezone := testutils.Must(t, time.LoadLocation, "America/Chicago")
		// The last time this was spent from was July, so we don't know anything
		// about whether October was paid or not.
		now := time.Date(2022, 10, 3, 12, 0, 0, 0, timezone)
		spentFrom := time.Date(2022, 7, 1, 0, 0, 0, 0, timezone)

		spendingRule := testutils.NewRuleSet(
			t,
			2022,
			1,
			1,
			timezone,
			"FREQ=MONTHLY;INTERVAL=1;BYMONTHDAY=1",
		)
		fundingRule := testutils.NewRuleSet(
			t,
			2022,
			1,
			15,
			timezone,
			"FREQ=MONTHLY;INTERVAL=1;BYMONTHDAY=15,-1",
		)

		spending := Spending{
			SpendingType:   SpendingTypeExpense,
			TargetAmount:   100000,
			CurrentAmount:  100000,
			NextRecurrence: time.Date(2022, 10, 1, 0, 0, 0, 0, timezone),
			LastSpentFrom:  &spentFrom,
			RuleSet:        spendingRule,
		}
		withoutSpentFrom := spending
		withoutSpentFrom.LastSpentFrom = nil

		spending.CalculateNextContribution(
			t.Context(),
			timezone,
			GiveMeAFundingSchedule(fundingRule.After(now, false), fundingRule),
			now,
			testutils.GetLog(t),
		)
		withoutSpentFrom.CalculateNextContribution(
			t.Context(),
			timezone,
			GiveMeAFundingSchedule(fundingRule.After(now, false), fundingRule),
			now,
			testutils.GetLog(t),
		)
		assert.Equal(
			t,
			withoutSpentFrom.IsBehind,
			spending.IsBehind,
			"should be the same as without last spent from",
		)
		assert.Equal(
			t,
			withoutSpentFrom.NextContributionAmount,
			spending.NextContributionAmount,
			"should be the same as without last spent from",
		)
	})

	t.Run("goal ignores last spent from", func(t *testing.T) {
		t.Parallel()

		timezone := testutils.Must(t, time.LoadLocation, "America/Chicago")
		now := time.Date(2022, 10, 3, 12, 0, 0, 0, timezone)
		spentFrom := time.Date(2022, 10, 2, 0, 0, 0, 0, timezone)

		fundingRule := testutils.NewRuleSet(
			t,
			2022,
			1,
			15,
			timezone,
			"FREQ=MONTHLY;INTERVAL=1;BYMONTHDAY=15,-1",
		)

		spending := Spending{
			SpendingType:   SpendingTypeGoal,
			TargetAmount:   100000,
			CurrentAmount:  20000,
			UsedAmount:     10000,
			NextRecurrence: time.Date(2022, 12, 1, 0, 0, 0, 0, timezone),
			LastSpentFrom:  &spentFrom,
		}
		withoutSpentFrom := spending
		withoutSpentFrom.LastSpentFrom = nil

		spending.CalculateNextContribution(
			t.Context(),
			timezone,
			GiveMeAFundingSchedule(fundingRule.After(now, false), fundingRule),
			now,
			testutils.GetLog(t),
		)
		withoutSpentFrom.CalculateNextContribution(
			t.Context(),
			timezone,
			GiveMeAFundingSchedule(fundingRule.After(now, false), fundingRule),
			now,
			testutils.GetLog(t),
		)
		assert.Equal(
			t,
			withoutSpentFrom.IsBehind,
			spending.IsBehind,
			"should be the same as without last spent from",
		)
		assert.Equal(
			t,
			withoutSpentFrom.NextContributionAmount,
			spending.NextContributionAmount,
			"should be the same as without last spent from",
		)
	})

	t.Run("more frequent than funding", func(t *testing.T) {
		t.Parallel()

		now := time.Date(2022, 4, 14, 12, 0, 0, 0, time.UTC)
		nextDueDate := time.Date(2022, 4, 15, 0, 0, 0, 0, time.UTC)

		// We need to spend this expense every Friday. In April the Fridays are the
		// 15th, 22nd, and 29th, and the 15th also happens to be a payday below.
		spendingRule := RuleToSet(
			t,
			time.UTC,
			"FREQ=WEEKLY;INTERVAL=1;BYDAY=FR",
			now,
		)

		// Contribute to the spending object on the 15th and last day of every
		// month, so the first paycheck after now lands on the 15th and the next on
		// the 30th.
		fundingRule := RuleToSet(
			t,
			time.UTC,
			"FREQ=MONTHLY;INTERVAL=1;BYMONTHDAY=15,-1",
			now,
		)

		spending := Spending{
			SpendingType:   SpendingTypeExpense,
			TargetAmount:   1500,
			CurrentAmount:  0,
			NextRecurrence: nextDueDate,
			RuleSet:        spendingRule,
		}

		spending.CalculateNextContribution(
			t.Context(),
			time.UTC,
			GiveMeAFundingSchedule(fundingRule.After(now, false), fundingRule),
			now,
			testutils.GetLog(t),
		)
		assert.False(t, spending.IsBehind, "should not be behind")
		// The paycheck on the 15th has to cover every Friday before the next one on
		// the 30th: the 15th, 22nd, and 29th. The Friday that lands on payday still
		// counts, so that is 3 * 1500.
		assert.EqualValues(
			t,
			4500,
			spending.NextContributionAmount,
			"should cover all three Fridays before the next paycheck",
		)
	})

	t.Run("more frequent, odd scenario", func(t *testing.T) {
		t.Parallel()

		now := time.Date(2022, 4, 9, 12, 0, 0, 0, time.UTC)
		nextDueDate := time.Date(2022, 4, 11, 0, 0, 0, 0, time.UTC)

		// We need to spend this expense every Friday.
		spendingRule := RuleToSet(
			t,
			time.UTC,
			"FREQ=WEEKLY;INTERVAL=1;BYDAY=MO",
			now,
		)

		// Contribute to the spending object on the 15th and last day of every month.
		fundingRule := RuleToSet(
			t,
			time.UTC,
			"FREQ=MONTHLY;INTERVAL=1;BYMONTHDAY=15,-1",
			now,
		)

		spending := Spending{
			SpendingType:   SpendingTypeExpense,
			TargetAmount:   5000,
			CurrentAmount:  5000, // We have enough to cover the 11th, but not subsequent ones.
			NextRecurrence: nextDueDate,
			RuleSet:        spendingRule,
		}
		spending.CalculateNextContribution(
			t.Context(),
			time.UTC,
			GiveMeAFundingSchedule(fundingRule.After(now, false), fundingRule),
			now,
			testutils.GetLog(t),
		)
		assert.False(t, spending.IsBehind, "should not be behind")
		assert.EqualValues(
			t,
			10000,
			spending.NextContributionAmount,
			"we should allocate the target * 2 to cover the next spending period for the expense",
		)

		// What if we spend it on the 12th?
		now = time.Date(2022, 4, 12, 12, 0, 0, 0, time.UTC)
		// This will make it evaluate how much it needs to allocate for the next two instances of the expense.
		spending.CurrentAmount = 0
		spending.CalculateNextContribution(
			t.Context(),
			time.UTC,
			GiveMeAFundingSchedule(fundingRule.After(now, false), fundingRule),
			now,
			testutils.GetLog(t),
		)
		assert.False(t, spending.IsBehind, "should not be behind")
		assert.EqualValues(
			t,
			10000,
			spending.NextContributionAmount,
			"we will need to contribute twice the target on the 15th in order to fulfill the expense",
		)
		expectedNextRecurrence := time.Date(2022, 4, 18, 0, 0, 0, 0, time.UTC)
		assert.Equal(
			t,
			expectedNextRecurrence,
			spending.NextRecurrence,
			"should then be needed next on the 18th",
		)
	})

	t.Run("more frequent over-allocated", func(t *testing.T) {
		t.Parallel()

		now := time.Date(2022, 4, 9, 12, 0, 0, 0, time.UTC)
		nextDueDate := time.Date(2022, 4, 11, 0, 0, 0, 0, time.UTC)

		// We need to spend this expense every Friday.
		spendingRule := RuleToSet(
			t,
			time.UTC,
			"FREQ=WEEKLY;INTERVAL=1;BYDAY=MO",
			now,
		)

		// Contribute to the spending object on the 15th and last day of every month.
		fundingRule := RuleToSet(
			t,
			time.UTC,
			"FREQ=MONTHLY;INTERVAL=1;BYMONTHDAY=15,-1",
			now,
		)

		spending := Spending{
			SpendingType:   SpendingTypeExpense,
			TargetAmount:   5000,
			CurrentAmount:  16000, // Allocate enough for this funding period and the next one.
			NextRecurrence: nextDueDate,
			RuleSet:        spendingRule,
		}
		spending.CalculateNextContribution(
			t.Context(),
			time.UTC,
			GiveMeAFundingSchedule(fundingRule.After(now, false), fundingRule),
			now,
			testutils.GetLog(t),
		)
		assert.False(t, spending.IsBehind, "should not be behind")
		assert.EqualValues(
			t,
			0,
			spending.NextContributionAmount,
			"because we are over-allocated we should not need to fund this spending at all this next period",
		)
	})

	t.Run("goal over allocated", func(t *testing.T) {
		t.Parallel()

		now := time.Date(2022, 4, 9, 12, 0, 0, 0, time.UTC)
		nextDueDate := time.Date(2022, 4, 11, 0, 0, 0, 0, time.UTC)

		// But we can only contribute to the expense twice a month.
		fundingRule := RuleToSet(
			t,
			time.UTC,
			"FREQ=MONTHLY;INTERVAL=1;BYMONTHDAY=15,-1",
			now,
		)

		spending := Spending{
			SpendingType:   SpendingTypeGoal,
			TargetAmount:   5000,
			CurrentAmount:  16000, // Allocate enough for this funding period and the next one.
			NextRecurrence: nextDueDate,
		}
		spending.CalculateNextContribution(
			t.Context(),
			time.UTC,
			GiveMeAFundingSchedule(fundingRule.After(now, false), fundingRule),
			now,
			testutils.GetLog(t),
		)
		assert.False(t, spending.IsBehind, "should not be behind")
		assert.EqualValues(
			t,
			0,
			spending.NextContributionAmount,
			"because we are beyond our target amount for the goal there is nothing more to contribute",
		)
	})

	t.Run(
		"dont spend more frequent expense before funding",
		func(t *testing.T) {
			t.Parallel()

			// This tests what happens if we need $50 every monday, but one monday we don't spend it. What happens on the
			// next funding.
			now := time.Date(2022, 4, 9, 12, 0, 0, 0, time.UTC)
			nextDueDate := time.Date(2022, 4, 11, 0, 0, 0, 0, time.UTC)

			spendingRule := RuleToSet(
				t,
				time.UTC,
				"FREQ=WEEKLY;INTERVAL=1;BYDAY=MO",
				now,
			)
			contributionRule := RuleToSet(
				t,
				time.UTC,
				"FREQ=MONTHLY;INTERVAL=1;BYMONTHDAY=15,-1",
				now,
			)

			spending := Spending{
				SpendingType:   SpendingTypeExpense,
				TargetAmount:   5000,
				CurrentAmount:  5000, // We have enough to cover the 11th, but not subsequent ones.
				NextRecurrence: nextDueDate,
				RuleSet:        spendingRule,
			}

			spending.CalculateNextContribution(
				t.Context(),
				time.UTC,
				GiveMeAFundingSchedule(
					contributionRule.After(now, false),
					contributionRule,
				),
				now,
				testutils.GetLog(t),
			)
			assert.False(t, spending.IsBehind, "should not be behind")
			assert.EqualValues(
				t,
				10000,
				spending.NextContributionAmount,
				"we will need to allocate the target * 2 for the 2 spending events in the second funding period",
			)

			// Now if the 15th (payday) comes and we still have not spent this expense. We need to calculate how much more
			// we need.
			now = time.Date(2022, 4, 15, 0, 0, 0, 0, time.UTC)
			spending.CalculateNextContribution(
				t.Context(),
				time.UTC,
				GiveMeAFundingSchedule(
					contributionRule.After(now, false),
					contributionRule,
				),
				now,
				testutils.GetLog(t),
			)
			// Because we are calculating the next contribution, on the day of that contribution it thinks that a
			// contribution cannot be made before the next X recurrences. Because of this the expense has fallen behind.
			assert.True(
				t,
				spending.IsBehind,
				"should be behind because this funding period needs $100 but only $50 is allocated to the spending object",
			)
			assert.EqualValues(
				t,
				10000,
				spending.NextContributionAmount,
				"we still need to allocate 2x the target for the second funding period",
			)
			expectedNextRecurrence := time.Date(
				2022,
				4,
				18,
				0,
				0,
				0,
				0,
				time.UTC,
			)
			assert.Equal(
				t,
				expectedNextRecurrence,
				spending.NextRecurrence,
				"should then be needed next on the 18th",
			)
		},
	)

	t.Run("generic monthly expense - central time", func(t *testing.T) {
		t.Parallel()

		location, err := time.LoadLocation("America/Chicago")
		require.NoError(t, err, "must be able to load timezone")
		// Now is before the pay day, so there should be two contributions.
		now := time.Date(2022, 4, 9, 12, 0, 0, 0, location)
		nextDueDate := time.Date(2022, 5, 2, 0, 0, 0, 0, location)

		spendingRule := RuleToSet(
			t,
			location,
			"FREQ=MONTHLY;INTERVAL=1;BYMONTHDAY=2",
			now,
		)
		contributionRule := RuleToSet(
			t,
			location,
			"FREQ=MONTHLY;INTERVAL=1;BYMONTHDAY=15,-1",
			now,
		)

		spending := Spending{
			SpendingType:   SpendingTypeExpense,
			TargetAmount:   5000,
			CurrentAmount:  0,
			NextRecurrence: nextDueDate,
			RuleSet:        spendingRule,
		}

		spending.CalculateNextContribution(
			t.Context(),
			time.UTC,
			GiveMeAFundingSchedule(
				contributionRule.After(now, false),
				contributionRule,
			),
			now,
			testutils.GetLog(t),
		)
		assert.False(t, spending.IsBehind, "should not be behind")
		assert.EqualValues(
			t,
			2500,
			spending.NextContributionAmount,
			"give that there will be 2 contributions, half of the target amount should be allocated on the next contribution",
		)
	})

	t.Run("generic monthly expense stale", func(t *testing.T) {
		t.Parallel()

		location, err := time.LoadLocation("America/Chicago")
		require.NoError(t, err, "must be able to load timezone")
		// Now is before the pay day, so there should be two contributions.
		now := time.Date(2022, 4, 9, 12, 0, 0, 0, location)
		nextDueDate := time.Date(2022, 4, 2, 0, 0, 0, 0, location)

		spendingRule := RuleToSet(
			t,
			location,
			"FREQ=MONTHLY;INTERVAL=1;BYMONTHDAY=2",
			now,
		)
		contributionRule := RuleToSet(
			t,
			location,
			"FREQ=MONTHLY;INTERVAL=1;BYMONTHDAY=15,-1",
			now,
		)

		spending := Spending{
			SpendingType:   SpendingTypeExpense,
			TargetAmount:   5000,
			CurrentAmount:  100, // We have enough to cover the 11th, but not subsequent ones.
			NextRecurrence: nextDueDate,
			RuleSet:        spendingRule,
		}

		spending.CalculateNextContribution(
			t.Context(),
			time.UTC,
			GiveMeAFundingSchedule(
				contributionRule.After(now, false),
				contributionRule,
			),
			now,
			testutils.GetLog(t),
		)
		assert.False(t, spending.IsBehind, "should not be behind")
		assert.EqualValues(
			t,
			2450,
			spending.NextContributionAmount,
			"little bit less than half per contribution",
		)
	})

	t.Run("yearly generic", func(t *testing.T) {
		t.Parallel()

		location, err := time.LoadLocation("America/Chicago")
		require.NoError(t, err, "must be able to load timezone")
		// Now is before the pay day, so there should be two contributions.
		now := time.Date(2022, 4, 9, 12, 0, 0, 0, location)
		nextDueDate := time.Date(2023, 1, 1, 0, 0, 0, 0, location)

		spendingRule := RuleToSet(
			t,
			location,
			"FREQ=YEARLY;INTERVAL=1;BYMONTH=2;BYMONTHDAY=1",
			now,
		)
		contributionRule := RuleToSet(
			t,
			location,
			"FREQ=MONTHLY;INTERVAL=1;BYMONTHDAY=15,-1",
			now,
		)

		spending := Spending{
			SpendingType:   SpendingTypeExpense,
			TargetAmount:   20000,
			CurrentAmount:  1454,
			NextRecurrence: nextDueDate,
			RuleSet:        spendingRule,
		}

		spending.CalculateNextContribution(
			t.Context(),
			time.UTC,
			GiveMeAFundingSchedule(
				contributionRule.After(now, false),
				contributionRule,
			),
			now,
			testutils.GetLog(t),
		)
		assert.False(t, spending.IsBehind, "should not be behind")
		assert.EqualValues(
			t,
			1030,
			spending.NextContributionAmount,
			"little bit less than half per contribution",
		)
	})

	t.Run("contribution rule is today", func(t *testing.T) {
		t.Parallel()

		location, err := time.LoadLocation("America/Chicago")
		require.NoError(t, err, "must be able to load timezone")
		// 3 minutes after the funding schedule is set to contribute.
		now := time.Date(2022, 4, 1, 0, 3, 0, 0, location)
		fundingDate := time.Date(2022, 4, 1, 0, 0, 0, 0, location)
		nextDueDate := time.Date(2023, 1, 1, 0, 0, 0, 0, location)

		spendingRule := RuleToSet(
			t,
			location,
			"FREQ=YEARLY;INTERVAL=1;BYMONTH=2;BYMONTHDAY=1",
			now,
		)
		contributionRule := RuleToSet(
			t,
			location,
			"FREQ=MONTHLY;INTERVAL=1;BYMONTHDAY=15,-1",
			now,
		)

		spending := Spending{
			SpendingType:   SpendingTypeExpense,
			TargetAmount:   20000,
			CurrentAmount:  1454,
			NextRecurrence: nextDueDate,
			RuleSet:        spendingRule,
		}

		spending.CalculateNextContribution(
			t.Context(),
			time.UTC,
			GiveMeAFundingSchedule(fundingDate, contributionRule),
			now,
			testutils.GetLog(t),
		)
		assert.False(t, spending.IsBehind, "should not be behind")
		assert.EqualValues(
			t,
			1030,
			spending.NextContributionAmount,
			"little bit less than half per contribution",
		)
	})

	t.Run("expense recurs on funding date", func(t *testing.T) {
		t.Parallel()

		timezone, err := time.LoadLocation("America/Chicago")
		require.NoError(t, err, "must be able to load timezone")
		now := time.Date(2022, 9, 27, 14, 32, 0, 0, timezone)
		nextFundingDate := time.Date(2022, 9, 30, 0, 0, 0, 0, timezone)
		nextDueDate := time.Date(2022, 10, 15, 0, 0, 0, 0, timezone)

		spendingRule := RuleToSet(
			t,
			timezone,
			"FREQ=MONTHLY;INTERVAL=1;BYMONTHDAY=15",
			now,
		)
		contributionRule := RuleToSet(
			t,
			timezone,
			"FREQ=MONTHLY;INTERVAL=1;BYMONTHDAY=15,-1",
			now,
		)

		spending := Spending{
			SpendingType:   SpendingTypeExpense,
			TargetAmount:   25000,
			CurrentAmount:  0,
			NextRecurrence: nextDueDate,
			RuleSet:        spendingRule,
		}

		spending.CalculateNextContribution(
			t.Context(),
			timezone,
			GiveMeAFundingSchedule(nextFundingDate, contributionRule),
			now,
			testutils.GetLog(t),
		)
		assert.EqualValues(
			t,
			12500,
			spending.NextContributionAmount,
			"should be half of the target amount",
		)
	})

	t.Run(
		"expense recurring on the first funding date is funded by that paycheck",
		func(t *testing.T) {
			t.Parallel()

			// Expense costs $100 every Friday and we get paid on the 15th and last day
			// of the month. In August 2025 the 15th is a Friday, so the spending lands
			// right on a payday. The paycheck on the 15th has to cover every spending
			// until the next paycheck on the 31st (the 15th, 22nd, and 29th), so we
			// need $300. We used to drop the spending that fell on the 15th and only
			// set aside $200, leaving us a spend short. Timezone is pinned to UTC so
			// this does not get flaky.
			now := time.Date(
				2025,
				8,
				11,
				12,
				0,
				0,
				0,
				time.UTC,
			) // Monday before payday
			nextDueDate := time.Date(
				2025,
				8,
				15,
				0,
				0,
				0,
				0,
				time.UTC,
			) // Friday, also a payday

			spendingRule := RuleToSet(
				t,
				time.UTC,
				"FREQ=WEEKLY;INTERVAL=1;BYDAY=FR",
				now,
			)
			fundingRule := RuleToSet(
				t,
				time.UTC,
				"FREQ=MONTHLY;INTERVAL=1;BYMONTHDAY=15,-1",
				now,
			)

			spending := Spending{
				SpendingType:   SpendingTypeExpense,
				TargetAmount:   100,
				CurrentAmount:  0,
				NextRecurrence: nextDueDate,
				RuleSet:        spendingRule,
			}

			spending.CalculateNextContribution(
				t.Context(),
				time.UTC,
				GiveMeAFundingSchedule(
					fundingRule.After(now, false),
					fundingRule,
				),
				now,
				testutils.GetLog(t),
			)

			assert.False(
				t,
				spending.IsBehind,
				"should not be behind before the first paycheck",
			)
			assert.EqualValues(
				t,
				300,
				spending.NextContributionAmount,
				"should cover the cleaning on the 15th too, so all three Fridays",
			)
		},
	)

	t.Run("goal is due on a funding date", func(t *testing.T) {
		t.Parallel()

		timezone, err := time.LoadLocation("America/Chicago")
		require.NoError(t, err, "must be able to load timezone")
		now := time.Date(2022, 1, 1, 14, 0, 0, 0, timezone)
		nextFundingDate := time.Date(2022, 1, 15, 0, 0, 0, 0, timezone)
		nextDueDate := time.Date(2022, 12, 31, 0, 0, 0, 0, timezone)

		// But we can only contribute to the goal twice a month.
		contributionRule := RuleToSet(
			t,
			timezone,
			"FREQ=MONTHLY;INTERVAL=1;BYMONTHDAY=15,-1",
			now,
		)

		spending := Spending{
			SpendingType:   SpendingTypeGoal,
			TargetAmount:   12000,
			CurrentAmount:  0,
			NextRecurrence: nextDueDate,
		}

		spending.CalculateNextContribution(
			t.Context(),
			timezone,
			GiveMeAFundingSchedule(nextFundingDate, contributionRule),
			now,
			testutils.GetLog(t),
		)
		assert.EqualValues(
			t,
			500,
			spending.NextContributionAmount,
			"should be 12000/24",
		)
	})

	t.Run("daylight savings time fix", func(t *testing.T) {
		t.Parallel()

		timezone, err := time.LoadLocation("America/Chicago")
		require.NoError(t, err, "must be able to load timezone")
		now, err := time.Parse(time.RFC3339, "2024-10-08T22:15:04.541Z")
		assert.NoError(t, err, "must be able to get now")

		expectedNextDate := time.Date(2025, 01, 01, 0, 0, 0, 0, timezone)

		spendingString := "DTSTART:20230401T050000Z\nRRULE:FREQ=MONTHLY;INTERVAL=3;BYMONTHDAY=1"
		spendingRule, err := NewRuleSet(spendingString)
		assert.NoError(t, err, "must be able to parse the rule")

		contributionString := "DTSTART:20230228T060000Z\nRRULE:FREQ=MONTHLY;INTERVAL=1;BYMONTHDAY=15,-1"
		contributionRule, err := NewRuleSet(contributionString)
		assert.NoError(t, err, "must be able to parse the rule")

		spending := Spending{
			SpendingType:           SpendingTypeExpense,
			TargetAmount:           20000,
			CurrentAmount:          0,
			NextContributionAmount: 0,
			NextRecurrence: time.Date(2024, 10, 1, 0, 0, 0, 0, timezone).
				UTC(),
			RuleSet: spendingRule,
		}
		spending.CalculateNextContribution(
			t.Context(),
			timezone,
			&FundingSchedule{
				FundingScheduleId: "fund_bogus",
				Name:              "Bogus Funding Schedule",
				Description:       "Bogus",
				RuleSet:           contributionRule,
				NextRecurrence: time.Date(2024, 10, 15, 0, 0, 0, 0, timezone).
					UTC(),
			},
			now,
			testutils.GetLog(t),
		)
		assert.EqualValues(t, 3333, spending.NextContributionAmount)
		assert.EqualValues(
			t,
			expectedNextDate.UTC(),
			spending.NextRecurrence.UTC(),
			"next recurrence should handle DST transition",
		)
	})

	t.Run("fund every wednesday", func(t *testing.T) {
		t.Parallel()

		userTimezone, err := time.LoadLocation("America/New_York")
		require.NoError(t, err, "must be able to load timezone")

		serverTimezone, err := time.LoadLocation("America/Chicago")
		require.NoError(t, err, "must be able to load timezone")

		now := time.Date(2025, 2, 23, 0, 0, 0, 0, userTimezone).
			In(serverTimezone)
		assert.NoError(t, err, "must be able to get now")

		spendingString := "DTSTART:20250122T050000\nRRULE:FREQ=MONTHLY;INTERVAL=1;BYMONTHDAY=22"
		spendingRule, err := NewRuleSet(spendingString)
		spendingRule.DTStart(spendingRule.GetDTStart().In(userTimezone))
		assert.NoError(t, err, "must be able to parse the rule")

		contributionString := "DTSTART:20250122T050000Z\nRRULE:FREQ=WEEKLY;INTERVAL=2;BYDAY=WE"
		contributionRule, err := NewRuleSet(contributionString)
		contributionRule.DTStart(contributionRule.GetDTStart().In(userTimezone))
		assert.NoError(t, err, "must be able to parse the rule")

		spending := Spending{
			SpendingType:           SpendingTypeExpense,
			TargetAmount:           20000,
			CurrentAmount:          0,
			NextContributionAmount: 0,
			NextRecurrence:         spendingRule.After(now, false).UTC(),
			RuleSet:                spendingRule,
		}
		funding := FundingSchedule{
			FundingScheduleId: "fund_bogus",
			Name:              "Bogus Funding Schedule",
			Description:       "Bogus",
			RuleSet:           contributionRule,
			NextRecurrence:    contributionRule.After(now, false).UTC(),
		}
		spending.CalculateNextContribution(
			t.Context(),
			userTimezone,
			&funding,
			now,
			testutils.GetLog(t),
		)
		assert.NoError(t, err)
		assert.EqualValues(
			t,
			10000,
			spending.NextContributionAmount,
			"should contribute half next time",
		)
	})

	t.Run("another miscalculation bug", func(t *testing.T) {
		t.Parallel()

		// Trying to reproduce the issue observed in
		// https://github.com/monetr/monetr/issues/2623 but I'm not able to
		// reproduce the issue. Ultimately the call stack ends at calculate next
		// contribution with the data setup below. But in this test the result is
		// correct and isn't wrong. But in the logged behavior it is wrong. Not sure
		// whats going on here.
		timezone, err := time.LoadLocation("America/Chicago")
		require.NoError(t, err, "must be able to load timezone")
		now := time.Date(2025, 5, 15, 15, 28, 9, 0, time.UTC)

		spendingString := "DTSTART:20241115T060000Z\nRRULE:FREQ=MONTHLY;INTERVAL=1;BYMONTHDAY=15"
		spendingRule, err := NewRuleSet(spendingString)
		spendingRule.DTStart(spendingRule.GetDTStart().In(timezone))
		assert.NoError(t, err, "must be able to parse the rule")

		contributionString := "DTSTART:20241115T060000Z\nRRULE:FREQ=MONTHLY;INTERVAL=1;BYMONTHDAY=15,-1"
		contributionRule, err := NewRuleSet(contributionString)
		contributionRule.DTStart(contributionRule.GetDTStart().In(timezone))
		assert.NoError(t, err, "must be able to parse the rule")

		lastRecurrence := time.Date(2025, 5, 15, 5, 0, 0, 0, time.UTC)
		spending := Spending{
			SpendingType:           SpendingTypeExpense,
			TargetAmount:           50000,
			CurrentAmount:          17890,
			NextContributionAmount: 0,
			NextRecurrence: time.Date(
				2025,
				6,
				15,
				5,
				0,
				0,
				0,
				time.UTC,
			),
			LastRecurrence: &lastRecurrence,
			RuleSet:        spendingRule,
			IsBehind:       false,
		}
		funding := FundingSchedule{
			FundingScheduleId:      "fund_bogus",
			Name:                   "Bogus Funding Schedule",
			Description:            "Bogus",
			RuleSet:                contributionRule,
			NextRecurrence:         contributionRule.After(now, false).UTC(),
			NextRecurrenceOriginal: contributionRule.After(now, false).UTC(),
		}
		spending.CalculateNextContribution(
			t.Context(),
			timezone,
			&funding,
			now,
			testutils.GetLog(t),
		)
		assert.NoError(t, err)
		assert.EqualValues(
			t,
			16055,
			spending.NextContributionAmount,
			"should contribute half of the remaining amount",
		)
	})

	t.Run(
		"timezone ahead of UTC counts events in the right funding period",
		func(t *testing.T) {
			t.Parallel()

			// The stored DTSTART on a ruleset is the instant of midnight in the user's
			// timezone but is represented in UTC. For timezones ahead of UTC that UTC
			// representation falls on the previous day, and evaluating the rule without
			// adjusting it back into the user's timezone shifts every occurrence a full
			// day late. Here the expense is due on the 14th, the day before it is
			// funded on the 15th, with nothing allocated to it; it must be considered
			// behind. With the shifted occurrences the due date would collide with the
			// funding date instead and the expense would not appear behind at all.
			timezone, err := time.LoadLocation("Australia/Sydney")
			require.NoError(t, err, "must be able to load timezone")
			now := time.Date(2022, 2, 1, 12, 0, 0, 0, timezone)

			// Due on the 14th of every month, midnight in Sydney (+11).
			spendingString := "DTSTART:20220113T130000Z\nRRULE:FREQ=MONTHLY;INTERVAL=1;BYMONTHDAY=14"
			spendingRule, err := NewRuleSet(spendingString)
			require.NoError(t, err, "must be able to parse the rule")

			// Funded on the 15th of every month, midnight in Sydney (+11).
			contributionString := "DTSTART:20220114T130000Z\nRRULE:FREQ=MONTHLY;INTERVAL=1;BYMONTHDAY=15"
			contributionRule, err := NewRuleSet(contributionString)
			require.NoError(t, err, "must be able to parse the rule")

			spending := Spending{
				SpendingType:  SpendingTypeExpense,
				TargetAmount:  5000,
				CurrentAmount: 0,
				NextRecurrence: time.Date(2022, 2, 14, 0, 0, 0, 0, timezone).
					UTC(),
				RuleSet: spendingRule,
			}

			spending.CalculateNextContribution(
				t.Context(),
				timezone,
				GiveMeAFundingSchedule(
					time.Date(2022, 2, 15, 0, 0, 0, 0, timezone).UTC(),
					contributionRule,
				),
				now,
				testutils.GetLog(t),
			)
			assert.True(
				t,
				spending.IsBehind,
				"should be behind, the expense is due the day before it is funded and has nothing allocated",
			)
			assert.EqualValues(
				t,
				5000,
				spending.NextContributionAmount,
				"should contribute the entire amount for the next spending event",
			)
		},
	)
}

func TestSpending_GetRecurrencesBefore(t *testing.T) {
	t.Parallel()

	t.Run(
		"occurrences are relative to midnight in the users timezone",
		func(t *testing.T) {
			t.Parallel()

			timezone, err := time.LoadLocation("Australia/Sydney")
			require.NoError(t, err, "must be able to load timezone")

			// Due on the 15th of every month, midnight in Sydney (+11). The DTSTART is
			// the same instant represented in UTC, which falls on the 14th; the
			// occurrences must still land on midnight of the 15th in Sydney.
			ruleset, err := NewRuleSet(
				"DTSTART:20220114T130000Z\nRRULE:FREQ=MONTHLY;INTERVAL=1;BYMONTHDAY=15",
			)
			require.NoError(t, err, "must be able to parse the rule")

			spending := Spending{
				SpendingType: SpendingTypeExpense,
				RuleSet:      ruleset,
			}

			recurrences := spending.GetRecurrencesBefore(
				time.Date(2022, 2, 1, 0, 0, 0, 0, timezone),
				time.Date(2022, 3, 1, 0, 0, 0, 0, timezone),
				timezone,
			)
			assert.Len(
				t,
				recurrences,
				1,
				"should recur exactly once in the window",
			)
			assert.True(
				t,
				recurrences[0].Equal(
					time.Date(2022, 2, 15, 0, 0, 0, 0, timezone),
				),
				"recurrence should be midnight on the 15th in the user's timezone",
			)
		},
	)

	t.Run(
		"half-open interval includes the start boundary and excludes the end boundary",
		func(t *testing.T) {
			t.Parallel()

			// This window is half-open: we keep an occurrence that lands right on the
			// start, but hand off one that lands on the end to the next window. If we
			// dropped both (like the old code did) an expense that recurs on a payday
			// would just vanish from the math. The 15th & last day rule only fires on
			// the 15th and 31st of January, so those two dates are both the window
			// edges and the only occurrences: we should get the 15th back but not the
			// 31st.
			ruleset := RuleToSet(
				t,
				time.UTC,
				"FREQ=MONTHLY;INTERVAL=1;BYMONTHDAY=15,-1",
				time.Date(2022, 1, 1, 0, 0, 0, 0, time.UTC),
			)
			spending := Spending{
				SpendingType: SpendingTypeExpense,
				RuleSet:      ruleset,
			}

			start := time.Date(2022, 1, 15, 0, 0, 0, 0, time.UTC)
			end := time.Date(2022, 1, 31, 0, 0, 0, 0, time.UTC)

			recurrences := spending.GetRecurrencesBefore(start, end, time.UTC)
			require.Len(
				t,
				recurrences,
				1,
				"should keep the 15th and drop the 31st",
			)
			assert.True(
				t,
				recurrences[0].Equal(start),
				"should be the occurrence on the 15th",
			)
		},
	)
}

func TestSpending_GetIsStale(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 11, 11, 12, 0, 0, 0, time.UTC)

	t.Run("expense in the past", func(t *testing.T) {
		t.Parallel()

		expense := Spending{
			SpendingType:   SpendingTypeExpense,
			NextRecurrence: now.Add(-24 * time.Hour),
		}
		assert.True(
			t,
			expense.GetIsStale(now),
			"expense with a past next recurrence should be stale",
		)
	})

	t.Run("expense in the future", func(t *testing.T) {
		t.Parallel()

		expense := Spending{
			SpendingType:   SpendingTypeExpense,
			NextRecurrence: now.Add(24 * time.Hour),
		}
		assert.False(
			t,
			expense.GetIsStale(now),
			"expense with a future next recurrence should not be stale",
		)
	})

	t.Run("goal past its target date", func(t *testing.T) {
		t.Parallel()

		goal := Spending{
			SpendingType:   SpendingTypeGoal,
			NextRecurrence: now.Add(-24 * time.Hour),
		}
		assert.False(
			t,
			goal.GetIsStale(now),
			"goals have nothing to advance to and should never be stale",
		)
	})
}
