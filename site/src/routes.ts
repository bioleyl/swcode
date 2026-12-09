import SiteRoot from './layout/site-root';
import FeaturesPage from './pages/features/features-page';
import GuidePage from './pages/guide/guide-page';
import HomePage from './pages/home/home-page';
import NotFoundPage from './pages/not-found/not-found-page';
import { NOT_FOUND_ROUTE, PAGE_KEYS, PAGE_PATH } from './site.constants';

import type { RouteDefinition } from '@jadis/core';
import type { PageKey } from './site.constants';

const PAGE_COMPONENT = {
  features: FeaturesPage,
  guide: GuidePage,
  home: HomePage,
  notFound: NotFoundPage,
} satisfies Record<PageKey, RouteDefinition['page']>;

const routeOf = (page: PageKey): RouteDefinition => ({
  options: { rootComponentSelector: SiteRoot.selector },
  page: PAGE_COMPONENT[page],
  path: page === 'notFound' ? NOT_FOUND_ROUTE : PAGE_PATH[page],
});

/**
 * The site's one route table: the browser's router follows it (entry-client.ts), the prerender renders from it
 * (entry-server.ts). The not-found route answers every path, so it comes last.
 */
// biome-ignore assist/source/useSortedKeys: the order of the routes is the order they are matched in
export const routes: Record<PageKey, RouteDefinition> = {
  home: routeOf('home'),
  features: routeOf('features'),
  guide: routeOf('guide'),
  notFound: routeOf('notFound'),
};

/** The page a route shows, from its name; a name the table does not hold is a mistake. */
export const pageOfRoute = (name: string): PageKey => {
  const page = PAGE_KEYS.find((key) => key === name);
  if (!page) {
    throw new Error(`No route of the table is named ${name}`);
  }
  return page;
};
