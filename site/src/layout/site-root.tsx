import { Jadis } from '@jadis/core';

import { pageKeyOf } from '../page-key';
import { SITE_ROOT_SELECTOR } from '../site.constants';
import SiteFooter from './site-footer';
import SiteHeader from './site-header';
import styles from './site-root.css?inline';

import type { PageKey } from '../site.constants';

/**
 * The frame of every page: the header, the page shown through the slot, the footer. The router makes it again with
 * each page, the page as its child: the header learns from it which link is current.
 */
export default class SiteRoot extends Jadis {
  static readonly selector = SITE_ROOT_SELECTOR;

  private readonly _refs = this.useRefs((ref) => ({
    main: ref('main'),
    skip: ref<HTMLAnchorElement>('.skip'),
  }));

  templateHtml(): Node {
    return (
      <>
        <a class="skip" href="#content">
          Skip to content
        </a>
        <SiteHeader page={this.pageShown()} />
        <main id="content" tabIndex={-1}>
          <slot />
        </main>
        <SiteFooter />
      </>
    );
  }

  /** The page in the slot, from its tag. */
  private pageShown(): PageKey {
    return pageKeyOf(this.firstElementChild);
  }

  templateCss(): string {
    return styles;
  }

  onConnect(): void {
    // The browser does not look for #content inside a shadow root: the skip link moves the focus itself.
    this.on(this._refs.skip, 'click', (event) => {
      event.preventDefault();
      this._refs.main.focus();
    });
  }
}

SiteRoot.register();
