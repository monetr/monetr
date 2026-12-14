import { act } from 'react';

import { within } from '@testing-library/react';

import { showRemoveLinkModal } from '@monetr/interface/modals/RemoveLinkModal';
import { ID } from '@monetr/interface/models/ID';
import Link, { LinkType } from '@monetr/interface/models/Link';
import FetchMock from '@monetr/interface/testutils/fetchMock';
import testRenderer from '@monetr/interface/testutils/renderer';

const link = new Link({
  linkId: ID.from<Link>('link_target'),
  institutionName: 'Credit Union',
  linkType: LinkType.Manual,
  description: null,
  bankAccountOrder: [],
  createdAt: '2024-01-01T00:00:00Z',
  updatedAt: '2024-01-01T00:00:00Z',
  createdBy: ID.from('user_owner'),
  plaidLink: null,
  lunchFlowLink: null,
  simpleFinLink: null,
  lunchFlowLinkId: null,
  simpleFinLinkId: null,
});
const endpoint = `/api/bank_accounts?link_id=${link.linkId}`;

describe('remove link modal', () => {
  let mockFetch: FetchMock;

  beforeEach(() => {
    mockFetch = new FetchMock();
  });
  afterEach(() => mockFetch.restore());

  async function openModal() {
    const world = testRenderer(<div />);
    await act(() => void showRemoveLinkModal({ link }));
    return world;
  }

  it('lists only the accounts belonging to the selected link before confirmation', async () => {
    const accounts = [
      { linkId: link.linkId, bankAccountId: 'bac_checking', name: 'Checking', mask: '1234' },
      { linkId: link.linkId, bankAccountId: 'bac_savings', name: 'Savings', mask: null },
      { linkId: 'link_other', bankAccountId: 'bac_other', name: 'Business' },
    ];
    mockFetch.onGet('/api/bank_accounts').reply(200, accounts);
    mockFetch.onGet(endpoint).reply(
      200,
      accounts.filter(account => account.linkId === link.linkId),
    );
    const world = await openModal();
    const items = within(await world.findByRole('list')).getAllByRole('listitem');
    expect(items.map(item => item.textContent)).toEqual(['Checking (•••• 1234)', 'Savings']);
    expect(mockFetch.history.get).toContainEqual(expect.objectContaining({ url: endpoint }));
    expect(world.getByRole('button', { name: 'Remove' })).toBeEnabled();
    expect(mockFetch.history.delete).toHaveLength(0);
  });

  it('allows removal of a link with no accounts', async () => {
    mockFetch.onGet(endpoint).reply(200, []);
    const world = await openModal();
    expect(await world.findByText('This link has no accounts.')).toBeVisible();
    expect(world.getByRole('button', { name: 'Remove' })).toBeEnabled();
  });

  it('keeps cancellation available when the preview fails', async () => {
    mockFetch.onGet(endpoint).reply(500, { error: 'Unavailable' });
    const world = await openModal();
    expect(await world.findByText('Loading affected accounts…')).toBeVisible();
    expect(world.getByRole('button', { name: 'Remove' })).toBeDisabled();
    expect(await world.findByText('Unable to load affected accounts.', {}, { timeout: 9000 })).toBeVisible();
    expect(world.getByRole('button', { name: 'Remove' })).toBeDisabled();
    expect(world.getByRole('button', { name: 'Cancel' })).toBeEnabled();
  }, 12000);
});
