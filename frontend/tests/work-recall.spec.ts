import { test, expect, type Page } from './helpers';

// "Memories returned by recall" in the Work tab (memory-browse): a
// memory_recall call's outcome renders as the records it returned —
// content, score, lanes — per call; an empty page says so; a malformed or
// failed outcome keeps the raw text. The tab proves what the call
// returned, never what the model used. Route-mocked daemon.

const NOW = '2026-11-30T12:00:00Z';
const SID = 'r-recall';
const ROOT = 'exec-root-recall';
const call = (id: string, name: string, args: unknown) => ({ id, function: { name, arguments: JSON.stringify(args) } });
const hit = (id: string, content: string, score: number, lanes: string[]) => ({ record: { id, kind: 'fact', subject: 'user', content, confidence: 0.9, status: 'active', provenance: { source: 'distiller', session_id: 's9' }, mention_count: 1, created_at: NOW, updated_at: NOW }, score, lanes });

const PAGE = JSON.stringify({ items: [hit('mem_a', 'Uses pnpm as the package manager', 0.42, ['keyword', 'vector']), hit('mem_b', 'Prefers concise answers', 0.3, ['keyword'])] });
const TRANSCRIPT = [
  { id: 'u1', seq: 1, role: 'user', agent: 'root', execution_id: ROOT, content: 'What do I use for packages?', created_at: NOW },
  // three calls in one intent row: a page, an empty page, a malformed body
  { id: 'a1', seq: 2, role: 'assistant', agent: 'root', execution_id: ROOT, content: 'Checking memory.', tool_calls: JSON.stringify([call('c1', 'memory_recall', { query: 'package manager' }), call('c2', 'memory_recall', { query: 'nothing' }), call('c3', 'memory_recall', { query: 'broken' })]), created_at: NOW },
  { id: 't1', seq: 3, role: 'tool', agent: 'root', execution_id: ROOT, tool_name: 'memory_recall', tool_call_id: 'c1', content: PAGE, created_at: NOW },
  { id: 't2', seq: 4, role: 'tool', agent: 'root', execution_id: ROOT, tool_name: 'memory_recall', tool_call_id: 'c2', content: JSON.stringify({ items: [] }), created_at: NOW },
  { id: 't3', seq: 5, role: 'tool', agent: 'root', execution_id: ROOT, tool_name: 'memory_recall', tool_call_id: 'c3', content: 'error: alaya unavailable', created_at: NOW },
  { id: 'a2', seq: 6, role: 'assistant', agent: 'root', execution_id: ROOT, content: 'You use pnpm.', created_at: NOW },
];

export async function mockDaemon(page: Page) {
  await page.route((url) => url.pathname.startsWith('/api/'), (route) => route.abort('failed'));
  await page.route('**/api/models', (route) => route.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify({ models: [{ provider: 'zai', id: 'glm-5.3' }], refreshed_at: { zai: NOW } }) }));
  await page.route('**/api/chat/default-model', (route) => route.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify({ model: 'zai/glm-5.3' }) }));
  await page.route('**/api/sessions?limit=100', (route) => route.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify({ sessions: [
    { id: 'default', type: 'chat', status: 'completed', updated_at: NOW },
    { id: SID, type: 'research', status: 'completed', title: 'Recall run', updated_at: NOW },
  ], truncated: false }) }));
  await page.route('**/api/wards', (route) => route.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify({ wards: [] }) }));
  await page.route((url) => url.pathname === '/api/chat/messages', (route) => {
    if (route.request().method() !== 'GET') return route.fallback();
    const u = new URL(route.request().url());
    const sid = u.searchParams.get('session_id') ?? 'default';
    const after = Number(u.searchParams.get('after_seq') ?? '0');
    const rows = sid === SID ? TRANSCRIPT.filter((m) => m.seq > after) : [];
    return route.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify({ messages: rows, next_cursor: rows.length ? rows[rows.length - 1].seq : after, truncated: false }) });
  });
  await page.route((url) => /^\/api\/sessions\/[^/]+\/state$/.test(url.pathname), (route) => {
    const sid = new URL(route.request().url()).pathname.split('/')[3];
    return route.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify({ session: { id: sid, type: sid === 'default' ? 'chat' : 'research', status: 'completed', updated_at: NOW } }) });
  });
}

test('a recall step shows the memories each call returned — a page, an empty page, and a failure kept raw', async ({ page }) => {
  await mockDaemon(page);
  await page.goto('/');
  await page.getByRole('button', { name: /Recall run/ }).click();
  const work = page.getByRole('tabpanel', { name: 'Work' });
  const step = work.locator('.step').first();
  await step.locator('button.step-row').first().click(); // expand: the calls list and the outcomes
  const outcomes = work.locator('.recall-outcome'); // a labelled div (generic role) — located by class; its aria-label names it for AT
  await expect(outcomes).toHaveCount(2); // the two successful calls, matched by call id; the failure keeps its raw text
  await expect(outcomes.nth(0)).toContainText('2 memories returned by recall');
  await expect(outcomes.nth(0)).toContainText('Uses pnpm as the package manager');
  await expect(outcomes.nth(0)).toContainText('score 0.42');
  await expect(outcomes.nth(0)).toContainText('keyword, vector');
  await expect(outcomes.nth(1)).toContainText('no memories matched');
  // the failed outcome is not a returned page: the raw error text stays
  await expect(step).toContainText('error: alaya unavailable');
  await expect(step).not.toContainText('"items"'); // the valid page is rendered, not dumped as JSON
});
