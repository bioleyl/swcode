import { SITE_BASE, SITE_URL } from './site.constants';

/** A path of the site as a link writes it, under the base it is served from: `/guide#install` → `/swcode/guide#install`. */
export const siteHref = (path: string): string => `${SITE_BASE}${path.replace(/^\//, '')}`;

/** The same path, absolute: canonical links, the sitemap and shared pictures name the published site. */
export const absoluteUrl = (path: string): string => `${SITE_URL}/${path.replace(/^\//, '')}`;

/** A link that may lead out of the site or into it: a path of the site gets the base, an address stays as it is. */
export const linkHref = (href: string): string => (href.startsWith('/') ? siteHref(href) : href);
