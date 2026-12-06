import { test as base, expect } from '@playwright/test';

// The shared Playwright fixture: every spec gets a hermetic preferences
// daemon. The shell now loads and saves its layout/appearance over
// GET/PUT /api/ui/preferences; a spec that does not mock those paths would
// otherwise reach the LIVE daemon through the dev proxy and write test
// residue into the operator's ~/.zbot/config/ui.yaml. The auto fixture
// answers {} to every GET and swallows every PUT unless the spec installs
// its own route for the path (routes registered later win).
export type PreferencesDaemon = { stored: Record<string, unknown> | null; puts: Record<string, any>[] };

export const test = base.extend<{ preferencesDaemon: PreferencesDaemon }>({
  preferencesDaemon: [async ({ context }, use) => {
    const state: PreferencesDaemon = { stored: null, puts: [] };
    // Every preference PUT is stubbed INSIDE the page by default, counted
    // on window.__prefPuts (keepalive ones also on __keepalivePuts; every
    // stubbed body on window.__prefBodies). Two
    // reasons: Chromium's keepalive requests after pagehide bypass EVERY
    // network-level interception (page.route and context.route alike), and
    // a spec that unroutes its mocks mid-test (or reloads within the 400 ms
    // debounce) would otherwise reach the live daemon through the dev proxy
    // and write test residue into the operator's ~/.zbot/config/ui.yaml —
    // observed, timing-dependent under parallel workers. Installed at the
    // CONTEXT level so every page of a test (auxiliary pages included) gets
    // it; a spec that needs the network path (ui-preferences.spec's
    // stateful mock) opts its pages back in with
    // `window.__stubPreferencePuts = false` from a later init script.
    await context.addInitScript(() => {
      const original = window.fetch.bind(window);
      const w = window as unknown as { __prefPuts: number; __keepalivePuts: number; __prefBodies: { body: unknown; keepalive: boolean }[]; __stubPreferencePuts?: boolean };
      w.__prefPuts = 0;
      w.__keepalivePuts = 0;
      w.__prefBodies = []; // every stubbed PUT body, in order (keepalive ones flagged)
      window.fetch = ((input: RequestInfo | URL, init?: RequestInit) => {
        const url = typeof input === 'string' ? input : input instanceof URL ? input.href : input.url;
        const isPrefPut = (init?.method ?? 'GET').toUpperCase() === 'PUT' && url.includes('/api/ui/preferences');
        if (isPrefPut && w.__stubPreferencePuts !== false) {
          w.__prefPuts++;
          let body: unknown = null;
          try { body = typeof init?.body === 'string' ? JSON.parse(init.body) : null; } catch { /* the test asserts on it */ }
          w.__prefBodies.push({ body, keepalive: !!init?.keepalive });
          if (init?.keepalive) w.__keepalivePuts++;
          return Promise.resolve(new Response('{}', { status: 200, headers: { 'Content-Type': 'application/json' } }));
        }
        return original(input, init);
      }) as typeof fetch;
    });
    // The fallback daemon for the GET (and any PUT a spec lets through at
    // the network level): context-wide, so auxiliary pages are hermetic
    // too; a spec's own page route for the path wins over it.
    await context.route((url) => url.pathname === '/api/ui/preferences', (route) => {
      if (route.request().method() === 'GET') {
        return route.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify(state.stored ?? {}) });
      }
      state.puts.push(route.request().postDataJSON());
      return route.fulfill({ status: 200, contentType: 'application/json', body: route.request().postData() ?? '{}' });
    });
    await use(state);
  }, { auto: true }],
});
export { expect };
export type { Page, Locator, JSHandle, BrowserContext } from '@playwright/test';
