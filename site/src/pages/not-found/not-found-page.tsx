import { Jadis } from '@jadis/core';
import { JlButton } from '@syware/jlib';

import '../../icons';

import { PAGE_SELECTOR } from '../../site.constants';
import { siteHref } from '../../site-paths';
import pageStyles from '../../styles/page.css?inline';
import styles from './not-found-page.css?inline';

/** Any address the site does not have: GitHub Pages answers it with 404.html, which is this page. */
export default class NotFoundPage extends Jadis {
  static readonly selector = PAGE_SELECTOR.notFound;

  templateHtml(): Node {
    return (
      <section class="section">
        <div class="container content">
          <p class="eyebrow">404</p>
          <h1>This page is not here</h1>
          <p class="lead">The address may be mistyped, or the page has moved.</p>
          <div class="actions">
            <JlButton variant="primary" label="Home page" href={siteHref('/')} />
            <JlButton icon="book-open" label="Guide" href={siteHref('/guide')} />
          </div>
        </div>
      </section>
    );
  }

  templateCss(): string {
    return pageStyles + styles;
  }
}

NotFoundPage.register();
