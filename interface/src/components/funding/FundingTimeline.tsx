import { format, getUnixTime } from 'date-fns';
import { ArrowUpRight } from 'lucide-react';

import Typography from '@monetr/interface/components/Typography';
import { useCurrentBalance } from '@monetr/interface/hooks/useCurrentBalance';
import { type ForecastEvent, useForecast } from '@monetr/interface/hooks/useForecast';
import { useFundingSchedule } from '@monetr/interface/hooks/useFundingSchedule';
import useLocaleCurrency from '@monetr/interface/hooks/useLocaleCurrency';
import useTimezone from '@monetr/interface/hooks/useTimezone';
import type FundingSchedule from '@monetr/interface/models/FundingSchedule';
import { AmountType } from '@monetr/interface/util/amounts';

import styles from './FundingTimeline.module.scss';

interface FundingTimelineProps {
  fundingScheduleId: string;
}

interface TimelineItemData {
  date: Date;
  funding: FundingSchedule;
  originalDate: Date;
  contributedAmount: number;
  totalContributedAmount: number;
  endingAllocation: number;
  spendingCount: number;
  estimatedFreeToUse: number | null;
}

export default function FundingTimeline(props: FundingTimelineProps): React.JSX.Element {
  const { data: funding } = useFundingSchedule(props.fundingScheduleId);
  const { data: forecast, isLoading: forecastIsLoading, isError: forecastIsError } = useForecast();
  const { data: balance, isLoading: balanceIsLoading, isError: balanceIsError } = useCurrentBalance();

  if (forecastIsLoading || balanceIsLoading) {
    return <Typography size='inherit'>Loading...</Typography>;
  }

  if (forecastIsError || balanceIsError || !funding || !balance) {
    return <Typography size='inherit'>Failed to load funding forecast!</Typography>;
  }

  // Keep only the events that have spending or contributions for this spending object.
  const events: Array<ForecastEvent> = (forecast?.events || [])
    .filter(event => event.funding.some(funding => funding.fundingScheduleId === props.fundingScheduleId))
    .map(event => ({
      ...event,
      funding: event.funding.filter(funding => funding.fundingScheduleId === props.fundingScheduleId) || [],
    }));

  // Take all of those events and prepare our data for the timeline.
  const timelineItems: Array<TimelineItemData> = [];
  let runningDeficit = Math.min(0, balance.free);
  for (const event of events) {
    const fundingOccurrence = event.funding.find(funding => funding.fundingScheduleId === props.fundingScheduleId);
    let contributedAmount = 0;
    let spendingCount = 0;

    for (const spending of event.spending) {
      if (!spending.funding.find(funding => funding.fundingScheduleId === props.fundingScheduleId)) {
        continue;
      }

      contributedAmount += spending.contributionAmount;
      spendingCount++;
    }

    let estimatedFreeToUse: number | null = null;
    if (funding.estimatedDeposit != null && funding.estimatedDeposit > 0) {
      estimatedFreeToUse = runningDeficit + funding.estimatedDeposit - contributedAmount;
      runningDeficit = Math.min(0, estimatedFreeToUse);
    }

    timelineItems.push({
      date: event.date,
      funding,
      originalDate: fundingOccurrence?.originalDate ?? event.date,
      totalContributedAmount: event.contribution,
      contributedAmount,
      endingAllocation: event.balance,
      spendingCount,
      estimatedFreeToUse,
    });
  }

  return (
    <ol className={styles.timeline}>
      {timelineItems.map(item => (
        <TimelineItem key={getUnixTime(item.date)} {...item} />
      ))}
    </ol>
  );
}

function TimelineItem({ funding, ...props }: TimelineItemData): React.JSX.Element | null {
  const { inTimezone } = useTimezone();
  const { data: currency } = useLocaleCurrency();

  if (!currency) {
    return null;
  }

  let header = '';
  let body = '';
  let dateExtra = '';
  const secondaryBody: string | null = null;
  let icon: React.JSX.Element | null = null;
  // Only contributed
  header = 'Contribution';
  icon = <ArrowUpRight className={styles.icon} />;
  body = `${funding.name} will contribute ${currency.formatAmount(props.contributedAmount, AmountType.Stored)} to ${props.spendingCount} budget(s), resulting in a total allocation of ${currency.formatAmount(props.endingAllocation, AmountType.Stored)}.`;
  if (props.estimatedFreeToUse !== null) {
    body += ' ';
    body += `An estimated ${currency.formatAmount(props.estimatedFreeToUse, AmountType.Stored)} will be left over for Free-to-Use after this contribution.`;
  }
  if (props.date.getDate() !== props.originalDate.getDate() && funding.excludeWeekends) {
    dateExtra = `(Avoided weekend or holiday on ${format(inTimezone(props.originalDate), 'MMMM do')})`;
  }

  return (
    <li className={styles.row}>
      <div className={styles.dot} />
      <time className={styles.date}>
        {format(inTimezone(props.date), 'MMMM do')} <br /> {dateExtra}
      </time>
      <h3 className={styles.header}>
        {header} {icon}
      </h3>
      <p className={styles.body}>{body}</p>
      {secondaryBody && <p className={styles.body}>{secondaryBody}</p>}
    </li>
  );
}
