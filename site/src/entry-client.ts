// The browser's side of the site: the router takes over the page the prerender wrote in #app, then shows every next
// page itself. Links to the site's pages are followed without loading a page (`links: true`).
import { Router } from '@jadis/core';

import { PAGE_META } from './page-meta.constants';
import { pageOfRoute, routes } from './routes';
import { APP_ID, SITE_BASE } from './site.constants';

import type { ActiveRoute } from '@jadis/core';

// The router lives as long as the page: nothing ever stops its listeners.
const forever = new AbortController().signal;

const showTitle = (route: ActiveRoute): void => {
  document.title = PAGE_META[pageOfRoute(route.name)].title;
};

/** A new page starts at the top, unless its address names a section: the page scrolls to it itself. */
const scrollToTop = (): void => {
  if (window.location.hash === '') {
    window.scrollTo({ top: 0 });
  }
};

const app = document.getElementById(APP_ID);
if (!app) {
  throw new Error(`The page has no #${APP_ID} to mount the site on`);
}
const router = new Router(routes, { baseUrl: SITE_BASE, links: true, mode: 'history' });
router.bus.register('change', showTitle, forever);
router.mountOn(app);
// Registered after the first page is shown: a reload keeps its scroll, a new page starts at the top.
router.bus.register('change', scrollToTop, forever);
