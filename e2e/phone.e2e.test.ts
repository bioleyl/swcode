import { afterEach, describe, expect, it } from 'vitest';

import { DESKTOP, expectPairNumber, PHONE, settle, shownPairNumber, start, stopRigs, tab } from './support.js';

afterEach(stopRigs);

/** Run in the page: the manifest it names, and how each of its icons is served. */
const MANIFEST_AND_ICONS = `(async () => {
  const manifest = await (await fetch(document.querySelector('link[rel=manifest]').href)).json();
  const icons = await Promise.all(manifest.icons.map(async (icon) => {
    const served = await fetch(icon.src);
    return served.status + ' ' + served.headers.get('content-type');
  }));
  return JSON.stringify({ display: manifest.display, icons, start: manifest.start_url });
})()`;
const WORKER_READY = 'navigator.serviceWorker.ready.then(() => true)';
const WORKER_CONTROLS = 'navigator.serviceWorker.controller !== null';
const PAGE_KEPT = "caches.match('/').then((kept) => kept !== undefined)";

describe('on a phone', () => {
  it('swcode is an app to install: a manifest with its icons, and a worker that keeps the app’s own files', async () => {
    const rig = await start({ replies: [] });
    const page = await rig.browser.newPage({ viewport: PHONE });
    await page.goto(rig.link);
    await settle(page);
    expect(JSON.parse(String(await page.evaluate(MANIFEST_AND_ICONS)))).toEqual({
      display: 'standalone',
      icons: ['200 image/png', '200 image/png', '200 image/png'],
      start: '/',
    });

    // The worker takes the page at its next load, and keeps the page itself for when the daemon is out of reach.
    expect(await page.evaluate(WORKER_READY)).toBe(true);
    await page.reload();
    await settle(page);
    await expect.poll(() => page.evaluate(WORKER_CONTROLS)).toBe(true);
    await expect.poll(() => page.evaluate(PAGE_KEPT)).toBe(true);
    await page.locator('home-page textarea').waitFor();
  });

  it('keeps the number it shows while its status is asked again', async () => {
    const rig = await start({ replies: [] });
    const page = await rig.browser.newPage({ viewport: PHONE });
    // No computer knows this page: its status reads as a refusal, and it holds no token, as the app's first launch does.
    await page.route('**/api/status', (route) => route.fulfill({ body: 'No daemon here.', status: 503 }));
    await page.goto(`${new URL(rig.link).origin}/`);
    await page.locator('#connect-name input').fill('home');
    await page.locator('#connect-address input').fill(new URL(rig.link).origin);
    await page.locator('sc-connect .connect-submit').click();
    const number = await shownPairNumber(page);

    // The status answer fifteen seconds on leaves the wait and its number where they are.
    await page.waitForTimeout(16_000);
    expect(await page.locator('sc-connect .connect-command').textContent()).toBe(`swcode pair ${number}`);
    expect(await page.locator('sc-connect form').isHidden()).toBe(true);
  });

  it('shows no number for an address nothing answers at, and says what to check', async () => {
    const rig = await start({ replies: [] });
    const page = await rig.browser.newPage({ viewport: PHONE });
    await page.route('**/api/status', (route) => route.fulfill({ body: 'No daemon here.', status: 503 }));
    await page.goto(`${new URL(rig.link).origin}/`);
    await page.locator('#connect-name input').fill('home');
    // Nothing listens there: a swcode on its computer alone, a wrong address, a computer that is off.
    await page.locator('#connect-address input').fill('http://127.0.0.1:9');
    await page.locator('sc-connect .connect-submit').click();

    await page.getByText('Nothing answers at http://127.0.0.1:9', { exact: false }).waitFor();
    expect(await page.locator('sc-connect .served').isHidden()).toBe(true);
    expect(await page.locator('sc-connect form').isHidden()).toBe(false);
  });

  it('gives the form back from a number nobody types, to try another address', async () => {
    const rig = await start({ replies: [] });
    const page = await rig.browser.newPage({ viewport: PHONE });
    await page.route('**/api/status', (route) => route.fulfill({ body: 'No daemon here.', status: 503 }));
    await page.goto(`${new URL(rig.link).origin}/`);
    await page.locator('#connect-name input').fill('home');
    await page.locator('#connect-address input').fill(new URL(rig.link).origin);
    await page.locator('sc-connect .connect-submit').click();
    await shownPairNumber(page);
    expect(await page.locator('sc-connect form').isHidden()).toBe(true);

    await page.getByRole('button', { name: 'Another address' }).click();
    await page.evaluate('0');
    await page.locator('sc-connect form').waitFor();
    expect(await page.locator('sc-connect .served').isHidden()).toBe(true);
  });

  it('the settings say how to install it where the browser has no button for it', async () => {
    const rig = await start({ replies: [] });
    const page = await rig.browser.newPage({ viewport: PHONE });
    await page.goto(rig.link);
    await tab(page, 'Settings').click();
    await settle(page);
    // Startup goes once the daemon says it cannot: the tabs shift when it does.
    await page
      .locator('settings-page jl-page > jl-tabs')
      .getByRole('tab', { name: 'Startup' })
      .waitFor({ state: 'detached' });
    await page.locator('settings-page jl-page > jl-tabs').getByText('Computers', { exact: true }).click();
    await settle(page);
    await page.locator('sc-computers').getByText('Add to Home Screen', { exact: false }).waitFor();
    expect(await page.locator('sc-computers .install-now').isHidden()).toBe(true);
    expect(new URL(page.url()).hash).toBe('#/settings/computers');
    // The topic has its own address, which opens on it.
    await page.reload();
    await page.locator('sc-computers').getByText('Add to Home Screen', { exact: false }).waitFor();
  });
});

describe('another computer’s swcode', () => {
  it('is added with the number its app shows, and left again for the one the page came from', async () => {
    const home = await start({ replies: [{ text: 'From home.' }] });
    const other = await start({ replies: [{ text: 'From the other one.' }] });

    // The other computer has a session of its own.
    const there = await other.browser.newPage({ viewport: DESKTOP });
    await there.goto(other.link);
    await there.locator('home-page textarea').fill('Over there');
    await there.locator('home-page textarea').press('Enter');
    await there.getByText('From the other one.').waitFor();

    // This browser asks for a number, then has it wait on the other computer, as `swcode pair` would there.
    const page = await home.browser.newPage({ viewport: DESKTOP });
    await page.goto(`${home.link}#/settings/computers`);
    await page.locator('sc-computers jl-tabs').getByRole('tab', { name: 'Connect a device' }).click();
    await settle(page);
    const computers = page.locator('sc-computers jl-list-item.computer');
    await computers.first().getByText('Shown here').waitFor();
    await page.locator('#computer-name input').fill('the other one');
    await page.locator('#computer-address input').fill(new URL(other.link).origin);
    await page.locator('sc-computers .add').click();
    await expectPairNumber(other.link, await shownPairNumber(page, 'sc-computers .pair-command'));
    await page.locator('sc-computers jl-alert').getByText('Added', { exact: false }).waitFor();
    await page.locator('sc-computers .edit').getByText('Edit the other one', { exact: true }).waitFor();
    await page.locator('sc-computers .edit-cancel').click();
    await settle(page);
    await expect.poll(() => computers.count()).toBe(2);

    // Opened, the page shows the other computer's sessions, marked as another computer's.
    const where = page.locator('sc-computer-switch');
    await computers.nth(1).locator('.open').click();
    await where.getByText('Remote', { exact: true }).waitFor();
    await settle(page);
    await page.goto(`${new URL(page.url()).origin}/#/sessions`);
    await page.locator('sessions-page').getByText('Over there').first().click();
    await page.locator('session-page').getByText('From the other one.').waitFor();

    // The pill leads back to the computer the page came from, which has no session.
    await where.locator('jl-select select').selectOption('local');
    await where.getByText('Remote', { exact: true }).waitFor({ state: 'hidden' });
    await settle(page);
    await page.goto(`${new URL(page.url()).origin}/#/sessions`);
    await settle(page);
    await page.locator('sessions-page').waitFor();
    expect(await page.getByText('Over there').count()).toBe(0);
  });
});
