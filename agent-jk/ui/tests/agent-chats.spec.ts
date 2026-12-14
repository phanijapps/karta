import AxeBuilder from '@axe-core/playwright';
import { test, expect, type Page } from './helpers';

// Quick Chat's `$<agent>` composer autocomplete (43): an ARIA combobox over
// the roster; the dedicated Agent Chat launches from the sidebar roster and
// dispatches under the agent's name.

const AGENTS = [
  { name: 'coder', type: 'ward', display_name: 'Go Coder', description: 'Writes Go.', ward: 'markets', max_depth: 0 },
  { name: 'reviewer', type: 'companion', description: 'Reviews work.' },
  { name: 'researcher', type: 'ward', description: 'Researches markets.', ward: 'markets', max_depth: 0 },
];

async function mockChat(page: Page) {
  await page.route('**/api/models', (route) => route.fulfill({ json: { models: [{ provider: 'local', id: 'fixture' }] } }));
  await page.route('**/api/chat/default-model', (route) => route.fulfill({ json: { model: 'local/fixture' } }));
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

test('Quick Chat hides companion commands and the new-chat chooser only shows ward agents', async ({ page }) => {
  await mockChat(page);
  await page.goto('/');
  const nav = page.getByRole('navigation', { name: 'Workspace navigation' });
  await expect(nav.getByRole('button', { name: 'Chats with Go Coder' })).toBeVisible();
  await page.locator('#composer-input').fill('$');
  await expect(page.getByRole('listbox', { name: 'Agent commands' })).toHaveCount(0);
  await nav.getByRole('button', { name: 'New chat', exact: true }).click();
  const choices = nav.getByRole('group', { name: 'Choose an agent' });
  await expect(choices.getByRole('button', { name: /Go Coder.*markets/ })).toBeVisible();
  await expect(choices.getByRole('button', { name: /Reviewer/ })).toHaveCount(0);
  expect((await new AxeBuilder({ page }).withTags(['wcag2a', 'wcag2aa']).analyze()).violations).toEqual([]);
});

test('the sidebar Agents roster opens a dedicated Agent Chat with a context header and dispatches under the agent', async ({ page }) => {
  await mockChat(page);
  let created = 0;
  let reads = 0;
  let releaseOldRoster!: () => void;
  const oldRoster = new Promise<void>((resolve) => { releaseOldRoster = resolve; });
  const chat = { id: 'agent-chat-1', type: 'research', status: 'created', is_warden: false, agent: 'coder', ward: 'markets', title: 'Check the release', created_at: new Date().toISOString(), updated_at: new Date().toISOString() };
  const quickChat = { ...chat, id: 'quick-chat', type: 'chat', agent: undefined, title: 'Quick Chat' };
  await page.route((url) => url.pathname === '/api/sessions', async (route) => {
    if (route.request().method() === 'GET') {
      if (++reads === 1) {
        await oldRoster;
        return route.fulfill({ json: { sessions: [], truncated: false } });
      }
      return route.fulfill({ json: { sessions: created ? [chat, quickChat] : [], truncated: false } });
    }
    if (route.request().method() !== 'POST') return route.fallback();
    expect(route.request().postDataJSON()).toEqual({ agent: 'coder' });
    created++;
    return route.fulfill({ status: 201, json: chat });
  });
  const rootExecution = { id: 'exec-root-agent-chat-1', agent: 'coder', role: 'root', status: 'completed', started_at: chat.created_at, tokens_in: 0, tokens_out: 0 };
  const childExecution = { ...rootExecution, id: 'exec-child', parent_id: rootExecution.id, role: 'delegated' };
  await page.route((url) => url.pathname === '/api/sessions/agent-chat-1/state', (route) =>
    route.fulfill({ json: { session: chat, executions: [rootExecution, childExecution] } }),
  );
  await page.route((url) => url.pathname === '/api/chat/messages', (route) => {
    if (route.request().method() === 'GET') {
      const messages = new URL(route.request().url()).searchParams.get('session_id') === chat.id ? [
        { id: 'prompt', role: 'user', agent: 'coder', execution_id: 'exec-root-agent-chat-1', content: 'Check the release', seq: 1 },
        { id: 'reply', role: 'assistant', agent: 'coder', execution_id: 'exec-root-agent-chat-1', content: 'Two edits:\n\n1. Update the changelog.\n2. Add a migration example.', seq: 2 },
        { id: 'child-report', role: 'assistant', agent: 'coder', execution_id: childExecution.id, content: 'Internal report', seq: 3 },
        { id: 'follow-up', role: 'user', agent: 'coder', execution_id: 'exec-root-agent-chat-1', content: 'Which first?', seq: 4 },
        { id: 'follow-up-reply', role: 'assistant', agent: 'coder', execution_id: 'exec-root-agent-chat-1', content: 'Start with the changelog.', seq: 5 },
      ] : [];
      return route.fulfill({ json: { messages, next_cursor: messages.length, truncated: false } });
    }
    return route.fallback();
  });
  let sent: { text?: string } | null = null;
  await page.route((url) => url.pathname === '/api/chat/messages', (route) => {
    if (route.request().method() !== 'POST') return route.fallback();
    sent = route.request().postDataJSON();
    return route.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify({ messages: [], end_cursor: 0 }) });
  });
  await page.route('**/api/agents/coder', (route) =>
    route.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify({ ...AGENTS[0], system_prompt: 'Write Go.', skills: true, memory_recall: true, memory_recall_limit: 8 }) }),
  );
  await page.goto('/');
  const nav = page.getByRole('navigation', { name: 'Workspace navigation' });
  await expect.poll(() => reads).toBeGreaterThan(0);
  const agentGroup = nav.getByRole('button', { name: 'Chats with Go Coder', exact: true });
  await agentGroup.click();
  await expect(agentGroup).toHaveAttribute('aria-expanded', 'true');
  await expect(nav.getByText('No chats yet', { exact: true })).toBeVisible();
  await expect(page).toHaveURL(/\/$/);
  await agentGroup.press('Enter');
  await expect(agentGroup).toHaveAttribute('aria-expanded', 'false');
  await expect.poll(() => created).toBe(0);
  const newChat = nav.getByRole('button', { name: 'New chat', exact: true });
  const choices = nav.getByRole('group', { name: 'Choose an agent' });
  await expect(nav.getByRole('heading', { name: 'Agents', exact: true })).toBeVisible();
  await expect(nav.getByRole('list', { name: 'Agents', exact: true }).getByRole('button', { name: 'Chats with researcher' })).toBeVisible();
  await newChat.click();
  await expect(choices.getByRole('button', { name: 'No agent' })).toBeFocused();
  await expect.poll(() => created).toBe(0);
  await page.keyboard.press('Escape');
  await expect(newChat).toBeFocused();
  await expect(choices).toHaveCount(0);
  await newChat.press('Enter');
  await page.keyboard.press('ArrowDown');
  await expect(choices.getByRole('button', { name: /Go Coder/ })).toBeFocused();
  await page.keyboard.press('Enter');
  await expect.poll(() => created).toBe(1);
  await expect(page).toHaveURL(/\/research\/agent-chat-1$/);
  await expect(choices).toHaveCount(0);
  await expect(nav.getByRole('list', { name: 'Chats with Go Coder' })).toBeVisible();
  await agentGroup.click();
  await expect(nav.getByRole('list', { name: 'Chats with Go Coder' })).toHaveCount(0);
  await expect(page).toHaveURL(/\/research\/agent-chat-1$/);
  await agentGroup.click();
  await expect(nav.getByRole('list', { name: 'Chats with Go Coder' })).toBeVisible();
  await expect.poll(() => created).toBe(1);
  const initialized = page.waitForResponse((response) => response.url().endsWith('/api/sessions/agent-chat-1/state'));
  releaseOldRoster();
  await initialized;
  const existingChat = nav.getByRole('list', { name: 'Chats with Go Coder' }).getByRole('button', { name: /Check the release/ });
  await nav.getByRole('button', { name: 'Quick Chat', exact: true }).click();
  await expect(page).toHaveURL(/\/$/);
  await existingChat.click();
  await expect(page).toHaveURL(/\/research\/agent-chat-1$/);
  await expect.poll(() => created).toBe(1);
  const reply = page.getByRole('article', { name: 'Assistant message' });
  await expect(reply).toHaveCount(2);
  await expect(reply.first().getByRole('list')).toHaveCSS('list-style-type', 'decimal');
  await expect(reply.last()).toContainText('Start with the changelog.');
  await expect(page.getByRole('article', { name: 'Final answer' })).toHaveCount(0);
  await page.reload();
  await expect(nav.getByRole('list', { name: 'Chats with Go Coder' }).getByRole('button', { name: /Check the release/ })).toBeVisible();
  // The header names the agent, its workspace, and the shared memory.
  const bar = page.getByLabel('Active agent $coder');
  await expect(bar).toContainText('$coder');
  await expect(bar).toContainText('markets');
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
  await expect(page.getByRole('button', { name: 'Chats with Go Coder' })).toBeVisible();
  await page.locator('#composer-input').fill('just a plain message');
  await page.getByRole('button', { name: 'Send message' }).click();
  await expect(page.getByLabel('Assistant is working')).toBeVisible();
  // Plain chat runs outside the engine: /cancel would be a silent no-op that
  // reported a stop that never happened — so no Stop button is offered.
  await expect(page.getByRole('button', { name: 'Stop run' })).toHaveCount(0);
});


test('a historical companion chat stays readable under Other chats', async ({ page }) => {
  await mockChat(page);
  const archived = { id: 'old-review', type: 'research', status: 'completed', is_warden: false, title: 'Old review', agent: 'reviewer', created_at: new Date().toISOString(), updated_at: new Date().toISOString() };
  await page.route('**/api/sessions?*', (route) => route.fulfill({ json: { sessions: [archived], truncated: false } }));
  await page.route('**/api/sessions/old-review/state', (route) => route.fulfill({ json: { session: archived, executions: [] } }));
  await page.route((url) => url.pathname === '/api/chat/messages' && url.searchParams.get('session_id') === archived.id,
    (route) => route.fulfill({ json: { messages: [
      { id: 'old-prompt', seq: 1, role: 'user', content: 'Review the release.' },
      { id: 'old-reply', seq: 2, role: 'assistant', agent: 'reviewer', content: 'Historical review result' },
    ], next_cursor: 2, truncated: false } }));
  await page.goto('/');
  const history = page.getByRole('listitem', { name: 'Other chats' });
  await history.getByRole('button', { name: /Old review/ }).click();
  await expect(page.getByText('Historical review result')).toBeVisible();
  await expect(page.getByText('This conversation is read-only.', { exact: false })).toBeVisible();
  await expect(page.getByRole('button', { name: 'Send message' })).toBeDisabled();
});
