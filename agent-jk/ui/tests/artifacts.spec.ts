import { test, expect } from './helpers';

test('static HTML preserves document styles and embedded raster images within its sandbox', async ({ page, context }) => {
  const png = 'data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mP8/x8AAwMCAO+jRZkAAAAASUVORK5CYII=';
  const html = `<!doctype html><html lang="en"><head>
    <style>h1 { color: rgb(20, 40, 60); } body { min-height: 2000px; background-image: url('/preview-probe-css'); }</style>
    <meta http-equiv="refresh" content="0;url=/preview-probe-navigation">
    </head><body><h1>Fixture magazine</h1>
    <img alt="Embedded image" src="${png}">
    <img alt="External image" src="/preview-probe-image">
    <a href="/preview-probe-link">Blocked link</a>
    <script>document.body.dataset.executed="true";fetch('/preview-probe-script')</script>
    </body></html>`;
  const unexpected: string[] = [];
  await context.route(url => url.pathname.startsWith('/preview-probe-'), route => {
    unexpected.push(route.request().url());
    return route.abort();
  });
  await context.route(url => url.pathname.startsWith('/api/'), route => route.abort());
  await context.route(url => url.pathname === '/api/artifacts/settings', route => route.fulfill({ json: {
    enabled: true, rich_previews: true, interactive_html: false, external_sharing: false,
  } }));
  await context.route(url => url.pathname === '/api/artifacts', route => route.fulfill({ json: [{
    id: 'fixture', title: 'Fixture magazine', session_id: '', execution_id: '', agent: '', ward: '',
    current_revision: 'v1', published: true, revisions: [{
      id: 'v1', filename: 'magazine.html', mime: 'text/html; charset=utf-8',
      size: html.length, digest: 'fixture', created_at: '2026-12-19T00:00:00Z',
    }],
  }] }));
  await context.route(url => url.pathname === '/api/artifacts/fixture/revisions/v1/content', route =>
    route.fulfill({ contentType: 'application/octet-stream', body: html }));
  await page.goto('/artifacts');
  const open = page.getByRole('link', { name: 'Open Fixture magazine' });
  await expect(open).toHaveAttribute('target','_blank');
  const popup = page.waitForEvent('popup');
  await open.click();
  const viewer = await popup;
  await expect(viewer).toHaveURL(/\/a\/fixture$/);
  await expect(page).toHaveURL(/\/artifacts$/);
  await expect(viewer.getByRole('navigation', { name: 'Workspace navigation' })).toHaveCount(0);
  await expect(viewer.getByRole('button',{name:'Artifact options'})).toBeVisible();
  await viewer.setViewportSize({width:390,height:844});
  const iframe = viewer.locator('iframe[title="Fixture magazine"]');
  await expect(iframe).toHaveAttribute('sandbox', '');
  const preview = iframe.contentFrame();
  await expect(preview.getByRole('heading', { name: 'Fixture magazine' })).toHaveCSS('color', 'rgb(20, 40, 60)');
  const image = preview.getByRole('img', { name: 'Embedded image' });
  await expect.poll(() => image.evaluate((node: HTMLImageElement) => node.naturalWidth)).toBe(1);
  await expect(preview.getByAltText('External image')).not.toHaveAttribute('src');
  await expect(preview.locator('a')).not.toHaveAttribute('href');
  await expect(preview.locator('script')).toHaveCount(0);
  await expect(preview.locator('body')).not.toHaveAttribute('data-executed');
  const bounds=await iframe.boundingBox();
  expect(bounds?.height).toBeGreaterThan(750);
  expect(unexpected).toEqual([]);
  const originalFrame = viewer.frames().find(frame=>frame.parentFrame()===viewer.mainFrame())!;
  await originalFrame.evaluate(()=>scrollTo(0,500));
  await expect.poll(()=>originalFrame.evaluate(()=>scrollY)).toBe(500);
  await viewer.waitForResponse(response=>new URL(response.url()).pathname==='/api/artifacts',{timeout:15000});
  await viewer.waitForTimeout(250);
  await expect.poll(()=>viewer.frames().includes(originalFrame)).toBe(true);
  await expect.poll(()=>originalFrame.evaluate(()=>scrollY)).toBe(500);
});
