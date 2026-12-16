import { Jadis } from '@jadis/core';

import { EXTERNAL_URL } from '../site.constants';
import { siteHref } from '../site-paths';
import styles from './site-footer.css?inline';

/** The foot of every page: what swcode is, where its code is, and who makes it. */
export default class SiteFooter extends Jadis {
  static readonly selector = 'site-footer';

  templateHtml(): Node {
    return (
      <footer>
        <div class="container">
          <div class="about">
            <a class="brand" href={siteHref('/')}>
              <img src={siteHref('favicon.svg')} alt="" width={18} height={21} loading="lazy" />
              <span>swcode</span>
            </a>
            <p>A coding agent for the models you run yourself. Open source, MIT licensed.</p>
          </div>
          <nav aria-label="Footer">
            <div>
              <h2>Use it</h2>
              <a href={siteHref('/guide')}>Guide</a>
              <a href={siteHref('/guide#install')}>Install</a>
              <a href={EXTERNAL_URL.releases}>Releases</a>
              <a href={EXTERNAL_URL.changelog}>Changelog</a>
            </div>
            <div>
              <h2>Project</h2>
              <a href={EXTERNAL_URL.repo}>Source code</a>
              <a href={EXTERNAL_URL.issues}>Issues</a>
              <a href={EXTERNAL_URL.license}>MIT license</a>
            </div>
            <div>
              <h2>Built with</h2>
              <a href={EXTERNAL_URL.jadis}>Jadis</a>
              <a href={EXTERNAL_URL.jlib}>jlib</a>
              <a href={EXTERNAL_URL.syware}>SyWare</a>
            </div>
          </nav>
        </div>
      </footer>
    );
  }

  templateCss(): string {
    return styles;
  }
}

SiteFooter.register();
