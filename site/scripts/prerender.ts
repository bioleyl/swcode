// Writes every page of the site as HTML into dist/site, with the components' stylesheet, the sitemap and robots.txt,
// then removes dist/server, which only served the render: dist/site is then the whole site. Runs after both Vite
// builds (npm run build).
import { mkdir, readFile, rm, writeFile } from 'node:fs/promises';
import { dirname, join } from 'node:path';
import { pathToFileURL } from 'node:url';

import { installServerDom, releaseDocumentCaches, uninstallServerDom } from './server-dom.ts';

import type { ServerEntry, StyleFile } from '../src/types/entry-server.types.ts';

const CLIENT_DIR = 'dist/site';
const SERVER_DIR = 'dist/server';
const SERVER_ENTRY = `${SERVER_DIR}/entry-server.js`;
const SHELL_FILE = 'index.html';
const SITEMAP_FILE = 'sitemap.xml';
const ROBOTS_FILE = 'robots.txt';
/** GitHub Pages runs Jekyll on what it publishes unless told not to, and Jekyll leaves out files starting with `_`. */
const NO_JEKYLL_FILE = '.nojekyll';
const SITE_BASE = process.env.SITE_BASE ?? '/swcode/';
const ENTRY_FUNCTIONS = [
  'prerenderTargets',
  'renderPage',
  'isShell',
  'pageHtml',
  'sitemapXml',
  'robotsTxt',
] as const satisfies ReadonlyArray<keyof ServerEntry>;

const isServerEntry = (module: unknown): module is ServerEntry =>
  typeof module === 'object'
  && module !== null
  && ENTRY_FUNCTIONS.every((name) => typeof Reflect.get(module, name) === 'function');

async function loadEntry(): Promise<ServerEntry> {
  // The bundle only exists during npm run build, which removes it once the pages are written.
  const module: unknown = await import(pathToFileURL(SERVER_ENTRY).href).catch((error: unknown) => {
    throw new Error(`${SERVER_ENTRY} could not be loaded: run npm run build`, { cause: error });
  });
  if (!isServerEntry(module)) {
    throw new Error(`${SERVER_ENTRY} does not export the prerender's functions: run npm run build`);
  }
  return module;
}

/** Vite's index.html, which the home page takes the place of: a second prerender would find a page, not the shell. */
async function readShell(entry: ServerEntry): Promise<string> {
  const built = await readFile(join(CLIENT_DIR, SHELL_FILE), 'utf8');
  if (!entry.isShell(built)) {
    throw new Error(`${CLIENT_DIR}/${SHELL_FILE} is already a page, not Vite's shell: run npm run build`);
  }
  return built;
}

async function writeOutput(file: string, content: string): Promise<void> {
  const path = join(CLIENT_DIR, file);
  await mkdir(dirname(path), { recursive: true });
  await writeFile(path, content);
}

/** A stylesheet's address names the site's base; its file sits at the same path inside dist/site. */
const fileOfHref = (href: string): string => href.slice(SITE_BASE.length);

/** Each stylesheet once, however many pages link to it. */
async function writeStyles(styles: ReadonlyArray<StyleFile>, written: Set<string>): Promise<void> {
  for (const style of styles.filter((candidate) => !written.has(candidate.href))) {
    await writeOutput(fileOfHref(style.href), style.css);
    written.add(style.href);
  }
}

async function prerender(): Promise<void> {
  installServerDom();
  const entry = await loadEntry();
  const shell = await readShell(entry);
  const writtenStyles = new Set<string>();
  // One page at a time: renders share the document.
  for (const target of entry.prerenderTargets()) {
    const page = await entry.renderPage(target.path);
    await writeOutput(target.file, entry.pageHtml(shell, page));
    await writeStyles(page.styles, writtenStyles);
    releaseDocumentCaches();
    console.log(`  ${target.path.padEnd(12)} → ${target.file}`);
  }
  console.log(`  ${writtenStyles.size} component stylesheets, shared by every page`);
  await writeOutput(SITEMAP_FILE, entry.sitemapXml());
  await writeOutput(ROBOTS_FILE, entry.robotsTxt());
  await writeOutput(NO_JEKYLL_FILE, '');
  await uninstallServerDom();
  await rm(SERVER_DIR, { force: true, recursive: true });
}

await prerender();
