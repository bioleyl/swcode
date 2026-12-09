import type { FeatureId } from '../pages/features/features-page.constants';

/** A card with an icon, a title and a short text. */
export interface IconCard {
  icon: string;
  heading: string;
  text: string;
}

/** A card of the home page, which opens its feature's section of the features page. */
export interface HomeCard extends IconCard {
  feature: FeatureId;
}

/** A platform swcode runs on, and the way to get it there: a download, or a section of the guide. */
export interface Platform extends IconCard {
  action: string;
  /** An address outside the site, or a path of the site (`/guide#install`). */
  href: string;
}
