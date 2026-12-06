import type React from 'react';
import NiceModal from '@ebay/nice-modal-react';
import { Router } from 'wouter';

import { type Queries, type queries, type RenderOptions, type RenderResult, render } from '@testing-library/react';

import MQueryClient from '@monetr/interface/components/MQueryClient';
import MSnackbarProvider from '@monetr/interface/components/MSnackbarProvider';
import { TooltipProvider } from '@monetr/interface/components/Tooltip';

import { memoryLocation } from 'wouter/memory-location';

export interface Options<Q extends Queries = typeof queries, Container extends Element | DocumentFragment = HTMLElement>
  extends RenderOptions<Q, Container> {
  initialRoute: string;
  // Render against the real browser history instead of an in memory location. The memory location does not react to
  // `history.pushState`/`history.replaceState` at all, so pages that manipulate the URL directly need the browser
  // location in order to be exercised the way they actually behave. When this is used the route comes from
  // `window.location` rather than `initialRoute`.
  browserLocation?: boolean;
}

function testRenderer<Q extends Queries = typeof queries, Container extends Element | DocumentFragment = HTMLElement>(
  ui: React.ReactElement,
  options?: Options<Q, Container>,
): RenderResult<Q, Container> {
  const { hook } = memoryLocation({ path: options?.initialRoute ?? '/' });
  // Wrapper is created once per render call and RTL keeps that same reference for the life of the render (including
  // rerender), so it is never recreated underneath mounted state.
  // biome-ignore lint/correctness/noComponentHookFactories: Stable for the life of the render, see above.
  const Wrapper = (props: React.PropsWithChildren<unknown>) => {
    return (
      <Router hook={options?.browserLocation ? undefined : hook}>
        <MQueryClient>
          <MSnackbarProvider>
            <TooltipProvider>
              <NiceModal.Provider>{props.children}</NiceModal.Provider>
            </TooltipProvider>
          </MSnackbarProvider>
        </MQueryClient>
      </Router>
    );
  };

  return render<Q, Container>(ui, { wrapper: Wrapper, ...options });
}

export default testRenderer;
