// The prerender's side of the site: each page of the route table rendered to HTML at build time.
// scripts/prerender.ts sets up the DOM, loads this bundle and writes what it gives into dist/site.
import { createHash } from 'node:crypto';

import { renderRoute } from '@jadis/core/server';

import { PAGE_META } from './page-meta.constants';
import { pageOfRoute, routes } from './routes';
import { IMAGE, NOT_FOUND_FILE, PAGE_PATH, SITE_NAME } from './site.constants';
import { absoluteUrl, siteHref } from './site-paths';

import type { ListedPageKey, PageKey } from './site.constants';
import type { PrerenderTarget, RenderedPage, StyleFile } from './types/entry-server.types';

const HEAD_INDENT = '\n    ';

/** Where index.html, as Vite builds it, takes each page's head and body. */
const SHELL_MARK = {
  body: '<!--app-body-->',
  head: '<!--app-head-->',
} as const;

/** Where the components' stylesheet goes, named after a hash of its CSS: a new CSS, a new name. */
const STYLES_DIR = 'assets/styles';
const STYLE_HASH_LENGTH = 12;
const NO_INDEX = '<meta name="robots" content="noindex" />';

/** The size of the picture a shared link shows (scripts/make-images.ts). */
const SOCIAL_IMAGE_SIZE = { height: 630, width: 1200 } as const;
const SOCIAL_IMAGE_ALT = 'swcode in a project: the agent ran the tests it wrote and sums up its fix.';

const LISTED_PAGES: ReadonlyArray<ListedPageKey> = ['home', 'features', 'guide'];
const isListedPage = (page: PageKey): page is ListedPageKey => page !== 'notFound';

const escapeHtml = (text: string): string =>
  text.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;').replace(/"/g, '&quot;');

/** The file a path is written to: / → index.html, /guide → guide.html, which GitHub Pages serves at /guide. */
const fileOfPath = (path: string): string => (path === '/' ? 'index.html' : `${path.slice(1)}.html`);

const styleHrefOf = (css: string): string =>
  siteHref(`${STYLES_DIR}/${createHash('sha256').update(css).digest('hex').slice(0, STYLE_HASH_LENGTH)}.css`);

/** A listed page names its address; the not-found page asks search engines to leave it out. */
const indexingTags = (page: PageKey): Array<string> =>
  isListedPage(page)
    ? [
        `<link rel="canonical" href="${absoluteUrl(PAGE_PATH[page])}" />`,
        `<meta property="og:url" content="${absoluteUrl(PAGE_PATH[page])}" />`,
      ]
    : [NO_INDEX];

/** How the page shows when someone shares it. */
const socialTags = (title: string, description: string): Array<string> => {
  const image = absoluteUrl(IMAGE.social);
  return [
    '<meta property="og:type" content="website" />',
    `<meta property="og:site_name" content="${SITE_NAME}" />`,
    `<meta property="og:title" content="${title}" />`,
    `<meta property="og:description" content="${description}" />`,
    `<meta property="og:image" content="${image}" />`,
    `<meta property="og:image:width" content="${SOCIAL_IMAGE_SIZE.width}" />`,
    `<meta property="og:image:height" content="${SOCIAL_IMAGE_SIZE.height}" />`,
    `<meta property="og:image:alt" content="${escapeHtml(SOCIAL_IMAGE_ALT)}" />`,
    '<meta name="twitter:card" content="summary_large_image" />',
    `<meta name="twitter:title" content="${title}" />`,
    `<meta name="twitter:description" content="${description}" />`,
    `<meta name="twitter:image" content="${image}" />`,
  ];
};

const iconTags = (): Array<string> => [
  `<link rel="icon" href="${siteHref('favicon.svg')}" type="image/svg+xml" />`,
  `<link rel="icon" href="${siteHref('swcode.ico')}" sizes="48x48 32x32 16x16" />`,
  `<link rel="apple-touch-icon" href="${siteHref('apple-touch-icon.png')}" />`,
];

/** The page's stylesheet starts loading from the head: the shadow roots that link it wait for it. */
const preloadTags = (styles: ReadonlyArray<StyleFile>): Array<string> =>
  styles.map((style) => `<link rel="preload" as="style" href="${style.href}" />`);

const headOf = (page: PageKey, styles: ReadonlyArray<StyleFile>): string => {
  const title = escapeHtml(PAGE_META[page].title);
  const description = escapeHtml(PAGE_META[page].description);
  return [
    `<title>${title}</title>`,
    `<meta name="description" content="${description}" />`,
    ...indexingTags(page),
    ...socialTags(title, description),
    ...iconTags(),
    ...preloadTags(styles),
  ].join(HEAD_INDENT);
};

/** Every page, the not-found page included (404.html, which GitHub Pages answers unknown addresses with). */
export const prerenderTargets = (): Array<PrerenderTarget> => [
  ...LISTED_PAGES.map((page) => ({ file: fileOfPath(PAGE_PATH[page]), path: PAGE_PATH[page] })),
  { file: NOT_FOUND_FILE, path: `/${NOT_FOUND_FILE}` },
];

/**
 * Renders the page of a path. The component stylesheets are merged into one file, declared once, that every shadow
 * root of the page links to: a first render collects each component's CSS, a second renders the page against the
 * merged stylesheet.
 */
export async function renderPage(path: string): Promise<RenderedPage> {
  const collected = new Set<string>();
  await renderRoute(routes, path, {
    styles: (css) => {
      collected.add(css);
      return '';
    },
  });
  const css = Array.from(collected).join('\n');
  const href = styleHrefOf(css);
  const rendered = await renderRoute(routes, path, { styles: () => href });
  if (!rendered) {
    throw new Error(`No route answers ${path}`);
  }
  const files: Array<StyleFile> = [{ css, href }];
  return { body: rendered.body, head: headOf(pageOfRoute(rendered.route.name), files), styles: files };
}

/**
 * Whether an HTML text is index.html as Vite built it, with every mark a page fills in: not a page the prerender
 * already wrote over it, which `pageHtml` would leave unfilled without a word.
 */
export const isShell = (html: string): boolean => Object.values(SHELL_MARK).every((mark) => html.includes(mark));

// Replaced with functions: a replacement string would read `$&` or `$'` in the page as patterns.
export const pageHtml = (shell: string, page: RenderedPage): string =>
  shell.replace(SHELL_MARK.head, () => page.head).replace(SHELL_MARK.body, () => page.body);

export const sitemapXml = (): string =>
  [
    '<?xml version="1.0" encoding="UTF-8"?>',
    '<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">',
    ...LISTED_PAGES.map((page) => `  <url><loc>${absoluteUrl(PAGE_PATH[page])}</loc></url>`),
    '</urlset>',
    '',
  ].join('\n');

export const robotsTxt = (): string =>
  ['User-agent: *', 'Allow: /', `Sitemap: ${absoluteUrl('sitemap.xml')}`, ''].join('\n');
