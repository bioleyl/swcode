import { Jadis } from '@jadis/core';
import { JlDialog, JlIcon } from '@syware/jlib';

import '../icons';
import { siteHref } from '../site-paths';
import { DARK_MEDIA, FULL_SCREEN_SIZES, SHOT } from './screen-shot.constants';
import styles from './screen-shot.css?inline';

import type { ShotName, ShotTheme } from './screen-shot.constants';

const EXPAND_ICON_SIZE = 16;

const srcsetOf = (name: ShotName, theme: ShotTheme): string =>
  SHOT[name].widths
    .map((width) => `${siteHref(`images/${SHOT[name].file}-${theme}-${width}.webp`)} ${width}w`)
    .join(', ');

const srcOf = (name: ShotName, theme: ShotTheme): string =>
  siteHref(`images/${SHOT[name].file}-${theme}-${SHOT[name].widths[0]}.webp`);

/** The picture in the page's theme, at the size it shows: the browser picks the file from `sizes`. */
const pictureOf = (name: ShotName, alt: string, sizes: string, eager: boolean): Node => (
  <picture>
    <source media={DARK_MEDIA} srcset={srcsetOf(name, 'dark')} sizes={sizes} />
    <img
      src={srcOf(name, 'light')}
      srcset={srcsetOf(name, 'light')}
      sizes={sizes}
      alt={alt}
      width={SHOT[name].width}
      height={SHOT[name].height}
      loading={eager ? 'eager' : 'lazy'}
      decoding="async"
      attrs={eager ? { fetchpriority: 'high' } : {}}
    />
  </picture>
);

/**
 * A screenshot of swcode in the page's theme, light or dark as the system is, in a frame like the app's window. A press
 * opens it full screen, at its full size, in a dialog made at the first press: a page holds no hidden copy of it.
 */
export default class ScreenShot extends Jadis {
  static readonly selector = 'screen-shot';

  shot: ShotName = 'code';
  alt = '';
  /** How wide the picture shows, for the browser to pick its file: the `sizes` attribute. */
  sizes = '100vw';
  /** The first picture of a page loads at once; the others when they come near. */
  eager = false;

  private readonly _refs = this.useRefs((ref) => ({
    open: ref('button'),
  }));

  private _dialog: JlDialog | undefined;

  templateHtml(): Node {
    return (
      <button type="button" class={this.shot} aria-label={`Open full screen: ${SHOT[this.shot].title}`}>
        <figure>{pictureOf(this.shot, this.alt, this.sizes, this.eager)}</figure>
        <span class="expand" aria-hidden="true">
          <JlIcon name="maximize-2" size={EXPAND_ICON_SIZE} />
        </span>
      </button>
    );
  }

  templateCss(): string {
    return styles;
  }

  onConnect(): void {
    this.on(this._refs.open, 'click', () => this.dialog().show());
  }

  private dialog(): JlDialog {
    if (this._dialog) {
      return this._dialog;
    }
    const dialog = (
      <JlDialog class="full" size="full" heading={SHOT[this.shot].title} description={this.alt}>
        <div class={`full-picture ${this.shot}`}>{pictureOf(this.shot, this.alt, FULL_SCREEN_SIZES, true)}</div>
      </JlDialog>
    );
    this._dialog = dialog instanceof JlDialog ? dialog : undefined;
    this.shadowRoot?.append(dialog);
    return this.dialog();
  }
}

ScreenShot.register();
