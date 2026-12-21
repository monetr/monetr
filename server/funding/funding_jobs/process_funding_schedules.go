package funding_jobs

import (
	"fmt"

	"github.com/getsentry/sentry-go"
	"github.com/monetr/monetr/server/crumbs"
	"github.com/monetr/monetr/server/internal/myownsanity"
	"github.com/monetr/monetr/server/logging"
	"github.com/monetr/monetr/server/models"
	"github.com/monetr/monetr/server/queue"
	"github.com/monetr/monetr/server/repository"
	"github.com/pkg/errors"
)

type ProcessFundingScheduleArguments struct {
	AccountId          models.ID[models.Account]           `json:"accountId"`
	BankAccountId      models.ID[models.BankAccount]       `json:"bankAccountId"`
	FundingScheduleIds []models.ID[models.FundingSchedule] `json:"fundingScheduleIds"`
}

func ProcessFundingSchedulesCron(ctx queue.Context) error {
	log := ctx.Log()

	jobRepo := repository.NewJobRepository(ctx.DB(), ctx.Clock())

	log.InfoContext(ctx, "retrieving funding schedules to process")
	fundingSchedules, err := jobRepo.GetFundingSchedulesToProcess(ctx)
	if err != nil {
		return errors.Wrap(
			err,
			"failed to retrieve funding schedules to process",
		)
	}

	if len(fundingSchedules) == 0 {
		crumbs.Debug(
			ctx,
			"No funding schedules to be processed at this time.",
			nil,
		)
		log.InfoContext(
			ctx,
			"no funding schedules to be processed at this time",
		)
		return nil
	}

	log.InfoContext(
		ctx,
		"preparing to enqueue funding schedules for processing",
		"count",
		len(fundingSchedules),
	)
	crumbs.Debug(
		ctx,
		"Preparing to enqueue funding schedules for processing.",
		map[string]any{
			"count": len(fundingSchedules),
		},
	)

	if err = queue.BulkEnqueue(
		ctx,
		ctx.Enqueuer(),
		ProcessFundingSchedule,
		myownsanity.Map(
			fundingSchedules,
			func(item repository.ProcessFundingSchedulesItem) ProcessFundingScheduleArguments {
				return ProcessFundingScheduleArguments{
					AccountId:          item.AccountId,
					BankAccountId:      item.BankAccountId,
					FundingScheduleIds: item.FundingScheduleIds,
				}
			},
		),
	); err != nil {
		log.WarnContext(
			ctx,
			"failed to enqueue jobs to process funding schedules",
			"err", err,
		)
		crumbs.Warn(
			ctx,
			"Failed to enqueue jobs to process funding schedules",
			"job",
			map[string]any{
				"error": err,
			},
		)
		return err
	}

	return nil
}

func ProcessFundingSchedule(
	ctx queue.Context,
	args ProcessFundingScheduleArguments,
) error {
	return ctx.RunInTransaction(ctx, func(ctx queue.Context) error {
		span := sentry.SpanFromContext(ctx)
		log := ctx.Log().With("bankAccountId", args.BankAccountId)

		repo := repository.NewRepositoryFromSession(
			ctx.Clock(),
			"user_system",
			args.AccountId,
			ctx.DB(),
			log,
		)

		account, err := repo.GetAccount(ctx)
		if err != nil {
			log.ErrorContext(
				ctx,
				"could not retrieve account for funding schedule processing",
				"err",
				err,
			)
			return err
		}

		timezone, err := account.GetTimezone()
		if err != nil {
			log.ErrorContext(
				ctx,
				"could not parse account's timezone",
				"err",
				err,
			)
			return err
		}

		// Only manual links can have transactions auto-created on their behalf;
		// Plaid links and others already receive real transactions from the
		// institution.
		isManual, err := repo.GetLinkIsManualByBankAccountId(
			ctx,
			args.BankAccountId,
		)
		if err != nil {
			log.ErrorContext(
				ctx,
				"failed to determine if link is manual",
				"err",
				err,
			)
			return err
		}

		expensesToUpdate := make([]models.Spending, 0)
		transactionsToCreate := make([]models.Transaction, 0)
		var bankAccount *models.BankAccount

		initialBalances, err := repo.GetBalances(ctx, args.BankAccountId)
		if err != nil {
			log.WarnContext(
				ctx,
				"failed to retrieve initial balances",
				"err",
				err,
			)
		}

		for _, fundingScheduleId := range args.FundingScheduleIds {
			fundingLog := log.With("fundingScheduleId", fundingScheduleId)

			fundingSchedule, err := repo.GetFundingSchedule(
				ctx,
				args.BankAccountId,
				fundingScheduleId,
			)
			if err != nil {
				fundingLog.ErrorContext(
					ctx,
					"failed to retrieve funding schedule for processing",
					"err",
					err,
				)
				return err
			}

			// If this funding schedule requires waiting for a deposit to process then
			// check to see if there are any.
			// TODO This approach is not going to scale well, if people were to create
			// funding schedules with wait for deposit enabled. But then they never
			// receive a deposit, or maybe the plaid link isn't active anymore, or some
			// other scenario. We would continue to try and process these over and over
			// again.
			if fundingSchedule.WaitForDeposit {
				log.InfoContext(
					ctx,
					"funding schedule requires a deposit to be present before processing",
				)
				// TODO Eventually this should be moved out of the for loop.
				// TODO Maybe this could just be a count? Idk what I'd like to use these
				// transactions for in the future.
				deposits, err := repo.GetRecentDepositTransactions(
					ctx,
					args.BankAccountId,
				)
				if err != nil {
					fundingLog.ErrorContext(
						ctx,
						"failed to retrieve recent deposits to process funding schedule",
						"err",
						err,
					)
					return err
				}

				// If there were any deposits then process the funding schedule, if there
				// were not any deposits then do nothing.
				if count := len(deposits); count > 0 {
					fundingLog.InfoContext(
						ctx,
						fmt.Sprintf(
							"found %d deposits in the last 24 hours",
							count,
						),
					)
				} else {
					fundingLog.InfoContext(
						ctx,
						"did not find any deposits in the past 24 hours, funding schedule will not be processed",
					)
					continue
				}
			}

			// Capture the funding date before CalculateNextOccurrence bumps the
			// recurrence forward; this is the date the funding schedule fired.
			fundingDate := fundingSchedule.NextRecurrence
			//nolint:staticcheck // not moved to the forecasting code yet
			if !fundingSchedule.CalculateNextOccurrence(
				ctx,
				ctx.Clock().Now(),
				timezone,
			) {
				crumbs.IndicateBug(
					ctx,
					"bug: funding schedule for processing occurs in the future",
					map[string]any{
						"nextOccurrence": fundingSchedule.NextRecurrence,
					},
				)
				if span != nil {
					span.Status = sentry.SpanStatusInvalidArgument
				}
				fundingLog.WarnContext(
					ctx,
					"skipping processing funding schedule, it does not occur yet",
				)
				continue
			}

			if err = repo.UpdateFundingSchedule(
				ctx,
				fundingSchedule,
			); err != nil {
				fundingLog.ErrorContext(
					ctx,
					"failed to update the funding schedule with the updated next recurrence",
					"err",
					err,
				)
				return err
			}

			// If this funding schedule has auto create transaction enabled, create a
			// deposit transaction for its estimated deposit amount.
			if isManual &&
				fundingSchedule.AutoCreateTransaction &&
				fundingSchedule.EstimatedDeposit != nil &&
				*fundingSchedule.EstimatedDeposit > 0 {
				if bankAccount == nil {
					bankAccount, err = repo.GetBankAccount(
						ctx,
						args.BankAccountId,
					)
					if err != nil {
						fundingLog.ErrorContext(
							ctx,
							"failed to retrieve bank account for auto created deposit",
							"err",
							err,
						)
						return err
					}
				}

				txn := models.Transaction{
					BankAccountId: args.BankAccountId,
					// Credits are stored as negative values in monetr.
					Amount:                     -*fundingSchedule.EstimatedDeposit,
					Date:                       fundingDate,
					Name:                       fundingSchedule.Name,
					OriginalName:               fundingSchedule.Name,
					IsPending:                  false,
					Source:                     models.TransactionSourceManual,
					CreatedByFundingScheduleId: &fundingSchedule.FundingScheduleId,
				}

				// Always subtract from our available balance. Subtract because credits
				// are represented as negative values in monetr.
				bankAccount.AvailableBalance -= txn.Amount
				bankAccount.CurrentBalance -= txn.Amount

				transactionsToCreate = append(transactionsToCreate, txn)
			}

			expenses, err := repo.GetSpendingByFundingSchedule(
				ctx,
				args.BankAccountId,
				fundingScheduleId,
			)
			if err != nil {
				fundingLog.ErrorContext(
					ctx,
					"failed to retrieve expenses for processing",
					"err", err,
				)
				return err
			}

			switch len(expenses) {
			case 0:
				crumbs.Debug(
					ctx,
					"There are no spending objects associated with this funding schedule",
					map[string]any{
						"fundingScheduleId": fundingScheduleId,
					},
				)
			default:
				for i := range expenses {
					spending := expenses[i]
					spendingLog := fundingLog.With(
						"spendingId",
						spending.SpendingId,
					)

					if spending.IsPaused {
						crumbs.Debug(
							ctx,
							"Spending object is paused, it will be skipped",
							map[string]any{
								"fundingScheduleId": fundingScheduleId,
								"spendingId":        spending.SpendingId,
							},
						)
						spendingLog.DebugContext(
							ctx,
							"skipping funding spending item, it is paused",
						)
						continue
					}

					// Being at the target amount does not mean nothing is needed. A late
					// expense still holds the money for the occurrence that has not
					// posted yet, and an expense that recurs more often than it is funded
					// needs more than its target each period. The contribution amount
					// already accounts for all of that, so only skip when it says nothing
					// is needed.
					if spending.NextContributionAmount <= 0 {
						crumbs.Debug(
							ctx,
							"Spending object does not need a contribution, it will be skipped",
							map[string]any{
								"fundingScheduleId": fundingScheduleId,
								"spendingId":        spending.SpendingId,
							},
						)
						spendingLog.Log(
							ctx,
							logging.LevelTrace,
							"skipping spending, no contribution is needed",
						)
						continue
					}

					// TODO Take free-to-use into account when allocating to expenses.
					//  As of writing this I am not going to consider that balance. I'm
					//  going to assume that the user has enough money in their account at
					//  the time of this running that this will accurately reflect a real
					//  allocated balance. This can be impacted though by a delay in a
					//  deposit showing in Plaid and thus us over-allocating temporarily
					//  until the deposit shows properly in Plaid.
					spending.CurrentAmount += spending.NextContributionAmount
					dueDate := spending.NextRecurrence
					(&spending).CalculateNextContribution(
						ctx,
						timezone,
						fundingSchedule,
						ctx.Clock().Now(),
						log,
					)

					// If this expense has auto create transaction enabled and its due
					// date has actually passed, create a transaction for that due date
					// and allocate it from the expense. Funding often happens before
					// the expense is due; in that case the transaction must not be
					// created early here, ProcessSpending will create it once the due
					// date passes. Goals are excluded by design.
					if isManual &&
						spending.SpendingType == models.SpendingTypeExpense &&
						spending.AutoCreateTransaction &&
						spending.TargetAmount > 0 &&
						dueDate.Before(ctx.Clock().Now()) {
						if bankAccount == nil {
							bankAccount, err = repo.GetBankAccount(
								ctx,
								args.BankAccountId,
							)
							if err != nil {
								log.ErrorContext(
									ctx,
									"failed to retrieve bank account for auto created transaction",
									"err",
									err,
								)
								return err
							}
						}

						txn := models.Transaction{
							BankAccountId:       spending.BankAccountId,
							Amount:              spending.TargetAmount,
							Date:                dueDate,
							Name:                spending.Name,
							OriginalName:        spending.Name,
							IsPending:           false,
							Source:              models.TransactionSourceManual,
							SpendingId:          &spending.SpendingId,
							CreatedBySpendingId: &spending.SpendingId,
						}

						// AddExpenseToTransaction recalculates the contribution using
						// spending.FundingSchedule, so make sure that relation is set.
						spending.FundingSchedule = fundingSchedule

						if err = repo.AddExpenseToTransaction(
							ctx,
							&txn,
							&spending,
						); err != nil {
							log.ErrorContext(
								ctx,
								"failed to add expense to auto created transaction",
								"err",
								err,
							)
							return err
						}

						// Always subtract from our available balance. Subtract because
						// credits are represented as negative values in monetr.
						bankAccount.AvailableBalance -= txn.Amount
						bankAccount.CurrentBalance -= txn.Amount

						transactionsToCreate = append(transactionsToCreate, txn)
					}

					expensesToUpdate = append(expensesToUpdate, spending)
				}
			}
		}

		if len(expensesToUpdate) == 0 && len(transactionsToCreate) == 0 {
			crumbs.Debug(
				ctx,
				"No spending objects to update for funding schedule",
				nil,
			)
			log.InfoContext(
				ctx,
				"no spending objects to update for funding schedule",
			)
			return nil
		}

		if len(expensesToUpdate) > 0 {
			log.DebugContext(
				ctx,
				fmt.Sprintf(
					"preparing to update %d spending(s)",
					len(expensesToUpdate),
				),
			)

			crumbs.Debug(
				ctx,
				"Updating spending objects with recalculated contributions",
				map[string]any{
					"count": len(expensesToUpdate),
				},
			)

			if err = repo.UpdateSpending(
				ctx,
				args.BankAccountId,
				expensesToUpdate,
			); err != nil {
				log.ErrorContext(ctx, "failed to update spending", "err", err)
				return err
			}
		}

		if bankAccount != nil {
			if err = repo.UpdateBankAccount(ctx, bankAccount); err != nil {
				return errors.Wrap(
					err,
					"failed to update bank account for auto created deposits",
				)
			}
		}

		for i := range transactionsToCreate {
			if err = repo.CreateTransaction(
				ctx,
				args.BankAccountId,
				&transactionsToCreate[i],
			); err != nil {
				return errors.Wrap(
					err,
					"failed to create auto created deposit transaction",
				)
			}
		}

		updatedBalances, err := repo.GetBalances(ctx, args.BankAccountId)
		if err != nil {
			log.WarnContext(
				ctx,
				"failed to retrieve updated balances",
				"err",
				err,
			)
		}

		// Trying to determine how often balances go negative.
		crumbs.Debug(ctx, "Funding result balances", map[string]any{
			"before": initialBalances,
			"after":  updatedBalances,
		})
		if initialBalances.Free > 0 && updatedBalances.Free < 0 {
			crumbs.Warn(ctx, "Free to use has gone negative!", "balance", nil)
			crumbs.AddTag(ctx, "free-to-use", "negative")
		} else if updatedBalances.Free > 0 {
			crumbs.AddTag(ctx, "free-to-use", "positive")
		}

		return nil
	})
}
