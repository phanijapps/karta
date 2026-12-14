import AxeBuilder from '@axe-core/playwright';
import { test, expect, type Page } from './helpers';
import { sameColor } from '../src/shared/styles/palette';
import { resolved } from '../src/shared/styles/themes';

async function mockChat(page: Page, messages: unknown[] = []) {
  await page.route('**/api/wards', (route) =>
    route.fulfill({ json: { vault_root: '/work/wards', wards: [{ name: 'markets', archetype: 'generic', lint_status: 'clean' }] } }));
  await page.route('**/api/agents/setup/inspect', (route) => {
    const { name, path } = route.request().postDataJSON();
    return route.fulfill({ json: { path: path ?? `/work/wards/${name}`, actions: ['create'], fingerprint: 'a'.repeat(64),
      has_instructions: false, local_only: false, locality_unknown: false } });
  });
  await page.route((url) => url.pathname === '/api/chat/messages', (route) => {
    if (route.request().method() === 'GET') {
      return route.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify({ messages, next_cursor: 0, truncated: false }) });
    }
    return route.fallback();
  });
}

async function configureDefaultWard(creator: ReturnType<Page['getByRole']>) {
  await expect(creator.getByRole('radio', { name: 'Default location' })).toBeChecked();
  await expect(creator.getByRole('combobox', { name: 'Ward', exact: true })).toHaveCount(0);
  await creator.getByRole('textbox', { name: 'Ward name' }).fill('coding');
  await expect(creator).toContainText('/work/wards/coding');
  await creator.getByRole('button', { name: 'Continue', exact: true }).click();
}

test('the sidebar is the only Agents destination', async ({ page }) => {
  await mockChat(page);
  await page.route('**/api/agents', (route) =>
    route.fulfill({
      status: 200,
      contentType: 'application/json',
      body: JSON.stringify({
        agents: [
          { type: 'ward', name: 'researcher', display_name: 'Research Agent', description: 'Gathers evidence.', model: 'zai/glm-5.3', tools: ['clock_now'], ward: 'markets', max_depth: 0 },
          { name: 'coder', description: 'Writes Go.', folder: '/work/app', max_depth: 0 },
        ],
      }),
    }),
  );
  await page.goto('/');
  await page.getByRole('button', { name: 'Settings', exact: true }).click();
  const settings = page.getByRole('dialog', { name: 'Settings' });
  await expect(settings.getByRole('button', { name: 'Agents', exact: true })).toHaveCount(0);
  await expect(settings.getByRole('button', { name: 'Skills', exact: true })).toHaveCount(0);
  await settings.getByRole('button', { name: 'Close Settings' }).click();
  await page.getByRole('button', { name: 'Agents', exact: true }).click();
  await expect(page).toHaveURL(/\/agents$/);
  await expect(page.getByRole('heading', { name: 'Agents', exact: true })).toBeVisible();
  const roster = page.getByRole('list', { name: 'Configured agents' });
  await expect(roster.getByRole('listitem')).toHaveCount(1);
  await roster.getByRole('button', { name: 'Research Agent Gathers evidence.', exact: true }).click();
  await expect(page.getByRole('heading', { name: 'Research Agent' })).toBeFocused();
  await expect(page.getByRole('button', { name: 'Chat', exact: true })).toBeVisible();
  const original = { type: 'ward', name: 'researcher', display_name: 'Research Agent', ward: 'markets', skills: true, memory_recall: true };
  let submitted: { ward?: string; folder?: string; description?: string } | undefined;
  await page.route('**/api/agents/researcher', (route) => {
    if (route.request().method() === 'PATCH') submitted = route.request().postDataJSON();
    return route.fulfill({ json: { ...original, ...submitted } });
  });
  await page.getByRole('button', { name: 'Configure', exact: true }).click();
  const form = page.getByRole('form', { name: 'Configure researcher' });
  await expect(form).toBeVisible();
  await expect(form.getByRole('group', { name: 'Workspace', exact: true })).toHaveCount(0);
  await form.getByRole('textbox', { name: 'Purpose' }).fill('Find primary sources');
  await form.getByRole('button', { name: 'Save changes' }).click();
  await expect.poll(() => submitted).toMatchObject({ ward: 'markets', description: 'Find primary sources' });
  expect(submitted?.folder).toBeUndefined();
});

test('the Agents directory shows its empty state and create action', async ({ page }) => {
  await mockChat(page);
  await page.route('**/api/agents', (route) =>
    route.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify({ agents: [] }) }),
  );
  await page.goto('/agents');
  await expect(page.getByRole('heading', { name: 'No agents yet' })).toBeVisible();
  await expect(page.getByRole('button', { name: 'Create agent' })).toBeVisible();
});

test('the Agents hub creates an agent and it appears in the sidebar roster immediately', async ({ page }) => {
  await mockChat(page);
  let created: { name?: string; ward?: string; type?: string; tools?: string[] } | null = null;
  await page.route('**/api/agents/setup', (route) => {
    created = route.request().postDataJSON().agent;
    return route.fulfill({ status: 201, json: { ...created, system_prompt: 'Write Go.', skills: true, memory_recall: true, memory_recall_limit: 8 } });
  });
  await page.route('**/api/agents', (route) => {
    return route.fulfill({
      status: 200,
      contentType: 'application/json',
      body: JSON.stringify({ agents: [
        { name: 'reviewer', display_name: 'Reviewer' },
        ...(created ? [{ name: created.name, ward: created.ward, type: created.type }] : []),
      ], load_errors: [] }),
    });
  });
  await page.goto('/agents');
  await page.getByRole('button', { name: 'Create agent' }).click();
  const creator = page.getByRole('dialog', { name: 'New agent' });
  await configureDefaultWard(creator);
  const display = creator.getByRole('textbox', { name: 'Display name' });
  await expect(display).toBeFocused();
  await display.fill('Coder');
  await creator.getByRole('button', { name: 'Advanced' }).click();
  await page.getByRole('group', { name: 'Tools' }).getByLabel('None').check();
  await creator.getByRole('textbox', { name: 'Goal', exact: true }).fill('Write Go.');
  await creator.getByRole('textbox', { name: 'Workflow', exact: true }).fill('Run tests.');
  // A numeric field (Svelte 5 coerces type=number to number|null — the P0 crash path).
  await page.getByRole('spinbutton', { name: /Max steps/ }).fill('24');
  await creator.getByRole('button', { name: 'Advanced' }).click();
  await creator.getByText('YAML preview', { exact: true }).click();
  const preview = creator.getByLabel('Agent YAML');
  await expect(preview).toContainText('tools: []');
  await expect(preview).toContainText('max_steps: 24');
  await expect(preview).toContainText('ward_prompt: true');
  await creator.getByText('SYSTEM_INSTRUCTIONS.md preview', { exact: true }).click();
  await expect(creator.getByLabel('Agent prompt')).toContainText('Run tests.');
  await creator.getByRole('button', { name: 'Create agent' }).click();
  await expect(creator).toHaveCount(0);
  await expect(page.getByRole('list', { name: 'Configured agents' }).locator('button[data-agent=coder]')).toBeFocused();
  await expect(page.getByText('$coder', { exact: true }).first()).toBeVisible();
  expect(created).toMatchObject({ name: 'coder', type: 'ward', ward: 'coding', ward_default: true, tools: [], max_steps: 24, system_prompt: '## Goal\n\nWrite Go.\n\n## Workflow\n\nRun tests.' });
  // The hub — cards, badges, action buttons and their target sizes — passes axe.
  expect((await new AxeBuilder({ page }).withTags(['wcag2a', 'wcag2aa', 'wcag21aa', 'wcag22aa']).analyze()).violations).toEqual([]);
  const undersized = await page.locator('button:visible:not(:disabled)').evaluateAll((els) => els.filter((el) => { const r = el.getBoundingClientRect(); return r.width < 24 || r.height < 24; }).map((el) => el.getAttribute('aria-label') ?? el.textContent));
  expect(undersized).toEqual([]);
  // The sidebar roster (expanded) shows the new agent too.
  const nav = page.getByRole('navigation', { name: 'Workspace navigation' });
  await expect(nav.getByRole('list', { name: 'Sessions' })).toHaveCount(0);
  await expect(nav.getByRole('button', { name: 'Schedules', exact: true })).toBeVisible();
  await expect(nav.getByRole('button', { name: 'Memory', exact: true })).toBeVisible();
  await nav.getByRole('button', { name: 'Chats', exact: true }).click();
  await expect(nav.getByRole('button', { name: 'Chats with coder' })).toBeVisible();
});

test('creation errors preserve the draft and Escape restores the opener', async ({ page }) => {
  await mockChat(page);
  await page.route('**/api/agents', (route) => route.fulfill({ json: { agents: [{ name: 'coder' }] } }));
  await page.route('**/api/agents/setup', (route) =>
    route.fulfill({ status: 409, json: { code: 'duplicate_name', message: 'An agent named coder already exists.' } }));
  await page.goto('/agents');
  const opener = page.getByRole('region', { name: 'Agents' }).getByRole('button', { name: 'Create agent' });
  await opener.click();
  const creator = page.getByRole('dialog', { name: 'New agent' });
  await configureDefaultWard(creator);
  await creator.getByRole('textbox', { name: 'Display name' }).fill('Coder');
  await creator.getByRole('textbox', { name: 'Goal', exact: true }).fill('Write Go.');
  await creator.getByText('Edit file name', { exact: true }).click();
  const name = creator.getByRole('textbox', { name: 'Name', exact: true });
  await name.fill('coder');
  await creator.getByRole('button', { name: 'Create agent' }).click();
  await expect(creator.getByRole('alert')).toContainText('already exists');
  await expect(name).toHaveValue('coder');
  await page.keyboard.press('Escape');
  await expect(creator).toHaveCount(0);
  await expect(opener).toBeFocused();
});

test('the new agent dialog and YAML preview follow the selected palette in System mode', async ({ page }) => {
  await mockChat(page);
  await page.route('**/api/agents', (route) => route.fulfill({ json: { agents: [] } }));
  await page.emulateMedia({ colorScheme: 'light' });
  await page.goto('/agents');
  await page.getByRole('button', { name: 'Settings', exact: true }).click();
  const settings = page.getByRole('dialog', { name: 'Settings' });
  await settings.getByRole('radio', { name: /Warm Paper/ }).click();
  await settings.getByRole('radio', { name: 'System', exact: true }).click();
  await page.keyboard.press('Escape');
  await page.getByRole('button', { name: 'Create agent', exact: true }).click();
  const creator = page.getByRole('dialog', { name: 'New agent' });
  await configureDefaultWard(creator);
  await creator.getByRole('textbox', { name: 'Display name', exact: true }).fill('Reviewer');
  await creator.getByText('YAML preview', { exact: true }).click();
  const preview = creator.getByLabel('Agent YAML');

  for (const scheme of ['light', 'dark'] as const) {
    await page.emulateMedia({ colorScheme: scheme });
    await expect(page.locator('html')).toHaveAttribute('data-scheme', scheme);
    const palette = resolved('warm-paper', scheme);
    const field = await preview.evaluate((el) => getComputedStyle(el).backgroundColor);
    const key = await preview.locator('span').first().evaluate((el) => getComputedStyle(el).color);
    expect(sameColor(field, palette['--ds-color-field'])).toBe(true);
    expect(sameColor(key, palette['--ds-color-accent-text'])).toBe(true);
  }
});

test('the Agents hub deletes an agent after confirmation', async ({ page }) => {
  await mockChat(page);
  let deleted = false;
  await page.route('**/api/agents', (route) => {
    if (route.request().method() === 'GET') {
      return route.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify({ agents: deleted ? [] : [{ name: 'gone', type: 'ward', ward: 'markets', description: 'Soon gone.' }], load_errors: [] }) });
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
  await page.getByRole('list', { name: 'Configured agents' }).locator('button[data-agent=gone]').click();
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
  await expect(page.getByRole('button', { name: 'Create agent' })).toBeFocused();
});


test('creating at a chosen location keeps editable instructions across a save retry', async ({ page }) => {
  await page.setViewportSize({ width: 960, height: 640 });
  const location = '/work/personal-wiki';
  let attempts = 0;
  let operationId = '';
  await mockChat(page);
  await page.route('**/api/chat/default-model', (route) => route.fulfill({ json: { model: 'local/model' } }));
  await page.route('**/api/agents/draft', (route) => {
    expect(attempts).toBe(0);
    expect(route.request().postDataJSON()).toEqual({ goal: 'Organize notes', notes: 'Keep links',
      setup_location: { name: 'personal-wiki', path: location }, setup_fingerprint: 'a'.repeat(64) });
    return route.fulfill({ json: { procedures: 'Preserve links.', workflow: 'Sort by subject.', error_handling: 'Ask before deleting.' } });
  });
  await page.route('**/api/agents', (route) => route.fulfill({ json: { agents: [] } }));
  await page.route('**/api/agents/setup', (route) => {
    const data = route.request().postDataJSON();
    expect(data.location).toEqual({ name: 'personal-wiki', path: location });
    expect(data.action).toBe('create');
    expect(data.agent).toMatchObject({ ward: 'personal-wiki', ward_prompt: true, ward_default: true, alaya_enabled: false });
    expect(data.agent.system_prompt).toContain('Group notes by subject.');
    if (attempts) expect(data.operation_id).toBe(operationId);
    operationId = data.operation_id;
    attempts++;
    return attempts === 1
      ? route.fulfill({ status: 500, json: { code: 'write', message: 'Temporary write failure.' } })
      : route.fulfill({ status: 201, json: data.agent });
  });
  await page.goto('/agents');
  await page.getByRole('button', { name: 'Create agent' }).click();
  const dialog = page.getByRole('dialog', { name: 'New agent' });
  await dialog.getByRole('radio', { name: 'Choose a location' }).check();
  await dialog.getByRole('textbox', { name: 'Ward name' }).fill('personal-wiki');
  const pathField = dialog.getByRole('textbox', { name: 'New folder path' });
  await pathField.fill(location);
  const next = dialog.getByRole('button', { name: 'Continue' });
  await expect(next).toBeInViewport({ ratio: 1 });
  await next.click();
  const displayName = dialog.getByRole('textbox', { name: 'Display name' });
  await displayName.fill('Archivist');
  const create = dialog.getByRole('button', { name: 'Create agent' });
  await expect(create).toBeInViewport({ ratio: 1 });
  await dialog.getByRole('button', { name: 'Back' }).click();
  await expect(pathField).toHaveValue(location);
  await next.click();
  await expect(displayName).toHaveValue('Archivist');
  await dialog.getByRole('textbox', { name: 'Goal', exact: true }).fill('Organize notes');
  await dialog.getByRole('textbox', { name: 'Notes (optional)' }).fill('Keep links');
  const generate = dialog.getByRole('button', { name: 'Generate instructions from goal' });
  await expect(generate).toHaveText('');
  await expect(generate.locator('svg')).toBeVisible();
  await generate.click();
  const workflow = dialog.getByRole('textbox', { name: 'Workflow' });
  await expect(workflow).toHaveValue('Sort by subject.');
  await workflow.fill('Group notes by subject.');
  await dialog.getByRole('checkbox', { name: 'Enable Alaya memory' }).uncheck();
  await dialog.getByRole('button', { name: 'Create agent' }).click();
  await expect(dialog.getByRole('alert')).toContainText('Temporary write failure');
  await expect(workflow).toHaveValue('Group notes by subject.');
  await dialog.getByRole('button', { name: 'Create agent' }).click();
  await expect(dialog).toHaveCount(0);
  expect(attempts).toBe(2);
});

test('ward locations offers relinking for a missing folder and updates its path', async ({ page }) => {
  let path = '/work/old-notes';
  let orphaned = true;
  await page.route('**/api/agents', (route) => route.fulfill({ json: { agents: [] } }));
  await page.route('**/api/wards', (route) => route.fulfill({
    json: { vault_root: '/ward-vault', wards: [{ name: 'notes', location: { id: 'ward-id', path, orphaned } }] },
  }));
  await page.route('**/api/wards/notes/location', (route) => {
    expect(route.request().postDataJSON()).toEqual({ mode: 'relink', path: '/work/new-notes' });
    path = '/work/new-notes';
    orphaned = false;
    return route.fulfill({ json: { name: 'notes', location: { id: 'ward-id', path, orphaned } } });
  });
  await page.goto('/agents');
  await page.getByRole('button', { name: 'Ward locations' }).click();
  const dialog = page.getByRole('dialog', { name: 'Ward locations' });
  await expect(dialog).toContainText('Folder missing');
  await dialog.getByRole('button', { name: 'Relink notes' }).click();
  await dialog.getByRole('textbox', { name: 'Current folder path' }).fill('/work/new-notes');
  await dialog.getByRole('button', { name: 'Relink folder' }).click();
  await expect(dialog.getByRole('status')).toContainText('Relinked notes');
  await expect(dialog).toContainText('/work/new-notes');
  await expect(dialog.getByRole('button', { name: 'Move notes' })).toBeVisible();
});

test('recreating an agent offers the registered missing ward and keeps its draft', async ({ page }) => {
  await mockChat(page);
  await page.route('**/api/agents', (route) => route.fulfill({ json: { agents: [] } }));
  await page.route('**/api/agents/setup/inspect', (route) => route.fulfill({ json: {
    path: '/work/wards/image-analyzer', registered_path: '/work/wards/image-analyzer',
    actions: ['recreate'], fingerprint: 'a'.repeat(64), has_instructions: false, local_only: true, locality_unknown: true,
  } }));
  let committed = false;
  await page.route('**/api/agents/setup', (route) => {
    const req = route.request().postDataJSON();
    expect(req).toMatchObject({ action: 'recreate', location: { name: 'image-analyzer' }, agent: { name: 'image-analyzer', ward_prompt: true } });
    expect(req.confirm_replace).toBeUndefined();
    expect(req.allow_remote).toBeUndefined();
    committed = true;
    return route.fulfill({ status: 201, json: req.agent });
  });
  await page.goto('/agents');
  await page.getByRole('button', { name: 'Create agent' }).click();
  const wizard = page.getByRole('dialog', { name: 'New agent' });
  await wizard.getByRole('textbox', { name: 'Ward name' }).fill('image-analyzer');
  await wizard.getByRole('button', { name: 'Continue' }).click();
  await expect(wizard.getByRole('radio', { name: 'Recreate ward folder' })).toBeChecked();
  await expect(wizard.getByText(/keeps the same ward identity/)).toBeVisible();
  await wizard.getByRole('button', { name: 'Continue' }).click();
  await wizard.getByRole('textbox', { name: 'Display name' }).fill('Image Analyzer');
  const goal = wizard.getByRole('textbox', { name: 'Goal', exact: true });
  await goal.fill('Describe the images in this folder.');
  await wizard.getByRole('button', { name: 'Back' }).click();
  await wizard.getByRole('button', { name: 'Continue' }).click();
  await expect(goal).toHaveValue('Describe the images in this folder.');
  await wizard.getByRole('button', { name: 'Create agent' }).click();
  await expect(wizard).toHaveCount(0);
  expect(committed).toBe(true);
});

test('replacing a ward runtime requires separate confirmation for the exact folder', async ({ page }) => {
  await mockChat(page);
  await page.route('**/api/agents', (route) => route.fulfill({ json: { agents: [] } }));
  await page.route('**/api/agents/setup/inspect', (route) => route.fulfill({ json: {
    path: '/work/wards/image-analyzer', actions: ['keep', 'replace'], fingerprint: 'b'.repeat(64),
    has_instructions: true, local_only: true, locality_unknown: false,
  } }));
  let committed = false;
  await page.route('**/api/agents/setup', (route) => {
    const req = route.request().postDataJSON();
    expect(req).toMatchObject({ action: 'replace', confirm_replace: true, fingerprint: 'b'.repeat(64) });
    committed = true;
    return route.fulfill({ status: 201, json: req.agent });
  });
  await page.goto('/agents');
  await page.getByRole('button', { name: 'Create agent' }).click();
  const wizard = page.getByRole('dialog', { name: 'New agent' });
  await wizard.getByRole('textbox', { name: 'Ward name' }).fill('image-analyzer');
  const next = wizard.getByRole('button', { name: 'Continue' });
  await next.click();
  await expect(wizard.getByRole('radio', { name: 'Keep ward files' })).toBeChecked();
  await wizard.getByRole('radio', { name: 'Replace ward runtime files' }).check();
  await expect(wizard.getByText('/work/wards/image-analyzer/.zbot/', { exact: true })).toBeVisible();
  await expect(next).toBeDisabled();
  expect(committed).toBe(false);
  await wizard.getByRole('checkbox', { name: 'Replace all ward runtime files' }).check();
  await next.click();
  await wizard.getByRole('textbox', { name: 'Display name' }).fill('Image Analyzer');
  await wizard.getByRole('textbox', { name: 'Goal', exact: true }).fill('Analyze these images.');
  await wizard.getByRole('button', { name: 'Create agent' }).click();
  await expect(wizard).toHaveCount(0);
  expect(committed).toBe(true);
});
