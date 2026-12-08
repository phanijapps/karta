import { test, expect, type Page } from './helpers';

// The transcript trusts the daemon's cursor and enforces it: a sync that
// re-serves rows at or below the cursor (a replay, a proxy, a mock) must
// not duplicate a turn. Before 17 a re-served user row doubled the turn
// and the transcript's keyed each collided (`each_key_duplicate` — Vite 8
// forwards that error to the dev server's terminal, Vite 6 did not; the
// page-error guard now fails it either way). In the suite the duplicate
// was a race (the re-sync had to land after the first load); here the
// re-sync is the one a send always triggers — the reconcile after the
// exchange — against a server that answers every cursor with everything.

const NOW = '2026-12-07T10:00:00Z';
const before = [
  { id: 'u1', seq: 1, role: 'user', content: 'AMD vs NVIDIA?', created_at: NOW },
  { id: 'a1', seq: 2, role: 'assistant', content: 'Pulling the filings first.', created_at: NOW },
];
const after = [
  ...before,
  { id: 'u2', seq: 3, role: 'user', content: 'and the margins?', created_at: NOW },
  { id: 'a2', seq: 4, role: 'assistant', content: 'Thin, and thinning.', created_at: NOW },
];

async function mockDaemon(page: Page) {
  // Registered first: Playwright runs the last matching route, so the
  // specific routes below must come after this catch-all.
  await page.route((url) => url.pathname.startsWith('/api/'), (route) => route.fulfill({ status: 200, contentType: 'application/json', body: '{}' }));
  await page.route('**/api/models', (route) => route.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify({ models: [{ provider: 'ollama', id: 'glm-5.3:cloud' }], refreshed_at: NOW }) }));
  const syncs: { after: string; served: number }[] = [];
  let sent = false;
  // The misbehaving server: before the send the first two rows; after it,
  // ALL four rows for every sync — whatever after_seq asked for.
  await page.route((url) => url.pathname === '/api/chat/messages', (route) => {
    const afterSeq = new URL(route.request().url()).searchParams.get('after_seq') ?? '';
    const rows = sent ? after : before;
    syncs.push({ after: afterSeq, served: rows.length });
    return route.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify({ messages: rows, next_cursor: rows[rows.length - 1].seq, truncated: false }) });
  });
  await page.route('**/api/chat/send', (route) => {
    sent = true;
    const events = [
      'event: chat_delta\ndata: {"kind":"content","text":"Thin, and thinning."}',
      'event: chat_exchange\ndata: ' + JSON.stringify({ messages: after, end_cursor: 4, error: null }),
    ];
    return route.fulfill({ status: 200, contentType: 'text/event-stream', body: events.join('\n\n') + '\n\n' });
  });
  return { syncs };
}

test('a sync that re-serves rows at or below the cursor does not duplicate a turn', async ({ page }) => {
  const { syncs } = await mockDaemon(page);
  await page.goto('/');
  const yours = page.getByRole('article', { name: 'Your message' });
  await expect(yours).toHaveCount(1); // the first load: one turn, the cursor at 2
  await expect(page.getByText('AMD vs NVIDIA?')).toHaveCount(1);

  // A send: the exchange lands, then the reconcile syncs from the cursor —
  // and the server answers with everything it has.
  const box = page.getByRole('textbox', { name: 'Message Karta' });
  await box.fill('and the margins?');
  await box.press('Enter');
  await expect(page.getByText('Thin, and thinning.')).toHaveCount(1, { timeout: 10000 }); // the reply landed
  await expect.poll(() => syncs.filter((s) => s.after === '2' && s.served === 4).length).toBeGreaterThan(0);
  await page.waitForTimeout(400); // the append, the render

  await expect(yours).toHaveCount(2); // the old turn and the new one — not the old one twice
  await expect(page.getByText('AMD vs NVIDIA?')).toHaveCount(1);
  await expect(page.getByRole('article', { name: /Assistant/ })).toHaveCount(2);
  await expect(page.getByText('Pulling the filings first.')).toHaveCount(1);
});
