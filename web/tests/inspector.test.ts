import { describe, expect, it } from 'vitest';

import { contextTone, partOptions } from '../src/lib/view/inspector';
import { sessionsLine } from '../src/lib/view/status-bar';

import type { SessionStatus, SessionSummary } from '../../shared/protocol/session.schema';

describe('partOptions', () => {
  it('always offers the activity, the other parts only when they have something, each named in a word', () => {
    expect(
      partOptions({ activity: 0, health: undefined, pins: 0, preview: undefined, terminals: undefined }).map(
        (each) => each.value
      )
    ).toEqual(['activity']);
    const all = partOptions({ activity: 2, health: 4, pins: 1, preview: 2, terminals: 0 });
    expect(all.map((each) => [each.value, each.label])).toEqual([
      ['activity', 'Activity'],
      ['terminals', 'Terminals'],
      ['pins', 'Pins'],
      ['preview', 'Preview'],
      ['health', 'Health'],
    ]);
  });
});

describe('contextTone', () => {
  it('warns past three quarters of the context and alarms past nine tenths', () => {
    expect(contextTone(10, undefined)).toBe('accent');
    expect(contextTone(50, 100)).toBe('accent');
    expect(contextTone(75, 100)).toBe('warn');
    expect(contextTone(90, 100)).toBe('danger');
  });
});

const session = (id: string, status: SessionStatus, extra: Partial<SessionSummary> = {}): SessionSummary => ({
  concise: false,
  host: { kind: 'local' },
  id,
  jobs: [],
  kind: 'code',
  mode: 'auto',
  pins: [],
  queued: [],
  queuedNow: false,
  status,
  subagents: 0,
  thinking: 'full',
  title: id,
  updatedAt: '2026-12-08T12:00:00.000Z',
  workspace: '/home/me/p',
  ...extra,
});

describe('sessionsLine', () => {
  it('says how many work and how many need the person, each only when there are some', () => {
    expect(sessionsLine([session('a', 'idle')])).toBe('');
    expect(sessionsLine([session('a', 'working'), session('b', 'waiting')])).toBe('1 working · 1 needs you');
    expect(sessionsLine([session('a', 'waiting'), session('b', 'waiting')])).toBe('2 need you');
  });

  it('counts a workflow through its run, not its steps', () => {
    expect(sessionsLine([session('a', 'working', { workflowStepId: 'dev' })])).toBe('');
  });
});
