/** The site's name, as titles and shared links say it. */
export const SITE_NAME = 'swcode';

/** Where the site is published, without the trailing slash: canonical links and the sitemap are absolute. */
export const SITE_URL = 'https://bioleyl.github.io/swcode';

/** The path the site is served under: `/swcode/` on GitHub Pages, `/` in development (vite.config.ts). */
export const SITE_BASE = import.meta.env.BASE_URL;

/** The element the router mounts the pages on. */
export const APP_ID = 'app';

export const PAGE_KEYS = ['home', 'features', 'guide', 'notFound'] as const;
export type PageKey = (typeof PAGE_KEYS)[number];
export type ListedPageKey = Exclude<PageKey, 'notFound'>;

/** Each page's path under the site's base. */
export const PAGE_PATH = {
  features: '/features',
  guide: '/guide',
  home: '/',
} as const satisfies Record<ListedPageKey, string>;

/** The route that answers every other path: it comes last. */
export const NOT_FOUND_ROUTE = '/:rest';

/** The file the not-found page is written to: GitHub Pages answers unknown addresses with it. */
export const NOT_FOUND_FILE = '404.html';

/** Each page's tag: the router and the frame know a page by it. */
export const PAGE_SELECTOR = {
  features: 'features-page',
  guide: 'guide-page',
  home: 'home-page',
  notFound: 'not-found-page',
} as const satisfies Record<PageKey, string>;

export const SITE_ROOT_SELECTOR = 'site-root';

const REPO_URL = 'https://github.com/bioleyl/swcode';
const LATEST_DOWNLOAD = `${REPO_URL}/releases/latest/download`;

/** Where the site sends people outside of it. */
export const EXTERNAL_URL = {
  android: `${LATEST_DOWNLOAD}/swcode-android.apk`,
  bubblewrap: 'https://github.com/containers/bubblewrap',
  changelog: `${REPO_URL}/blob/main/CHANGELOG.md`,
  issues: `${REPO_URL}/issues`,
  jadis: 'https://bioleyl.github.io/jadis/',
  jlib: 'https://bioleyl.github.io/jlib/',
  license: `${REPO_URL}/blob/main/LICENSE`,
  llamaServer: 'https://github.com/ggml-org/llama.cpp/tree/master/tools/server',
  mcp: 'https://modelcontextprotocol.io',
  releases: `${REPO_URL}/releases/latest`,
  repo: REPO_URL,
  skillsSh: 'https://skills.sh',
  swcodeBase: `${REPO_URL}/blob/main/plugins/swcode-base/skills/swcode-base/SKILL.md`,
  syware: 'https://www.syware.ch',
  tailscale: 'https://tailscale.com',
  windows: `${LATEST_DOWNLOAD}/swcode-desktop.exe`,
} as const;

/** The one line that installs swcode on Linux and WSL. */
export const INSTALL_COMMAND = 'curl -fsSL https://raw.githubusercontent.com/bioleyl/swcode/main/install.sh | sh';

/** The pictures every page's head names. */
export const IMAGE = {
  social: 'images/social.png',
} as const;
