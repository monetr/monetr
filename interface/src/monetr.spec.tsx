import { act } from 'react';

import { waitFor } from '@testing-library/react';

import Monetr from '@monetr/interface/monetr';
import FetchMock from '@monetr/interface/testutils/fetchMock';
import apiSampleResponses from '@monetr/interface/testutils/fixtures/apiSampleResponses';
import testRenderer from '@monetr/interface/testutils/renderer';

// jsdom makes window.location non-configurable, so spy on its internal Location implementation instead. Same approach as
// billing.spec.tsx. This is a jsdom internal so there isn't a real type for it.
const jsdomWindow = window as unknown as { _document?: { _location?: Location } };
const locationImpl = jsdomWindow._document?._location;
if (!locationImpl) {
  throw new Error('jsdom location implementation not found on window._document');
}

describe('monetr app', () => {
  let mockFetch: FetchMock;

  beforeEach(() => {
    mockFetch = new FetchMock();
  });
  afterEach(() => {
    mockFetch.reset();
    rs.restoreAllMocks();
  });
  afterAll(() => {
    mockFetch.restore();
  });

  it('will render the demo app used in docs', async () => {
    apiSampleResponses(mockFetch);
    // jsdom doesn't do any layout so every day in the virtualized transaction list would measure as 0 tall, which makes
    // it impossible for the virtualizer to tell which days are actually on screen. Pretend each day has a real height.
    rs.spyOn(HTMLElement.prototype, 'offsetHeight', 'get').mockImplementation(function (this: HTMLElement) {
      return this.matches('li[data-index]') ? 100 : 0;
    });
    // The virtualizer scrolls the window itself, jsdom doesn't implement that and complains loudly.
    rs.spyOn(window, 'scrollTo').mockImplementation(() => {});

    const world = testRenderer(<Monetr />, {
      initialRoute: '/bank/bac_01gds6eqsq7h5mgevwtmw3cyxb/transactions',
    });

    await waitFor(() => expect(world.getByTestId('bank-sidebar-subscription')).toBeVisible());
    // Make sure that at least one of our transactions renders.
    await waitFor(() => expect(world.getByTestId('txn_01j68vszqeq30t7jz7atk9yd9r')).toBeVisible());
  });

  it('will only logout once when the session goes away', async () => {
    apiSampleResponses(mockFetch);
    mockFetch.onGet('/api/authentication/logout').reply(200);
    const replaceSpy = rs.spyOn(locationImpl, 'replace').mockImplementation(() => {});

    // Once the logout request goes through the session cookie is gone, so the user endpoint starts returning 401. That
    // flips the app into its logged out state while the logout page is still on screen.
    const mockedFetch = globalThis.fetch;
    let loggedOut = false;
    rs.spyOn(globalThis, 'fetch').mockImplementation((input, init) => {
      const url = input.toString();
      if (url === '/api/authentication/logout') {
        loggedOut = true;
      } else if (loggedOut && url === '/api/users/me') {
        return Promise.resolve(Response.json({ error: 'unauthorized' }, { status: 401 }));
      }
      return mockedFetch(input, init);
    });

    testRenderer(<Monetr />, { initialRoute: '/logout' });

    await waitFor(() => expect(replaceSpy).toHaveBeenCalledWith('/login'));
    // The logged out state reaches react a tick after the redirect is requested, give it time to render.
    await act(() => new Promise(resolve => setTimeout(resolve, 50)));

    const getHistory = mockFetch.history.get;
    expect(getHistory).toBeDefined();
    expect(getHistory?.filter(entry => entry.url === '/api/authentication/logout')).toHaveLength(1);
    expect(replaceSpy).toHaveBeenCalledTimes(1);
  });
});
