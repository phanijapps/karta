import { test, expect } from './helpers';

// The Semantic recall card reads the daemon's health on every open and,
// while open and not yet on, every few seconds — never once per page. The
// producer initialises after the server starts listening, so a card that
// cached its first reading showed "off" for the life of the page (15's
// operator saw exactly that after the daemon was already fixed).
test('the semantic recall card follows the producer, not its first reading', async ({ page }) => {
  let producer = 'off';
  let reason = 'init_failed';
  let reads = 0;
  await page.route((url) => url.pathname === '/healthz', (route) => {
    reads++;
    return route.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify({ status: 'ok', service: 'zbotd', memory: { embeddings: { producer, reason, model: producer === 'on' ? 'BAAI/bge-small-en-v1.5' : '', pending: 0 } } }) });
  });
  await page.route((url) => url.pathname.startsWith('/api/') && !url.pathname.endsWith('/healthz'), (route) => route.fulfill({ status: 200, contentType: 'application/json', body: '{}' }));
  await page.goto('/');
  await page.getByRole('button', { name: 'Settings', exact: true }).click();
  await page.getByRole('button', { name: /^Advanced/ }).click();
  const card = page.locator('.capability-card, article, section, div').filter({ hasText: 'Semantic recall' }).first();
  await expect(page.getByText('Semantic recall')).toBeVisible();
  await page.getByText('Semantic recall').click(); // expand the card: its rows show the producer
  await expect(page.getByText('Producer').locator('..')).toContainText('off');

  // The producer turns on while the card is open: the card follows.
  producer = 'on';
  reason = '';
  await expect(page.getByText('Producer').locator('..')).toContainText('on', { timeout: 12_000 });
  await expect(page.getByText('BAAI/bge-small-en-v1.5').first()).toBeVisible();
  expect(reads).toBeGreaterThan(1);

  // Close and reopen Settings: a fresh read, not the cached one.
  producer = 'off';
  reason = 'cold_cache';
  const before = reads;
  await page.getByRole('button', { name: /Back to workspace/ }).click();
  await page.getByRole('button', { name: 'Settings', exact: true }).click();
  await page.getByRole('button', { name: /^Advanced/ }).click();
  await page.getByText('Semantic recall').click();
  await expect(page.getByText('Producer').locator('..')).not.toContainText('on', { timeout: 10_000 });
  await expect(page.getByText('the embedding model is not fetched yet')).toBeVisible({ timeout: 10_000 });
  expect(reads).toBeGreaterThan(before);
});
