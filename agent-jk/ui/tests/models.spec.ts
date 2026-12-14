import { test, expect, type Page } from './helpers';

// The chat surface loads /api/chat/messages on mount; every test stubs it.
async function mockChat(page: import('@playwright/test').Page, messages: unknown[] = []) {
  await page.route((url) => url.pathname === '/api/chat/messages', (route) => {
    if (route.request().method() === 'GET') {
      return route.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify({ messages, next_cursor: 0, truncated: false }) });
    }
    return route.fallback();
  });
}


// The header model picker is catalog-backed: route-mocked, no daemon.

async function mockCatalog(page: Page, models: unknown[], refreshed: Record<string, string> = {}) {
  await page.route('**/api/models', (route) =>
    route.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify({ models, refreshed_at: refreshed }) }),
  );
}

test('picker groups catalog models by provider and selects in memory @scenario:models.list', async ({ page }) => {
  await mockCatalog(page, [
    { provider: 'ollama', id: 'glm-4.7' },
    { provider: 'ollama', id: 'qwen:7b' },
    { provider: 'zai', id: 'glm-5.3' },
  ]);
  await mockChat(page);
  await page.goto('/');
  const header = page.getByRole('combobox', { name: 'Header model' });
  await header.click();
  const list = page.getByRole('listbox', { name: 'Header model' });
  await expect(list.getByRole('group', { name: 'ollama' }).getByRole('option')).toHaveCount(2);
  await expect(list.getByRole('group', { name: 'zai' }).getByRole('option')).toHaveCount(1);
  await list.getByRole('option', { name: 'glm-5.3' }).click();
  await expect(header).toHaveAttribute('title', 'zai/glm-5.3');
  await expect(header).toBeFocused();
  await expect(list).toHaveCount(0);
});

test('empty catalog shows an explicit state, never fixture models', async ({ page }) => {
  await mockCatalog(page, []);
  await mockChat(page);
  await page.goto('/');
  await expect(page.getByRole('combobox', { name: 'Header model' })).toBeDisabled();
  await expect(page.getByRole('combobox', { name: 'Header model' })).toContainText('No models');
  const input = page.getByRole('textbox', { name: 'Message Karta' });
  await input.fill('Keep this draft');
  await expect(page.getByRole('button', { name: 'Send message' })).toBeDisabled();
  await input.press('Enter');
  await expect(input).toHaveValue('Keep this draft');
  await page.getByRole('button', { name: 'Set up a provider' }).click();
  await expect(page.getByRole('dialog', { name: 'Settings' }).getByRole('heading', { name: 'Providers', exact: true })).toBeVisible();
});

test('daemon unreachable picker state', async ({ page }) => {
  await page.route((url) => url.pathname.startsWith('/api/'), (route) => route.abort());
  await mockChat(page);
  await page.goto('/');
  await expect(page.getByRole('combobox', { name: 'Header model' })).toBeDisabled();
  await expect(page.getByRole('combobox', { name: 'Header model' })).toContainText('Models unavailable');
});

test('settings refresh action updates the catalog the picker reads', async ({ page }) => {
  let models = [{ provider: 'ollama', id: 'old-model' }];
  // Live closure so the catalog read sees the refresh's reassignment.
  await page.route('**/api/models', (route) =>
    route.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify({ models, refreshed_at: {} }) }),
  );
  await page.route('**/api/providers/ollama/models/refresh', (route) => {
    models = [{ provider: 'ollama', id: 'fresh-model' }];
    return route.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify({ models: [{ id: 'fresh-model' }] }) });
  });
  await page.route('**/api/providers', (route) =>
    route.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify({ providers: [{ name: 'ollama', type: 'openai-compatible', base_url: 'http://localhost:11434/v1', credential: 'none', credential_status: 'unset', origin: 'config', credential_configured: false }] }) }),
  );
  await mockChat(page);
  await page.goto('/');
  const picker = page.getByRole('combobox', { name: 'Header model' });
  const choices = page.getByRole('listbox', { name: 'Header model' });
  await picker.click();
  await expect(choices.getByRole('option', { name: 'old-model' })).toBeVisible();
  await page.getByRole('button', { name: 'Settings', exact: true }).click();
  const dialog = page.getByRole('dialog', { name: 'Settings', exact: true });
  await dialog.getByRole('button', { name: 'Providers', exact: true }).click(); // Appearance is the default section
  await dialog.getByRole('button', { name: 'Refresh models' }).click();
  await page.getByRole('heading', { name: /Connection OK — models \(1\)/ }).waitFor();
  await page.keyboard.press('Escape');
  await picker.click();
  await expect(choices.getByRole('option', { name: 'fresh-model' })).toBeVisible();
  await expect(choices.getByRole('option', { name: 'old-model' })).toHaveCount(0);
});

test('selection preserves provider identity across duplicate ids', async ({ page }) => {
  await mockCatalog(page, [
    { provider: 'ollama', id: 'shared-model' },
    { provider: 'zai', id: 'shared-model' },
  ]);
  await mockChat(page);
  await page.goto('/');
  const header = page.getByRole('combobox', { name: 'Header model' });
  for (const provider of ['ollama', 'zai']) {
    await header.click();
    const group = page.getByRole('listbox').getByRole('group', { name: provider });
    await group.getByRole('option', { name: 'shared-model' }).click();
    await expect(header).toHaveAttribute('title', `${provider}/shared-model`);
    await expect(header).toHaveAccessibleDescription(`${provider} · shared-model`);
  }
});

test('stale selection clears when a refresh removes the model', async ({ page }) => {
  let models = [{ provider: 'ollama', id: 'old-model' }];
  await page.route('**/api/models', (route) =>
    route.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify({ models, refreshed_at: {} }) }),
  );
  await page.route('**/api/providers', (route) => {
    if (route.request().method() === 'GET') {
      return route.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify({ providers: [{ name: 'ollama', type: 'openai-compatible', base_url: 'http://localhost:11434/v1', credential: 'none', credential_status: 'unset', origin: 'config', credential_configured: false }] }) });
    }
    return route.fallback();
  });
  await page.route('**/api/providers/ollama/models/refresh', (route) => {
    models = [{ provider: 'ollama', id: 'fresh-model' }];
    return route.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify({ models: [{ id: 'fresh-model' }] }) });
  });
  await mockChat(page);
  await page.goto('/');
  const header = page.getByRole('combobox', { name: 'Header model' });
  await header.click();
  await page.getByRole('listbox').getByRole('option', { name: 'old-model' }).click();
  await page.getByRole('button', { name: 'Settings', exact: true }).click();
  await page.getByRole('dialog', { name: 'Settings', exact: true }).getByRole('button', { name: 'Providers', exact: true }).click();
  await page.getByRole('dialog', { name: 'Settings', exact: true }).getByRole('button', { name: 'Refresh models' }).click();
  await page.keyboard.press('Escape');
  // The removed model's selection clears to the placeholder, not a
  // silent mismatch between displayed option and bound state.
  await expect(header).toHaveText('Select a model');
});

test('refresh typed failure renders guidance and keeps the catalog', async ({ page }) => {
  await mockCatalog(page, [{ provider: 'ollama', id: 'existing' }]);
  await page.route('**/api/providers', (route) => {
    if (route.request().method() === 'GET') {
      return route.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify({ providers: [{ name: 'ollama', type: 'openai-compatible', base_url: 'http://localhost:11434/v1', credential: 'none', credential_status: 'unset', origin: 'config', credential_configured: false }] }) });
    }
    return route.fallback();
  });
  await page.route('**/api/providers/ollama/models/refresh', (route) =>
    route.fulfill({ status: 502, contentType: 'application/json', body: JSON.stringify({ code: 'provider_failure', message: 'dial refused', reason: 'unreachable' }) }),
  );
  await mockChat(page);
  await page.goto('/');
  await page.getByRole('button', { name: 'Settings', exact: true }).click();
  const dialog = page.getByRole('dialog', { name: 'Settings', exact: true });
  await dialog.getByRole('button', { name: 'Providers', exact: true }).click(); // Appearance is the default section
  await dialog.getByRole('button', { name: 'Refresh models' }).click();
  await expect(dialog.getByRole('heading', { name: 'Connection failed' })).toBeVisible();
  await expect(dialog.getByText(/Could not reach the provider/)).toBeVisible();
  await page.keyboard.press('Escape');
  await page.getByRole('combobox', { name: 'Header model' }).click();
  await expect(page.getByRole('listbox', { name: 'Header model' }).getByRole('option', { name: 'existing' })).toBeVisible();
});

test('model picker supports keyboard navigation, typeahead and dismissal', async ({ page }) => {
  await mockCatalog(page, [
    { provider: 'local', id: 'alpha' },
    { provider: 'local', id: 'beta' },
    { provider: 'remote', id: 'delta' },
  ]);
  await mockChat(page);
  await page.goto('/');
  const header = page.getByRole('combobox', { name: 'Header model' });
  const list = page.getByRole('listbox', { name: 'Header model' });
  const activeOption = () => header.getAttribute('aria-activedescendant');

  await header.focus();
  await header.press('ArrowDown');
  await expect(list).toBeVisible();
  await expect.poll(activeOption).toBe(await list.getByRole('option', { name: 'alpha' }).getAttribute('id'));
  await header.press('End');
  await expect.poll(activeOption).toBe(await list.getByRole('option', { name: 'delta' }).getAttribute('id'));
  await header.press('Escape');
  await expect(list).toHaveCount(0);
  await expect(header).toHaveText('Select a model');
  await expect(header).toBeFocused();

  await page.getByRole('button', { name: 'Choose a model' }).click();
  await expect(header).toBeFocused();
  await header.press('b');
  await expect.poll(activeOption).toBe(await list.getByRole('option', { name: 'beta' }).getAttribute('id'));
  await header.press('Enter');
  await expect(header).toHaveAttribute('title', 'local/beta');
  await header.click();
  await expect(list.getByRole('option', { name: 'beta' })).toHaveAttribute('aria-selected', 'true');
  await page.getByRole('textbox', { name: 'Message Karta' }).click();
  await expect(list).toHaveCount(0);
});

test('chat title, transcript and composer stay aligned when resized', async ({ page }) => {
  await mockCatalog(page, [{ provider: 'local', id: 'a-model-with-a-long-name-to-exercise-the-header' }]);
  await mockChat(page);
  for (const width of [1440, 960, 375]) {
    await page.setViewportSize({ width, height: 640 });
    if (width === 1440) await page.goto('/');
    const picker = page.getByRole('combobox', { name: 'Header model' });
    const toggle = page.getByRole('button', { name: 'Toggle right sidebar' });
    await picker.click();
    const list = page.getByRole('listbox', { name: 'Header model' });
    await expect(list).toBeInViewport({ ratio: 1 });
    await list.getByRole('option').click();
    await expect(picker).toHaveAccessibleDescription('local · a-model-with-a-long-name-to-exercise-the-header');
    await expect(picker).toBeInViewport({ ratio: 1 });
    if (width >= 960) await toggle.click();
    if (width < 1280) await expect(page.locator('.right-panel')).toHaveCount(0);
    if (width === 960) {
      await expect(page.getByRole('dialog', { name: 'Session context' })).toBeVisible();
      await page.keyboard.press('Escape');
    }
    await expect.poll(() => page.locator('.thread-heading').evaluate((title) => {
      const transcript = document.querySelector<HTMLElement>('.transcript')!;
      const composer = document.querySelector<HTMLElement>('.composer')!;
      const readingStart = transcript.getBoundingClientRect().left + parseFloat(getComputedStyle(transcript).paddingInlineStart);
      return Math.max(
        Math.abs(title.getBoundingClientRect().left - readingStart),
        Math.abs(composer.getBoundingClientRect().left - readingStart),
      );
    })).toBeLessThan(1);
  }
});
