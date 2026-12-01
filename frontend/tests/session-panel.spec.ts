// Session panel redesign: Work answers "what happened / what's happening /
// what can I do" with NOW on top and the past collapsed; Session shows the
// ward, the deliverables it wrote, and deduped agents. Tabs follow the
// Modern Web Guidance "tabs" guide (aria-selected + underline shape).
import { test, expect, type Page } from '@playwright/test';

async function openPanel(page: Page, tab: 'work' | 'context') {
  await page.goto('/');
  // Wait for the ward LIST, not a clock: against the real daemon under the
  // full suite the wards request lands well after 1.5s, and a fixed wait
  // found zero rows (every probe here timed out on that click).
  const row = page.getByRole('navigation', { name: /Workspace navigation/ }).locator('.ward-row', { hasText: 'india-econ-factcheck' });
  await row.waitFor({ state: 'visible', timeout: 30000 });
  await row.click();
  // Let the session transcript + panel replay land before measuring.
  await page.getByRole('complementary', { name: /Session context/ }).waitFor({ timeout: 30000 });
  await page.waitForTimeout(3000);
  // Open the right panel if it is not showing. Decide from the PANEL's
  // presence, not the toggle's aria-expanded: the layout preference
  // persists across tests in a context, and reading the attribute right
  // after navigation races the store (a stale 'false' closed an open
  // panel in the full suite).
  const panel = page.getByRole('complementary', { name: /Session context/ }).filter({ has: page.getByRole('tablist', { name: 'Session panel' }) });
  if (!(await panel.isVisible().catch(() => false))) {
    await page.getByRole('button', { name: 'Toggle right sidebar' }).click();
  }
  await panel.waitFor();
  // Under the full suite the panel mounts and its header re-renders while
  // the roster/transcript loads; a tab queried in that window can be
  // detached mid-click. Retry the click until it sticks (aria-selected).
  const tabBtn = panel.getByRole('tab', { name: tab === 'work' ? /^Work$/ : /^Context$/ });
  await expect(async () => {
    await tabBtn.click({ timeout: 5000 });
    await expect(tabBtn).toHaveAttribute('aria-selected', 'true', { timeout: 3000 });
  }).toPass({ timeout: 30000 });
  await expect(tabBtn).toHaveAttribute('aria-selected', 'true');
  await page.waitForTimeout(2500);
  return panel;
}

test.describe('Work tab', () => {
  test('leads with the last result when idle, opens the latest turn, and collapses earlier turns to one line', async ({ page }, info) => {
    const panel = await openPanel(page, 'work');
    await expect(panel.locator('.now-card')).toContainText('completed');
    await expect(panel.locator('.now-card')).toContainText('Send a message to continue');
    const turns = panel.locator('details.work-turn');
    await expect(turns).toHaveCount(2);
    // The latest turn is open; the earlier 88-step one is a single summary line.
    await expect(turns.first()).toHaveAttribute('open', '');
    await expect(turns.nth(1)).not.toHaveAttribute('open', '');
    await expect(turns.nth(1).locator(':scope > summary')).toContainText('88 steps');
    const h = await turns.nth(1).evaluate((el) => Math.round(el.getBoundingClientRect().height));
    expect(h).toBeLessThan(48);
    // With the past collapsed, the scroll is bounded by the OPEN latest turn
    // alone (plus the now-card) — not by every earlier turn's steps. The
    // session's earlier turns total hundreds of steps; they contribute only
    // their one-line summaries.
    const body = panel.locator('.context-body.work');
    const scrollH = await body.evaluate((el) => el.scrollHeight);
    const collapsed = await turns.nth(1).evaluate((el) => el.getBoundingClientRect().height);
    const latest = await turns.first().evaluate((el) => el.getBoundingClientRect().height);
    expect(collapsed).toBeLessThan(48);
    expect(scrollH).toBeLessThan(latest + collapsed + 300);
    await info.attach('work-redesign', { body: await panel.first().screenshot(), contentType: 'image/png' });
    // Opening the earlier one closes the latest (exclusive group).
    await turns.nth(1).locator(':scope > summary').click();
    await expect(turns.nth(1)).toHaveAttribute('open', '');
    await expect(turns.first()).not.toHaveAttribute('open', '');
  });

  test('analysis and delegations live INSIDE their turn, not piled at the bottom', async ({ page }) => {
    const panel = await openPanel(page, 'work');
    // Every delegation card is inside a turn's body.
    const outside = await panel.evaluate(() => [...document.querySelectorAll('.delegation-card')].filter((c) => !c.closest('details.work-turn')).length);
    expect(outside).toBe(0);
    // Every analysis line is inside a turn's body.
    const analysisOutside = await panel.evaluate(() => [...document.querySelectorAll('.analysis-line')].filter((c) => !c.closest('details.work-turn')).length);
    expect(analysisOutside).toBe(0);
  });

  test('the hidden turn stays reachable by find-in-page and keyboard', async ({ page }) => {
    const panel = await openPanel(page, 'work');
    const earlier = panel.locator('details.work-turn').nth(1);
    await expect(earlier).not.toHaveAttribute('open', '');
    // Native <details>: hidden text is still in the DOM and findable.
    const inDom = await earlier.evaluate((el) => el.textContent?.includes('Entered ward'));
    expect(inDom).toBe(true);
    // Keyboard: summary is focusable and toggles with Enter/Space.
    await earlier.locator(':scope > summary').focus();
    await page.keyboard.press('Enter');
    await expect(earlier).toHaveAttribute('open', '');
  });
});

test.describe('Session (Context) tab', () => {
  test('shows the ward as a link, the files it wrote, and deduped agents — no dead tree', async ({ page }, info) => {
    const panel = await openPanel(page, 'context');
    await expect(panel.getByRole('link', { name: 'india-econ-factcheck' })).toBeVisible();
    await expect(panel.locator('.ward-files')).toHaveCount(0); // the file tree is gone
    const dels = await panel.locator('.del-file').allTextContents();
    expect(dels.some((d) => d.includes('outputs/report-upa-nda-factcheck'))).toBe(true);
    expect(dels.some((d) => d.includes('outputs/chart-'))).toBe(true);
    expect(dels.some((d) => d.trim() === 'matplotlib.use')).toBe(false); // prose false-positive filtered
    await expect(panel.locator('.agent-row')).toHaveCount(4);
    await expect(panel.locator('.agent-row > summary').first()).toContainText('writing-agent');
    await expect(panel.locator('.agent-row > summary').first()).toContainText('×2');
    await info.attach('session-redesign', { body: await panel.first().screenshot(), contentType: 'image/png' });
  });
});

test.describe('tab strip', () => {
  test('selected tab carries aria-selected and an underline shape (not colour alone)', async ({ page }) => {
    const panel = await openPanel(page, 'work');
    const work = panel.getByRole('tab', { name: /^Work$/ });
    const ctx = panel.getByRole('tab', { name: /^Context$/ });
    await expect(work).toHaveAttribute('aria-selected', 'true');
    await expect(ctx).toHaveAttribute('aria-selected', 'false');
    // The guide's shape indicator: a pseudo-element border on the selected tab.
    const after = await work.evaluate((el) => { const s = getComputedStyle(el, '::after'); return { content: s.content, border: s.borderBottomWidth, style: s.borderBottomStyle }; });
    expect(after.content).toBe('""');
    expect(parseFloat(after.border)).toBeGreaterThanOrEqual(2);
    // No aria-controls (the guide: no screen reader uses it).
    await expect(work).not.toHaveAttribute('aria-controls');
    // Arrow keys move selection (selection follows focus).
    await work.focus();
    await page.keyboard.press('ArrowRight');
    await expect(ctx).toHaveAttribute('aria-selected', 'true');
    await expect(work).toHaveAttribute('aria-selected', 'false');
  });
});
