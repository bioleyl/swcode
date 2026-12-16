import { readFileSync } from 'node:fs';
import { join } from 'node:path';

import { afterEach, describe, expect, it } from 'vitest';

import { startFakeLab } from './fake-lab.js';
import {
  configSection,
  DESKTOP,
  navItem,
  overflow,
  PHONE,
  projectTab,
  settle,
  start,
  stopRigs,
} from './support.js';

import type { FakeLab } from './types/fake-lab.types.js';

const labs: FakeLab[] = [];

afterEach(async () => {
  await stopRigs();
  await Promise.all(labs.splice(0).map((lab) => lab.stop()));
});

const fakeLab = async (): Promise<FakeLab> => {
  const lab = await startFakeLab();
  labs.push(lab);
  return lab;
};

describe('a setup link', () => {
  it('pasted in the project dialog clones its project, connects it and proposes a first message', async () => {
    const lab = await fakeLab();
    const rig = await start({ replies: [{ text: 'Here is my plan.' }] });
    const page = await rig.browser.newPage({ viewport: DESKTOP });
    await page.goto(rig.link);
    await page.locator('home-page .new-project').click();
    await settle(page);
    const dialog = page.locator('sc-project-dialog');
    await dialog.locator('jl-segmented').getByText('From a link', { exact: true }).click();
    await page.evaluate('0');

    const confirm = dialog.locator('.confirm button');
    expect(await confirm.isDisabled()).toBe(true);
    await dialog.locator('.link input').fill('http://example.com/nothing');
    await dialog.locator('.link input').blur();
    await dialog.getByText('This is not a setup link', { exact: false }).waitFor();

    await dialog.locator('.link input').fill(lab.link);
    await dialog.getByText('The shop', { exact: true }).waitFor();
    await dialog.getByText(`Lab at ${lab.url} gives Ada this project.`, { exact: false }).waitFor();
    expect(await dialog.locator('.name input').inputValue()).toBe('SHOP');
    await dialog.locator('.name input').fill('shop');
    await dialog.getByText(`Clones into ${join(rig.workspace, 'shop')}`).waitFor();
    expect(lab.machines).toEqual([]);
    await dialog.locator('.confirm button', { hasText: 'Set up shop' }).click();

    // What the clone says of itself is the server's words: the person is asked, as for any folder already there.
    await page.locator('jl-confirm').getByText('Trust shop?').waitFor();
    await page.locator('jl-confirm').getByRole('button', { name: 'Trust this folder' }).click();
    await settle(page);
    expect(readFileSync(join(rig.workspace, 'shop', 'README.md'), 'utf8')).toBe('The shop.\n');
    expect(lab.machines).toHaveLength(1);

    const composer = page.locator('home-page textarea');
    await expect.poll(() => composer.inputValue()).toBe('Take the next ticket and show me your plan.');
    await composer.press('Enter');
    await page.getByText('Here is my plan.').waitFor();

    await navItem(page, 'shop').click();
    await settle(page);
    await projectTab(page, 'Config').click();
    await settle(page);
    await configSection(page, 'MCP servers').click();
    await settle(page);
    const servers = page.locator('sc-project-mcp');
    await servers.locator('.server .heading').getByText('lab-shop', { exact: true }).waitFor();
    await servers.getByText('Ready', { exact: true }).waitFor();
    await page.locator('sc-project-tokens').getByText(`git’s login for ${lab.url}`, { exact: false }).waitFor();
  });

  it('opened as an address shows what it sets up, and does nothing until the person agrees', async () => {
    const lab = await fakeLab();
    const rig = await start({ replies: [] });
    const page = await rig.browser.newPage({ viewport: PHONE });
    await page.goto(`${rig.link}#/connect/${encodeURIComponent(lab.link)}`);
    const dialog = page.locator('sc-project-dialog');
    await dialog.getByText('The shop', { exact: true }).waitFor();
    await dialog.locator('.confirm button', { hasText: 'Set up SHOP' }).waitFor();
    expect(await overflow(page)).toBe(0);
    expect(new URL(page.url()).hash).toBe('#/new');

    await dialog.locator('.cancel').click();
    await page.evaluate('0');
    expect(lab.machines).toEqual([]);
  });
});
