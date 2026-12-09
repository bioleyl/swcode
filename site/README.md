# swcode's website

The site at <https://bioleyl.github.io/swcode/>: a home page that presents swcode, a features page that details each feature, and a guide to using it. Its pages
are [Jadis](https://bioleyl.github.io/jadis/) components built from [jlib](https://bioleyl.github.io/jlib/)'s, rendered
to static HTML at build time (`@jadis/core/server` over happy-dom): they paint before any script runs, search engines
read them, and Jadis takes them over in the browser, where the next page shows without a page load.

It is a package of its own, beside the app: its dependencies never enter swcode's.

```bash
cd site
npm install
npm run dev        # http://localhost:5320, pages rendered in the browser
npm run build      # the two Vite builds, then the prerender: dist/site is the whole site
npm run preview    # http://localhost:4320/swcode/, the build
npm run typecheck
npm run images     # the WebP screenshots and the social picture, again from ../docs/*.png
```

Biome is the repository's (`npx biome check site` from the root).

## How a page is made

1. `src/routes.ts` is the one route table: the browser's router and the prerender both read it.
2. `npm run build` builds the browser's code into `dist/site` and the render into `dist/server/entry-server.js`.
3. `scripts/prerender.ts` installs happy-dom as Node's DOM and renders each route: `index.html`, `features.html`, `guide.html` (which
   GitHub Pages serves at `/swcode/guide`) and `404.html` (which it answers unknown addresses with). Each shadow root
   is written as declarative shadow DOM, linking one stylesheet that holds every component's CSS. It also writes
   `sitemap.xml`, `robots.txt` and `.nojekyll`, then removes `dist/server`.
4. In the browser, `src/entry-client.ts` mounts the router on the prerendered page; links to the site's pages are
   followed without a page load.

The site is served under `/swcode/` (`SITE_BASE`, from Vite's `base`): links to its own pages go through `siteHref()`.
A page's sections live in its shadow root, where the browser does not look for `#id`: `followHash()` scrolls to them.

## Where things are

| | |
|---|---|
| `src/site.constants.ts` | The site's address, its pages and their paths, external links, the install command |
| `src/page-meta.constants.ts` | Each page's title and description |
| `src/pages/home/` | The home page; its cards and lists are in `home-page.constants.ts` |
| `src/pages/features/` | The features page: a section per feature (`/features#plans`), which each home card links to; the sections are in `features-page.constants.ts` |
| `src/pages/guide/` | The guide; its sections, commands and tables are in `guide-page.constants.ts` |
| `src/layout/` | The frame: `site-root` (header, page, footer), the header on jlib's `JlNavbar` |
| `src/components/` | `screen-shot` (light and dark, with `srcset`), `feature-card`, `flow-diagram` |
| `src/styles/` | `global.css` (fonts, jlib's tokens) and `page.css`, what each page's shadow root starts from |
| `public/` | Served as they are: the icons and `images/`, made by `npm run images` |

Colours, spaces, radii and fonts are jlib's `--jl-*` tokens, so the site follows the system's light or dark theme
like the app.

## Publishing

`.github/workflows/site.yml` builds the site and publishes it on GitHub Pages when a push to `main` changes `site/`,
or when run by hand. The repository's Pages source must be **GitHub Actions** (Settings → Pages), set once.

When the app's look changes, run `npm run screenshots` at the repository's root (`e2e/screenshots.ts` drives the real app on the e2e rig, with a scripted model, and writes `docs/screenshot-*-{light,dark}.png`, which the README uses too), then `npm run images` here. A screenshot on the site opens full screen when pressed (`src/components/screen-shot.tsx`, a jlib dialog made at the first press), at its full size: `npm run images` makes each one up to its original width.
