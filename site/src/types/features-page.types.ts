import type { ShotName } from '../components/screen-shot.constants';
import type { FeatureId } from '../pages/features/features-page.constants';
import type { GuideSection } from '../pages/guide/guide-page.constants';

/** A drawing a feature can show in place of a screenshot. */
export type FeatureDiagram = 'computers';

/** One feature on the features page: what it is, what it does, and a screenshot when there is one. */
export interface FeatureSection {
  id: FeatureId;
  icon: string;
  heading: string;
  lead: string;
  points: ReadonlyArray<string>;
  shot?: ShotName;
  shotAlt?: string;
  /** A drawing shown in place of a screenshot. */
  diagram?: FeatureDiagram;
  /** The guide's section that says how to use it. */
  guide?: GuideSection;
}

/** Features shown together under one heading. */
export interface FeatureGroup {
  heading: string;
  lead: string;
  sections: ReadonlyArray<FeatureSection>;
}
