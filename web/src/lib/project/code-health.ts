import type { SegmentedOption } from '@syware/jlib';
import type {
  ArchitectureProblem,
  ArchitectureRule,
  ArchitectureThreshold,
} from '../../../../shared/protocol/architecture.schema';
import type { CodeHealthGroup, CodeHealthPreset } from '../../types/code-health.types';

/** The groups the analyses are listed in, by the daemon's ids; one it adds later goes under Other. */
const GROUPS: readonly { label: string; ids: readonly string[] }[] = [
  { ids: ['coupling', 'hotspot', 'knowledge'], label: 'History' },
  { ids: ['file-circle'], label: 'Structure' },
  { ids: ['layering', 'forbidden'], label: 'Your rules' },
  { ids: ['complexity', 'long', 'parameters', 'nesting', 'clone'], label: 'Functions' },
];
const OTHER = 'Other';

export const CODE_HEALTH_PRESETS: SegmentedOption<CodeHealthPreset>[] = [
  { label: 'Recommended', value: 'recommended' },
  { label: 'Strict', value: 'strict' },
  { label: 'Custom', value: 'custom' },
];

// Whether each preset turns an analysis on; Custom keeps what the person chose.
const PRESET_ON: Readonly<Record<CodeHealthPreset, (rule: ArchitectureRule) => boolean>> = {
  custom: (rule) => rule.on,
  recommended: (rule) => rule.recommended,
  strict: () => true,
};

/** The analyses in their groups, in the order the daemon lists them in each; an empty group is left out. */
export function groupedRules(rules: readonly ArchitectureRule[]): CodeHealthGroup[] {
  const known = new Set(GROUPS.flatMap((group) => group.ids));
  const groups = GROUPS.map((group) => ({
    label: group.label,
    rules: rules.filter((rule) => group.ids.includes(rule.id)),
  }));
  const other = { label: OTHER, rules: rules.filter((rule) => !known.has(rule.id)) };
  return [...groups, other].filter((group) => group.rules.length > 0);
}

/** The preset the analyses are in: Recommended or Strict when they match one exactly, else Custom. */
export function presetOf(rules: readonly ArchitectureRule[]): CodeHealthPreset {
  const matches = (preset: CodeHealthPreset): boolean =>
    rules.every((rule) => rule.on === PRESET_ON[preset](rule));
  if (matches('recommended')) {
    return 'recommended';
  }
  return matches('strict') ? 'strict' : 'custom';
}

/** What turning a preset on changes: each analysis to switch, and to what. */
export const presetChanges = (
  rules: readonly ArchitectureRule[],
  preset: CodeHealthPreset
): { ruleId: string; on: boolean }[] =>
  rules
    .filter((rule) => rule.on !== PRESET_ON[preset](rule))
    .map((rule) => ({ on: PRESET_ON[preset](rule), ruleId: rule.id }));

/** How many undecided problems the analyses the project reads find: the figure its tab and badge show. */
export const undecidedCount = (rules: readonly ArchitectureRule[]): number =>
  rules.filter((rule) => rule.on).reduce((total, rule) => total + rule.found, 0);

/** The problems still to decide on: an accepted one leaves the session's list and its count (the project's tab keeps it). */
export const openProblems = (problems: readonly ArchitectureProblem[]): ArchitectureProblem[] =>
  problems.filter((problem) => problem.decided !== 'accepted');

/** The thresholds one analysis reads by, shown on its row. */
export const thresholdsOf = (
  thresholds: readonly ArchitectureThreshold[],
  ruleId: string
): ArchitectureThreshold[] => thresholds.filter((limit) => limit.rule === ruleId);
