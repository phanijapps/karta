import { test, expect, type Page } from './helpers';

const stamp = '2026-12-14T12:00:00Z';
const personal = {
  id: 'personal', type: 'research', agent: 'personal-wiki', title: 'Personal Wiki',
  status: 'created', created_at: stamp, updated_at: stamp, is_warden: false,
};
const other = { ...personal, id: 'other', agent: undefined, title: 'Other chat' };

async function fixture(page: Page) {
  const runtime = { id: undefined as string | undefined, status: '', staleRoster: false, unavailable: false };
  await page.route((url) => url.pathname.startsWith('/api/'), (route) => route.fulfill({ status: 404, json: {} }));
  await page.route('**/api/agents', (route) => route.fulfill({
    json: { agents: [{ name: 'personal-wiki', display_name: 'Personal Wiki', type: 'ward', ward: 'notes' }] },
  }));
  await page.route((url) => url.pathname === '/api/sessions', (route) => route.fulfill({
    json: { sessions: [{ ...personal, run: runtime.staleRoster ? 'running' : undefined }, other], truncated: false },
  }));
  await page.route((url) => url.pathname === '/api/chat/messages', (route) => {
    if (route.request().method() === 'POST') return route.fallback();
    return route.fulfill({ json: { messages: [], next_cursor: 0, truncated: false } });
  });
  await page.route('**/api/sessions/*/state', (route) => {
    const selected = route.request().url().endsWith('/personal/state') ? personal : other;
    if (selected === personal && runtime.unavailable) return route.abort();
    return route.fulfill({ json: {
      session: selected,
      cancellable_run_id: selected === personal ? runtime.id : undefined,
      executions: selected === personal && runtime.status ? [{
        id: 'exec-root-personal', role: 'root', agent: personal.agent, status: runtime.status,
        tokens_in: 0, tokens_out: 0, started_at: stamp,
      }] : [],
    } });
  });
  return runtime;
}

test('a legacy running row cannot show Stop in a fresh agent chat', async ({ page }) => {
  const runtime = await fixture(page);
  runtime.staleRoster = true;
  runtime.status = 'running';
  await page.goto('/research/personal');
  await expect(page.locator('#composer-input')).toBeVisible();
  await expect(page.getByRole('button', { name: 'Stop run', exact: true })).toHaveCount(0);
  await expect(page.locator('.composer-run-border')).toHaveCount(0);
  await expect(page.getByRole('button', { name: 'Send message' })).toBeVisible();
});

test('Stop follows engine admission and termination while the submit response is still pending', async ({ page }) => {
  const runtime = await fixture(page);
  let releaseSend!: () => void;
  const response = new Promise<void>((resolve) => { releaseSend = resolve; });
  let sent = false;
  await page.route((url) => url.pathname === '/api/chat/messages', async (route) => {
    if (route.request().method() !== 'POST') return route.fallback();
    sent = true;
    await response;
    return route.fulfill({ json: { messages: [], end_cursor: 0 } });
  });
  await page.goto('/research/personal');
  await page.locator('#composer-input').fill('Organize the notes');
  await page.getByRole('button', { name: 'Send message' }).click();
  await expect.poll(() => sent).toBe(true);
  const stop = page.getByRole('button', { name: 'Stop run', exact: true });
  const ray = page.locator('.composer-run-ray');
  await expect(ray).toBeVisible();
  const originalLap = await ray.elementHandle();
  await expect(stop).toHaveCount(0);
  runtime.id = 'first';
  runtime.status = 'running';
  await expect(stop).toBeEnabled();
  expect(await originalLap?.evaluate((node) => node.isConnected)).toBe(true);
  await page.getByRole('button', { name: 'Pause composer animation' }).focus();
  runtime.id = undefined;
  runtime.status = 'interrupted';
  await expect(stop).toHaveCount(0);
  await expect(page.locator('.composer-run-border')).toHaveCount(0);
  await expect(page.locator('#composer-input')).toBeFocused();
  await expect(page.getByRole('button', { name: 'Send message' })).toBeDisabled();
  releaseSend();
});

test('an external start keeps moving, supports pause, and reopens with a static border', async ({ page }) => {
  const runtime = await fixture(page);
  const firstSnapshot = page.waitForResponse('**/api/sessions/personal/state');
  await page.goto('/research/personal');
  await firstSnapshot;
  await expect(page.locator('#composer-input')).toBeVisible();
  runtime.id = 'scheduled';
  runtime.status = 'running';
  const border = page.locator('.composer-run-border');
  const ray = page.locator('.composer-run-ray');
  await expect(ray).toBeVisible();
  await expect(ray).toHaveCSS('animation-duration', '4.6s');
  await expect(ray).toHaveCSS('animation-iteration-count', 'infinite');
  await expect(border).toHaveCSS('pointer-events', 'none');
  await expect.poll(() => ray.evaluate((node) => node.getAnimations()[0]?.effect?.getComputedTiming().currentIteration),
    { timeout: 7_000 }).toBeGreaterThanOrEqual(1);
  await page.getByRole('button', { name: 'Pause composer animation' }).press('Space');
  await expect(ray).toHaveCSS('animation-play-state', 'paused');
  await expect(ray).toBeHidden();
  await expect(border).toBeVisible();
  await page.getByRole('button', { name: 'Resume composer animation' }).press('Space');
  await expect(ray).toHaveCSS('animation-play-state', 'running');
  await expect(ray).toBeVisible();
  await page.goto('/research/other');
  await expect(border).toHaveCount(0);
  await page.goto('/research/personal');
  await expect(border).toBeVisible();
  await expect(ray).toHaveCount(0);
});

test('reduced motion keeps a static border when a run starts', async ({ page }) => {
  const runtime = await fixture(page);
  await page.emulateMedia({ reducedMotion: 'reduce' });
  const firstSnapshot = page.waitForResponse('**/api/sessions/personal/state');
  await page.goto('/research/personal');
  await firstSnapshot;
  await expect(page.locator('#composer-input')).toBeVisible();
  runtime.id = 'reduced';
  runtime.status = 'running';
  await expect(page.locator('.composer-run-border')).toBeVisible();
  await expect(page.locator('.composer-run-ray')).toBeHidden();
  await expect(page.getByRole('button', { name: 'Pause composer animation' })).toHaveCount(0);
  await page.emulateMedia({ reducedMotion: 'no-preference' });
  await expect(page.locator('.composer-run-ray')).toHaveCount(0);
  runtime.id = 'next-attempt';
  const pause = page.getByRole('button', { name: 'Pause composer animation' });
  await pause.focus();
  await page.emulateMedia({ reducedMotion: 'reduce' });
  await expect(pause).toHaveCount(0);
  await expect(page.locator('#composer-input')).toBeFocused();
});

test('steering and reconnecting to the same active run leave the border static', async ({ page }) => {
  const runtime = await fixture(page);
  runtime.id = 'already-active';
  runtime.status = 'running';
  runtime.staleRoster = true;
  let steered = 0;
  await page.route('**/api/sessions/personal/steer', (route) => {
    steered++;
    return route.fulfill({ json: { queued: true } });
  });
  await page.goto('/research/personal');
  const border = page.locator('.composer-run-border');
  const ray = page.locator('.composer-run-ray');
  await expect(border).toBeVisible();
  await expect(ray).toHaveCount(0);
  await page.locator('#composer-input').fill('Include the newest notes');
  await page.getByRole('button', { name: 'Send message' }).click();
  await expect.poll(() => steered).toBe(1);
  await expect(ray).toHaveCount(0);
  runtime.unavailable = true;
  await page.evaluate(() => window.dispatchEvent(new Event('offline')));
  await expect(border).toHaveCount(0);
  runtime.unavailable = false;
  await page.evaluate(() => window.dispatchEvent(new Event('online')));
  await expect(border).toBeVisible();
  await expect(ray).toHaveCount(0);
});

test('guarded Stop avoids duplicate requests and waits for fresh state after disconnect', async ({ page }) => {
  const runtime = await fixture(page);
  runtime.id = 'first';
  runtime.status = 'running';
  const attempts: string[] = [];
  await page.route((url) => url.pathname.endsWith('/cancel'), (route) => {
    attempts.push(new URL(route.request().url()).searchParams.get('run_id') ?? '');
    runtime.unavailable = true;
    return route.abort();
  });
  await page.goto('/research/personal');
  const stop = page.getByRole('button', { name: 'Stop run', exact: true });
  await expect(stop).toBeEnabled();
  await stop.click();
  await expect(stop).toHaveCount(0);
  expect(attempts).toEqual(['first']);
  runtime.unavailable = false;
  await expect(stop).toBeEnabled();
  await page.goto('/research/other');
  await expect(page.locator('#composer-input')).toBeVisible();
  await expect(stop).toHaveCount(0);
  expect(attempts).toEqual(['first']);
});

test('a newer attempt can be stopped while the previous response is delayed', async ({ page }) => {
  const runtime = await fixture(page);
  runtime.id = 'first';
  runtime.status = 'running';
  const attempts: (string | null)[] = [];
  let releaseFirst!: () => void;
  const firstResponse = new Promise<void>((resolve) => { releaseFirst = resolve; });
  await page.route((url) => url.pathname.endsWith('/cancel'), async (route) => {
    const id = new URL(route.request().url()).searchParams.get('run_id');
    attempts.push(id);
    if (id === 'first') {
      await firstResponse;
      return route.fulfill({ status: 409, json: {} });
    }
    runtime.id = undefined;
    return route.fulfill({ status: 200, json: {} });
  });
  await page.goto('/research/personal');
  const stop = page.getByRole('button', { name: 'Stop run', exact: true });
  try {
    await stop.click();
    await expect(page.getByRole('button', { name: 'Stopping run' })).toBeDisabled();
    await expect.poll(() => attempts).toEqual(['first']);
    runtime.id = 'second';
    await expect(stop).toBeEnabled();
    await stop.click();
    await expect.poll(() => attempts).toEqual(['first', 'second']);
    runtime.status = 'cancelled';
    await expect(stop).toHaveCount(0);
    await expect(page.getByRole('button', { name: 'Stopping run' })).toHaveCount(0);
  } finally {
    releaseFirst();
  }
});
