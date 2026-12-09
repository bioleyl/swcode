import { describe, expect, it } from 'vitest';

import {
  navProjects,
  projectColor,
  projectMark,
  projectState,
  shortAge,
  shownSessions,
} from '../src/lib/project/nav-projects';

import type { Project } from '../../shared/protocol/project.schema';
import type { SessionStatus, SessionSummary } from '../../shared/protocol/session.schema';
import type { ProjectGroup } from '../src/types/conversation.types';

const NOW = new Date('2026-12-08T12:00:00.000Z');
const MINUTE = 60_000;
const DAY = 24 * 60 * MINUTE;
const ago = (ms: number): string => new Date(NOW.getTime() - ms).toISOString();

const session = (id: string, status: SessionStatus, updatedAt = ago(MINUTE)): SessionSummary => ({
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
  updatedAt,
  workspace: '/home/me/p',
});

const project = (id: string, extra: Partial<Project> = {}): Project => ({
  createdAt: ago(30 * DAY),
  host: { kind: 'local' },
  id,
  name: id,
  path: `/home/me/${id}`,
  skillsOff: [],
  todos: [],
  ...extra,
});

const group = (id: string, sessions: SessionSummary[]): ProjectGroup => ({
  host: { kind: 'local' },
  name: id,
  path: `/home/me/${id}`,
  projectId: id,
  sessions,
});

const names = (groups: readonly ProjectGroup[]): string[] => groups.map((each) => each.name);

describe('projectMark', () => {
  it('takes the first letters of two words, in any spelling, else the first two letters', () => {
    expect(projectMark('docuteam-feeder')).toBe('DF');
    expect(projectMark('syware site')).toBe('SS');
    expect(projectMark('docuFeeder')).toBe('DF');
    expect(projectMark('swcode')).toBe('SW');
    expect(projectMark('x')).toBe('X');
  });
});

describe('projectColor', () => {
  it('keeps the colour the person gave, else picks the same one for the same id every time', () => {
    expect(projectColor({ color: 'teal', id: 'a' })).toBe('teal');
    expect(projectColor({ id: 'some-id' })).toBe(projectColor({ id: 'some-id' }));
  });
});

describe('shortAge', () => {
  it('says how long ago in the fewest words', () => {
    expect(shortAge(ago(10_000), NOW)).toBe('now');
    expect(shortAge(ago(4 * MINUTE), NOW)).toBe('4m');
    expect(shortAge(ago(120 * MINUTE), NOW)).toBe('2h');
    expect(shortAge(ago(DAY + MINUTE), NOW)).toBe('yesterday');
    expect(shortAge(ago(3 * DAY), NOW)).toBe('3d');
    expect(shortAge(ago(15 * DAY), NOW)).toBe('2w');
  });
});

describe('shownSessions', () => {
  const sessions = ['a', 'b', 'c', 'd', 'e'].map((id) => session(id, 'idle'));

  it('shows the latest three, all once asked, and the one shown whatever its age', () => {
    expect(shownSessions(sessions, false, undefined).map((each) => each.id)).toEqual(['a', 'b', 'c']);
    expect(shownSessions(sessions, true, undefined)).toHaveLength(5);
    expect(shownSessions(sessions, false, 'e').map((each) => each.id)).toEqual(['a', 'b', 'c', 'e']);
    expect(shownSessions(sessions, false, 'b').map((each) => each.id)).toEqual(['a', 'b', 'c']);
  });
});

describe('projectState', () => {
  it('says who waits, else what works, else what is done and not seen, else how many sessions', () => {
    expect(projectState([session('a', 'waiting'), session('b', 'working')], {})).toBe('1 needs you');
    expect(projectState([session('a', 'waiting'), session('b', 'waiting')], {})).toBe('2 need you');
    expect(projectState([session('a', 'working'), session('b', 'idle')], {})).toBe('1 working');
    expect(projectState([session('a', 'idle')], { a: ago(2 * MINUTE) })).toBe('1 done');
    expect(projectState([session('a', 'idle')], { a: ago(MINUTE) })).toBe('1 session');
    expect(projectState([], {})).toBe('0 sessions');
  });
});

describe('navProjects', () => {
  const old = ago(20 * DAY);
  const seen = { idle: old };

  it('keeps pinned projects apart and folds the ones nobody worked in lately', () => {
    const groups = [
      group('fresh', [session('f', 'idle')]),
      group('pinned', [session('p', 'idle', old)]),
      group('idle', [session('idle', 'idle', old)]),
      group('empty', []),
    ];
    const projects = [project('fresh'), project('pinned', { pinned: true }), project('idle'), project('empty')];
    const listed = navProjects(groups, { projects, seen }, { now: NOW });
    expect(names(listed.pinned)).toEqual(['pinned']);
    expect(names(listed.active)).toEqual(['fresh']);
    expect(names(listed.quiet)).toEqual(['idle', 'empty']);
  });

  it('keeps awake an old project that has something going on or holds the page shown', () => {
    const groups = [group('working', [session('w', 'working', old)]), group('shown', [session('s', 'idle', old)])];
    const projects = [project('working'), project('shown')];
    const listed = navProjects(groups, { projects, seen: { s: old } }, { now: NOW, sessionId: 's' });
    expect(names(listed.active)).toEqual(['working', 'shown']);
    expect(listed.quiet).toEqual([]);
  });

  it('counts a project made lately as awake, sessions or none', () => {
    const groups = [group('new', [])];
    const listed = navProjects(
      groups,
      { projects: [project('new', { createdAt: ago(DAY) })], seen },
      { now: NOW }
    );
    expect(names(listed.active)).toEqual(['new']);
  });
});
