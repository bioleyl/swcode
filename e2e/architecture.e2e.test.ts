import { basename } from 'node:path';

import { afterEach, describe, expect, it } from 'vitest';

import {
  askForTheEdit,
  configTab,
  DESKTOP,
  EDIT_FLOW,
  navItem,
  openPanelPart,
  projectTab,
  settle,
  start,
  stopRigs,
} from './support.js';

import type { Page } from 'playwright-core';

afterEach(stopRigs);

/** One of the Code health tab's own tabs: the analyses, the thresholds, or what was accepted. */
const architectureTab = (page: Page, label: string) =>
  page.locator('project-page sc-project-architecture jl-tabs').getByRole('tab', { exact: true, name: label });

// The analyses the daemon knows, in the order its catalogue lists them: circles, files, instability, hubs, layers,
// orphans, chains, twins, size, tests, complexity, long functions, parameters, nesting, coupling, hotspots, clones,
// knowledge concentration, stable dependencies, forbidden dependencies.
const ANALYSES = 20;
const ORPHANS = 5;
const COMPLEXITY = 10;
const HOTSPOTS = 15;
const FORBIDDEN = 19;

/** One analysis's switch in the project's Code health tab, by its place in the catalogue. */
const toggleOf = (page: Page, index: number) =>
  page.locator('project-page sc-project-architecture jl-switch.rule').nth(index).locator('input');

describe('a project’s structure', () => {
  it('reads the analyses the person turns on, and says beside the session what they find', async () => {
    const rig = await start(EDIT_FLOW);
    const page = await rig.browser.newPage({ viewport: DESKTOP });
    await page.goto(rig.link);
    await askForTheEdit(page);
    await page.locator('sc-permission .allow button').click();
    await settle(page);
    await page.getByText('it says').waitFor();

    // The project's Code health tab lists every analysis, the three the project reads already on.
    await navItem(page, basename(rig.workspace)).click();
    await settle(page);
    await projectTab(page, 'Config').click();
    await settle(page);
    await configTab(page, 'Code health').click();
    await settle(page);
    const switches = page.locator('project-page sc-project-architecture jl-switch.rule');
    await expect.poll(() => switches.count()).toBe(ANALYSES);
    expect(await toggleOf(page, 0).isChecked()).toBe(true);
    expect(await toggleOf(page, COMPLEXITY).isChecked()).toBe(true);
    expect(await toggleOf(page, HOTSPOTS).isChecked()).toBe(false);
    expect(await toggleOf(page, ORPHANS).isChecked()).toBe(false);

    // Turned on, an analysis reads what the project keeps: no reading of the code again, and it stays on.
    await toggleOf(page, ORPHANS).click();
    await expect.poll(() => toggleOf(page, ORPHANS).isChecked()).toBe(true);
    // The forbidden dependencies are kept with the analyses: the field is there once its analysis is on.
    await toggleOf(page, FORBIDDEN).click();
    const forbidden = page.locator('project-page sc-project-architecture .forbidden-input textarea');
    await forbidden.waitFor();
    await forbidden.fill('daemon -> web');
    const saved = page.waitForResponse(
      (response) => response.url().includes('/api/architecture/choice') && response.request().method() === 'POST'
    );
    await page.locator('project-page sc-project-architecture .keep-forbidden').click();
    expect((await saved).ok()).toBe(true);
    await page.reload();
    await settle(page);
    await projectTab(page, 'Config').click();
    await settle(page);
    await configTab(page, 'Code health').click();
    await settle(page);
    await expect.poll(() => toggleOf(page, ORPHANS).isChecked()).toBe(true);
    await expect.poll(() => toggleOf(page, FORBIDDEN).isChecked()).toBe(true);
    await expect
      .poll(() => page.locator('project-page sc-project-architecture .forbidden-input textarea').inputValue())
      .toBe('daemon -> web');

    // The session's own panel says what the analysis found, which rule it broke, and what may be done about it.
    await projectTab(page, 'Sessions').click();
    await settle(page);
    await page.locator('project-page sc-session-row').first().click();
    await settle(page);
    await openPanelPart(page, 'architecture-section');
    const problem = page.locator('session-page sc-side-panel .problems .problem');
    await expect.poll(() => problem.count()).toBe(1);
    expect(await problem.locator('.rule').textContent()).toBe('Orphans');
    expect(await problem.locator('.said').textContent()).toContain('nothing reaches into it');
    // Accepting asks why; the panel then says the problem is accepted, and the project keeps the reason.
    const accept = problem.locator('jl-button.accept');
    await accept.click();
    const reason = page.locator('session-page sc-side-panel jl-dialog .accept-reason textarea');
    await reason.fill('the folder is a way into the app');
    await page.locator('session-page sc-side-panel jl-dialog .accept-confirm').click();
    await expect.poll(() => accept.getAttribute('variant')).toBe('primary');
    await expect.poll(() => problem.locator('.reason').textContent()).toBe('the folder is a way into the app');

    // The project's Code health tab lists what was accepted and why, and takes it back.
    await navItem(page, basename(rig.workspace)).click();
    await settle(page);
    await projectTab(page, 'Config').click();
    await settle(page);
    await configTab(page, 'Code health').click();
    await settle(page);
    await architectureTab(page, 'Accepted problems').click();
    const accepted = page.locator('project-page sc-project-architecture .accepted-problem');
    await expect.poll(() => accepted.count()).toBe(1);
    expect(await accepted.locator('.said').textContent()).toContain('nothing reaches into it');
    expect(await accepted.locator('.reason').textContent()).toBe('the folder is a way into the app');
    expect(await accepted.locator('.by').textContent()).toBe('Accepted by you');
    await accepted.locator('jl-button.unaccept').click();
    await expect.poll(() => accepted.count()).toBe(0);

    // A threshold the person changes is kept, and reads the code again.
    await architectureTab(page, 'Thresholds').click();
    const threshold = page.locator('project-page sc-project-architecture jl-number-input.threshold').first();
    await threshold.locator('input').fill('2');
    await threshold.locator('input').press('Enter');
    const savedThreshold = page.waitForResponse(
      (response) => response.url().includes('/api/architecture/choice') && response.request().method() === 'POST'
    );
    await page.locator('project-page sc-project-architecture .keep-thresholds').click();
    expect((await savedThreshold).ok()).toBe(true);
    await page.reload();
    await settle(page);
    await projectTab(page, 'Config').click();
    await settle(page);
    await configTab(page, 'Code health').click();
    await settle(page);
    await architectureTab(page, 'Thresholds').click();
    await expect
      .poll(() =>
        page
          .locator('project-page sc-project-architecture jl-number-input.threshold')
          .first()
          .locator('input')
          .inputValue()
      )
      .toBe('2');
  });
});
