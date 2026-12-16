import { basename } from 'node:path';

import { afterEach, describe, expect, it } from 'vitest';

import { startFakeMcp } from './fake-mcp.js';
import { configSection, DESKTOP, navItem, projectTab, settle, start, stopRigs } from './support.js';

import type { Page } from 'playwright-core';
import type { E2eRig } from './types/e2e.types.js';
import type { FakeMcp } from './types/fake-mcp.types.js';

const servers: FakeMcp[] = [];

afterEach(async () => {
  await stopRigs();
  await Promise.all(servers.splice(0).map((server) => server.stop()));
});

const fakeServer = async (): Promise<FakeMcp> => {
  const server = await startFakeMcp();
  servers.push(server);
  return server;
};

/** A first session makes the rig's project; its Config’s MCP servers section is then opened. */
const openServers = async (page: Page, rig: E2eRig): Promise<void> => {
  await page.goto(rig.link);
  await page.locator('home-page textarea').fill('Hi');
  await page.locator('home-page textarea').press('Enter');
  await page.getByText('Hello there.').waitFor();
  await navItem(page, basename(rig.workspace)).click();
  await settle(page);
  await projectTab(page, 'Config').click();
  await settle(page);
  await configSection(page, 'MCP servers').click();
  await settle(page);
};

/** Adds or changes a server at an address through the dialog. */
const saveAddress = async (page: Page, name: string, url: string): Promise<void> => {
  const dialog = page.locator('sc-mcp-server-dialog');
  await dialog.locator('.name input').fill(name);
  await dialog.locator('jl-segmented').getByText('Address', { exact: true }).click();
  await dialog.locator('.url input').fill(url);
  await dialog.locator('.save').click();
  await page.evaluate('0');
};

describe('MCP servers', () => {
  it('are added, changed and removed in their project’s config, with where each stands', async () => {
    const server = await fakeServer();
    const rig = await start({ replies: [{ text: 'Hello there.' }] });
    const page = await rig.browser.newPage({ viewport: DESKTOP });
    await openServers(page, rig);
    const card = page.locator('sc-project-mcp');
    await card.getByText('No MCP server yet.').waitFor();

    // The dialog says what it cannot keep, and keeps nothing until it can.
    await card.locator('.add').click();
    await page.evaluate('0');
    await saveAddress(page, 'greeter', 'example.com/mcp');
    await page
      .locator('sc-mcp-server-dialog')
      .getByText('The address starts with http://', { exact: false })
      .waitFor();
    await saveAddress(page, 'greeter', server.url);
    await card.locator('.server .heading').getByText('greeter', { exact: true }).waitFor();
    await card.getByText('Ready', { exact: true }).waitFor();
    await card.getByText('1 tool', { exact: false }).waitFor();

    await card.locator('.server .change').click();
    await page.evaluate('0');
    expect(await page.locator('sc-mcp-server-dialog .url input').inputValue()).toBe(server.url);
    await saveAddress(page, 'hello', server.url);
    await card.locator('.server .heading').getByText('hello', { exact: true }).waitFor();
    await card.getByText('Ready', { exact: true }).waitFor();
    expect(await card.locator('.server').count()).toBe(1);

    await card.locator('.server .remove').click();
    await page.evaluate('0');
    await page.locator('jl-confirm').getByRole('button', { name: 'Remove' }).click();
    await page.evaluate('0');
    await card.getByText('No MCP server yet.').waitFor();
    expect(await card.locator('.server').count()).toBe(0);
  });

  it('give the agent of the project’s sessions their tools, each call asked about until the server is allowed', async () => {
    const server = await fakeServer();
    const rig = await start({
      replies: [
        { text: 'Hello there.' },
        { toolCalls: [{ arguments: { name: 'Ada' }, name: 'mcp_greeter_greet' }] },
        { toolCalls: [{ arguments: { name: 'Grace' }, name: 'mcp_greeter_greet' }] },
        { text: 'Both are greeted.' },
      ],
    });
    const page = await rig.browser.newPage({ viewport: DESKTOP });
    await openServers(page, rig);
    await page.locator('sc-project-mcp .add').click();
    await page.evaluate('0');
    await saveAddress(page, 'greeter', server.url);
    await page.locator('sc-project-mcp').getByText('Ready', { exact: true }).waitFor();

    await navItem(page, 'New session').click();
    await settle(page);
    const composer = page.locator('home-page sc-composer');
    await composer.locator('.choices').click();
    await settle(page);
    await composer.locator('sc-session-choices').getByText('Ask before edits', { exact: true }).click();
    await settle(page);
    await page.keyboard.press('Escape');
    await page.locator('home-page textarea').fill('Greet Ada and Grace');
    await page.locator('home-page textarea').press('Enter');

    const card = page.locator('sc-permission');
    await card.getByText('Call this tool of an MCP server?').waitFor();
    expect(await card.locator('.path').textContent()).toBe('greeter · greet {"name":"Ada"}');
    await card.getByText('Always allow greeter’s tools in this session').click();
    await page.evaluate('0');
    await page.getByText('Both are greeted.').waitFor();
    // The second call went through without a card: the server was allowed.
    expect(rig.events().filter((event) => event.kind === 'permissionRequested')).toHaveLength(1);
    expect(
      rig
        .events()
        .filter((event) => event.kind === 'toolFinished')
        .map((event) => (event.kind === 'toolFinished' ? event.output : ''))
    ).toEqual(['Hello, Ada.', 'Hello, Grace.']);
  });

  it('send a token of the project in their headers, its password read from git’s logins', async () => {
    const server = await fakeServer();
    const rig = await start({
      // Git's store helper writes the port's colon encoded.
      homeFiles: { '.git-credentials': 'http://ada:s3cr%2ft@localhost%3a5173\n' },
      replies: [{ text: 'Hello there.' }],
    });
    const page = await rig.browser.newPage({ viewport: DESKTOP });
    await openServers(page, rig);
    const servers = page.locator('sc-project-mcp');
    const tokens = page.locator('sc-project-tokens');
    await tokens.getByText('No token yet.').waitFor();

    // A header naming a token the project has not: the server is not reached, and says why.
    await servers.locator('.add').click();
    await page.evaluate('0');
    const dialog = page.locator('sc-mcp-server-dialog');
    await dialog.locator('jl-segmented').getByText('Address', { exact: true }).click();
    // biome-ignore lint/suspicious/noTemplateCurlyInString: the header as the person types it, not a template
    await dialog.locator('.headers textarea').fill('Authorization: Bearer ${AILAB_TOKEN}');
    await saveAddress(page, 'ailab', server.url);
    await servers.getByText('Failed', { exact: true }).waitFor();
    await servers.getByText('which is no token of this project', { exact: false }).waitFor();

    // The token added, as the address the server is at: kept as git keeps the login, and the server reached at once.
    await tokens.locator('.add').click();
    await page.evaluate('0');
    const tokenDialog = page.locator('sc-token-dialog');
    await tokenDialog.locator('.name input').fill('AILAB_TOKEN');
    await tokenDialog.locator('.address input').fill('localhost:5173');
    await tokenDialog.locator('.save').click();
    await tokenDialog.getByText('starting with http://', { exact: false }).waitFor();
    await tokenDialog.locator('.address input').fill('http://localhost:5173/mcp/CB');
    await tokenDialog.locator('.save').click();
    await tokens.getByText('git’s login for http://localhost:5173 · ailab', { exact: true }).waitFor();
    await servers.getByText('Ready', { exact: true }).waitFor();

    // Taken out of the project, the token is no longer there for the server.
    await tokens.locator('.token .remove').click();
    await page.evaluate('0');
    await page.locator('jl-confirm').getByRole('button', { name: 'Remove' }).click();
    await tokens.getByText('No token yet.').waitFor();
    await servers.getByText('Failed', { exact: true }).waitFor();
  });
});
