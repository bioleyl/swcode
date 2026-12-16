import { Jadis } from '@jadis/core';
import { JlButton, JlNavbar } from '@syware/jlib';

import '../icons';

import { EXTERNAL_URL } from '../site.constants';
import { siteHref } from '../site-paths';
import { HEADER_LINKS } from './site-header.constants';
import styles from './site-header.css?inline';

import type { NavbarLink } from '@syware/jlib';
import type { PageKey } from '../site.constants';

const linksFor = (page: PageKey): Array<NavbarLink> =>
  HEADER_LINKS.map((link) => ({
    active: link.page === page,
    href: siteHref(link.href),
    label: link.label,
  }));

/** The bar at the top of every page: the brand, the links, the repository and the download. */
export default class SiteHeader extends Jadis {
  static readonly selector = 'site-header';

  page: PageKey = 'home';

  templateHtml(): Node {
    return (
      <JlNavbar sticky label="Main" links={linksFor(this.page)}>
        <a class="brand" slot="brand" href={siteHref('/')} aria-label="swcode, home">
          <img src={siteHref('favicon.svg')} alt="" width={22} height={26} />
          <span>swcode</span>
        </a>
        <div class="actions" slot="actions">
          <JlButton variant="ghost" icon="code-xml" label="GitHub" href={EXTERNAL_URL.repo} />
          <JlButton variant="primary" icon="download" label="Download" href={EXTERNAL_URL.releases} />
        </div>
      </JlNavbar>
    );
  }

  templateCss(): string {
    return styles;
  }
}

SiteHeader.register();
