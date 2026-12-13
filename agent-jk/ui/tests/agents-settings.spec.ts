import AxeBuilder from '@axe-core/playwright';
import { test, expect, type Page } from './helpers';

// Settings → Agents is a summary that points at the Agents Hub (/agents);
// the hub itself carries the CRUD. The section lists the roster honestly:
// workspace pills, no delegation-depth metadata (einohand ignores per-agent
// depth — only runtime-enforced fields are shown).

async function mockChat(page: Page, messages: unknown[] = []) {
  await page.route((url) => url.pathname === '/api/chat/messages', (route) => {
    if (route.request().method() === 'GET') {
      return route.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify({ messages, next_cursor: 0, truncated: false }) });
    }
    return route.fallback();
  });
}

test('settings agents section summarises the roster and opens the hub', async ({ page }) => {
  await mockChat(page);
  await page.route('**/api/agents', (route) =>
    route.fulfill({
      status: 200,
      contentType: 'application/json',
      body: JSON.stringify({
        agents: [
          { name: 'researcher', display_name: 'Research Agent', description: 'Gathers evidence.', model: 'zai/glm-5.3', tools: ['clock_now'], ward: 'markets', max_depth: 0 },
          { name: 'coder', description: 'Writes Go.', folder: '/work/app', max_depth: 0 },
        ],
      }),
    }),
  );
  await page.goto('/');
  await page.getByRole('button', { name: 'Settings', exact: true }).click();
  const settings = page.getByRole('dialog', { name: 'Settings' });
  await settings.getByRole('button', { name: 'Agents', exact: true }).click();
  const list = settings.getByLabel('Configured agents');
  await expect(list).toBeVisible();
  await expect(list).toContainText('Research Agent');
  await expect(list).toContainText('Gathers evidence.');
  await expect(list).toContainText('$researcher');
  await expect(list).toContainText('ward:markets');
  await expect(list).toContainText('folder:/work/app');
  // The hub is one click away, and it leaves Settings for /agents.
  await settings.getByRole('button', { name: 'Open Agents Hub' }).click();
  await expect(page).toHaveURL(/\/agents$/);
  await expect(page.getByRole('heading', { name: 'Agents', exact: true })).toBeVisible();
  await expect(page.getByRole('button', { name: 'Chat', exact: true })).toHaveCount(2);
  await expect(page.getByRole('button', { name: 'Configure', exact: true })).toHaveCount(2);
});

test('agents empty state points at the directory', async ({ page }) => {
  await mockChat(page);
  await page.route('**/api/agents', (route) =>
    route.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify({ agents: [] }) }),
  );
  await page.goto('/');
  await page.getByRole('button', { name: 'Settings', exact: true }).click();
  const settings = page.getByRole('dialog', { name: 'Settings' });
  await settings.getByRole('button', { name: 'Agents', exact: true }).click();
  await expect(settings.getByText('No agents configured under ~/.zbot/agents/*.yaml.')).toBeVisible();
});

test('the Agents hub creates an agent and it appears in the sidebar roster immediately', async ({ page }) => {
  await mockChat(page);
  let created: { name?: string; folder?: string; tools?: string[] } | null = null;
  await page.route('**/api/agents', (route) => {
    if (route.request().method() === 'POST') {
      created = route.request().postDataJSON();
      return route.fulfill({ status: 201, contentType: 'application/json', body: JSON.stringify({ ...created, system_prompt: 'Write Go.', skills: true, memory_recall: true, memory_recall_limit: 8 }) });
    }
    return route.fulfill({
      status: 200,
      contentType: 'application/json',
      body: JSON.stringify({ agents: created ? [{ name: created.name, folder: created.folder }] : [], load_errors: [] }),
    });
  });
  await page.goto('/agents');
  // The header's New agent (the empty state's is the same action).
  await page.getByRole('button', { name: 'New agent' }).first().click();
  await page.getByRole('textbox', { name: /Name \(required\)/ }).fill('coder');
  await page.getByLabel('Local folder').check();
  await page.getByRole('textbox', { name: /Folder path/ }).fill('/tmp/repo');
  await page.getByRole('group', { name: 'Tools' }).getByLabel('None').check();
  await page.getByRole('textbox', { name: /System prompt/ }).fill('Write Go.');
  // A numeric field (Svelte 5 coerces type=number to number|null — the P0 crash path).
  await page.getByRole('spinbutton', { name: /Max steps/ }).fill('24');
  await page.getByRole('button', { name: 'Create agent' }).click();
  await expect(page.getByText('$coder', { exact: true }).first()).toBeVisible();
  expect(created).toMatchObject({ name: 'coder', folder: '/tmp/repo', tools: [], max_steps: 24 });
  // The hub — cards, badges, action buttons and their target sizes — passes axe.
  expect((await new AxeBuilder({ page }).withTags(['wcag2a', 'wcag2aa', 'wcag21aa', 'wcag22aa']).analyze()).violations).toEqual([]);
  const undersized = await page.locator('button:visible:not(:disabled)').evaluateAll((els) => els.filter((el) => { const r = el.getBoundingClientRect(); return r.width < 24 || r.height < 24; }).map((el) => el.getAttribute('aria-label') ?? el.textContent));
  expect(undersized).toEqual([]);
  // The sidebar roster (expanded) shows the new agent too.
  const nav = page.getByRole('navigation', { name: 'Workspace navigation' });
  await expect(nav.getByRole('button', { name: /Start chat with \$coder/ })).toBeVisible();
});

test('the Agents hub deletes an agent after confirmation', async ({ page }) => {
  await mockChat(page);
  let deleted = false;
  await page.route('**/api/agents', (route) => {
    if (route.request().method() === 'GET') {
      return route.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify({ agents: deleted ? [] : [{ name: 'gone', description: 'Soon gone.' }], load_errors: [] }) });
    }
    return route.fallback();
  });
  await page.route('**/api/agents/gone', (route) => {
    if (route.request().method() === 'DELETE') {
      deleted = true;
      return route.fulfill({ status: 204, body: '' });
    }
    return route.fallback();
  });
  await page.goto('/agents');
  await page.getByRole('button', { name: 'Delete', exact: true }).click();
  const dialog = page.getByRole('alertdialog');
  await expect(dialog).toContainText('Delete $gone?');
  // The destructive action stays readable on hover (the generic button:hover
  // rule once repainted its fill under the on-danger label): axe measures it.
  await page.getByRole('alertdialog').getByRole('button', { name: 'Delete agent' }).hover();
  await page.waitForTimeout(200);
  expect((await new AxeBuilder({ page }).withTags(['wcag2a', 'wcag2aa', 'wcag21aa']).analyze()).violations).toEqual([]);
  await dialog.getByRole('button', { name: 'Delete agent' }).click();
  await expect(dialog).toHaveCount(0);
  await expect(page.getByText('No agents yet')).toBeVisible();
  // Focus lands on a surviving control after the row unmounts, never on <body>.
  await expect(page.getByRole('button', { name: 'New agent' }).first()).toBeFocused();
});
