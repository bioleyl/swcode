import { PAGE_KEYS, PAGE_SELECTOR } from './site.constants';

import type { PageKey } from './site.constants';

/** The page an element is, from its tag; anything else is the not-found page. */
export const pageKeyOf = (element: Element | null): PageKey =>
  PAGE_KEYS.find((key) => PAGE_SELECTOR[key] === element?.localName) ?? 'notFound';
