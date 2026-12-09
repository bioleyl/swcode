import { Jadis } from '@jadis/core';
import { JlButton, JlIcon } from '@syware/jlib';

import ComputersDiagram from '../../components/computers-diagram';
import ScreenShot from '../../components/screen-shot';
import '../../icons';

import { followHash } from '../../lib/section-scroll';
import { PAGE_SELECTOR } from '../../site.constants';
import { siteHref } from '../../site-paths';
import pageStyles from '../../styles/page.css?inline';
import { GUIDE_SECTION_LABEL } from '../guide/guide-page.constants';
import { FEATURE_GROUPS, FEATURE_SECTIONS } from './features-page.constants';
import styles from './features-page.css?inline';

import type { FeatureDiagram, FeatureGroup, FeatureSection } from '../../types/features-page.types';

/** How wide a feature's screenshot shows: half of the content on a wide screen, and the phone's own width. */
const SHOT_SIZES = '(min-width: 64rem) 40rem, 94vw';
const PHONE_SHOT_SIZES = '20rem';
const CHECK_ICON_SIZE = 18;
const FEATURE_ICON_SIZE = 20;
const INDEX_ICON_SIZE = 16;

/** The drawing each diagram name stands for. */
const DIAGRAM: Record<FeatureDiagram, () => Node> = {
  computers: () => <ComputersDiagram />,
};

/** A feature shows a picture beside its text when it has a screenshot or a drawing. */
const hasPicture = (section: FeatureSection): boolean =>
  section.shot !== undefined || section.diagram !== undefined;

const pictureOf = (section: FeatureSection): Node | null => {
  if (section.shot) {
    return (
      <ScreenShot
        shot={section.shot}
        sizes={section.shot === 'phone' ? PHONE_SHOT_SIZES : SHOT_SIZES}
        alt={section.shotAlt ?? ''}
      />
    );
  }
  return section.diagram ? DIAGRAM[section.diagram]() : null;
};

const iconOf = (section: FeatureSection, size: number): Node => (
  <span class="icon">
    <JlIcon name={section.icon} size={size} />
  </span>
);

const pointsOf = (section: FeatureSection): Node => (
  <ul class="checks">
    {section.points.map((point) => (
      <li>
        <JlIcon name="check" size={CHECK_ICON_SIZE} />
        <span>{point}</span>
      </li>
    ))}
  </ul>
);

const guideLinkOf = (section: FeatureSection): Node | null =>
  section.guide ? (
    <a class="guide-link" href={siteHref(`/guide#${section.guide}`)}>
      In the guide: {GUIDE_SECTION_LABEL[section.guide]}
      <JlIcon name="arrow-right" size={INDEX_ICON_SIZE} />
    </a>
  ) : null;

/** A feature with a picture: its text on one side, the picture on the other. */
const rowOf = (section: FeatureSection): Node => (
  <article class="row" id={section.id}>
    <div class="text">
      {iconOf(section, FEATURE_ICON_SIZE)}
      <h3>{section.heading}</h3>
      <p class="lead">{section.lead}</p>
      {pointsOf(section)}
      {guideLinkOf(section)}
    </div>
    {pictureOf(section)}
  </article>
);

/** A feature without a picture: a card of its own. */
const cardOf = (section: FeatureSection): Node => (
  <article class="card" id={section.id}>
    {iconOf(section, FEATURE_ICON_SIZE)}
    <h3>{section.heading}</h3>
    <p class="card-lead">{section.lead}</p>
    {pointsOf(section)}
    {guideLinkOf(section)}
  </article>
);

const groupOf = (group: FeatureGroup, index: number): Node => {
  const rows = group.sections.filter(hasPicture);
  const cards = group.sections.filter((section) => !hasPicture(section));
  return (
    <section class={index % 2 === 1 ? 'section alt' : 'section'}>
      <div class="container">
        <div class="heading">
          <h2>{group.heading}</h2>
          <p class="lead">{group.lead}</p>
        </div>
        <div class="rows">{rows.map(rowOf)}</div>
        {cards.length > 0 ? <div class="grid cards">{cards.map(cardOf)}</div> : null}
      </div>
    </section>
  );
};

/** Everything swcode does, a section each: the cards of the home page open their section here. */
export default class FeaturesPage extends Jadis {
  static readonly selector = PAGE_SELECTOR.features;

  templateHtml(): Node {
    return (
      <>
        <header class="intro">
          <div class="container">
            <p class="eyebrow">Features</p>
            <h1>Everything swcode does</h1>
            <p class="lead">
              A coding agent for the models you run yourself, and everything around it: the tools, the guard rails,
              git, your phone.
            </p>
            <nav class="index" aria-label="Features">
              {FEATURE_SECTIONS.map((section) => (
                <a href={`#${section.id}`}>
                  <JlIcon name={section.icon} size={INDEX_ICON_SIZE} />
                  {section.heading}
                </a>
              ))}
            </nav>
          </div>
        </header>
        {FEATURE_GROUPS.map(groupOf)}
        <section class="section">
          <div class="container end">
            <h2>Try it on your own project</h2>
            <div class="actions">
              <JlButton
                size="lg"
                variant="primary"
                icon="book-open"
                label="Get started"
                href={siteHref('/guide')}
              />
              <JlButton size="lg" icon="download" label="Download" href={siteHref('/guide#install')} />
            </div>
          </div>
        </section>
      </>
    );
  }

  templateCss(): string {
    return pageStyles + styles;
  }

  onConnect(): void {
    if (this.shadowRoot) {
      followHash(this.shadowRoot, this.killSignal);
    }
  }
}

FeaturesPage.register();
