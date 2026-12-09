import { Jadis } from '@jadis/core';
import { JlIcon } from '@syware/jlib';

import '../icons';
import styles from './feature-card.css?inline';

/** What the icon is drawn at, in pixels. */
const FEATURE_ICON_SIZE = 20;
const MORE_ICON_SIZE = 16;

/** One thing swcode does: an icon, a title and a short text, and the link to its details when there are some. */
export default class FeatureCard extends Jadis {
  static readonly selector = 'feature-card';

  icon = '';
  heading = '';
  text = '';
  /** Where the card leads: the card is a link when it is set. */
  href = '';

  templateHtml(): Node {
    const content = [
      <span class="icon">
        <JlIcon name={this.icon} size={FEATURE_ICON_SIZE} />
      </span>,
      <h3>{this.heading}</h3>,
      <p>{this.text}</p>,
    ];
    return this.href ? (
      <a class="card" href={this.href}>
        {content}
        <span class="more">
          See the details
          <JlIcon name="arrow-right" size={MORE_ICON_SIZE} />
        </span>
      </a>
    ) : (
      <article class="card">{content}</article>
    );
  }

  templateCss(): string {
    return styles;
  }
}

FeatureCard.register();
