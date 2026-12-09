import { describe, expect, it } from 'vitest';

import {
  groupedRules,
  openProblems,
  presetChanges,
  presetOf,
  thresholdsOf,
  undecidedCount,
} from '../src/lib/project/code-health';

import type {
  ArchitectureProblem,
  ArchitectureRule,
  ArchitectureThreshold,
} from '../../shared/protocol/architecture.schema';

const rule = (id: string, on: boolean, extra: Partial<ArchitectureRule> = {}): ArchitectureRule => ({
  found: 0,
  id,
  label: id,
  on,
  recommended: false,
  said: `${id} said`,
  ...extra,
});

const limit = (id: string, ruleId: string): ArchitectureThreshold => ({
  default: 1,
  id,
  label: id,
  rule: ruleId,
  said: id,
  value: 1,
  whole: true,
});

describe('groupedRules', () => {
  it('lists the analyses in their groups, leaves empty groups out, and puts an unknown one under Other', () => {
    const groups = groupedRules([
      rule('coupling', true),
      rule('complexity', false),
      rule('hotspot', true),
      rule('new', false),
    ]);
    expect(groups.map((group) => group.label)).toEqual(['History', 'Functions', 'Other']);
    expect(groups[0]?.rules.map((each) => each.id)).toEqual(['coupling', 'hotspot']);
    expect(groups[2]?.rules.map((each) => each.id)).toEqual(['new']);
  });
});

describe('presets', () => {
  const recommended = [rule('coupling', true, { recommended: true }), rule('clone', false)];

  it('names the preset the analyses match, else Custom', () => {
    expect(presetOf(recommended)).toBe('recommended');
    expect(presetOf([rule('coupling', true, { recommended: true }), rule('clone', true)])).toBe('strict');
    expect(presetOf([rule('coupling', false, { recommended: true }), rule('clone', true)])).toBe('custom');
  });

  it('switches only what the preset changes, and nothing for Custom', () => {
    expect(presetChanges(recommended, 'strict')).toEqual([{ on: true, ruleId: 'clone' }]);
    expect(presetChanges(recommended, 'recommended')).toEqual([]);
    expect(presetChanges(recommended, 'custom')).toEqual([]);
  });
});

describe('undecidedCount', () => {
  it('counts what the analyses the project reads find, not the ones it turned off', () => {
    expect(undecidedCount([rule('coupling', true, { found: 2 }), rule('long', false, { found: 5 })])).toBe(2);
  });
});

describe('thresholdsOf', () => {
  it('gives an analysis its own thresholds only', () => {
    const limits = [
      limit('hotspotChanges', 'hotspot'),
      limit('complexPoints', 'complexity'),
      limit('hotspotPoints', 'hotspot'),
    ];
    expect(thresholdsOf(limits, 'hotspot').map((each) => each.id)).toEqual(['hotspotChanges', 'hotspotPoints']);
    expect(thresholdsOf(limits, 'clone')).toEqual([]);
  });
});

describe('openProblems', () => {
  const problem = (id: string, extra: Partial<ArchitectureProblem> = {}): ArchitectureProblem => ({
    id,
    rule: 'coupling',
    said: `${id} said`,
    suggest: `${id} suggest`,
    ...extra,
  });

  it('leaves out the problems the person or the agent accepted', () => {
    const problems = [problem('one'), problem('two', { decided: 'accepted', reason: 'known' }), problem('three')];
    expect(openProblems(problems).map((each) => each.id)).toEqual(['one', 'three']);
  });
});
