import type { ListedPageKey } from '../site.constants';

/** The links of the header, in their order. */
export const HEADER_LINKS = [
  { href: '/features', label: 'Features', page: 'features' },
  { href: '/guide', label: 'Guide', page: 'guide' },
] as const satisfies ReadonlyArray<{ href: string; label: string; page: ListedPageKey }>;
