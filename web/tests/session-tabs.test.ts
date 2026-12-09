import { describe, expect, it } from 'vitest';

import {
  sessionTabKey,
  sessionTabs,
  tabAfterClosing,
  tabKeyLabel,
  tabsOf,
  withoutTab,
  withTab,
} from '../src/lib/project/session-tabs';
import { nextNeedingYou, nowSessions } from '../src/lib/session-lights';

import type { SessionStatus, SessionSummary } from '../../shared/protocol/session.schema';

const AT = '2026-12-08T09:00:00.000Z';
const LATER = '2026-12-08T09:05:00.000Z';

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
  title: `Title ${id}`,
  updatedAt: LATER,
  workspace: `/home/me/${id}-project`,
  ...extra,
});

const press = (code: string, modifiers: Partial<KeyboardEvent> = {}) => ({
  altKey: true,
  code,
  ctrlKey: false,
  metaKey: false,
  shiftKey: false,
  ...modifiers,
});

const ids = (sessions: readonly SessionSummary[]): string[] => sessions.map((each) => each.id);

describe('nowSessions', () => {
  it('lists what needs the person, then what works, then what is done and not seen, newest first in each', () => {
    const sessions = [
      session('done', 'idle'),
      session('seen', 'idle'),
      session('work1', 'working'),
      session('wait', 'waiting'),
      session('work2', 'working'),
    ];
    const seen = { done: AT, seen: LATER };
    expect(ids(nowSessions(sessions, seen))).toEqual(['wait', 'work1', 'work2', 'done']);
  });

  it('counts a session whose subagents still work as working, and leaves a workflow step to its run', () => {
    const sessions = [
      session('agents', 'idle', { subagents: 2 }),
      session('step', 'working', { workflowStepId: 's' }),
    ];
    expect(ids(nowSessions(sessions, { agents: LATER }))).toEqual(['agents']);
  });

  it('is empty when everything was seen', () => {
    expect(nowSessions([session('a', 'idle')], { a: LATER })).toEqual([]);
    expect(nowSessions([], {})).toEqual([]);
  });
});

describe('nextNeedingYou', () => {
  const now = [session('w1', 'waiting'), session('w2', 'waiting'), session('busy', 'working')];

  it('goes to the next session waiting for the person, round to the first', () => {
    expect(nextNeedingYou(now, 'w1')?.id).toBe('w2');
    expect(nextNeedingYou(now, 'w2')?.id).toBe('w1');
  });

  it('starts at the first waiting one from a session that does not wait', () => {
    expect(nextNeedingYou(now, 'busy')?.id).toBe('w1');
    expect(nextNeedingYou(now, '')?.id).toBe('w1');
  });

  it('has none when nothing waits, or only the session shown does', () => {
    expect(nextNeedingYou([session('busy', 'working')], '')).toBeUndefined();
    expect(nextNeedingYou([session('w1', 'waiting')], 'w1')).toBeUndefined();
  });
});

describe('the tab list', () => {
  it('adds a session once, at the end', () => {
    expect(withTab([], 'a')).toEqual(['a']);
    expect(withTab(['a', 'b'], 'c')).toEqual(['a', 'b', 'c']);
    expect(withTab(['a', 'b'], 'a')).toEqual(['a', 'b']);
  });

  it('closes a tab, and drops those whose session is gone', () => {
    expect(withoutTab(['a', 'b'], 'a')).toEqual(['b']);
    expect(tabsOf(['a', 'b', 'c'], new Set(['c', 'a']))).toEqual(['a', 'c']);
  });

  it('shows the tab after the closed one, else the one before, else none', () => {
    expect(tabAfterClosing(['a', 'b', 'c'], 'b')).toBe('c');
    expect(tabAfterClosing(['a', 'b', 'c'], 'c')).toBe('b');
    expect(tabAfterClosing(['a'], 'a')).toBeUndefined();
  });

  it('names Alt+1 to Alt+9 on the first nine tabs only', () => {
    expect(tabKeyLabel(0)).toBe('Alt+1');
    expect(tabKeyLabel(8)).toBe('Alt+9');
    expect(tabKeyLabel(9)).toBeUndefined();
  });
});

describe('sessionTabs', () => {
  const link = (id: string): string => `#/sessions/${id}`;

  it('draws each tab with its session, its place, its light, and a hint with its state in words and its key', () => {
    const lists = { seen: { b: AT }, sessions: [session('a', 'waiting'), session('b', 'idle')] };
    expect(sessionTabs(['b', 'a'], lists, link)).toEqual([
      {
        description: 'b-project',
        hint: 'Title b · b-project · Done, not seen · Alt+1',
        href: '#/sessions/b',
        icon: 'message-done',
        id: 'b',
        label: 'Title b',
      },
      {
        description: 'a-project',
        hint: 'Title a · a-project · Needs you · Alt+2',
        href: '#/sessions/a',
        icon: 'message-waiting',
        id: 'a',
        label: 'Title a',
      },
    ]);
  });

  it('leaves out a tab whose session is not listed yet, and keys the others by their place', () => {
    const lists = { seen: { a: LATER }, sessions: [session('a', 'idle')] };
    const tabs = sessionTabs(['new', 'a'], lists, link);
    expect(tabs.map((tab) => [tab.id, tab.hint, tab.icon])).toEqual([
      ['a', 'Title a · a-project · Alt+1', 'message'],
    ]);
  });

  it('keys the first nine tabs only', () => {
    const sessions = Array.from({ length: 10 }, (_, index) => session(`s${index}`, 'idle'));
    const seen = Object.fromEntries(sessions.map((each) => [each.id, LATER]));
    const tabs = sessionTabs(ids(sessions), { seen, sessions }, link);
    expect(tabs[8]?.hint).toContain('Alt+9');
    expect(tabs[9]?.hint).toBe('Title s9 · s9-project');
  });
});

describe('sessionTabKey', () => {
  it('reads Alt and a digit as a tab by its place, on any layout', () => {
    expect(sessionTabKey(press('Digit1'))).toEqual({ index: 0, kind: 'tab' });
    expect(sessionTabKey(press('Digit9'))).toEqual({ index: 8, kind: 'tab' });
  });

  it('reads Alt+N as the next session that needs the person', () => {
    expect(sessionTabKey(press('KeyN'))).toEqual({ kind: 'nextNeedingYou' });
  });

  it('ignores the same keys without Alt, or with another modifier such as AltGr', () => {
    expect(sessionTabKey(press('Digit1', { altKey: false }))).toBeUndefined();
    expect(sessionTabKey(press('Digit1', { ctrlKey: true }))).toBeUndefined();
    expect(sessionTabKey(press('KeyN', { shiftKey: true }))).toBeUndefined();
    expect(sessionTabKey(press('Digit0'))).toBeUndefined();
    expect(sessionTabKey(press('KeyK'))).toBeUndefined();
  });
});
