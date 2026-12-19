import { Route } from 'wouter';

import FetchMock from '@monetr/interface/testutils/fetchMock';
import apiSampleResponses from '@monetr/interface/testutils/fixtures/apiSampleResponses';
import testRenderer from '@monetr/interface/testutils/renderer';

import GoalDetails from './details';

describe('goal details view', () => {
  const bankAccountId = 'bac_01gds6eqsq7h5mgevwtmw3cyxb';
  const spendingId = 'spnd_vacation';
  const accountUrl = `/api/bank_accounts/${bankAccountId}`;
  const goalUrl = `${accountUrl}/spending/${spendingId}`;
  const transactionsUrl = `${goalUrl}/transactions`;
  let mockFetch: FetchMock;

  beforeEach(() => {
    mockFetch = new FetchMock();
    apiSampleResponses(mockFetch);
    mockFetch.onGet(goalUrl).reply(200, {
      bankAccountId,
      spendingId,
      spendingType: 'goal',
      fundingScheduleId: 'fund_01hym37k3kj4ghv67nfx7vkvr0',
      name: 'Vacation',
      targetAmount: 100000,
      currentAmount: 50000,
      usedAmount: 15000,
      nextRecurrence: '2030-06-01T05:00:00Z',
      isPaused: false,
    });
    mockFetch.onGet(`${accountUrl}/forecast`).reply(200, {
      startingTime: '2026-06-01T05:00:00Z',
      endingTime: '2026-07-01T05:00:00Z',
      events: [],
    });
  });

  afterEach(() => {
    mockFetch.restore();
  });

  function renderGoal() {
    return testRenderer(<Route component={GoalDetails} path='/bank/:bankAccountId/goals/:spendingId/details' />, {
      initialRoute: `/bank/${bankAccountId}/goals/${spendingId}/details`,
    });
  }

  it('shows transactions spent from the selected goal with amounts and detail links', async () => {
    mockFetch.onGet(transactionsUrl).reply(200, [
      {
        bankAccountId,
        spendingId,
        transactionId: 'txn_hotel',
        name: 'Lake Hotel',
        date: '2026-05-31T12:00:00Z',
        amount: 12550,
        isPending: true,
      },
      {
        bankAccountId,
        spendingId,
        transactionId: 'txn_train',
        name: 'Train Ticket',
        date: '2026-05-30T12:00:00Z',
        amount: 2450,
        isPending: false,
      },
    ]);

    const world = renderGoal();
    expect(await world.findByText('Transactions')).toBeVisible();
    expect(mockFetch.history.get?.map(request => request.url)).toContain(transactionsUrl);

    const hotel = world.getByRole('link', { name: /Lake Hotel/ });
    expect(hotel).toHaveTextContent('$125.50');
    expect(hotel).toHaveAttribute('href', `/bank/${bankAccountId}/transactions/txn_hotel/details`);
    const train = world.getByRole('link', { name: /Train Ticket/ });
    expect(train).toHaveTextContent('$24.50');
    expect(train).toHaveAttribute('href', `/bank/${bankAccountId}/transactions/txn_train/details`);
  });

  it('keeps the timeline and editing controls visible when there are no transactions', async () => {
    mockFetch.onGet(transactionsUrl).reply(200, []);

    const world = renderGoal();
    expect(await world.findByText('Today')).toBeVisible();
    expect(mockFetch.history.get?.map(request => request.url)).toContain(transactionsUrl);
    expect(world.queryByText('Transactions')).not.toBeInTheDocument();
    expect(world.getByText('Goal Timeline')).toBeVisible();
    expect(world.getByDisplayValue('Vacation')).toBeEnabled();
    expect(world.getByTestId('goal-details-paused')).toBeEnabled();
  });
});
