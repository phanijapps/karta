import { test, expect, type Page, type JSHandle } from './helpers';
import AxeBuilder from '@axe-core/playwright';

// workspace-panels: the layout store's derived rules in the DOM, the
// rail, focus recovery, the APG tabs, and the ONE shared session stream.
// Route-mocked throughout; no daemon.

const NOW = '2026-11-24T10:00:00Z';

async function mockBase(page: Page) {
  await page.route((url) => url.pathname === '/api/models', (route) =>
    route.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify({ models: [{ provider: 'zai', id: 'glm-5.3' }], refreshed_at: { zai: NOW } }) }),
  );
  await page.route((url) => url.pathname === '/api/chat/default-model', (route) =>
    route.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify({ model: 'zai/glm-5.3' }) }),
  );
}

/** Roster: the quick chat, a ward with one session (optionally running)
 *  and a shell. Pins the ward roster. */
async function mockSessions(page: Page, running = false) {
  await page.route('**/api/wards', (route) =>
    route.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify({ vault_root: '/v', wards: [
      { name: 'stock-analysis', archetype: 'research', lint_status: 'clean', finding_count: 0, canonical_title: 'Stock Analysis' },
    ] }) }),
  );
  await page.route((url) => url.pathname === '/api/sessions', (route) => {
    if (route.request().method() !== 'GET') return route.fallback();
    return route.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify({ sessions: [
      { id: 'default', type: 'chat', status: 'completed', updated_at: NOW },
      { id: 'r-stock', type: 'research', status: 'completed', ward: 'stock-analysis', updated_at: NOW, ...(running ? { run: 'running' } : {}) },
      { id: 'r-cloud', type: 'research', status: 'created', title: 'Cloud Pricing', updated_at: NOW },
    ], truncated: false }) });
  });
}

const TRANSCRIPTS: Record<string, unknown[]> = {
  'r-stock': [
    { id: 'u1', seq: 1, role: 'user', content: 'AMD vs NVIDIA?', created_at: NOW },
    { id: 'a1', seq: 2, role: 'assistant', content: '', tool_calls: JSON.stringify([{ id: 'c1', function: { name: 'ward_use', arguments: JSON.stringify({ name: 'stock-analysis' }) } }]), created_at: NOW },
    { id: 't1', seq: 3, role: 'tool', tool_name: 'ward_use', tool_call_id: 'c1', content: 'ACTIVE WARD: stock-analysis', created_at: NOW },
    { id: 'a2', seq: 4, role: 'assistant', content: 'NVIDIA holds 90-98% of datacenter share.', created_at: NOW },
  ],
  default: [
    { id: 'c-u1', seq: 1, role: 'user', content: 'quick hello', created_at: NOW },
    { id: 'c-a1', seq: 2, role: 'assistant', content: 'quick reply', created_at: NOW },
  ],
  // One turn, so the Work tab renders its run footer (the state's executions).
  'r-cloud': [
    { id: 'cl-u1', seq: 1, role: 'user', content: 'cloud pricing question', created_at: NOW },
  ],
};

async function mockTranscripts(page: Page) {
  await page.route((url) => url.pathname === '/api/chat/messages', (route) => {
    if (route.request().method() !== 'GET') return route.fallback();
    const u = new URL(route.request().url());
    const sid = u.searchParams.get('session_id') ?? 'default';
    const after = Number(u.searchParams.get('after_seq') ?? '0');
    const rows = (TRANSCRIPTS[sid] ?? []).filter((m) => (m as { seq: number }).seq > after);
    return route.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify({
      messages: rows, next_cursor: rows.length ? (rows[rows.length - 1] as { seq: number }).seq : after, truncated: false,
    }) });
  });
}

async function mockStates(page: Page) {
  await page.route((url) => /^\/api\/sessions\/[^/]+\/state$/.test(url.pathname), (route) => {
    const sid = new URL(route.request().url()).pathname.split('/')[3];
    // Research sessions carry the previous run's decision on the state surface
    // (consistent with the streams' replayed p1 frame: "prior-run").
    const session = sid === 'default'
      ? { id: 'default', type: 'chat', status: 'completed', updated_at: NOW }
      : { id: sid, type: 'research', status: 'completed', ward: 'stock-analysis', updated_at: NOW };
    const body: Record<string, unknown> = { session, executions: [] };
    if (sid !== 'default') body.intent_analysis = { status: 'analyzed', primary_intent: 'prior-run', complexity: 'S', step_budget: 4, approach: 'simple' };
    return route.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify(body) });
  });
}

/** The session's SSE stream. `frames` = null keeps the request pending
 *  (an open connection that never reconnects — for connection counts). */
async function mockEvents(page: Page, frames: string[] | null) {
  await page.route((url) => url.pathname === '/api/sessions/r-stock/events', (route) => {
    if (frames === null) return new Promise(() => {});
    return route.fulfill({ status: 200, contentType: 'text/event-stream', body: frames.join('\n\n') + '\n\n' });
  });
}

/** Count EventSource constructions (one per active session, ever). */
async function countEventSources(page: Page) {
  await page.addInitScript(() => {
    const Native = window.EventSource;
    const counter = { built: 0 };
    (window as unknown as { __es: typeof counter }).__es = counter;
    window.EventSource = class extends Native {
      constructor(url: string | URL, init?: EventSourceInit) {
        super(url, init);
        counter.built++;
      }
    };
  });
  return () => page.evaluate(() => (window as unknown as { __es: { built: number } }).__es.built);
}

const WARD_TRANSITIONS = [
  'event: ward_entered\ndata: ' + JSON.stringify({ id: 'w1', kind: 'ward_entered', text: '📁 entered stock-analysis', ward: { name: 'stock-analysis', action: 'use_existing' } }),
];
const WARD_CREATED = 'event: ward_created\ndata: ' + JSON.stringify({ id: 'w2', kind: 'ward_created', text: '📁 created briefs', ward: { name: 'briefs', action: 'created' } });

async function openStock(page: Page) {
  await page.goto('/');
  await page.getByRole('navigation', { name: 'Workspace navigation' }).locator('.ward-row', { hasText: 'stock-analysis' }).click();
  await expect(page.getByRole('textbox', { name: 'Research question' })).toBeVisible();
}

const trackWidth = (page: Page, selector: string) => page.locator(selector).evaluate((el) => Math.round(el.getBoundingClientRect().width));
/** Tracks transition (160ms unless reduced motion) — poll a measured width. */
const widthIs = (page: Page, selector: string, px: number) => expect.poll(() => trackWidth(page, selector)).toBe(px);

test('the grid follows the layout rules: 260 / 320 defaults, breakpoints, the centre takes the rest', async ({ page }) => {
  await mockBase(page);
  await mockSessions(page);
  await mockTranscripts(page);
  await mockStates(page);
  await mockEvents(page, []);
  await page.goto('/');
  const workspace = page.locator('.workspace');
  await expect(workspace).toHaveCSS('grid-template-columns', /^260px /);
  expect(await trackWidth(page, '#left-sidebar')).toBe(260);
  expect(await trackWidth(page, '.main-column')).toBe(1440 - 260);
  await page.getByRole('button', { name: 'Toggle right sidebar' }).click();
  await expect(trackWidth(page, '#right-sidebar')).resolves.toBe(320);
  await expect(trackWidth(page, '.main-column')).resolves.toBe(1440 - 260 - 320);
  // Below 1280 the right panel is a drawer: closed → no track at all.
  await page.setViewportSize({ width: 1024, height: 800 });
  await expect(page.getByRole('complementary', { name: 'Session context' })).toHaveCount(0);
  await expect(trackWidth(page, '.main-column')).resolves.toBe(1024 - 260);
  // 768 is the left docking boundary: the left still docks.
  await page.setViewportSize({ width: 768, height: 800 });
  await widthIs(page, '#left-sidebar', 260);
  await expect(trackWidth(page, '.main-column')).resolves.toBe(768 - 260);
  // Below it, the left is a drawer: the preference (expanded) is untouched.
  await page.setViewportSize({ width: 767, height: 800 });
  await expect(page.locator('#left-sidebar')).toHaveCount(0);
  await page.getByRole('button', { name: 'Toggle left sidebar' }).click();
  await expect(page.getByRole('dialog', { name: 'Workspace navigation' })).toBeVisible();
  await page.setViewportSize({ width: 1440, height: 900 });
  await expect(page.getByRole('dialog')).toHaveCount(0); // breakpoint crossing closes the drawer
  await widthIs(page, '#left-sidebar', 260);
  await expect(page.getByRole('button', { name: 'Toggle left sidebar' })).toHaveAttribute('aria-expanded', 'true');
});

test('the rail is 48px of named ward icons: Karta stays, the disclosure is truthful, a ward icon expands and opens', async ({ page }) => {
  await mockBase(page);
  await mockSessions(page, true);
  await mockTranscripts(page);
  await mockStates(page);
  await mockEvents(page, []);
  await page.goto('/');
  const nav = page.getByRole('navigation', { name: 'Workspace navigation' });
  await expect(nav.locator('.ward-row')).toHaveAttribute('aria-expanded', 'false');
  await page.getByRole('button', { name: 'Toggle left sidebar' }).click();
  await expect(page.getByRole('button', { name: 'Toggle left sidebar' })).toHaveAttribute('aria-expanded', 'false');
  await widthIs(page, '#left-sidebar', 48);
  // Labels hidden, names explicit; no aria-expanded claim; sessions not listed.
  const ward = nav.getByRole('button', { name: 'stock-analysis — 1 session' });
  await expect(ward).toBeVisible();
  await expect(ward).not.toHaveAttribute('aria-expanded');
  await expect(nav.locator('.session.child')).toHaveCount(0);
  await expect(nav.getByRole('button', { name: /Quick Chat/ })).toHaveCount(0);
  await expect(nav.getByRole('button', { name: /Cloud Pricing/ })).toHaveCount(0);
  await expect(nav.getByRole('button', { name: 'New Research' })).toBeVisible();
  // The running dot is an overlaid badge on the 24px icon box — static, named.
  const box = ward.locator('.icon');
  expect(await box.evaluate((el) => Math.round(el.getBoundingClientRect().width))).toBe(24);
  const badge = ward.locator('.live-dot.badge');
  await expect(badge).toBeVisible();
  await expect(badge).toHaveAttribute('role', 'img');
  await expect(badge).toHaveAttribute('aria-label', 'working');
  expect(await badge.evaluate((el) => getComputedStyle(el).animationName)).toBe('none');
  // The icon fits the rail's inner width (48 − 2×4 padding; no border) with room for the badge.
  expect(await nav.evaluate((el) => el.clientWidth - parseFloat(getComputedStyle(el).paddingLeft) - parseFloat(getComputedStyle(el).paddingRight))).toBe(40);
  // The wordmark keeps its K + the hidden suffix; the sr-only "Karta" names the product.
  const wordmark = nav.locator('.wordmark');
  await expect(wordmark).toBeVisible();
  await expect(wordmark).toHaveText('Karta');
  await expect(wordmark.locator('.brand-text')).toBeHidden();
  await expect(nav.getByText('Karta', { exact: true }).last()).toBeAttached();
  // A ward icon expands the sidebar AND opens the ward (selectWard: last session active).
  await ward.click();
  await widthIs(page, '#left-sidebar', 260);
  await expect(nav.locator('.ward-row')).toHaveAttribute('aria-expanded', 'true');
  await expect(nav.locator('.session.child')).toHaveAttribute('aria-current', 'true');
  await expect(page.getByRole('textbox', { name: 'Research question' })).toBeVisible();
});

test('the internal Collapse button and the header toggles recover focus: a docked panel that hides under focus hands it to the header toggle', async ({ page }) => {
  await mockBase(page);
  await mockSessions(page);
  await mockTranscripts(page);
  await mockStates(page);
  await mockEvents(page, []);
  await page.goto('/');
  // Left: keyboard-activate the sidebar's own collapse button.
  const collapse = page.getByRole('button', { name: 'Collapse left sidebar' });
  await collapse.focus();
  await page.keyboard.press('Enter');
  await expect(collapse).toHaveCount(0);
  await expect(page.getByRole('button', { name: 'Toggle left sidebar' })).toBeFocused();
  await expect(page.getByRole('button', { name: 'Toggle left sidebar' })).toHaveAttribute('aria-expanded', 'false');
  // Left again, from a session row (hidden once the rail shows): ⌘B is covered in the shortcut spec; the header toggle with focus inside works the same way.
  await page.getByRole('button', { name: 'Toggle left sidebar' }).click();
  await navRow(page, /Quick Chat/).focus();
  await page.getByRole('button', { name: 'Toggle left sidebar' }).click();
  await expect(page.getByRole('button', { name: 'Toggle left sidebar' })).toBeFocused();
  // Right: focus inside the panel (its close button), close it.
  await page.getByRole('button', { name: 'Toggle left sidebar' }).click(); // back to expanded
  await page.getByRole('button', { name: 'Toggle right sidebar' }).click();
  const panel = page.getByRole('complementary', { name: 'Session context' });
  await expect(panel).toBeVisible();
  await page.getByRole('button', { name: 'Close right sidebar' }).focus();
  await page.keyboard.press('Enter');
  await expect(panel).toHaveCount(0);
  await expect(page.getByRole('button', { name: 'Toggle right sidebar' })).toBeFocused();
  await expect(page.getByRole('button', { name: 'Toggle right sidebar' })).toHaveAttribute('aria-expanded', 'false');
  // Nothing to recover when focus was outside the panel: a toggle click keeps its own focus.
  await page.getByRole('button', { name: 'Toggle right sidebar' }).click();
  await page.getByRole('textbox', { name: 'Message Karta' }).focus();
  await page.getByRole('button', { name: 'Close right sidebar' }).click({ force: true });
  await expect(page.getByRole('button', { name: 'Close right sidebar' })).toHaveCount(0);
});

function navRow(page: Page, name: RegExp) {
  return page.getByRole('navigation', { name: 'Workspace navigation' }).getByRole('button', { name });
}

test('Work/Context tabs follow the APG contract: roving tabindex, arrows wrap, Home/End, activation follows focus', async ({ page }) => {
  await mockBase(page);
  await mockSessions(page);
  await mockTranscripts(page);
  await mockStates(page);
  await mockEvents(page, WARD_TRANSITIONS);
  await openStock(page);
  const panel = page.getByRole('complementary', { name: 'Session context' });
  await expect(panel).toBeVisible(); // research auto-docks the panel
  const work = panel.getByRole('tab', { name: /Work/ });
  const context = panel.getByRole('tab', { name: 'Context' });
  await expect(work).toHaveAttribute('aria-selected', 'true');
  await expect(work).toHaveAttribute('tabindex', '0');
  await expect(context).toHaveAttribute('tabindex', '-1');
  // Per the Modern Web Guidance tabs guide, tabs carry no aria-controls
  // (no screen reader uses it); the panel is identified by its name.
  await expect(work).not.toHaveAttribute('aria-controls');
  await expect(panel.getByRole('tabpanel', { name: 'Work' })).toHaveAttribute('id', 'right-panel-work');
  await work.focus();
  await page.keyboard.press('ArrowRight');
  await expect(context).toBeFocused();
  await expect(context).toHaveAttribute('aria-selected', 'true');
  await expect(context).toHaveAttribute('tabindex', '0');
  await expect(work).toHaveAttribute('tabindex', '-1');
  await expect(panel.getByRole('tabpanel', { name: 'Context' })).toBeVisible();
  await page.keyboard.press('ArrowRight'); // wraps
  await expect(work).toBeFocused();
  await expect(panel.getByRole('tabpanel', { name: 'Work' })).toBeVisible();
  await page.keyboard.press('End');
  await expect(context).toBeFocused();
  await page.keyboard.press('Home');
  await expect(work).toBeFocused();
  // The tablist is one Tab stop: Tab leaves it for the header's resize
  // menu, then the close button, then the panel itself.
  await page.keyboard.press('Tab');
  await expect(page.getByRole('button', { name: 'Resize right context panel' })).toBeFocused();
  await page.keyboard.press('Tab');
  await expect(page.getByRole('button', { name: 'Close right sidebar' })).toBeFocused();
  await page.keyboard.press('Tab');
  await expect(panel.getByRole('tabpanel', { name: 'Work' })).toBeFocused();
});

test('ONE session stream: opening and closing the right panel never opens a second EventSource', async ({ page }) => {
  await mockBase(page);
  await mockSessions(page);
  await mockTranscripts(page);
  await mockStates(page);
  await mockEvents(page, null); // a connection that stays open
  const built = await countEventSources(page);
  await page.goto('/');
  expect(await built()).toBe(0); // the quick chat never connects
  await openStock(page);
  await expect.poll(built).toBe(1);
  const toggle = page.getByRole('button', { name: 'Toggle right sidebar' });
  for (let i = 0; i < 3; i++) {
    await toggle.click();
    await expect(page.getByRole('complementary', { name: 'Session context' })).toHaveCount(0);
    await toggle.click();
    await expect(page.getByRole('complementary', { name: 'Session context' })).toBeVisible();
    expect(await built()).toBe(1);
  }
  // Switching to the quick chat drops the stream; back to research → one new connection for that session.
  await navRow(page, /Quick Chat/).click();
  await expect.poll(built).toBe(1);
  await navRow(page, /stock-analysis/).click();
  await expect.poll(built).toBe(2);
});

test('collapsing the right panel during a stream loses nothing: a frame that lands while it is closed shows when it reopens, on the same connection', async ({ page }) => {
  await mockBase(page);
  await mockSessions(page);
  await mockTranscripts(page);
  await mockStates(page);
  // A mocked SSE response ends, so the EventSource reconnects (~3 s) and
  // the route is served again: the second delivery carries a NEW frame.
  let served = 0;
  let second = false;
  await page.route((url) => url.pathname === '/api/sessions/r-stock/events', (route) => {
    served++;
    const frames = [...WARD_TRANSITIONS, ...(second ? [WARD_CREATED] : [])];
    return route.fulfill({ status: 200, contentType: 'text/event-stream', body: frames.join('\n\n') + '\n\n' });
  });
  const built = await countEventSources(page);
  await openStock(page);
  const panel = page.getByRole('complementary', { name: 'Session context' });
  const transitions = panel.getByRole('region', { name: 'Ward transitions' });
  await expect(transitions).toContainText('entered stock-analysis');
  const before = await built();
  await page.getByRole('button', { name: 'Close right sidebar' }).click();
  await expect(panel).toHaveCount(0);
  // While the panel is unmounted the session's stream stays connected:
  // the reconnect delivers the new frame to the SAME EventSource.
  second = true;
  await expect.poll(() => served, { timeout: 10_000 }).toBeGreaterThanOrEqual(2);
  expect(await built()).toBe(before);
  await page.getByRole('button', { name: 'Toggle right sidebar' }).click();
  await expect(transitions).toContainText('entered stock-analysis');
  await expect(transitions).toContainText('created briefs');
  expect(await built()).toBe(before);
});

test('the right panel tab is a global preference: research opens on Work; once Context is chosen it stays Context across research sessions', async ({ page }) => {
  await mockBase(page);
  await mockSessions(page);
  await mockTranscripts(page);
  await mockStates(page);
  await mockEvents(page, []);
  await openStock(page);
  const panel = page.getByRole('complementary', { name: 'Session context' });
  await expect(panel.getByRole('tab', { name: 'Context' })).toHaveAttribute('aria-selected', 'false');
  await panel.getByRole('tab', { name: 'Context' }).click();
  await expect(panel.getByRole('tabpanel', { name: 'Context' })).toBeVisible();
  // Another research session: the preference wins over the session-type default.
  await navRow(page, /Cloud Pricing/).click();
  await expect(page.getByRole('textbox', { name: 'Research question' })).toBeVisible();
  await expect(panel.getByRole('tab', { name: 'Context' })).toHaveAttribute('aria-selected', 'true');
  // Back on the ward's session: still Context (the preference), until Work is chosen.
  await navRow(page, /stock-analysis/).click();
  await expect(panel.getByRole('tab', { name: 'Context' })).toHaveAttribute('aria-selected', 'true');
  await panel.getByRole('tab', { name: /Work/ }).click();
  // Closing and reopening the panel keeps the tab and the expanded steps (state lives above the view).
  const step = panel.getByRole('button', { name: /Entered ward stock-analysis/ });
  await step.click();
  await expect(step).toHaveAttribute('aria-expanded', 'true');
  await page.getByRole('button', { name: 'Close right sidebar' }).click();
  await page.getByRole('button', { name: 'Toggle right sidebar' }).click();
  await expect(panel.getByRole('tab', { name: /Work/ })).toHaveAttribute('aria-selected', 'true');
  await expect(panel.getByRole('button', { name: /Entered ward stock-analysis/ })).toHaveAttribute('aria-expanded', 'true');
});

test('running indicators are static (WCAG 2.2.2) and named "working"', async ({ page }) => {
  await mockBase(page);
  await mockSessions(page, true);
  await mockTranscripts(page);
  await mockStates(page);
  await mockEvents(page, []);
  await openStock(page);
  const nav = page.getByRole('navigation', { name: 'Workspace navigation' });
  const dot = nav.locator('.ward-row .live-dot:not(.badge)');
  await expect(dot).toBeVisible();
  await expect(dot).toHaveAttribute('role', 'img');
  await expect(dot).toHaveAttribute('aria-label', 'working');
  expect(await dot.evaluate((el) => getComputedStyle(el).animationName)).toBe('none');
  // The TAB's dot: static (WCAG 2.2.2) and aria-hidden — the live state
  // is the TAB'S DESCRIPTION, not a named child inside it: a named child
  // made the tab "Work working" (unmatchable by name, and noise to a
  // screen reader). The tab keeps the stable name "Work" and announces
  // "working" as state (2026-12-02).
  const workTab = page.getByRole('complementary', { name: 'Session context' }).getByRole('tab', { name: 'Work', exact: true });
  await expect(workTab).toHaveAccessibleDescription('working');
  const tabDot = workTab.locator('.live-dot');
  await expect(tabDot).toHaveAttribute('aria-hidden', 'true');
  expect(await tabDot.evaluate((el) => getComputedStyle(el).animationName)).toBe('none');
  // Completion is announced through the existing polite live region (the
  // spec's second half): a quick-chat reply that lands announces "Reply complete.".
  const rows = [{ id: 'u1', seq: 1, role: 'user', content: 'hi', created_at: NOW }, { id: 'a1', seq: 2, role: 'assistant', content: 'the answer', created_at: NOW }];
  await page.route('**/api/chat/send', (route) => route.fulfill({ status: 200, contentType: 'text/event-stream', body: 'event: chat_exchange\ndata: ' + JSON.stringify({ messages: rows, end_cursor: 2 }) + '\n\n' }));
  await navRow(page, /Quick Chat/).click();
  await page.getByRole('textbox', { name: 'Message Karta' }).fill('hi');
  await page.getByRole('textbox', { name: 'Message Karta' }).press('Enter');
  await expect(page.locator('[aria-live="polite"]')).toContainText('Reply complete.');
});

test('open placeholder destination: an unfinished Settings section (Logging) is a named preview with an explicit not-implemented label, and no daemon operation occurs', async ({ page }) => {
  await mockBase(page);
  await mockSessions(page);
  await mockTranscripts(page);
  await mockStates(page);
  let apiCalls = 0;
  page.on('request', (req) => { if (new URL(req.url()).pathname.startsWith('/api/')) apiCalls++; });
  await page.goto('/');
  await page.getByRole('button', { name: 'Settings', exact: true }).click();
  const dialog = page.getByRole('dialog', { name: 'Settings', exact: true });
  await dialog.getByRole('button', { name: 'Logging', exact: true }).click();
  const section = dialog.getByRole('region', { name: 'Logging settings' });
  await expect(section.getByRole('heading', { name: 'Logging', exact: true })).toBeVisible(); // the destination is named
  await expect(section.getByText('Shell preview', { exact: true })).toBeVisible();
  await expect(section.getByText('Proposed UI-only settings. No daemon logging configuration is changed.')).toBeVisible(); // its future purpose
  await expect(section.getByText('Logging integration is not implemented.', { exact: false })).toBeVisible(); // the explicit not-implemented label
  const actions = section.getByRole('button', { name: /Live tail|Export|Open log/ });
  await expect(actions).toHaveCount(3);
  expect(await actions.evaluateAll((els) => els.map((el) => (el as HTMLButtonElement).disabled))).toEqual([true, true, true]);
  // Changing a draft control performs no daemon, tool or filesystem operation.
  const before = apiCalls;
  await section.getByRole('combobox', { name: 'Log level' }).selectOption('Debug');
  await page.waitForTimeout(300);
  expect(apiCalls).toBe(before);
});

for (const theme of ['dark', 'light'] as const) {
  test(`accessibility: the rail and the drawers pass axe in ${theme} theme`, async ({ page }) => {
    await mockBase(page);
    await mockSessions(page, true);
    await mockTranscripts(page);
    await mockStates(page);
    await mockEvents(page, []);
    await page.emulateMedia({ colorScheme: theme, reducedMotion: 'reduce' });
    await page.goto('/');
    const audit = async () => {
      const result = await new AxeBuilder({ page }).withTags(['wcag2a', 'wcag2aa', 'wcag21aa']).analyze();
      expect(result.violations).toEqual([]);
      const undersized = await page.locator('button:visible:not(:disabled)').evaluateAll((els) => els.filter((el) => { const r = el.getBoundingClientRect(); return r.width < 24 || r.height < 24; }).map((el) => el.getAttribute('aria-label') ?? el.textContent));
      expect(undersized).toEqual([]);
    };
    await page.getByRole('button', { name: 'Toggle left sidebar' }).click(); // the rail
    await audit();
    await page.setViewportSize({ width: 375, height: 812 });
    await page.getByRole('button', { name: 'Toggle left sidebar' }).click(); // the left drawer
    await expect(page.getByRole('dialog', { name: 'Workspace navigation' })).toBeVisible();
    await audit();
    await page.keyboard.press('Escape');
    await page.getByRole('button', { name: 'Toggle right sidebar' }).click(); // the right drawer
    await expect(page.getByRole('dialog', { name: 'Session context' })).toBeVisible();
    await audit();
  });
}

// ---------------------------------------------------------------------------
// Slice 1 — separators, width states, shortcuts (design.md "Separators",
// "Shortcuts", the transition table; spec "Panels are resizable with
// keyboard parity", "Panels toggle by shortcut and recover focus").
// ---------------------------------------------------------------------------

const leftSep = (page: Page) => page.getByRole('separator', { name: 'Resize left sidebar' });
const rightSep = (page: Page) => page.getByRole('separator', { name: 'Resize right context panel' });

test('separators: ARIA value/bounds, arrows ±16 (⇧ ±4), Home/End at the effective bounds, Enter and double-click reset, pointer drag', async ({ page }) => {
  await mockBase(page);
  await mockSessions(page);
  await mockTranscripts(page);
  await mockStates(page);
  await mockEvents(page, []);
  await page.goto('/');
  const sep = leftSep(page);
  await expect(sep).toHaveAttribute('aria-orientation', 'vertical');
  await expect(sep).toHaveAttribute('aria-controls', 'left-sidebar');
  await expect(sep).toHaveAttribute('aria-valuemin', '200');
  await expect(sep).toHaveAttribute('aria-valuemax', '480');
  await expect(sep).toHaveAttribute('aria-valuenow', '260');
  // No separator on the right while it is closed; none on the rail.
  await expect(rightSep(page)).toHaveCount(0);
  // Keyboard: → +16, ⇧← −4, End = max, Home = min, Enter = default.
  await sep.focus();
  await page.keyboard.press('ArrowRight');
  await expect(sep).toHaveAttribute('aria-valuenow', '276');
  await widthIs(page, '#left-sidebar', 276);
  await page.keyboard.press('Shift+ArrowLeft');
  await expect(sep).toHaveAttribute('aria-valuenow', '272');
  await page.keyboard.press('End');
  await expect(sep).toHaveAttribute('aria-valuenow', '480');
  await page.keyboard.press('Home');
  await expect(sep).toHaveAttribute('aria-valuenow', '200');
  await page.keyboard.press('ArrowLeft'); // clamped at the minimum
  await expect(sep).toHaveAttribute('aria-valuenow', '200');
  await page.keyboard.press('End');
  await page.keyboard.press('Enter');
  await expect(sep).toHaveAttribute('aria-valuenow', '260');
  // Pointer drag: +100px → 360 (the preference; the track follows the
  // pointer). Measure the handle only once the width transition settled.
  await widthIs(page, '#left-sidebar', 260);
  const box = (await sep.boundingBox())!;
  await page.mouse.move(box.x + box.width / 2, box.y + box.height / 2);
  await page.mouse.down();
  await page.mouse.move(box.x + box.width / 2 + 50, box.y + box.height / 2, { steps: 5 });
  await page.mouse.move(box.x + box.width / 2 + 100, box.y + box.height / 2, { steps: 5 });
  await page.mouse.up();
  await expect(sep).toHaveAttribute('aria-valuenow', '360');
  await page.mouse.dblclick(box.x + box.width / 2 + 100, box.y + box.height / 2);
  await expect(sep).toHaveAttribute('aria-valuenow', '260');
  // The right separator mirrors: moving it LEFT widens the right panel.
  await page.getByRole('button', { name: 'Toggle right sidebar' }).click();
  const rsep = rightSep(page);
  await expect(rsep).toHaveAttribute('aria-valuemin', '280');
  await expect(rsep).toHaveAttribute('aria-valuemax', '560');
  await expect(rsep).toHaveAttribute('aria-valuenow', '320');
  await rsep.focus();
  await page.keyboard.press('ArrowLeft');
  await expect(rsep).toHaveAttribute('aria-valuenow', '336');
  await page.keyboard.press('ArrowRight');
  await expect(rsep).toHaveAttribute('aria-valuenow', '320');
  await page.keyboard.press('End');
  await expect(rsep).toHaveAttribute('aria-valuenow', '560');
  await widthIs(page, '#right-sidebar', 560);
  // The hit area overlays the edge: 6px wide, no track consumed (the panel keeps its width).
  const rbox = (await rsep.boundingBox())!;
  expect(Math.round(rbox.width)).toBe(6);
  // Collapsing the left to the rail removes ITS separator; the right keeps its preference.
  await page.getByRole('button', { name: 'Toggle left sidebar' }).click();
  await expect(leftSep(page)).toHaveCount(0);
  await expect(rsep).toHaveAttribute('aria-valuenow', '560');
});

test('the sizing policy through the separators: 768 with 480 → 408 and a 360 centre; 1280 with 480/560 → 360/560; the rail never grows the right', async ({ page }) => {
  await mockBase(page);
  await mockSessions(page);
  await mockTranscripts(page);
  await mockStates(page);
  await mockEvents(page, []);
  await page.goto('/');
  const sep = leftSep(page);
  await sep.focus();
  await page.keyboard.press('End'); // preference 480
  await expect(sep).toHaveAttribute('aria-valuenow', '480');
  // 768: the left docks alone; the cap is 768 − 360 = 408 and the centre keeps exactly its floor.
  await page.setViewportSize({ width: 768, height: 800 });
  await expect(sep).toHaveAttribute('aria-valuenow', '408');
  await expect(sep).toHaveAttribute('aria-valuemax', '408'); // the bound the user can set NOW
  await widthIs(page, '.main-column', 360);
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true);
  // Back wide: the preference returns untouched.
  await page.setViewportSize({ width: 1440, height: 900 });
  await expect(sep).toHaveAttribute('aria-valuenow', '480');
  await widthIs(page, '#left-sidebar', 480);
  // 1280 with 480/560: the left yields (360), the right keeps its preference (560).
  await page.getByRole('button', { name: 'Toggle right sidebar' }).click();
  await rightSep(page).focus();
  await page.keyboard.press('End');
  await expect(rightSep(page)).toHaveAttribute('aria-valuenow', '560');
  await page.setViewportSize({ width: 1280, height: 800 });
  await expect(sep).toHaveAttribute('aria-valuenow', '360');
  await expect(sep).toHaveAttribute('aria-valuemax', '360');
  await expect(rightSep(page)).toHaveAttribute('aria-valuenow', '560');
  await widthIs(page, '.main-column', 360);
  // Collapsing the left to the rail relaxes the right's cap (1280 − 48 − 360 = 872) — the right STAYS at 560.
  await page.getByRole('button', { name: 'Toggle left sidebar' }).click();
  await expect(leftSep(page)).toHaveCount(0);
  await expect(rightSep(page)).toHaveAttribute('aria-valuenow', '560');
  await expect(rightSep(page)).toHaveAttribute('aria-valuemax', '560');
  await widthIs(page, '.main-column', 1280 - 48 - 560);
  // Closing the right lets the left return to 480.
  await page.getByRole('button', { name: 'Toggle left sidebar' }).click();
  await expect(sep).toHaveAttribute('aria-valuenow', '360');
  await page.getByRole('button', { name: 'Close right sidebar' }).click();
  await expect(sep).toHaveAttribute('aria-valuenow', '480');
});

test('left width states by shortcut: ⌘/Ctrl+B expanded ↔ rail, ⇧⌘/Ctrl+Shift+B hidden ↔ last shown, ⌘/Ctrl+J right', async ({ page }) => {
  await mockBase(page);
  await mockSessions(page);
  await mockTranscripts(page);
  await mockStates(page);
  await mockEvents(page, []);
  await page.goto('/');
  const left = page.getByRole('button', { name: 'Toggle left sidebar' });
  const right = page.getByRole('button', { name: 'Toggle right sidebar' });
  const sep = leftSep(page);
  await sep.focus();
  await page.keyboard.press('End'); // preference 480 survives everything below
  // ⌘B: expanded → rail (⌘ = Meta here; Ctrl is exercised below).
  await page.keyboard.press('Meta+b');
  await expect(left).toHaveAttribute('aria-expanded', 'false');
  await widthIs(page, '#left-sidebar', 48);
  await expect(leftSep(page)).toHaveCount(0);
  // ⌘B from the rail: back to expanded, at the remembered preference.
  await page.keyboard.press('Meta+b');
  await expect(left).toHaveAttribute('aria-expanded', 'true');
  await widthIs(page, '#left-sidebar', 480);
  // ⇧⌘B hides: the track is gone, the header toggle remains and says so.
  await page.keyboard.press('Meta+Shift+b');
  await expect(page.locator('#left-sidebar')).toHaveCount(0);
  await expect(left).toBeVisible();
  await expect(left).toHaveAttribute('aria-expanded', 'false');
  await expect(page.locator('.main-column')).toHaveCSS('width', '1440px');
  // ⌘B from hidden shows the LAST SHOWN mode (expanded), not the rail.
  await page.keyboard.press('Meta+b');
  await expect(left).toHaveAttribute('aria-expanded', 'true');
  await widthIs(page, '#left-sidebar', 480);
  // Collapse to the rail, hide, show: lastShown was the rail.
  await page.keyboard.press('Meta+b'); // → rail
  await page.keyboard.press('Meta+Shift+b'); // → hidden
  await expect(page.locator('#left-sidebar')).toHaveCount(0);
  await page.keyboard.press('Meta+Shift+b'); // → lastShown = rail
  await widthIs(page, '#left-sidebar', 48);
  await expect(left).toHaveAttribute('aria-expanded', 'false');
  // Ctrl works too (non-Mac chord) — the header toggle from the rail goes to expanded.
  await page.keyboard.press('Control+b');
  await widthIs(page, '#left-sidebar', 480);
  // ⌘J: the right panel docks ↔ closes.
  await page.keyboard.press('Control+j');
  await expect(page.getByRole('complementary', { name: 'Session context' })).toBeVisible();
  await expect(right).toHaveAttribute('aria-expanded', 'true');
  await page.keyboard.press('Control+j');
  await expect(page.getByRole('complementary', { name: 'Session context' })).toHaveCount(0);
  // Modifier-free keys and Alt chords never toggle.
  await page.keyboard.press('b');
  await page.keyboard.press('Alt+Control+b');
  await expect(left).toHaveAttribute('aria-expanded', 'true');
});

test('shortcut policy: the composer keeps its draft and caret; the browser default is suppressed; handled/composing/repeat/dialog/confirmation events are skipped; the modifier is exact', async ({ page }) => {
  await mockBase(page);
  await mockSessions(page);
  await mockTranscripts(page);
  await mockStates(page);
  await mockEvents(page, []);
  await page.goto('/');
  const left = page.getByRole('button', { name: 'Toggle left sidebar' });
  const right = page.getByRole('button', { name: 'Toggle right sidebar' });
  const composer = page.getByRole('textbox', { name: 'Message Karta' });
  await composer.fill('a draft with a caret');
  await composer.evaluate((el) => { (el as HTMLTextAreaElement).setSelectionRange(2, 5); });
  await composer.focus();
  // A listener registered AFTER the shell's observes defaultPrevented (Ctrl+J is "downloads").
  await page.evaluate(() => window.addEventListener('keydown', (e) => { (window as unknown as { __dp: boolean }).__dp = e.defaultPrevented; }));
  await page.keyboard.press('Control+b');
  await expect(left).toHaveAttribute('aria-expanded', 'false');
  expect(await page.evaluate(() => (window as unknown as { __dp: boolean }).__dp)).toBe(true);
  await expect(composer).toHaveValue('a draft with a caret');
  expect(await composer.evaluate((el) => [(el as HTMLTextAreaElement).selectionStart, (el as HTMLTextAreaElement).selectionEnd])).toEqual([2, 5]);
  await page.keyboard.press('Control+b'); // back, still untouched
  await expect(composer).toHaveValue('a draft with a caret');
  // Exact modifier: exactly one of Ctrl/⌘ — both together is not a chord.
  await page.keyboard.press('Control+Meta+b');
  await expect(left).toHaveAttribute('aria-expanded', 'true');
  // Layout-independent: the physical KeyB toggles whatever `key` it produces.
  await page.evaluate(() => document.body.dispatchEvent(new KeyboardEvent('keydown', { ctrlKey: true, code: 'KeyB', key: 'x', bubbles: true, cancelable: true })));
  await expect(left).toHaveAttribute('aria-expanded', 'false');
  await page.evaluate(() => document.body.dispatchEvent(new KeyboardEvent('keydown', { ctrlKey: true, code: 'KeyB', key: 'x', bubbles: true, cancelable: true })));
  await expect(left).toHaveAttribute('aria-expanded', 'true');
  // Shift+J is not the right-panel chord.
  await page.keyboard.press('Control+Shift+j');
  await expect(right).toHaveAttribute('aria-expanded', 'false');
  // Already handled upstream: a capture listener calls preventDefault first → no toggle;
  // it is removed again so the cases below are not masked by it.
  await page.evaluate(() => {
    const block = (e: KeyboardEvent) => { if (e.ctrlKey && e.code === 'KeyB') e.preventDefault(); };
    window.addEventListener('keydown', block, true);
    (window as unknown as { __block: typeof block }).__block = block;
  });
  await page.keyboard.press('Control+b');
  await expect(left).toHaveAttribute('aria-expanded', 'true');
  await page.evaluate(() => window.removeEventListener('keydown', (window as unknown as { __block: EventListener }).__block, true));
  // Each synthetic guard case is followed by an ordinary event that MUST toggle,
  // proving the guard (not a leftover handler) skipped it.
  const base = { ctrlKey: true, code: 'KeyB', key: 'b', bubbles: true, cancelable: true } as Record<string, unknown>;
  const fire = (init: Record<string, unknown>) => page.evaluate((i: Record<string, unknown>) => document.body.dispatchEvent(new KeyboardEvent('keydown', i as KeyboardEventInit)), { ...base, ...init });
  await fire({ isComposing: true });
  await expect(left).toHaveAttribute('aria-expanded', 'true');
  await fire({});
  await expect(left).toHaveAttribute('aria-expanded', 'false');
  await fire({ repeat: true });
  await expect(left).toHaveAttribute('aria-expanded', 'false');
  await fire({});
  await expect(left).toHaveAttribute('aria-expanded', 'true');
  // An open dialog (Settings) swallows the chord; the state is unchanged.
  await page.getByRole('button', { name: 'Settings', exact: true }).click();
  await expect(page.getByRole('dialog', { name: 'Settings', exact: true })).toBeVisible();
  await page.keyboard.press('Control+b');
  await page.keyboard.press('Control+j');
  await expect(left).toHaveAttribute('aria-expanded', 'true');
  await page.keyboard.press('Escape');
  await expect(page.getByRole('dialog')).toHaveCount(0);
  // The clear-confirmation overlay (role=alertdialog) is modal too.
  await page.getByRole('button', { name: 'Clear conversation' }).click();
  await expect(page.getByRole('alertdialog', { name: 'Clear conversation' })).toBeVisible();
  await page.keyboard.press('Control+b');
  await page.keyboard.press('Control+j');
  await expect(left).toHaveAttribute('aria-expanded', 'true');
  await expect(right).toHaveAttribute('aria-expanded', 'false');
  await page.getByRole('button', { name: 'Cancel' }).click();
  await fire({});
  await expect(left).toHaveAttribute('aria-expanded', 'false'); // chords work again after the overlay
  // Enter/Shift+Enter in the composer are untouched by the shortcut handler.
  await composer.fill('');
  await composer.press('Shift+Enter');
  await expect(composer).toHaveValue('\n');
});

test('rail tooltips: hoverable (WCAG 1.4.13), shown on mouse hover and on focus, Escape dismisses, gone when the rail expands', async ({ page }) => {
  await mockBase(page);
  await mockSessions(page);
  await mockTranscripts(page);
  await mockStates(page);
  await mockEvents(page, []);
  // Time is stepped, not waited for (rail-peek task 2.2): with the page clock
  // paused, a hover can never outlive the peek's 400 ms intent delay under
  // this test, and the tooltip's own 120 ms grace fires exactly where the
  // test already expected it to have settled. Every "the pointer left" move
  // steps 130 ms itself; the assertions are unchanged.
  await page.clock.install({ time: new Date('2026-11-28T12:00:00') });
  await page.goto('/');
  await page.clock.pauseAt(new Date('2026-11-28T12:00:01'));
  const leave = async () => { await page.mouse.move(600, 600); await page.clock.runFor(130); };
  const toggle = page.getByRole('button', { name: 'Toggle left sidebar' });
  await toggle.click();
  const nav = page.getByRole('navigation', { name: 'Workspace navigation' });
  const ward = nav.getByRole('button', { name: 'stock-analysis — 1 session' });
  await expect(ward).not.toHaveAttribute('title');
  const tip = page.getByRole('tooltip');
  await expect(tip).toHaveCount(0);
  await ward.hover();
  await expect(tip).toBeVisible();
  await expect(tip).toHaveText('stock-analysis — 1 session');
  await expect(ward).toHaveAttribute('aria-describedby', 'rail-tip');
  // Placed to the right of the rail, vertically centred on the control, inside the viewport.
  const [wb, tb] = await Promise.all([ward.boundingBox(), tip.boundingBox()]);
  expect(tb!.x).toBeGreaterThanOrEqual(wb!.x + wb!.width);
  expect(Math.abs(tb!.y + tb!.height / 2 - (wb!.y + wb!.height / 2))).toBeLessThan(2);
  // Hoverable: the pointer crosses the gap onto the tooltip and it stays.
  await page.mouse.move(tb!.x + tb!.width / 2, tb!.y + tb!.height / 2, { steps: 4 });
  await page.clock.runFor(130);
  await expect(tip).toBeVisible();
  await leave();
  await expect(tip).toHaveCount(0);
  // Keyboard: focusing a rail control shows its tooltip; the pointer leaving
  // never hides a focused control's tooltip; Escape dismisses it (focus stays).
  await nav.getByRole('button', { name: 'New Research' }).focus();
  await expect(tip).toHaveText('New Research');
  await expect(nav.getByRole('button', { name: 'New Research' })).toHaveAttribute('aria-describedby', 'rail-tip');
  await ward.hover();
  await leave();
  await expect(tip).toHaveText('New Research');
  await page.keyboard.press('Escape');
  await expect(tip).toHaveCount(0);
  await expect(nav.getByRole('button', { name: 'New Research' })).toBeFocused();
  await nav.getByRole('button', { name: 'Schedules', exact: true }).focus();
  await expect(tip).toHaveText('Schedules');
  await nav.getByRole('button', { name: 'Schedules', exact: true }).blur();
  await expect(tip).toHaveCount(0);
  // Touch pointers never hover: a tap-type pointerenter shows nothing.
  await ward.dispatchEvent('pointerenter', { pointerType: 'touch' });
  await expect(tip).toHaveCount(0);
  // Escape dismisses a HOVERED tooltip even when focus is outside the nav
  // (the composer): the listener is not the nav's own.
  await page.getByRole('textbox', { name: 'Message Karta' }).focus();
  await ward.hover();
  await expect(tip).toBeVisible();
  await page.keyboard.press('Escape');
  await expect(tip).toHaveCount(0);
  await expect(page.getByRole('textbox', { name: 'Message Karta' })).toBeFocused();
  // When the pointer leaves a hovered control, the FOCUSED control's tooltip
  // returns — at ITS position (not the hovered one's).
  await nav.getByRole('button', { name: 'New Research' }).focus();
  await expect(tip).toHaveText('New Research');
  const nrBox = (await nav.getByRole('button', { name: 'New Research' }).boundingBox())!;
  await leave(); // leave the dismissed ward first: a fresh hover
  await ward.hover();
  await expect(tip).toHaveText('stock-analysis — 1 session');
  await leave();
  await expect(tip).toHaveText('New Research');
  const backBox = (await tip.boundingBox())!;
  expect(Math.abs(backBox.y + backBox.height / 2 - (nrBox.y + nrBox.height / 2))).toBeLessThan(2);
  // Two different controls (hover + focus), two Escapes: the second dismisses
  // the next in line and never re-arms the first — nothing shows until the
  // pointer moves or focus changes.
  await leave();
  await ward.hover();
  await page.keyboard.press('Escape');
  await expect(tip).toHaveText('New Research');
  await page.keyboard.press('Escape');
  await expect(tip).toHaveCount(0);
  await leave();
  await ward.hover();
  await expect(tip).toHaveText('stock-analysis — 1 session'); // re-entering re-arms
  // Leaving rail mode drops the tooltip with its anchors — by the header
  // toggle, and by activating the hovered ward icon itself.
  await ward.hover();
  await expect(tip).toBeVisible();
  await toggle.click();
  await expect(tip).toHaveCount(0);
  await widthIs(page, '#left-sidebar', 260);
  await toggle.click();
  await ward.hover();
  await expect(tip).toBeVisible();
  await ward.click();
  await expect(tip).toHaveCount(0);
  await widthIs(page, '#left-sidebar', 260);
  await expect(nav.locator('.session.child')).toHaveCount(1);
  // A ward literally named like a footer row shares nothing with it: only the active control is described.
  // Routes registered later win (reverse registration order).
  await page.route('**/api/wards', (route) => route.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify({ vault_root: '/v', wards: [{ name: 'settings', archetype: 'research', lint_status: 'clean', finding_count: 0 }] }) }));
  await page.route((url) => url.pathname === '/api/sessions', (route) => {
    if (route.request().method() !== 'GET') return route.fallback();
    return route.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify({ sessions: [
      { id: 'default', type: 'chat', status: 'completed', updated_at: NOW },
      { id: 'ward-settings', type: 'research', status: 'completed', ward: 'settings', updated_at: NOW },
    ], truncated: false }) });
  });
  await page.reload();
  await page.getByRole('button', { name: 'Toggle left sidebar' }).click();
  const wardSettings = page.getByRole('navigation', { name: 'Workspace navigation' }).getByRole('button', { name: 'settings — 1 session' });
  const footerSettings = page.getByRole('navigation', { name: 'Workspace navigation' }).getByRole('button', { name: 'Settings', exact: true });
  await wardSettings.hover();
  await expect(tip).toHaveText('settings — 1 session');
  await expect(wardSettings).toHaveAttribute('aria-describedby', 'rail-tip');
  await expect(footerSettings).not.toHaveAttribute('aria-describedby');
  await leave();
  await footerSettings.focus();
  await expect(tip).toHaveText('Settings');
  await expect(footerSettings).toHaveAttribute('aria-describedby', 'rail-tip');
  await expect(wardSettings).not.toHaveAttribute('aria-describedby');
});

test('reflow and motion: 320px and a 200%-zoom-equivalent viewport have no horizontal scroll; reduced motion removes the width transition', async ({ page }) => {
  await mockBase(page);
  await mockSessions(page);
  await mockTranscripts(page);
  await mockStates(page);
  await mockEvents(page, []);
  await page.emulateMedia({ reducedMotion: 'reduce' });
  await page.goto('/');
  expect(await page.locator('.workspace').evaluate((el) => getComputedStyle(el).transitionDuration)).toBe('0s');
  await page.setViewportSize({ width: 320, height: 800 });
  await expect(page.locator('#left-sidebar')).toHaveCount(0);
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true);
  await page.getByRole('button', { name: 'Toggle left sidebar' }).click();
  await expect(page.getByRole('dialog', { name: 'Workspace navigation' })).toBeVisible();
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true);
  await page.keyboard.press('Escape');
  await page.getByRole('button', { name: 'Toggle right sidebar' }).click();
  await expect(page.getByRole('dialog', { name: 'Session context' })).toBeVisible();
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true);
  await page.keyboard.press('Escape');
  // 1440×900 at 200% ≈ a 720×450 viewport: both panels are drawers, nothing overflows.
  await page.setViewportSize({ width: 720, height: 450 });
  await expect(page.getByRole('dialog')).toHaveCount(0);
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true);
  await expect(page.getByRole('textbox', { name: 'Message Karta' })).toBeVisible();
  // Without the preference, the tracks animate (160ms) and the dragging state suspends it.
  await page.emulateMedia({ reducedMotion: 'no-preference' });
  await page.setViewportSize({ width: 1440, height: 900 });
  await expect(page.locator('.workspace')).toHaveCSS('transition-property', 'grid-template-columns');
  await expect(page.locator('.workspace')).toHaveCSS('transition-duration', '0.16s');
  const sep = leftSep(page);
  await widthIs(page, '#left-sidebar', 260);
  const box = (await sep.boundingBox())!;
  await page.mouse.move(box.x + 3, box.y + 100);
  await page.mouse.down();
  await expect(page.locator('.workspace')).toHaveClass(/dragging/);
  expect(await page.locator('.workspace').evaluate((el) => getComputedStyle(el).transitionDuration)).toBe('0s');
  await page.mouse.up();
  await expect(page.locator('.workspace')).not.toHaveClass(/dragging/);
});

test('accessibility: the separators pass axe (both themes) and are reachable by keyboard', async ({ page }) => {
  await mockBase(page);
  await mockSessions(page);
  await mockTranscripts(page);
  await mockStates(page);
  await mockEvents(page, []);
  await page.emulateMedia({ colorScheme: 'light', reducedMotion: 'reduce' });
  await page.goto('/');
  await page.getByRole('button', { name: 'Toggle right sidebar' }).click();
  for (const theme of ['light', 'dark']) {
    await page.evaluate((t) => { document.documentElement.dataset.theme = t; }, theme);
    const audit = await new AxeBuilder({ page }).withTags(['wcag2a', 'wcag2aa', 'wcag21aa']).analyze();
    expect(audit.violations).toEqual([]);
  }
  // Tab order reaches the left separator before the sidebar's controls? No — it is inside the panel, after the nav's controls.
  await page.getByRole('navigation', { name: 'Workspace navigation' }).getByRole('button', { name: 'Settings', exact: true }).focus();
  await page.keyboard.press('Tab');
  await expect(leftSep(page)).toBeFocused();
  await expect(leftSep(page)).toHaveCSS('cursor', 'col-resize');
});

// ---------------------------------------------------------------------------
// Gate G5 regressions (sol + terra findings on slice 1).
// ---------------------------------------------------------------------------

test('a drag ended by removing the separator (breakpoint crossing) never leaves the workspace dragging', async ({ page }) => {
  await mockBase(page);
  await mockSessions(page);
  await mockTranscripts(page);
  await mockStates(page);
  await mockEvents(page, []);
  await page.goto('/');
  const workspace = page.locator('.workspace');
  const sep = leftSep(page);
  const box = (await sep.boundingBox())!;
  await page.mouse.move(box.x + 3, box.y + 200);
  await page.mouse.down();
  await page.mouse.move(box.x + 53, box.y + 200, { steps: 3 });
  await expect(workspace).toHaveClass(/dragging/);
  // Below the docking width the left panel (and its separator) unmount mid-drag.
  await page.setViewportSize({ width: 375, height: 812 });
  await expect(sep).toHaveCount(0);
  await page.mouse.up();
  await expect(workspace).not.toHaveClass(/dragging/);
  expect(await workspace.evaluate((el) => getComputedStyle(el).userSelect)).toBe('auto');
  // Back wide: the panel returns expanded at its preference, the transition is live again.
  await page.setViewportSize({ width: 1440, height: 900 });
  await widthIs(page, '#left-sidebar', 310);
  expect(await workspace.evaluate((el) => getComputedStyle(el).transitionDuration)).toBe('0.16s');
  // Pointer cancel ends a drag the same way.
  const again = (await sep.boundingBox())!;
  await page.mouse.move(again.x + 3, again.y + 200);
  await page.mouse.down();
  await expect(workspace).toHaveClass(/dragging/);
  await sep.dispatchEvent('pointercancel', { pointerId: 1 });
  await expect(workspace).not.toHaveClass(/dragging/);
});

test('resize menus give a clicks-only path through the range (WCAG 2.5.7) on both docked panels; Escape closes and returns focus', async ({ page }) => {
  await mockBase(page);
  await mockSessions(page);
  await mockTranscripts(page);
  await mockStates(page);
  await mockEvents(page, []);
  await page.goto('/');
  // Left: the brand row's menu (expanded, docked only — absent in the rail and in drawers).
  const leftMenu = page.getByRole('button', { name: 'Resize left sidebar', exact: true });
  await leftMenu.click();
  const group = page.getByRole('group', { name: 'Resize left sidebar' });
  await expect(group).toBeVisible();
  await expect(leftMenu).toHaveAttribute('aria-expanded', 'true');
  await group.getByRole('button', { name: 'Narrower' }).click();
  await widthIs(page, '#left-sidebar', 244);
  await expect(leftSep(page)).toHaveAttribute('aria-valuenow', '244');
  await group.getByRole('button', { name: 'Wider' }).click();
  await group.getByRole('button', { name: 'Wider' }).click();
  await widthIs(page, '#left-sidebar', 276);
  await expect(group).toBeVisible(); // stays open for repeated clicks
  await page.keyboard.press('Escape');
  await expect(group).toHaveCount(0);
  await expect(leftMenu).toBeFocused();
  // Clicking elsewhere closes it too.
  await leftMenu.click();
  await page.getByRole('textbox', { name: 'Message Karta' }).click();
  await expect(group).toHaveCount(0);
  // Right: the header's menu, next to Close; Reset restores 320.
  await page.getByRole('button', { name: 'Toggle right sidebar' }).click();
  const rightMenu = page.getByRole('button', { name: 'Resize right context panel' });
  await rightMenu.click();
  const rgroup = page.getByRole('group', { name: 'Resize right context panel' });
  await rgroup.getByRole('button', { name: 'Wider' }).click();
  await expect(rightSep(page)).toHaveAttribute('aria-valuenow', '336');
  await rgroup.getByRole('button', { name: 'Reset width' }).click();
  await expect(rightSep(page)).toHaveAttribute('aria-valuenow', '320');
  await expect(rgroup).toHaveCount(0);
  await expect(rightMenu).toBeFocused();
  // The menus are absent where nothing can be resized: the rail, the drawers.
  await page.getByRole('button', { name: 'Toggle left sidebar' }).click();
  await expect(leftMenu).toHaveCount(0);
  await page.setViewportSize({ width: 375, height: 812 });
  await page.getByRole('button', { name: 'Toggle right sidebar' }).click();
  await expect(page.getByRole('dialog', { name: 'Session context' })).toBeVisible();
  await expect(page.getByRole('button', { name: 'Resize right context panel' })).toHaveCount(0);
  await page.keyboard.press('Escape');
});

test('every research session activation docks the right panel when wide (A → close → B re-docks); narrow activations open nothing; each research session is one EventSource', async ({ page }) => {
  await mockBase(page);
  await mockSessions(page);
  await mockTranscripts(page);
  await mockStates(page);
  await page.route((url) => url.pathname === '/api/sessions/r-cloud/events', (route) => route.fulfill({ status: 200, contentType: 'text/event-stream', body: '' }));
  await mockEvents(page, null);
  const built = await countEventSources(page);
  await page.goto('/');
  await openStock(page);
  const panel = page.getByRole('complementary', { name: 'Session context' });
  await expect(panel).toBeVisible();
  await page.getByRole('button', { name: 'Close right sidebar' }).click();
  await expect(panel).toHaveCount(0);
  // Another research session: the panel docks again (the transition table's
  // "opening a research session"), on a new connection for that session.
  await navRow(page, /Cloud Pricing/).click();
  await expect(page.getByRole('textbox', { name: 'Research question' })).toBeVisible();
  await expect(panel).toBeVisible();
  await expect.poll(built).toBe(2);
  // Closing it inside B stays closed: nothing about the layout re-opens it.
  await page.getByRole('button', { name: 'Close right sidebar' }).click();
  await expect(panel).toHaveCount(0);
  await page.setViewportSize({ width: 1441, height: 900 });
  await expect(panel).toHaveCount(0);
  // Narrow (768–1279): opening a research session opens no drawer and docks nothing later.
  await page.setViewportSize({ width: 1024, height: 800 });
  await navRow(page, /stock-analysis/).click();
  await expect(page.getByRole('dialog')).toHaveCount(0);
  await expect(panel).toHaveCount(0);
  await page.setViewportSize({ width: 1440, height: 900 });
  await expect(panel).toHaveCount(0);
  await expect.poll(built).toBe(3);
});

test('a live step the user collapsed stays collapsed after the panel remounts (the auto-open memory lives above the view)', async ({ page }) => {
  await mockBase(page);
  await mockSessions(page, true); // r-stock is running → its last turn's step is live
  await mockTranscripts(page);
  await mockStates(page);
  await mockEvents(page, []);
  await openStock(page);
  const panel = page.getByRole('complementary', { name: 'Session context' });
  const step = panel.getByRole('button', { name: /Entered ward stock-analysis/ });
  await expect(step).toHaveAttribute('aria-expanded', 'true'); // auto-opened once: it is live
  await step.click(); // the user collapses it
  await expect(step).toHaveAttribute('aria-expanded', 'false');
  await page.getByRole('button', { name: 'Close right sidebar' }).click();
  await expect(panel).toHaveCount(0);
  await page.getByRole('button', { name: 'Toggle right sidebar' }).click();
  await expect(panel.getByRole('button', { name: /Entered ward stock-analysis/ })).toHaveAttribute('aria-expanded', 'false');
});

// ---------------------------------------------------------------------------
// Gate G5 round 2 — the replay guarantees (terra) as regression tests.
// ---------------------------------------------------------------------------

const sseFrame = (kind: string, body: Record<string, unknown>) => `event: ${kind}\ndata: ${JSON.stringify({ kind, ...body })}`;

test('the timeline publishes a replay that never falls quiet within its 2 s bound, then continues live', async ({ page }) => {
  await mockBase(page);
  await mockSessions(page);
  await mockTranscripts(page);
  await mockStates(page);
  await mockEvents(page, null);
  await page.goto('/');
  // Drive the store itself (the same module instance the app loaded) with a
  // fake EventSource that lets the test deliver frames on a clock.
  const result = await page.evaluate(async () => {
    const specifier = '/src/shared/sse/timeline.svelte.ts';
    const { createTimeline } = await import(specifier);
    class FakeEventSource {
      static last: FakeEventSource | null = null;
      listeners = new Map<string, Array<(ev: { data: string; lastEventId: string }) => void>>();
      onopen: (() => void) | null = null;
      onerror: (() => void) | null = null;
      constructor(public url: string) { FakeEventSource.last = this; setTimeout(() => this.onopen?.(), 0); }
      addEventListener(kind: string, fn: (ev: { data: string; lastEventId: string }) => void) { this.listeners.set(kind, [...(this.listeners.get(kind) ?? []), fn]); }
      close() {}
      emit(kind: string, body: Record<string, unknown>) { for (const fn of this.listeners.get(kind) ?? []) fn({ data: JSON.stringify({ kind, ...body }), lastEventId: String(body.id) }); }
    }
    (window as unknown as { EventSource: unknown }).EventSource = FakeEventSource;
    const t = createTimeline();
    const started = performance.now();
    t.connect('sess');
    const out: { publishedAt: number | null } = { publishedAt: null };
    let n = 0;
    await new Promise<void>((resolve) => {
      const tick = setInterval(() => {
        FakeEventSource.last?.emit('agent_step', { id: `f${n}`, text: `frame ${n}`, timestamp: new Date().toISOString() });
        n++;
        if (out.publishedAt === null && t.events.length > 0) out.publishedAt = performance.now() - started;
        if (performance.now() - started > 2600) { clearInterval(tick); resolve(); }
      }, 100); // never quiet for 150 ms
    });
    const atPublish = out.publishedAt;
    const countAtEnd = t.events.length;
    const before = countAtEnd;
    FakeEventSource.last?.emit('agent_step', { id: 'live-after', text: 'live after the bound', timestamp: new Date().toISOString() });
    const liveAfter = t.events.length === Math.min(200, before + 1) && t.events.at(-1)?.text === 'live after the bound';
    t.close();
    return { atPublish, countAtEnd, frames: n, liveAfter };
  });
  expect(result.frames).toBeGreaterThan(20);
  expect(result.atPublish).not.toBeNull();
  expect(result.atPublish!).toBeGreaterThanOrEqual(1900); // not before the bound (never quiet)
  expect(result.atPublish!).toBeLessThan(2500); // published AT the bound
  // Every frame delivered so far is in view (well under the 200 cap), and a
  // frame delivered AFTER the bound lands as a live push.
  expect(result.countAtEnd).toBeGreaterThanOrEqual(result.frames - 2);
  expect(result.liveAfter).toBe(true);
});

test('the replay ends on the replay_done control frame; the pending quiet timer does not wipe the view; live frames follow', async ({ page }) => {
  await mockBase(page);
  await mockSessions(page);
  await mockTranscripts(page);
  await mockStates(page);
  await mockEvents(page, null);
  await page.goto('/');
  const result = await page.evaluate(async () => {
    const specifier = '/src/shared/sse/timeline.svelte.ts';
    const { createTimeline } = await import(specifier);
    class FakeEventSource {
      static last: FakeEventSource | null = null;
      listeners = new Map<string, Array<(ev: { data: string }) => void>>();
      onopen: (() => void) | null = null;
      onerror: (() => void) | null = null;
      constructor(_url: string) { FakeEventSource.last = this; setTimeout(() => this.onopen?.(), 0); }
      addEventListener(kind: string, fn: (ev: { data: string }) => void) { this.listeners.set(kind, [...(this.listeners.get(kind) ?? []), fn]); }
      close() {}
      emit(kind: string, body: Record<string, unknown>) { for (const fn of this.listeners.get(kind) ?? []) fn({ data: JSON.stringify({ kind, ...body }) }); }
    }
    (window as unknown as { EventSource: unknown }).EventSource = FakeEventSource;
    const t = createTimeline();
    t.connect('sess');
    await new Promise((r) => setTimeout(r, 20));
    const ts = new Date().toISOString();
    FakeEventSource.last?.emit('agent_step', { id: 'f0', text: 'replayed zero', timestamp: ts });
    FakeEventSource.last?.emit('agent_step', { id: 'f1', text: 'replayed one', timestamp: ts });
    const beforeBoundary = t.events.length; // still buffering (the previous view stays)
    FakeEventSource.last?.emit('replay_done', { type: 'replay_done', last_event_id: 'f1', count: 2 });
    await new Promise((r) => setTimeout(r, 30));
    const atBoundary = t.events.length; // published at once
    await new Promise((r) => setTimeout(r, 300)); // past the 150 ms quiet timer the last frame scheduled
    const afterTheOrphanWouldHaveFired = t.events.length;
    FakeEventSource.last?.emit('agent_step', { id: 'live-1', text: 'live after the boundary', timestamp: ts });
    await new Promise((r) => setTimeout(r, 30));
    const live = { count: t.events.length, last: t.events.at(-1)?.text, replayed: t.events.at(-1)?.replayed };
    t.close();
    return { beforeBoundary, atBoundary, afterTheOrphanWouldHaveFired, live };
  });
  expect(result.beforeBoundary).toBe(0);
  expect(result.atBoundary).toBe(2);
  expect(result.afterTheOrphanWouldHaveFired).toBe(2); // not wiped
  expect(result.live.count).toBe(3);
  expect(result.live.last).toBe('live after the boundary');
  expect(result.live.replayed).toBe(false);
});
