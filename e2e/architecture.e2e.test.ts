import { basename } from 'node:path';

import { afterEach, describe, expect, it } from 'vitest';

import {
  askForTheEdit,
  DESKTOP,
  EDIT_FLOW,
  GREET,
  navItem,
  openPanelPart,
  projectTab,
  settle,
  start,
  stopRigs,
} from './support.js';

import type { Page } from 'playwright-core';

afterEach(stopRigs);

// The analyses the daemon knows: files that change together, hotspots, knowledge concentration, layers, forbidden
// dependencies, complex and long functions, parameters, nesting, clones.
const ANALYSES = 11;
const HEALTH = 'project-page sc-code-health';

/** One analysis's switch in the project's Code health tab, by the daemon's id for it. */
const toggleOf = (page: Page, rule: string) =>
  page.locator(`${HEALTH} jl-switch.rule[data-rule="${rule}"]`).locator('input');

/** Opens the project's Code health tab from the nav. */
async function openHealth(page: Page, project: string): Promise<void> {
  await navItem(page, project).click();
  await settle(page);
  await projectTab(page, 'Code health').click();
  await settle(page);
}

describe('a project’s structure', () => {
  it('reads the analyses the person turns on, and says beside the session what they find', async () => {
    const rig = await start({
      ...EDIT_FLOW,
      files: {
        'src/daemon/store.ts': 'export const stored = 1;\n',
        'src/greet.ts': GREET,
        'src/web/page.ts': "import { stored } from '../daemon/store';\n\nexport const shown = stored;\n",
      },
    });
    const page = await rig.browser.newPage({ viewport: DESKTOP });
    await page.goto(rig.link);
    await askForTheEdit(page);
    await page.locator('sc-permission .allow button').click();
    await settle(page);
    await page.getByText('it says').waitFor();

    // The project's Code health tab lists every analysis, those a project reads from the start already on.
    const project = basename(rig.workspace);
    await openHealth(page, project);
    const switches = page.locator(`${HEALTH} jl-switch.rule`);
    await expect.poll(() => switches.count()).toBe(ANALYSES);
    expect(await toggleOf(page, 'coupling').isChecked()).toBe(true);
    expect(await toggleOf(page, 'complexity').isChecked()).toBe(true);
    expect(await toggleOf(page, 'forbidden').isChecked()).toBe(true);
    expect(await toggleOf(page, 'clone').isChecked()).toBe(false);

    // The forbidden dependencies are written in a dialog its row opens.
    await page.locator(`${HEALTH} jl-button.written[data-rule="forbidden"]`).click();
    const forbidden = page.locator(`${HEALTH} jl-dialog textarea`);
    await forbidden.fill('src/web -> src/daemon');
    const saved = page.waitForResponse(
      (response) => response.url().includes('/api/architecture/choice') && response.request().method() === 'POST'
    );
    await page.locator(`${HEALTH} jl-dialog .dialog-save`).click();
    expect((await saved).ok()).toBe(true);
    await settle(page);

    // An analysis that is off still says what it finds; turned on again, it stays on.
    await toggleOf(page, 'forbidden').click();
    await expect.poll(() => toggleOf(page, 'forbidden').isChecked()).toBe(false);
    await expect
      .poll(() => page.locator(`${HEALTH} .row:has([data-rule="forbidden"]) jl-badge.found`).count())
      .toBe(1);
    await toggleOf(page, 'forbidden').click();
    await expect.poll(() => toggleOf(page, 'forbidden').isChecked()).toBe(true);
    await page.reload();
    await settle(page);
    await expect.poll(() => toggleOf(page, 'forbidden').isChecked()).toBe(true);
    await page.locator(`${HEALTH} jl-button.written[data-rule="forbidden"]`).click();
    await expect
      .poll(() => page.locator(`${HEALTH} jl-dialog textarea`).inputValue())
      .toBe('src/web -> src/daemon');
    await page.locator(`${HEALTH} jl-dialog`).getByRole('button', { name: 'Close' }).first().click();
    await settle(page);

    // The session's own panel says what the analysis found, which rule it broke, and what may be done about it.
    await projectTab(page, 'Sessions').click();
    await settle(page);
    await page.locator('project-page sc-session-row').first().click();
    await settle(page);
    await openPanelPart(page, 'health');
    const problem = page.locator('session-page sc-side-panel .problems .problem');
    await expect.poll(() => problem.count()).toBe(1);
    expect(await problem.locator('.rule').textContent()).toBe('Forbidden dependencies');
    expect(await problem.locator('.said').textContent()).toContain('which the project forbids');
    // Accepting asks why; the problem then leaves the session's list, and the project keeps the reason.
    await problem.locator('jl-button.accept').click();
    const reason = page.locator('session-page sc-side-panel jl-dialog .accept-reason textarea');
    await reason.fill('the page shows what was stored');
    await page.locator('session-page sc-side-panel jl-dialog .accept-confirm').click();
    await expect.poll(() => problem.count()).toBe(0);

    // Another page keeps the session's panel open: what the project keeps anew reaches it without a reload.
    const sessionAddress = page.url();
    const watcher = await rig.browser.newPage({ viewport: DESKTOP });
    await watcher.goto(rig.link);
    await watcher.goto(sessionAddress);
    await settle(watcher);
    await openPanelPart(watcher, 'health');
    const watched = watcher.locator('session-page sc-side-panel .problems .problem');
    await expect.poll(() => watched.count()).toBe(0);

    // The project's Code health tab lists what was accepted and why, and takes it back.
    await openHealth(page, project);
    await page.locator(`${HEALTH} jl-accordion-item.accepted-item summary`).click();
    const accepted = page.locator(`${HEALTH} .accepted-problem`);
    await expect.poll(() => accepted.count()).toBe(1);
    expect(await accepted.locator('.said').textContent()).toContain('which the project forbids');
    expect(await accepted.locator('.reason').textContent()).toBe('the page shows what was stored');
    expect(await accepted.locator('.by').textContent()).toBe('Accepted by you');
    await accepted.locator('jl-button.unaccept').click();
    await expect.poll(() => accepted.count()).toBe(0);
    await expect.poll(() => watched.count()).toBe(1);
    await watcher.close();

    // A threshold the person changes, on its analysis's row, is kept, and reads the code again.
    const threshold = () => page.locator(`${HEALTH} jl-number-input.threshold[data-limit="complexPoints"] input`);
    const savedThreshold = page.waitForResponse(
      (response) => response.url().includes('/api/architecture/choice') && response.request().method() === 'POST'
    );
    await threshold().fill('2');
    await threshold().press('Enter');
    expect((await savedThreshold).ok()).toBe(true);
    await page.reload();
    await settle(page);
    await expect.poll(() => threshold().inputValue()).toBe('2');
  });

  it('turns a preset’s analyses on at once, and names the preset the switches match', async () => {
    const rig = await start({ replies: [{ text: 'Hello there.' }] });
    const page = await rig.browser.newPage({ viewport: DESKTOP });
    await page.goto(rig.link);
    await page.locator('home-page textarea').fill('Hi');
    await page.locator('home-page textarea').press('Enter');
    await page.getByText('Hello there.').waitFor();
    await openHealth(page, basename(rig.workspace));
    const preset = (name: string) => page.locator(`${HEALTH} jl-segmented.preset`).getByRole('radio', { name });
    const on = page.locator(`${HEALTH} jl-switch.rule input:checked`);
    await expect.poll(() => preset('Recommended').getAttribute('aria-checked')).toBe('true');

    await preset('Strict').click();
    await expect.poll(() => on.count()).toBe(ANALYSES);
    await expect.poll(() => preset('Strict').getAttribute('aria-checked')).toBe('true');

    // One switch turned by hand: the analyses match no preset any more.
    await toggleOf(page, 'clone').click();
    await expect.poll(() => preset('Custom').getAttribute('aria-checked')).toBe('true');

    await preset('Recommended').click();
    await expect.poll(() => toggleOf(page, 'clone').isChecked()).toBe(false);
    expect(await toggleOf(page, 'coupling').isChecked()).toBe(true);
  });
});
