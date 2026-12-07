import { waitFor } from '@testing-library/react';

import FundingTimeline from '@monetr/interface/components/funding/FundingTimeline';
import FetchMock from '@monetr/interface/testutils/fetchMock';
import apiSampleResponses from '@monetr/interface/testutils/fixtures/apiSampleResponses';
import testRenderer from '@monetr/interface/testutils/renderer';

const bankAccountId = 'bac_01gds6eqsq7h5mgevwtmw3cyxb';
const fundingScheduleId = 'fund_01hym37k3kj4ghv67nfx7vkvr0';
const initialRoute = `/bank/${bankAccountId}/funding/${fundingScheduleId}/details`;

function makeForecastEvent(date: string, contributionAmount: number, endingBalance: number) {
  return {
    date,
    delta: contributionAmount,
    contribution: contributionAmount,
    transaction: 0,
    balance: endingBalance,
    funding: [
      {
        date,
        originalDate: date,
        fundingScheduleId,
        weekendAvoided: false,
      },
    ],
    spending: [
      {
        date,
        spendingId: 'spnd_01h264znvxkghmxp5s0wmdbr9j',
        contributionAmount,
        transactionAmount: 0,
        rollingAllocation: endingBalance,
        funding: [
          {
            date,
            originalDate: date,
            fundingScheduleId,
            weekendAvoided: false,
          },
        ],
      },
    ],
  };
}

describe('funding timeline', () => {
  let mockFetch: FetchMock;

  beforeEach(() => {
    mockFetch = new FetchMock();
  });
  afterEach(() => {
    mockFetch.reset();
  });
  afterAll(() => {
    mockFetch.restore();
  });

  function setupMocks(options: {
    freeBalance: number;
    estimatedDeposit: number | null;
    events: Array<{ date: string; contributionAmount: number; endingBalance: number }>;
  }) {
    mockFetch.onGet(`/api/bank_accounts/${bankAccountId}/balances`).reply(200, {
      bankAccountId,
      current: 47986,
      available: 47986,
      free: options.freeBalance,
      expenses: 30262,
      goals: 10000,
    });
    mockFetch.onGet(`/api/bank_accounts/${bankAccountId}/funding_schedules/${fundingScheduleId}`).reply(200, {
      fundingScheduleId,
      bankAccountId,
      name: "Elliot's Contribution",
      description: '15th and last day of every month',
      ruleset: 'DTSTART:20230228T060000Z\nRRULE:FREQ=MONTHLY;INTERVAL=1;BYMONTHDAY=15,-1',
      excludeWeekends: false,
      autoCreateTransaction: false,
      estimatedDeposit: options.estimatedDeposit,
      lastRecurrence: '2024-08-15T05:00:00Z',
      nextRecurrence: '2024-08-30T05:00:00Z',
      nextRecurrenceOriginal: '2024-08-30T05:00:00Z',
    });
    mockFetch.onGet(`/api/bank_accounts/${bankAccountId}/forecast`).reply(200, {
      startingTime: '2024-08-29T05:00:00Z',
      endingTime: '2024-11-29T05:00:00Z',
      startingBalance: 0,
      endingBalance: options.events.at(-1)?.endingBalance ?? 0,
      events: options.events.map(event => makeForecastEvent(event.date, event.contributionAmount, event.endingBalance)),
    });
    apiSampleResponses(mockFetch);
  }

  it('reduces first event Free-to-Use when starting Free-to-Use is negative', async () => {
    setupMocks({
      freeBalance: -47619,
      estimatedDeposit: 150000,
      events: [
        { date: '2024-08-30T05:00:00Z', contributionAmount: 47619, endingBalance: 47619 },
        { date: '2024-09-15T05:00:00Z', contributionAmount: 47619, endingBalance: 95238 },
      ],
    });

    const world = testRenderer(<FundingTimeline fundingScheduleId={fundingScheduleId} />, {
      initialRoute,
    });

    await waitFor(() => expect(world.getAllByRole('listitem')).toHaveLength(2));
    const items = world.getAllByRole('listitem');
    expect(items[0]).toHaveTextContent(
      'An estimated $547.62 will be left over for Free-to-Use after this contribution.',
    );
    expect(items[1]).toHaveTextContent(
      'An estimated $1,023.81 will be left over for Free-to-Use after this contribution.',
    );
  });

  it('carries a large negative Free-to-Use deficit across multiple funding events', async () => {
    setupMocks({
      freeBalance: -200000,
      estimatedDeposit: 150000,
      events: [
        { date: '2024-08-30T05:00:00Z', contributionAmount: 47619, endingBalance: 47619 },
        { date: '2024-09-15T05:00:00Z', contributionAmount: 47619, endingBalance: 95238 },
        { date: '2024-09-30T05:00:00Z', contributionAmount: 47619, endingBalance: 142857 },
      ],
    });

    const world = testRenderer(<FundingTimeline fundingScheduleId={fundingScheduleId} />, {
      initialRoute,
    });

    await waitFor(() => expect(world.getAllByRole('listitem')).toHaveLength(3));
    const items = world.getAllByRole('listitem');
    expect(items[0]).toHaveTextContent(
      'An estimated -$976.19 will be left over for Free-to-Use after this contribution.',
    );
    expect(items[1]).toHaveTextContent(
      'An estimated $47.62 will be left over for Free-to-Use after this contribution.',
    );
    expect(items[2]).toHaveTextContent(
      'An estimated $1,023.81 will be left over for Free-to-Use after this contribution.',
    );
  });

  it('renders Free-to-Use sentence when projected leftover is exactly $0.00', async () => {
    setupMocks({
      freeBalance: -100000,
      estimatedDeposit: 150000,
      events: [{ date: '2024-08-30T05:00:00Z', contributionAmount: 50000, endingBalance: 50000 }],
    });

    const world = testRenderer(<FundingTimeline fundingScheduleId={fundingScheduleId} />, {
      initialRoute,
    });

    await waitFor(() => expect(world.getAllByRole('listitem')).toHaveLength(1));
    expect(world.getAllByRole('listitem')[0]).toHaveTextContent(
      'An estimated $0.00 will be left over for Free-to-Use after this contribution.',
    );
  });

  it('does not carry forward positive starting Free-to-Use', async () => {
    setupMocks({
      freeBalance: 50000,
      estimatedDeposit: 150000,
      events: [
        { date: '2024-08-30T05:00:00Z', contributionAmount: 47619, endingBalance: 47619 },
        { date: '2024-09-15T05:00:00Z', contributionAmount: 47619, endingBalance: 95238 },
      ],
    });

    const world = testRenderer(<FundingTimeline fundingScheduleId={fundingScheduleId} />, {
      initialRoute,
    });

    await waitFor(() => expect(world.getAllByRole('listitem')).toHaveLength(2));
    const items = world.getAllByRole('listitem');
    expect(items[0]).toHaveTextContent(
      'An estimated $1,023.81 will be left over for Free-to-Use after this contribution.',
    );
    expect(items[1]).toHaveTextContent(
      'An estimated $1,023.81 will be left over for Free-to-Use after this contribution.',
    );
  });

  it('displays per-paycheck Free-to-Use when starting Free-to-Use is zero', async () => {
    setupMocks({
      freeBalance: 0,
      estimatedDeposit: 150000,
      events: [
        { date: '2024-08-30T05:00:00Z', contributionAmount: 47619, endingBalance: 47619 },
        { date: '2024-09-15T05:00:00Z', contributionAmount: 47619, endingBalance: 95238 },
      ],
    });

    const world = testRenderer(<FundingTimeline fundingScheduleId={fundingScheduleId} />, {
      initialRoute,
    });

    await waitFor(() => expect(world.getAllByRole('listitem')).toHaveLength(2));
    const items = world.getAllByRole('listitem');
    expect(items[0]).toHaveTextContent(
      'An estimated $1,023.81 will be left over for Free-to-Use after this contribution.',
    );
    expect(items[1]).toHaveTextContent(
      'An estimated $1,023.81 will be left over for Free-to-Use after this contribution.',
    );
  });

  it('omits the Free-to-Use sentence when estimatedDeposit is not configured', async () => {
    setupMocks({
      freeBalance: -47619,
      estimatedDeposit: null,
      events: [{ date: '2024-08-30T05:00:00Z', contributionAmount: 47619, endingBalance: 47619 }],
    });

    const world = testRenderer(<FundingTimeline fundingScheduleId={fundingScheduleId} />, {
      initialRoute,
    });

    await waitFor(() => expect(world.getAllByRole('listitem')).toHaveLength(1));
    const item = world.getAllByRole('listitem')[0];
    expect(item).toHaveTextContent("Elliot's Contribution will contribute $476.19 to 1 budget(s)");
    expect(item).not.toHaveTextContent('Free-to-Use');
  });
});
