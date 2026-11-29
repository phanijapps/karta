import { expect, test } from '@playwright/test';

// The Knowledge types card (Settings → Advanced) over the contract
// surface (knowledge-ontology D-O10; @scenario:knowledge.types for the
// web client): the registry by kind and status with definitions; accept
// with confirmation; a typed refusal (a protected root) shown with its
// reason, never swallowed.
const type = (over: Record<string, unknown>) => ({
  id: 'entity:tool',
  kind: 'entity',
  key: 'tool',
  name: 'tool',
  definition: 'Software or an instrument used to do work.',
  aliases: [],
  parent_key: '',
  status: 'accepted',
  origin: 'seed',
  support: 0,
  usage: 3,
  revision: 1,
  created_at: '2026-11-29T00:00:00Z',
  updated_at: '2026-11-29T00:00:00Z',
  ...over,
});

async function openCard(page: import('@playwright/test').Page, types: unknown[], patch?: (status: number, body: unknown) => void) {
  await page.route((url) => url.pathname === '/api/knowledge/types' && !url.searchParams.has('cursor'), (route) =>
    route.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify({ items: types }) })
  );
  await page.route((url) => url.pathname.startsWith('/api/knowledge/types/'), (route) => {
    if (route.request().method() === 'PATCH' && patch) {
      patch(409, { code: 'protected_root', message: 'a seed root cannot be retired' });
      return route.fulfill({ status: 409, contentType: 'application/json', body: JSON.stringify({ code: 'protected_root', message: 'a seed root cannot be retired' }) });
    }
    return route.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify({ type: type({}), proposals: [] }) });
  });
  await page.goto('/');
  await page.getByRole('button', { name: 'Settings', exact: true }).click();
  const dialog = page.getByRole('dialog', { name: 'Settings', exact: true });
  await dialog.getByRole('button', { name: 'Advanced', exact: true }).click();
  await dialog.getByRole('button', { name: /Knowledge types/ }).click();
  return dialog.getByRole('button', { name: /Knowledge types/ }).locator('..');
}

test('@scenario:knowledge.types the registry with its definitions, and a pending type accepted with confirmation', async ({ page }) => {
  const card = await openCard(page, [
    type({}),
    type({ id: 'entity:editor', key: 'editor', name: 'editor', definition: 'A text editor.', parent_key: 'tool', status: 'proposed', origin: 'proposal', support: 2, usage: 0 }),
  ]);
  await expect(card.getByText('Software or an instrument used to do work.')).toBeVisible();
  await expect(card.getByText('A text editor.')).toBeVisible();
  await expect(card.getByText('a kind of tool')).toBeVisible();
  await expect(card.getByRole('button', { name: 'Retire' })).toHaveCount(0); // a seed root is never offered retirement
  await card.getByRole('button', { name: 'Accept', exact: true }).click();
  await expect(card.getByRole('dialog', { name: 'Confirm the decision' })).toBeVisible();
  await card.getByRole('button', { name: 'Confirm' }).click();
  await expect(card.getByRole('status').filter({ hasText: 'Accepted editor.' })).toBeVisible();
});

test('@scenario:knowledge.types a refused decision explains itself', async ({ page }) => {
  const card = await openCard(page, [type({}), type({ id: 'entity:editor', key: 'editor', name: 'editor', definition: 'A text editor.', parent_key: 'tool', status: 'accepted', origin: 'user', support: 3, usage: 1, revision: 4 })], () => {});
  await expect(card.getByRole('button', { name: 'Retire', exact: true })).toBeVisible();
  await card.getByRole('button', { name: 'Retire', exact: true }).click();
  await expect(card.getByRole('dialog', { name: 'Confirm the decision' })).toContainText('Retire editor?');
  await card.getByRole('button', { name: 'Confirm', exact: true }).click();
  await expect(card.getByRole('alert')).toContainText('a seed root cannot be retired');
});
