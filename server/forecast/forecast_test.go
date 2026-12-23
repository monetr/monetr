package forecast

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/monetr/monetr/server/internal/testutils"
	"github.com/monetr/monetr/server/models"
	"github.com/monetr/monetr/server/util"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestForecasterBase_GetForecast(t *testing.T) {
	t.Parallel()

	t.Run("simple", func(t *testing.T) {
		t.Parallel()

		timezone := testutils.Must(t, time.LoadLocation, "America/Chicago")
		fundingRule := testutils.NewRuleSet(t, 2022, 9, 15, timezone, "FREQ=MONTHLY;INTERVAL=1;BYMONTHDAY=15,-1")
		spendingRuleOne := testutils.NewRuleSet(t, 2022, 10, 8, timezone, "FREQ=MONTHLY;INTERVAL=1;BYMONTHDAY=8")
		spendingRuleTwo := testutils.NewRuleSet(t, 2022, 9, 26, timezone, "FREQ=MONTHLY;INTERVAL=1;BYMONTHDAY=26")
		spendingRuleThree := testutils.NewRuleSet(t, 2022, 10, 1, timezone, "FREQ=MONTHLY;INTERVAL=1;BYMONTHDAY=1")
		now := time.Date(2022, 9, 13, 0, 0, 1, 0, timezone).UTC()
		log := testutils.GetLog(t)

		fundingSchedules := []models.FundingSchedule{
			{
				RuleSet:         fundingRule,
				ExcludeWeekends: true,
				NextRecurrence:  time.Date(2022, 9, 15, 0, 0, 0, 0, timezone),
			},
		}
		spending := []models.Spending{
			{
				SpendingType:   models.SpendingTypeExpense,
				TargetAmount:   5000,
				CurrentAmount:  0,
				NextRecurrence: time.Date(2022, 10, 8, 0, 0, 0, 0, timezone),
				RuleSet:        spendingRuleOne,
				SpendingId:     "spnd_1",
			},
			{
				SpendingType:   models.SpendingTypeExpense,
				TargetAmount:   12354,
				CurrentAmount:  6177,
				NextRecurrence: time.Date(2022, 9, 26, 0, 0, 0, 0, timezone),
				RuleSet:        spendingRuleTwo,
				SpendingId:     "spnd_2",
			},
			{
				SpendingType:   models.SpendingTypeExpense,
				TargetAmount:   180000,
				CurrentAmount:  0,
				NextRecurrence: time.Date(2022, 10, 1, 0, 0, 0, 0, timezone),
				RuleSet:        spendingRuleThree,
				SpendingId:     "spnd_3",
			},
			{
				SpendingType:   models.SpendingTypeGoal,
				TargetAmount:   1000000,
				CurrentAmount:  0,
				NextRecurrence: time.Date(2025, 10, 1, 0, 0, 0, 0, timezone),
				SpendingId:     "spnd_4",
			},
		}

		var firstAverage, secondAverage int64
		{ // Initial
			forecaster := NewForecaster(log, spending, fundingSchedules)
			forecast, err := forecaster.GetForecast(t.Context(), now, now.AddDate(0, 1, 4), timezone)
			assert.NoError(t, err, "should not return an error")
			assert.Greater(t, forecast.StartingBalance, int64(0))
			firstAverage, err = forecaster.GetAverageContribution(t.Context(), now, now.AddDate(0, 1, 4), timezone)
			assert.NoError(t, err, "should not return an error")
		}

		{ // With added expense
			forecaster := NewForecaster(log, append(spending, models.Spending{
				SpendingType:   models.SpendingTypeGoal,
				TargetAmount:   1000000,
				CurrentAmount:  0,
				NextRecurrence: util.Midnight(now.AddDate(1, 0, 0), timezone),
			}), fundingSchedules)
			forecast, err := forecaster.GetForecast(t.Context(), now, now.AddDate(0, 1, 4), timezone)
			assert.NoError(t, err, "should not return an error")
			assert.Greater(t, forecast.StartingBalance, int64(0))
			secondAverage, err = forecaster.GetAverageContribution(t.Context(), now, now.AddDate(0, 1, 4), timezone)
			assert.NoError(t, err, "should not return an error")
		}
		assert.Greater(t, secondAverage, firstAverage, "should need to contribute more per funding")
	})

	t.Run("dont timeout", func(t *testing.T) {
		t.Parallel()

		// This is part of: https://github.com/monetr/monetr/issues/1243
		// This test previously proved that a timeout bug existed, but now proves that one does not; at least not the one
		// that was originally causing the problem.
		timezone := testutils.Must(t, time.LoadLocation, "America/Chicago")
		fundingRule := testutils.NewRuleSet(t, 2022, 1, 15, timezone, "FREQ=MONTHLY;INTERVAL=1;BYMONTHDAY=15,-1")
		now := time.Date(2022, 11, 29, 14, 30, 1, 0, timezone).UTC()
		end := time.Date(2022, 12, 2, 0, 0, 0, 0, timezone).UTC()
		log := testutils.GetLog(t)

		fundingSchedules := []models.FundingSchedule{
			{
				RuleSet:           fundingRule,
				ExcludeWeekends:   true,
				NextRecurrence:    time.Date(2022, 11, 30, 0, 0, 0, 0, timezone),
				FundingScheduleId: "fund_1",
			},
		}
		spending := []models.Spending{
			{
				FundingScheduleId: "fund_1",
				SpendingType:      models.SpendingTypeGoal,
				TargetAmount:      1000,
				CurrentAmount:     0,
				NextRecurrence:    time.Date(2022, 12, 1, 0, 0, 0, 0, timezone),
				RuleSet:           nil,
				SpendingId:        "spnd_1",
			},
		}

		forecaster := NewForecaster(log, spending, fundingSchedules)
		ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
		defer cancel()
		assert.NotPanics(t, func() {
			result, err := forecaster.GetForecast(ctx, now, end, timezone)
			assert.NoError(t, err, "should not return an error")
			assert.NotNil(t, result, "just make sure something is returned, this is to make sure we dont timeout")
		})
	})

	t.Run("midnight goofiness", func(t *testing.T) {
		t.Parallel()

		// This test was part of a bugfix. Previously there was an issue where when we would adjust times to midnight of
		// that day. We would sometimes return a timestamp that was actually the next day. This happened when the timezone
		// we were working in was behind UTC, but the timestamp itself was such that UTC was the next day. This caused the
		// forecaster to miss a funding schedule that was in just a few hours because it believed it had already happened.
		// This test proves that the bug is resolved and if it fails again in the future, that means the timezone bug has
		// been reintroduced somehow.
		timezone := testutils.Must(t, time.LoadLocation, "America/Chicago")
		fundingRule := testutils.NewRuleSet(t, 2022, 1, 15, timezone, "FREQ=MONTHLY;INTERVAL=1;BYMONTHDAY=15,-1")
		spendingRule := testutils.NewRuleSet(t, 2023, 9, 1, timezone, "FREQ=MONTHLY;INTERVAL=1;BYMONTHDAY=1")
		// Monday August 14th, 2023. Payday is Tuesday August 15th.
		now := time.Date(2023, 8, 14, 19, 30, 1, 0, timezone).UTC()
		// Project 1 month into the future exactly.
		end := time.Date(2023, 9, 14, 19, 30, 1, 0, timezone).UTC()
		log := testutils.GetLog(t)

		fundingSchedules := []models.FundingSchedule{
			{
				RuleSet:           fundingRule,
				ExcludeWeekends:   true,
				NextRecurrence:    time.Date(2023, 8, 15, 0, 0, 0, 0, timezone),
				FundingScheduleId: "fund_1",
			},
		}
		spending := []models.Spending{
			{
				FundingScheduleId: "fund_1",
				SpendingType:      models.SpendingTypeExpense,
				TargetAmount:      2000,
				CurrentAmount:     0,
				NextRecurrence:    time.Date(2023, 9, 1, 0, 0, 0, 0, timezone),
				RuleSet:           spendingRule,
				SpendingId:        "spnd_1",
			},
		}

		forecaster := NewForecaster(log, spending, fundingSchedules)
		// ctx := context.Background()
		ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
		defer cancel()
		result, err := forecaster.GetForecast(ctx, now, end, timezone)
		assert.NoError(t, err, "should not return an error")
		expected := Forecast{
			LateSpending:    []LateSpending{},
			StartingTime:    now,
			EndingTime:      end,
			StartingBalance: 0,
			EndingBalance:   0,
			Events: []Event{
				{
					Date:         time.Date(2023, 8, 15, 5, 0, 0, 0, time.UTC),
					Delta:        1000,
					Contribution: 1000,
					Transaction:  0,
					Balance:      1000,
					Spending: []SpendingEvent{
						{
							Date:               time.Date(2023, 8, 15, 5, 0, 0, 0, time.UTC),
							TransactionAmount:  0,
							ContributionAmount: 1000,
							RollingAllocation:  1000,
							Funding: []FundingEvent{
								{
									Date:              time.Date(2023, 8, 15, 5, 0, 0, 0, time.UTC),
									OriginalDate:      time.Date(2023, 8, 15, 5, 0, 0, 0, time.UTC),
									WeekendAvoided:    false,
									FundingScheduleId: "fund_1",
								},
							},
							SpendingId: "spnd_1",
						},
					},
					Funding: []FundingEvent{
						{
							Date:              time.Date(2023, 8, 15, 5, 0, 0, 0, time.UTC),
							OriginalDate:      time.Date(2023, 8, 15, 5, 0, 0, 0, time.UTC),
							WeekendAvoided:    false,
							FundingScheduleId: "fund_1",
						},
					},
				},
				{
					Date:         time.Date(2023, 8, 31, 5, 0, 0, 0, time.UTC),
					Delta:        1000,
					Contribution: 1000,
					Transaction:  0,
					Balance:      2000,
					Spending: []SpendingEvent{
						{
							Date:               time.Date(2023, 8, 31, 5, 0, 0, 0, time.UTC),
							TransactionAmount:  0,
							ContributionAmount: 1000,
							RollingAllocation:  2000,
							Funding: []FundingEvent{
								{
									Date:              time.Date(2023, 8, 31, 5, 0, 0, 0, time.UTC),
									OriginalDate:      time.Date(2023, 8, 31, 5, 0, 0, 0, time.UTC),
									WeekendAvoided:    false,
									FundingScheduleId: "fund_1",
								},
							},
							SpendingId: "spnd_1",
						},
					},
					Funding: []FundingEvent{
						{
							Date:              time.Date(2023, 8, 31, 5, 0, 0, 0, time.UTC),
							OriginalDate:      time.Date(2023, 8, 31, 5, 0, 0, 0, time.UTC),
							WeekendAvoided:    false,
							FundingScheduleId: "fund_1",
						},
					},
				},
				{
					Date:         time.Date(2023, 9, 1, 5, 0, 0, 0, time.UTC),
					Delta:        -2000,
					Contribution: 0,
					Transaction:  2000,
					Balance:      0,
					Spending: []SpendingEvent{
						{
							Date:               time.Date(2023, 9, 1, 5, 0, 0, 0, time.UTC),
							TransactionAmount:  2000,
							ContributionAmount: 0,
							RollingAllocation:  0,
							Funding:            []FundingEvent{},
							SpendingId:         "spnd_1",
						},
					},
					Funding: []FundingEvent{},
				},
			},
		}

		expectedJson, _ := json.MarshalIndent(expected, "", "  ")
		resultJson, _ := json.MarshalIndent(result, "", "  ")
		assert.JSONEq(t, string(expectedJson), string(resultJson))
		// assert.EqualValues(t, , result, "expected forecast")
	})

	t.Run("with elliot fixtures 20230705", func(t *testing.T) {
		t.Parallel()

		funding := make([]models.FundingSchedule, 0)
		spending := make([]models.Spending, 0)

		{ // Read fixture data into the test.
			fundingJson := testutils.Must(t, forecastingFixtureData.ReadFile, "fixtures/elliots-funding-20230705.json")
			spendingJson := testutils.Must(t, forecastingFixtureData.ReadFile, "fixtures/elliots-spending-20230705.json")
			testutils.MustUnmarshalJSON(t, fundingJson, &funding)
			testutils.MustUnmarshalJSON(t, spendingJson, &spending)
			assert.NotEmpty(t, funding, "must have funding schedules loaded")
			assert.NotEmpty(t, spending, "must have spending data loaded")
		}

		timezone := testutils.Must(t, time.LoadLocation, "America/Chicago")
		now := time.Date(2023, 07, 05, 15, 9, 0, 0, timezone).UTC()
		log := testutils.GetLog(t)

		end := funding[0].NextRecurrence
		end = end.AddDate(0, 0, 20)
		assert.Greater(t, end, now, "make sure that our end is actually in the future")

		forecaster := NewForecaster(log, spending, funding)
		ctx, cancel := context.WithTimeout(t.Context(), 1000*time.Second)
		defer cancel()
		result, err := forecaster.GetForecast(ctx, now, end, timezone)
		assert.NoError(t, err, "should not return an error")
		assert.NotNil(t, result, "just make sure something is returned, this is to make sure we dont timeout")
		fixture := testutils.Must(t, forecastingFixtureData.ReadFile, "fixtures/elliots-result-20230705.json")
		var expected map[string]json.RawMessage
		testutils.MustUnmarshalJSON(t, fixture, &expected)
		// The saved fixture predates lateSpending and has no payment history.
		expected["lateSpending"] = json.RawMessage(`[]`)
		expectedJSON, err := json.Marshal(expected)
		require.NoError(t, err)
		actualJSON, err := json.Marshal(result)
		require.NoError(t, err)
		assert.JSONEq(t, string(expectedJSON), string(actualJSON))
	})

	t.Run("with a completed goal", func(t *testing.T) {
		t.Parallel()

		// This test is part of a bug report: https://github.com/monetr/monetr/issues/1561
		// It proves that when a goal is completed more contributions will not be made to it. The bug showed that if the
		// goal's target date was in the future and the balance of the goal was less than the target (not taking into
		// account the used amount) it would still try to contribute to the goal. This test shows that is no longer the case
		// and that we are doing the correct thing going forward.
		timezone := testutils.Must(t, time.LoadLocation, "America/Chicago")
		fundingRule := testutils.NewRuleSet(t, 2022, 1, 15, timezone, "FREQ=MONTHLY;INTERVAL=1;BYMONTHDAY=15,-1")
		now := time.Date(2023, 10, 16, 4, 30, 1, 0, timezone).UTC()
		end := time.Date(2023, 11, 1, 5, 30, 1, 0, timezone).UTC()
		log := testutils.GetLog(t)

		fundingSchedules := []models.FundingSchedule{
			{
				RuleSet:           fundingRule,
				ExcludeWeekends:   true,
				NextRecurrence:    time.Date(2023, 10, 31, 0, 0, 0, 0, timezone),
				FundingScheduleId: "fund_1",
			},
		}
		spending := []models.Spending{
			{
				FundingScheduleId: "fund_1",
				SpendingType:      models.SpendingTypeGoal,
				TargetAmount:      2000,
				UsedAmount:        2001,
				CurrentAmount:     0,
				NextRecurrence:    time.Date(2023, 11, 17, 0, 0, 0, 0, timezone),
				SpendingId:        "spnd_1",
			},
		}

		forecaster := NewForecaster(log, spending, fundingSchedules)
		ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
		defer cancel()
		result, err := forecaster.GetForecast(ctx, now, end, timezone)
		assert.NoError(t, err, "should not return an error")
		expected := Forecast{
			LateSpending:    []LateSpending{},
			StartingTime:    now,
			EndingTime:      end,
			StartingBalance: 0,
			EndingBalance:   0,
			Events: []Event{
				{
					Date:         time.Date(2023, 10, 31, 0, 0, 0, 0, timezone).UTC(),
					Delta:        0,
					Contribution: 0,
					Transaction:  0,
					Balance:      0,
					Spending: []SpendingEvent{
						{
							Date:               time.Date(2023, 10, 31, 0, 0, 0, 0, timezone).UTC(),
							TransactionAmount:  0,
							ContributionAmount: 0,
							RollingAllocation:  0,
							Funding: []FundingEvent{
								{
									Date:              time.Date(2023, 10, 31, 0, 0, 0, 0, timezone).UTC(),
									OriginalDate:      time.Date(2023, 10, 31, 0, 0, 0, 0, timezone).UTC(),
									WeekendAvoided:    false,
									FundingScheduleId: "fund_1",
								},
							},
							SpendingId: "spnd_1",
						},
					},
					Funding: []FundingEvent{
						{
							Date:              time.Date(2023, 10, 31, 0, 0, 0, 0, timezone).UTC(),
							OriginalDate:      time.Date(2023, 10, 31, 0, 0, 0, 0, timezone).UTC(),
							WeekendAvoided:    false,
							FundingScheduleId: "fund_1",
						},
					},
				},
			},
		}
		assert.Equal(t, expected, result, "forecast should not have any contributions to the goal")
	})
}

func TestForecasterBase_LateSpending(t *testing.T) {
	timezone := testutils.Must(t, time.LoadLocation, "America/Chicago")
	date := func(month time.Month, day int) time.Time {
		return time.Date(2022, month, day, 0, 0, 0, 0, timezone)
	}
	start := date(time.October, 6).UTC()
	funding := []models.FundingSchedule{{
		RuleSet:        testutils.NewRuleSet(t, 2022, 1, 15, timezone, "FREQ=MONTHLY;INTERVAL=1;BYMONTHDAY=15,-1"),
		NextRecurrence: date(time.October, 15),
	}}
	september := date(time.September, 1)
	rent := models.Spending{
		SpendingId:     "spnd_2",
		SpendingType:   models.SpendingTypeExpense,
		TargetAmount:   100000,
		CurrentAmount:  100000,
		NextRecurrence: date(time.October, 1),
		LastSpentFrom:  &september,
		RuleSet:        testutils.NewRuleSet(t, 2022, 1, 1, timezone, "FREQ=MONTHLY;INTERVAL=1;BYMONTHDAY=1"),
	}
	forecast := func(t *testing.T, end time.Time, items ...models.Spending) Forecast {
		t.Helper()
		f := NewForecaster(testutils.GetLog(t), items, funding)
		result, err := f.GetForecast(t.Context(), start, end.UTC(), timezone)
		require.NoError(t, err)
		return result
	}

	t.Run("late rent is reserved once and stays out of the timeline", func(t *testing.T) {
		result := forecast(t, date(time.November, 2), rent)
		assert.Equal(t, []LateSpending{{
			SpendingId:        rent.SpendingId,
			DueDate:           date(time.October, 1).UTC(),
			TransactionAmount: rent.TargetAmount,
		}}, result.LateSpending)
		assert.EqualValues(t, 100000, result.StartingBalance)
		require.Len(t, result.Events, 3)
		for i, day := range []int{15, 31} {
			event := result.Events[i]
			assert.Equal(t, date(time.October, day).UTC(), event.Date)
			assert.EqualValues(t, 50000, event.Contribution)
			assert.EqualValues(t, 0, event.Transaction)
			require.Len(t, event.Spending, 1)
			assert.EqualValues(t, (i+1)*50000, event.Spending[0].RollingAllocation)
			assert.EqualValues(t, 100000+(i+1)*50000, event.Balance)
		}
		november := result.Events[2]
		assert.Equal(t, date(time.November, 1).UTC(), november.Date)
		assert.EqualValues(t, 100000, november.Transaction)
		require.Len(t, november.Spending, 1)
		assert.Zero(t, november.Spending[0].RollingAllocation)
		assert.EqualValues(t, 100000, result.EndingBalance)
	})

	t.Run("only active expenses with an unpaid occurrence qualify", func(t *testing.T) {
		paid, early, paused, goal, unknown := rent, rent, rent, rent, rent
		october := date(time.October, 1)
		septemberEnd := date(time.September, 30)
		paid.LastSpentFrom = &october
		early.LastSpentFrom = &septemberEnd
		paused.IsPaused = true
		goal.SpendingType = models.SpendingTypeGoal
		goal.RuleSet = nil
		unknown.LastSpentFrom = nil
		for name, item := range map[string]models.Spending{
			"paid":       paid,
			"paid early": early,
			"paused":     paused,
			"goal":       goal,
			"no history": unknown,
		} {
			t.Run(name, func(t *testing.T) {
				result := forecast(t, date(time.October, 7), item)
				assert.Equal(t, []LateSpending{}, result.LateSpending)
			})
		}
	})

	t.Run("short forecast lists overdue expenses in UTC by date then ID", func(t *testing.T) {
		later, sameDay := rent, rent
		later.SpendingId = "spnd_1"
		later.NextRecurrence = date(time.October, 3)
		later.RuleSet = testutils.NewRuleSet(t, 2022, 1, 3, timezone, "FREQ=MONTHLY;INTERVAL=1;BYMONTHDAY=3")
		sameDay.SpendingId = "spnd_3"
		sameDay.TargetAmount = 5000
		result := forecast(t, date(time.October, 7), later, sameDay, rent)
		assert.Empty(t, result.Events)
		data, err := json.Marshal(result)
		require.NoError(t, err)
		var fields map[string]json.RawMessage
		testutils.MustUnmarshalJSON(t, data, &fields)
		assert.JSONEq(t, `[
			{"spendingId":"spnd_2","dueDate":"2022-10-01T05:00:00Z","transactionAmount":100000},
			{"spendingId":"spnd_3","dueDate":"2022-10-01T05:00:00Z","transactionAmount":5000},
			{"spendingId":"spnd_1","dueDate":"2022-10-03T05:00:00Z","transactionAmount":100000}
		]`, string(fields["lateSpending"]))
	})
}
