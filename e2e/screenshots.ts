// Takes the screenshots of the README and of the website (docs/screenshot-*.png) from the app as it is now: the e2e
// rig's daemon serving the built app, a fake llm-server playing scripted sessions in a project of real files with a
// git history, and Chromium shooting each scene light and dark. Run it with `npm run screenshots` after a change to
// how the app looks (`npm run screenshots -- workflow` takes one scene's); then `npm run images` in site/ makes the
// website's pictures from them.
import { execFileSync } from 'node:child_process';
import { readFileSync, rmSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';

import { DAEMON_BINARY, ROOT } from './e2e.constants.js';
import { startRig } from './rig.js';

import type { Page } from 'playwright-core';
import type { ScriptedReply } from './types/fake-llama.types.js';

const DOCS = join(ROOT, 'docs');
const DESKTOP = { height: 900, width: 1440 };
const FEATURE = { height: 800, width: 1280 };
const PHONE = { height: 844, width: 390 };
const DESKTOP_SCALE = 2;
const PHONE_SCALE = 3;
const THEMES = ['light', 'dark'] as const;
// Long enough to show subagents at work in a shot, short enough for the run.
const SUBAGENT_MS = 12_000;
const WAIT_MS = 30_000;
const SLOTS = 4;
// What a page needs once a click or a scroll went in: the next frames drawn, and jlib's page outlet settled.
const NEXT_FRAMES = 'new Promise((done) => requestAnimationFrame(() => requestAnimationFrame(done)))';
const SETTLE_MS = 400;

/** The project the sessions work in: a folder named like a person's, under the system's temporary folder. */
const PROJECT = join(tmpdir(), 'projects', 'acme-shop');

const CART = `export function subtotal(items) {
  return items.reduce((sum, item) => sum + item.price * item.quantity, 0);
}

export function total(items) {
  const sub = subtotal(items);
  return sub >= 50 ? sub : sub + 4.9;
}
`;

const CART_WITH_CODES = `const CODES = {
  SPRING20: { kind: 'percent', value: 20 },
  WELCOME5: { kind: 'amount', value: 5 },
};
const FREE_SHIPPING_FROM = 50;
const SHIPPING = 4.9;

const cents = (amount) => Math.round(amount * 100) / 100;

export function subtotal(items) {
  return items.reduce((sum, item) => sum + item.price * item.quantity, 0);
}

/** What a code takes off a subtotal: never more than the subtotal itself. */
export function discount(sub, code) {
  const found = CODES[code];
  if (!found) {
    return 0;
  }
  const off = found.kind === 'percent' ? (sub * found.value) / 100 : found.value;
  return Math.min(cents(off), sub);
}

export function total(items, code) {
  const sub = subtotal(items);
  const toPay = sub - discount(sub, code);
  return cents(toPay >= FREE_SHIPPING_FROM ? toPay : toPay + SHIPPING);
}
`;

const CART_TEST = `import assert from 'node:assert/strict';
import { test } from 'node:test';

import { total } from '../src/cart.js';

const shoes = [{ price: 60, quantity: 1 }];
const socks = [{ price: 8, quantity: 2 }];

test('adds up the items and ships for free from 50.00', () => {
  assert.equal(total(shoes), 60);
  assert.equal(total(socks), 20.9);
});

test('takes a percentage code off the subtotal', () => {
  assert.equal(total(shoes, 'SPRING20'), 52.9);
});

test('takes an amount code off, never below zero', () => {
  assert.equal(total([{ price: 3, quantity: 1 }], 'WELCOME5'), 4.9);
});

test('ignores a code it does not know', () => {
  assert.equal(total(shoes, 'NOPE'), 60);
});
`;

const FILES = {
  'AGENTS.md': '# acme-shop\n\nRun the tests with `node --test`.\n',
  'package.json': '{\n  "name": "acme-shop",\n  "type": "module",\n  "scripts": { "test": "node --test" }\n}\n',
  'src/cart.js': CART,
  'src/orders.js': 'export const orders = [];\n',
};

/** swcode-base in the home, as most people have it: the app then offers no install over the shots. */
const HOME_FILES = {
  '.agents/skills/swcode-base/SKILL.md': '---\nname: swcode-base\ndescription: Coding rules.\n---\n',
};

/** The daemon built as a release is, saying the version package.json gives: the app shows it at its foot. */
function buildDaemon(): void {
  const { version } = JSON.parse(readFileSync(join(ROOT, 'package.json'), 'utf8'));
  execFileSync(
    'go',
    ['build', '-ldflags', `-X swcode/daemon/version.Build=${version}`, '-o', DAEMON_BINARY, './cmd/swcode'],
    {
      cwd: ROOT,
      stdio: 'inherit',
    }
  );
}

const step = (content: string, status: string) => ({ content, status });
const plan = (...steps: Array<ReturnType<typeof step>>): ScriptedReply => ({
  toolCalls: [{ arguments: { steps }, name: 'plan' }],
});

const MAIN_ASK = 'Apply discount codes to the cart total: SPRING20 takes 20% off, WELCOME5 takes 5.00 off.';
const MAIN: ReadonlyArray<ScriptedReply> = [
  plan(
    step('Read the cart', 'in_progress'),
    step('Add the codes', 'pending'),
    step('Write the tests', 'pending'),
    step('Run the tests', 'pending')
  ),
  { toolCalls: [{ arguments: { path: 'src/cart.js' }, name: 'read' }] },
  { toolCalls: [{ arguments: { content: CART_WITH_CODES, path: 'src/cart.js' }, name: 'write' }] },
  { toolCalls: [{ arguments: { content: CART_TEST, path: 'test/cart.test.js' }, name: 'write' }] },
  { toolCalls: [{ arguments: { command: 'node --test' }, name: 'bash' }] },
  plan(
    step('Read the cart', 'completed'),
    step('Add the codes', 'completed'),
    step('Write the tests', 'completed'),
    step('Run the tests', 'completed')
  ),
  {
    text: [
      'Discount codes now come off the cart total.',
      '',
      '- **Percentage codes** such as `SPRING20` take their share of the subtotal, rounded to the cent.',
      '- **Amount codes** such as `WELCOME5` take their value off, never more than the subtotal.',
      '- **Free shipping** is decided on what is left to pay, so a code can bring an order back under 50.00.',
      '',
      'Four new tests in `test/cart.test.js` cover both kinds of code, and all of them pass.',
    ].join('\n'),
  },
];

const LOG_ASK = 'Why does checkout log the order twice?';
const CSV_ASK = 'Add a CSV export of the orders';
const SEARCH_ASK = 'Where are prices rounded, and where is shipping decided?';
const QUESTION_ASK = 'Add a coupon field to the checkout page';
const COMMAND_ASK = 'Update the dependencies';

// The subagents' tasks, told apart by a word their prompts start with.
const ROUNDING_TASK = 'ROUNDING';
const SHIPPING_TASK = 'SHIPPING';

const SCRIPTS: Readonly<Record<string, ReadonlyArray<ScriptedReply>>> = {
  [COMMAND_ASK]: [
    { toolCalls: [{ arguments: { command: 'npm outdated' }, name: 'bash' }] },
    { text: 'Everything is up to date.' },
  ],
  [CSV_ASK]: [{ text: 'Done: `exportOrders()` in `src/orders.js` writes them as CSV, a line per order.' }],
  [LOG_ASK]: [
    {
      text: 'The `submit` listener is registered twice: once on the form and once on its button. Keep the form’s.',
    },
  ],
  [MAIN_ASK]: MAIN,
  [QUESTION_ASK]: [
    {
      toolCalls: [
        {
          arguments: {
            questions: [
              {
                header: 'Placement',
                options: [
                  { description: 'Under the cart’s lines, before the total.', label: 'Above the total' },
                  { description: 'Folded behind a “Have a code?” link.', label: 'Behind a link' },
                  { description: 'On the payment step, beside the card fields.', label: 'At payment' },
                ],
                question: 'Where should the coupon field go?',
              },
            ],
          },
          name: 'question',
        },
      ],
    },
    { text: 'Placed above the total.' },
  ],
  [SEARCH_ASK]: [
    {
      toolCalls: [
        {
          arguments: { description: 'Find the rounding', prompt: `${ROUNDING_TASK}: where are prices rounded?` },
          name: 'agent',
        },
        {
          arguments: { description: 'Find the shipping', prompt: `${SHIPPING_TASK}: where is shipping decided?` },
          name: 'agent',
        },
      ],
    },
    { text: 'Prices are rounded in `cents()` and shipping is decided in `total()`, both in `src/cart.js`.' },
  ],
  [ROUNDING_TASK]: [
    { delayMs: SUBAGENT_MS, toolCalls: [{ arguments: { path: 'src', pattern: 'round' }, name: 'grep' }] },
    { text: 'In `cents()`, src/cart.js.' },
  ],
  [SHIPPING_TASK]: [
    { delayMs: SUBAGENT_MS, toolCalls: [{ arguments: { pattern: 'src/**/*.js' }, name: 'glob' }] },
    { text: 'In `total()`, src/cart.js.' },
  ],
};

const CHAT_ASK = 'Should my JSON API send ETag or Last-Modified?';
const CHAT_HANDLER_ASK = 'Show me the handler in Go';
const CHAT_SCRIPTS: Readonly<Record<string, ReadonlyArray<ScriptedReply>>> = {
  [CHAT_ASK]: [
    {
      text: [
        'Send an **ETag**: a JSON resource rarely has a meaningful modification time, and a hash of the body is exact.',
        '',
        '| | ETag | Last-Modified |',
        '| --- | --- | --- |',
        '| Precision | exact, per byte | one second |',
        '| Computed from | the body (a hash) | a stored date |',
        '| Request header | `If-None-Match` | `If-Modified-Since` |',
        '| Safe updates | `If-Match` | `If-Unmodified-Since`, coarse |',
        '',
        'Send both only if you already keep an `updated_at`.',
      ].join('\n'),
    },
    {
      text: [
        'Hash the JSON you are about to send, and answer `304` when the client already has it:',
        '',
        '```go',
        'func (h *Handler) getOrder(w http.ResponseWriter, r *http.Request) {',
        '\tbody, err := json.Marshal(h.orders.Find(r.PathValue("id")))',
        '\tif err != nil {',
        '\t\thttp.Error(w, "no such order", http.StatusNotFound)',
        '\t\treturn',
        '\t}',
        '\tsum := sha256.Sum256(body)',
        '\tetag := `"` + hex.EncodeToString(sum[:8]) + `"`',
        '\tw.Header().Set("ETag", etag)',
        '\tw.Header().Set("Cache-Control", "no-cache")',
        '\tif r.Header.Get("If-None-Match") == etag {',
        '\t\tw.WriteHeader(http.StatusNotModified)',
        '\t\treturn',
        '\t}',
        '\tw.Write(body)',
        '}',
        '```',
        '',
        '`no-cache` lets clients keep the response but makes them ask first, and a `304` costs one hash and no body.',
      ].join('\n'),
    },
  ],
};

const sleep = (ms: number): Promise<void> => new Promise((done) => setTimeout(done, ms));

/** A click lands on the next command in headless Chromium, and a page it opens takes a moment to settle. */
async function settle(page: Page): Promise<void> {
  await page.evaluate('0');
  await page.evaluate(NEXT_FRAMES);
  await sleep(SETTLE_MS);
}

/** Shoots the page in each theme as docs/screenshot-<name>-<theme>.png. */
async function shoot(page: Page, name: string): Promise<void> {
  for (const theme of THEMES) {
    await page.emulateMedia({ colorScheme: theme });
    await settle(page);
    const file = join(DOCS, `screenshot-${name}-${theme}.png`);
    await page.screenshot({ path: file });
    console.log(`  ${file}`);
  }
  await page.emulateMedia({ colorScheme: 'light' });
}

async function newSession(page: Page, ask: string): Promise<void> {
  await page.locator('sc-nav').getByText('New session', { exact: true }).first().click();
  await settle(page);
  await page.locator('home-page textarea').fill(ask);
  await page.locator('home-page textarea').press('Enter');
  await settle(page);
}

/** Picks a permission mode in the new session's composer. */
async function pickMode(page: Page, mode: string): Promise<void> {
  await page.locator('sc-nav').getByText('New session', { exact: true }).first().click();
  await settle(page);
  const composer = page.locator('home-page sc-composer');
  await composer.locator('.choices').click();
  await settle(page);
  await composer.locator('sc-session-choices').getByText(mode, { exact: true }).click();
  await settle(page);
  await page.keyboard.press('Escape');
}

const gitIn = (folder: string, ...args: string[]): void => {
  execFileSync('git', ['-c', 'user.name=Dev', '-c', 'user.email=dev@example.com', ...args], { cwd: folder });
};

async function codeScenes(): Promise<void> {
  rmSync(PROJECT, { force: true, recursive: true });
  const rig = await startRig({
    files: FILES,
    homeFiles: HOME_FILES,
    replies: [],
    scripts: SCRIPTS,
    slots: SLOTS,
    workspace: PROJECT,
  });
  try {
    gitIn(PROJECT, 'init', '-q', '-b', 'main');
    gitIn(PROJECT, 'add', '-A');
    gitIn(PROJECT, 'commit', '-q', '-m', 'A cart and its orders');
    const page = await rig.browser.newPage({ deviceScaleFactor: DESKTOP_SCALE, viewport: FEATURE });
    await page.goto(rig.link);
    await page.locator('home-page textarea').waitFor();

    for (const ask of [LOG_ASK, CSV_ASK]) {
      await newSession(page, ask);
      await page
        .getByText(ask === LOG_ASK ? 'Keep the form’s.' : 'a line per order')
        .waitFor({ timeout: WAIT_MS });
    }

    await newSession(page, SEARCH_ASK);
    await page.getByText("Waiting for the subagents' reports").waitFor({ timeout: WAIT_MS });
    const panel = page.locator('session-page sc-side-panel');
    if (!(await panel.isVisible())) {
      await page.locator('session-page .panel-toggle').click();
      await settle(page);
    }
    await panel.getByText('Find the shipping').waitFor({ timeout: WAIT_MS });
    await shoot(page, 'subagents');
    await page.getByText('both in').waitFor({ timeout: SUBAGENT_MS * 3 });

    await newSession(page, QUESTION_ASK);
    const question = page.locator('sc-question');
    await question.getByText('Where should the coupon field go?').waitFor({ timeout: WAIT_MS });
    await shoot(page, 'question');
    await question.getByText('Above the total', { exact: true }).click();
    await settle(page);
    // A single question is sent by its pick; several wait for Send.
    const send = question.locator('.send button');
    if (await send.isVisible()) {
      await send.click();
    }
    await page.getByText('Placed above the total.').waitFor({ timeout: WAIT_MS });

    await pickMode(page, 'Ask before commands');
    await page.locator('home-page textarea').fill(COMMAND_ASK);
    await page.locator('home-page textarea').press('Enter');
    const permission = page.locator('sc-permission');
    await permission.getByText('Run this command?').waitFor({ timeout: WAIT_MS });
    await shoot(page, 'permission');
    await permission.locator('.allow').click();
    await page.getByText('Everything is up to date.').waitFor({ timeout: WAIT_MS });

    await pickMode(page, 'Run everything');
    await page.locator('home-page textarea').fill(MAIN_ASK);
    await page.locator('home-page textarea').press('Enter');
    await page.getByText('all of them pass').waitFor({ timeout: WAIT_MS });
    await settle(page);

    await page.locator('sc-conversation .checkpoint .changes').last().click();
    await page
      .locator('sc-checkpoint-diff jl-dialog')
      .getByText('src/cart.js')
      .first()
      .waitFor({ timeout: WAIT_MS });
    await shoot(page, 'changes');
    await page.keyboard.press('Escape');
    await settle(page);

    await page.locator('session-page .review').click();
    await page.locator('sc-review').getByText('test/cart.test.js').first().waitFor({ timeout: WAIT_MS });
    await shoot(page, 'review');
    await page.keyboard.press('Escape');
    await settle(page);

    const session = page.url();
    await page.setViewportSize(DESKTOP);
    if (!(await panel.isVisible())) {
      await page.locator('session-page .panel-toggle').click();
    }
    await settle(page);
    await shoot(page, 'code');

    const phone = await rig.browser.newPage({ deviceScaleFactor: PHONE_SCALE, viewport: PHONE });
    await phone.goto(rig.link);
    await phone.goto(session);
    await phone.getByText('all of them pass').waitFor({ timeout: WAIT_MS });
    await shoot(phone, 'phone');
  } finally {
    await rig.stop();
  }
}

const WORKFLOW_ASK = 'Make me a feature team: a PO, a developer and a reviewer';
const WORKFLOW_NAME = 'Feature team';
const WORKFLOW = {
  description: 'A PO writes the tickets, Dev builds each one, Review sends it back until it holds.',
  edges: [
    { from: 'po', to: 'dev' },
    { from: 'dev', to: 'review' },
    { from: 'review', port: 'fix', to: 'dev' },
    { from: 'review', port: 'pass', to: 'check' },
    { from: 'check', port: 'more', to: 'dev' },
    { from: 'check', port: 'done', to: 'end' },
  ],
  name: WORKFLOW_NAME,
  steps: [
    {
      id: 'po',
      name: 'PO',
      prompt: 'Split the brief into small tickets, each with what done looks like, and hand the first to Dev.',
      role: 'You are the product owner: you write tickets a developer can finish in one sitting.',
    },
    {
      id: 'dev',
      name: 'Dev',
      prompt: 'Implement the ticket you are handed, with its tests, and hand it to Review.',
      role: 'You are the developer: small changes, tests first.',
    },
    {
      exits: [
        { id: 'fix', label: 'Fix needed', when: 'a test fails or the review finds a problem' },
        { id: 'pass', label: 'Passed', when: 'it tests and reads cleanly' },
      ],
      id: 'review',
      name: 'Review',
      prompt: 'Run the tests and review the diff. Send it back to Dev with what to fix, or pass it on.',
      role: 'You are the reviewer: you read every line and run every test.',
    },
    {
      exits: [
        { id: 'more', label: 'Another ticket', when: 'a ticket is left' },
        { id: 'done', label: 'Done', when: 'every ticket is validated' },
      ],
      id: 'check',
      name: 'PO check',
      prompt: 'Check the work against its ticket. Hand Dev the next ticket, or finish.',
      role: 'You are the product owner again: you accept what meets the ticket.',
    },
  ],
};
const WORKFLOW_REPLIES: ReadonlyArray<ScriptedReply> = [
  { toolCalls: [{ arguments: WORKFLOW, name: 'workflow' }] },
  { text: 'I proposed the Feature team: confirm it in Workflows.' },
];

/** A workflow the agent proposed, confirmed in its editor: its graph, with the step that goes two ways open. */
async function workflowScene(): Promise<void> {
  rmSync(PROJECT, { force: true, recursive: true });
  const rig = await startRig({
    files: FILES,
    homeFiles: HOME_FILES,
    replies: WORKFLOW_REPLIES,
    workspace: PROJECT,
  });
  try {
    gitIn(PROJECT, 'init', '-q', '-b', 'main');
    gitIn(PROJECT, 'add', '-A');
    gitIn(PROJECT, 'commit', '-q', '-m', 'A cart and its orders');
    const page = await rig.browser.newPage({ deviceScaleFactor: DESKTOP_SCALE, viewport: FEATURE });
    await page.goto(rig.link);
    await page.locator('home-page textarea').fill(WORKFLOW_ASK);
    await page.locator('home-page textarea').press('Enter');
    await page.getByText('confirm it in Workflows').waitFor({ timeout: WAIT_MS });

    await page.goto(`${rig.link}#/workflows`);
    await settle(page);
    await page.locator('workflows-page .workflows').getByRole('link', { name: WORKFLOW_NAME }).click();
    await settle(page);
    await page.locator('workflows-page .confirm').click();
    await page.locator('workflows-page .draft-badge').waitFor({ state: 'hidden', timeout: WAIT_MS });
    await settle(page);
    // The step with two outputs, open beside the graph, says best what a workflow is.
    const graph = page.locator('workflows-page jl-flow');
    await graph.evaluate((flow) => flow.scrollIntoView({ block: 'center' }));
    await graph.getByText('Review', { exact: true }).click();
    await settle(page);
    await graph.evaluate((flow) => flow.scrollIntoView({ block: 'center' }));
    await shoot(page, 'workflow');
  } finally {
    await rig.stop();
  }
}

async function chatScene(): Promise<void> {
  const rig = await startRig({ homeFiles: HOME_FILES, replies: [], scripts: CHAT_SCRIPTS });
  try {
    const page = await rig.browser.newPage({ deviceScaleFactor: DESKTOP_SCALE, viewport: DESKTOP });
    await page.goto(rig.link);
    await page.locator('home-page textarea').waitFor();
    await page.locator('sc-nav jl-segmented').getByRole('radio', { name: 'Chat' }).click();
    await settle(page);
    const composer = page.locator('new-chat-page sc-composer textarea');
    await composer.fill(CHAT_ASK);
    await composer.press('Enter');
    await page.getByText('Send both only if').waitFor({ timeout: WAIT_MS });
    const followUp = page.locator('session-page sc-composer textarea');
    await followUp.fill(CHAT_HANDLER_ASK);
    await followUp.press('Enter');
    await page.getByText('costs one hash').waitFor({ timeout: WAIT_MS });
    await shoot(page, 'chat');
  } finally {
    await rig.stop();
  }
}

/** The scenes by name: `tsx e2e/screenshots.ts workflow` takes only that one's pictures, all of them without a name. */
const SCENES = { chat: chatScene, code: codeScenes, workflow: workflowScene } as const;
const isScene = (name: string): name is keyof typeof SCENES => name in SCENES;

const asked = process.argv.slice(2);
const unknown = asked.filter((name) => !isScene(name));
if (unknown.length > 0) {
  throw new Error(`No scene ${unknown.join(', ')}: the scenes are ${Object.keys(SCENES).join(', ')}.`);
}
buildDaemon();
for (const name of asked.length > 0 ? asked.filter(isScene) : Object.keys(SCENES).filter(isScene)) {
  await SCENES[name]();
}
