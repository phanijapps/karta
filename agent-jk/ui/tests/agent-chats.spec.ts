import AxeBuilder from '@axe-core/playwright';
import { test, expect, type Page } from './helpers';

// Quick Chat's `$<agent>` composer autocomplete (43): an ARIA combobox over
// the roster; the dedicated Agent Chat launches from the sidebar roster and
// dispatches under the agent's name.

const AGENTS = [
  { name: 'coder', display_name: 'Go Coder', description: 'Writes Go.', folder: '/work/app', max_depth: 0 },
  { name: 'researcher', description: 'Researches markets.', ward: 'markets', max_depth: 0 },
];

async function mockChat(page: Page) {
  await page.route('**/api/agents', (route) =>
    route.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify({ agents: AGENTS, load_errors: [] }) }),
  );
  await page.route((url) => url.pathname === '/api/chat/messages', (route) => {
    if (route.request().method() === 'GET') {
      return route.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify({ messages: [], next_cursor: 0, truncated: false }) });
    }
    return route.fallback();
  });
}

test('typing $ opens the agent autocomplete; arrows, Enter and Escape behave; the choice dispatches under the agent', async ({ page }) => {
  await mockChat(page);
  let sent: { text?: string; model?: string } | null = null;
  await page.route((url) => url.pathname === '/api/chat/send', (route) => {
    sent = route.request().postDataJSON();
    return route.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify({ messages: [], end_cursor: 0 }) });
  });
  await page.goto('/');
  // The popover lists nothing until the roster has loaded: wait for the
  // sidebar roster (the same store) to render the agents, then type.
  const nav = page.getByRole('navigation', { name: 'Workspace navigation' });
  await expect(nav.getByRole('button', { name: 'Start chat with $coder' })).toBeVisible();
  // Located by id: the field is role=textbox normally and role=combobox
  // while the picker is open (the ARIA pattern) — a role locator would lose
  // it the moment the listbox appears.
  const composer = page.locator('#composer-input');
  await expect(composer).toHaveAttribute('aria-label', 'Message Karta');
  await composer.fill('$');
  const list = page.getByRole('listbox', { name: 'Agent commands' });
  await expect(list).toBeVisible();
  await expect(composer).toHaveAttribute('role', 'combobox');
  await expect(composer).toHaveAttribute('aria-expanded', 'true');
  await expect(composer).toHaveAttribute('aria-controls', 'dollar-listbox');
  // The open picker and its combobox pass axe (the reviewer's gap: the
  // popover state was never audited).
  expect((await new AxeBuilder({ page }).withTags(['wcag2a', 'wcag2aa', 'wcag21aa', 'wcag22aa']).analyze()).violations).toEqual([]);
  await expect(list.getByRole('option')).toHaveCount(2);
  // Narrowing filters by name.
  await composer.fill('$res');
  await expect(list.getByRole('option')).toHaveCount(1);
  await expect(list).toContainText('$researcher');
  await expect(list).toContainText('ward:markets');
  // Escape dismisses without clearing the draft.
  await page.keyboard.press('Escape');
  await expect(list).toHaveCount(0);
  await expect(composer).not.toHaveAttribute('role', 'combobox');
  await expect(composer).toHaveValue('$res');
  // Arrow keys move the selection; Enter inserts `$<name> ` and keeps focus.
  await composer.fill('$');
  await expect(list).toBeVisible();
  await page.keyboard.press('ArrowDown');
  await expect(list.getByRole('option', { name: /\$researcher/ })).toHaveAttribute('aria-selected', 'true');
  await page.keyboard.press('ArrowUp');
  await expect(list.getByRole('option', { name: /\$coder/ })).toHaveAttribute('aria-selected', 'true');
  await page.keyboard.press('Enter');
  await expect(composer).toBeFocused();
  await expect(composer).toHaveValue('$coder ');
  await expect(list).toHaveCount(0);
  // The message goes out under the agent.
  await composer.fill('$coder check status');
  await page.getByRole('button', { name: 'Send message' }).click();
  await expect.poll(() => sent?.text).toBe('$coder check status');
});

test('the sidebar Agents roster opens a dedicated Agent Chat with a context header and dispatches under the agent', async ({ page }) => {
  await mockChat(page);
  let created = 0;
  await page.route((url) => url.pathname === '/api/sessions', (route) => {
    if (route.request().method() !== 'POST') return route.fallback();
    created++;
    return route.fulfill({ status: 201, contentType: 'application/json', body: JSON.stringify({ id: 'agent-chat-1', type: 'research', status: 'created', is_warden: false, created_at: new Date().toISOString(), updated_at: new Date().toISOString() }) });
  });
  await page.route((url) => url.pathname === '/api/sessions/agent-chat-1/state', (route) =>
    route.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify({ session: { id: 'agent-chat-1', type: 'research', status: 'created', is_warden: false } }) }),
  );
  await page.route((url) => url.pathname === '/api/chat/messages', (route) => {
    if (route.request().method() === 'GET') return route.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify({ messages: [], next_cursor: 0, truncated: false }) });
    return route.fallback();
  });
  let sent: { text?: string } | null = null;
  await page.route((url) => url.pathname === '/api/chat/send', (route) => {
    sent = route.request().postDataJSON();
    return route.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify({ messages: [], end_cursor: 0 }) });
  });
  await page.route('**/api/agents/coder', (route) =>
    route.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify({ ...AGENTS[0], system_prompt: 'Write Go.', skills: true, memory_recall: true, memory_recall_limit: 8 }) }),
  );
  await page.goto('/');
  const nav = page.getByRole('navigation', { name: 'Workspace navigation' });
  await nav.getByRole('button', { name: /Start chat with \$coder/ }).click();
  await expect.poll(() => created).toBe(1);
  // The header names the agent, its workspace, and the shared memory.
  const bar = page.getByLabel('Active agent $coder');
  await expect(bar).toContainText('$coder');
  await expect(bar).toContainText('folder:/work/app');
  await expect(bar).toContainText('Shared Alaya memory');
  await expect(bar.getByRole('button', { name: 'Configure' })).toBeVisible();
  // The composer is the agent's, and a plain message goes out under its name.
  const composer = page.locator('#composer-input');
  await expect(composer).toHaveAttribute('aria-label', 'Message $coder');
  await composer.fill('list files');
  await page.getByRole('button', { name: 'Send message' }).click();
  await expect.poll(() => sent?.text).toBe('$coder list files');
  // Configure opens the hub on this agent.
  await bar.getByRole('button', { name: 'Configure' }).click();
  await expect(page).toHaveURL(/\/agents$/);
  await expect(page.getByRole('heading', { name: 'Configure $coder' })).toBeVisible();
});

test('Stop is offered only where a stop does something: never during a plain Quick Chat send', async ({ page }) => {
  await mockChat(page);
  // A plain Quick Chat send that never completes (the stream stays open).
  await page.route((url) => url.pathname === '/api/chat/send', () => new Promise(() => {}));
  await page.goto('/');
  await expect(page.getByRole('button', { name: 'Start chat with $coder' })).toBeVisible();
  await page.locator('#composer-input').fill('just a plain message');
  await page.getByRole('button', { name: 'Send message' }).click();
  await expect(page.getByLabel('Assistant is working')).toBeVisible();
  // Plain chat runs outside the engine: /cancel would be a silent no-op that
  // reported a stop that never happened — so no Stop button is offered.
  await expect(page.getByRole('button', { name: 'Stop run' })).toHaveCount(0);
});
