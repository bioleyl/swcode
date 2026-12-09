import { expect } from 'vitest';

import { startRig } from './rig.js';

import type { Page } from 'playwright-core';
import type { E2eRig } from './types/e2e.types.js';

export const DESKTOP = { height: 900, width: 1440 };
// Wide enough for the side panel, which leaves the composer 650 pixels.
export const LAPTOP = { height: 900, width: 1280 };
export const PHONE = { height: 844, width: 390 };
export const GREET = 'export const greet = (name: string) => "Hello, " + name;\n';

/** Reads greet.ts, asks to edit it, then answers: the flow the session tests start from. */
export const EDIT_FLOW = {
  files: { 'src/greet.ts': GREET },
  replies: [
    { toolCalls: [{ arguments: { path: 'src/greet.ts' }, name: 'read' }] },
    { toolCalls: [{ arguments: { newString: 'Hi', oldString: 'Hello', path: 'src/greet.ts' }, name: 'edit' }] },
    { text: 'Done: it says **Hi** now.' },
  ],
};

const rigs: E2eRig[] = [];

export const start = async (options: Parameters<typeof startRig>[0]): Promise<E2eRig> => {
  const rig = await startRig(options);
  rigs.push(rig);
  return rig;
};

/** Stops every rig the file started: each test file registers it with `afterEach`. */
export const stopRigs = async (): Promise<void> => {
  await Promise.all(rigs.splice(0).map((rig) => rig.stop()));
};

// Run in the page: the tests are typed for Node, and these few expressions need no more.
const PAGE_OVERFLOW = 'document.documentElement.scrollWidth - window.innerWidth';

/** How much wider than the screen the page is: nothing should ever scroll sideways. */
export const overflow = (page: Page) => page.evaluate(PAGE_OVERFLOW);

/**
 * An item of the navigation down the side, by its label: a project, a session under it, a link of the nav's own. The
 * Now section's rows, which repeat a session and name its project, are `nowItem`'s.
 */
export const navItem = (page: Page, label: string) =>
  page.locator('sc-nav jl-side-nav .item:not([data-id^="now:"])').getByText(label, { exact: true });

/** A session's row in the navigation's Now section, by its title. */
export const nowItem = (page: Page, title: string) =>
  page.locator('sc-nav jl-side-nav .item[data-id^="now:"]').filter({ hasText: title });

/** The settings' cog, at the foot of the navigation. */
export const settingsLink = (page: Page) => page.locator('sc-nav .settings');

/**
 * The number a page shows to pair with a computer, as the person types it there: read from the command it shows, which
 * `swcode pair` would run.
 */
export const shownPairNumber = async (page: Page, selector = 'sc-connect .connect-command'): Promise<string> => {
  const command = page.locator(selector);
  await expect.poll(async () => (await command.textContent()) ?? '').toMatch(/^swcode pair \d{6}$/);
  return ((await command.textContent()) ?? '').replace('swcode pair ', '').trim();
};

/** Makes a number wait on a daemon, as `swcode pair <number>` does on its computer. */
export async function expectPairNumber(link: string, number: string): Promise<void> {
  const address = new URL(link);
  const response = await fetch(`${address.origin}/api/pairing/pending`, {
    body: JSON.stringify({ number }),
    headers: {
      authorization: `Bearer ${address.searchParams.get('token') ?? ''}`,
      'content-type': 'application/json',
    },
    method: 'POST',
  });
  expect(response.ok).toBe(true);
}

/** The style of the first shape of a navigation item's icon, by the start of its id: its light's fill, or none. */
export const navIconFill = (page: Page, id: string) =>
  page.locator(`sc-nav .item[data-id^="${id}"] svg > *`).first().getAttribute('style');

/** A tab of the project page, by its label. */
export const projectTab = (page: Page, label: string) =>
  page.locator('project-page jl-tabs').getByRole('tab', { exact: true, name: label });

/** A section of the project's Config, by its label in the outline: New sessions, Trust and sandbox, Schedules… */
export const configSection = (page: Page, label: string) =>
  page.locator('project-page jl-outline.outline').getByText(label, { exact: true });

/** A tab of a phone's bar under the page, by its label. */
export const tab = (page: Page, label: string) => page.locator('jl-tab-bar').getByText(label, { exact: true });

// Two frames: the router has the next page, and the outlet decided when it shows.
const NEXT_FRAMES = 'new Promise((done) => requestAnimationFrame(() => requestAnimationFrame(done)))';
// The pages the router shows.
const PAGES = 'home-page, session-page, sessions-page, project-page, settings-page, workflows-page';

/**
 * A click is delivered on the next command in headless Chromium; a page it opens shows once it has its data, the
 * one before staying meanwhile (jlib's page outlet): both are in the document until then.
 */
export const settle = async (page: Page) => {
  await page.evaluate('0');
  await page.evaluate(NEXT_FRAMES);
  await expect.poll(() => page.locator(PAGES).count()).toBe(1);
};

/** The side panel's parts, as its segments name them before their count. */
const PANEL_PART_LABELS = {
  activity: 'Activity',
  health: 'Health',
  pins: 'Pins',
  terminals: 'Terminals',
} as const;

/**
 * Shows one part of the side panel: opens the panel when it is closed (it is while nothing is live), then picks the
 * part's segment. A part already shown is left alone, so a test may call it before every press on what is inside.
 */
export const openPanelPart = async (page: Page, part: keyof typeof PANEL_PART_LABELS): Promise<void> => {
  const panel = page.locator('session-page sc-side-panel');
  if (!(await panel.isVisible())) {
    await page.locator('session-page .panel-toggle').click();
    await settle(page);
  }
  const label = new RegExp(`^${PANEL_PART_LABELS[part]}( \\d+)?$`);
  await panel.locator('jl-segmented.parts').getByRole('radio', { name: label }).click();
  await settle(page);
};

/** In a session that asks before edits, picked in the composer's panel: new ones run everything. */
export async function askForTheEdit(page: Page): Promise<void> {
  const composer = page.locator('home-page sc-composer');
  await composer.locator('.choices').click();
  await settle(page);
  await composer.locator('sc-session-choices').getByText('Ask before edits', { exact: true }).click();
  await settle(page);
  expect(await composer.locator('.summary').textContent()).toContain('Ask before edits');
  await page.keyboard.press('Escape');
  await page.locator('home-page textarea').fill('Make greet say Hi');
  await page.locator('home-page textarea').press('Enter');
  await page.getByText('Edit this file?').waitFor();
}
