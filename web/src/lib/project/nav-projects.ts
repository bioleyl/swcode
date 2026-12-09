import { COMPUTER_COLORS } from '../../../../shared/protocol/desktop.schema';
import { NOW_LIGHTS, sessionLight } from './session-lights';

import type { ComputerColor } from '../../../../shared/protocol/desktop.schema';
import type { Project } from '../../../../shared/protocol/project.schema';
import type { SessionSummary } from '../../../../shared/protocol/session.schema';
import type { ProjectGroup } from '../../types/conversation.types';
import type { NavProjects } from '../../types/nav.types';

/** How many of a project's sessions the nav shows before "Show older". */
export const LATEST_SHOWN = 3;
/** A project nobody worked in for this long folds into the quiet ones, unless it is pinned. */
export const QUIET_DAYS = 14;

const MS_PER_MINUTE = 60_000;
const MINUTES_PER_HOUR = 60;
const HOURS_PER_DAY = 24;
const DAYS_PER_WEEK = 7;
const WEEKS_SHOWN = 5;
const MS_PER_DAY = MS_PER_MINUTE * MINUTES_PER_HOUR * HOURS_PER_DAY;
const MARK_LETTERS = 2;
// An older date, as short as a row's end can hold: `29 Oct`, `Oct 29`.
const OLD_DATE: Intl.DateTimeFormatOptions = { day: 'numeric', month: 'short' };
const WORD_BREAKS = /[\s._-]+/;
const HASH_FACTOR = 31;
// What tells two words of one name apart when it is written in camel case: `docuFeeder`.
const CAMEL_BREAK = /(?<=[a-z])(?=[A-Z])/;

/**
 * Each colour a project can take, as its mark's ground: the light theme's value of the computers' colours, dark enough
 * to carry white letters on either theme.
 */
export const PROJECT_COLOR_VALUES: Readonly<Record<ComputerColor, string>> = {
  amber: '#9a5b00',
  blue: '#0c72b0',
  green: '#17784a',
  orange: '#c2410c',
  pink: '#b0306a',
  red: '#b42318',
  slate: '#4b5563',
  teal: '#127a72',
  violet: '#6d4bd0',
};

/** A small, stable number for an id: the same project always gets the same colour. */
const hashOf = (text: string): number =>
  [...text].reduce((hash, letter) => (hash * HASH_FACTOR + letter.charCodeAt(0)) % Number.MAX_SAFE_INTEGER, 0);

/** A project's colour: the one the person gave it, else one picked from its id. */
export const projectColor = (project: Pick<Project, 'color' | 'id'>): ComputerColor =>
  project.color ?? COMPUTER_COLORS[hashOf(project.id) % COMPUTER_COLORS.length] ?? 'blue';

/** A project's mark: the first letters of its name's first two words (`docuteam-feeder` → `DF`), else its first two. */
export const projectMark = (name: string): string => {
  const words = name
    .split(WORD_BREAKS)
    .flatMap((word) => word.split(CAMEL_BREAK))
    .filter((word) => word !== '');
  const letters = words.length >= MARK_LETTERS ? words.map((word) => word.charAt(0)).join('') : (words[0] ?? name);
  return letters.slice(0, MARK_LETTERS).toUpperCase();
};

/** How long ago, in the fewest words a row's end holds: now, 4m, 2h, yesterday, 3d, 2w, else the date. */
export function shortAge(iso: string, now: Date): string {
  const minutes = Math.floor((now.getTime() - new Date(iso).getTime()) / MS_PER_MINUTE);
  if (minutes < 1) {
    return 'now';
  }
  if (minutes < MINUTES_PER_HOUR) {
    return `${minutes}m`;
  }
  const hours = Math.floor(minutes / MINUTES_PER_HOUR);
  if (hours < HOURS_PER_DAY) {
    return `${hours}h`;
  }
  const days = Math.floor(hours / HOURS_PER_DAY);
  if (days === 1) {
    return 'yesterday';
  }
  if (days < DAYS_PER_WEEK) {
    return `${days}d`;
  }
  const weeks = Math.floor(days / DAYS_PER_WEEK);
  return weeks < WEEKS_SHOWN ? `${weeks}w` : new Date(iso).toLocaleDateString(undefined, OLD_DATE);
}

/** When a project was last worked in: its newest session's activity, else when it was made. */
const lastWorked = (group: ProjectGroup, projects: readonly Project[]): string | undefined =>
  group.sessions[0]?.updatedAt ?? projects.find((project) => project.id === group.projectId)?.createdAt;

const isPinned = (group: ProjectGroup, projects: readonly Project[]): boolean =>
  projects.some((project) => project.id === group.projectId && project.pinned === true);

/** Whether a project has something going on: a session that works, waits, or is done and not seen. */
const isLive = (group: ProjectGroup, seen: Readonly<Record<string, string>>): boolean =>
  group.sessions.some((session) => NOW_LIGHTS.has(sessionLight(session, seen[session.id])));

/**
 * The projects as the nav lists them: the pinned ones; the others worked in lately, or with something going on, or
 * holding the page shown; and the quiet rest, folded. Each keeps the order it came in (worked in last first).
 */
export function navProjects(
  groups: readonly ProjectGroup[],
  lists: { projects: readonly Project[]; seen: Readonly<Record<string, string>> },
  shown: { now: Date; sessionId?: string; projectId?: string }
): NavProjects {
  const since = shown.now.getTime() - QUIET_DAYS * MS_PER_DAY;
  const holdsShown = (group: ProjectGroup): boolean =>
    group.projectId === shown.projectId || group.sessions.some((session) => session.id === shown.sessionId);
  const recent = (group: ProjectGroup): boolean => {
    const last = lastWorked(group, lists.projects);
    return last === undefined || new Date(last).getTime() >= since;
  };
  const pinned = groups.filter((group) => isPinned(group, lists.projects));
  const rest = groups.filter((group) => !isPinned(group, lists.projects));
  const awake = (group: ProjectGroup): boolean => recent(group) || isLive(group, lists.seen) || holdsShown(group);
  return { active: rest.filter(awake), pinned, quiet: rest.filter((group) => !awake(group)) };
}

/**
 * The sessions a project's row shows: its latest few, all of them once the person asked for the older ones, and the
 * one shown whatever its age, so the page shown always has its row.
 */
export function shownSessions(
  sessions: readonly SessionSummary[],
  expanded: boolean,
  shownId: string | undefined
): SessionSummary[] {
  if (expanded) {
    return [...sessions];
  }
  const latest = sessions.slice(0, LATEST_SHOWN);
  const shown = sessions.find((session) => session.id === shownId);
  return shown === undefined || latest.includes(shown) ? latest : [...latest, shown];
}

/**
 * What a project's row says under its name: who waits for the person, what works, what is done and not seen yet, else
 * how many sessions it has.
 */
export function projectState(sessions: readonly SessionSummary[], seen: Readonly<Record<string, string>>): string {
  const lights = sessions.map((session) => sessionLight(session, seen[session.id]));
  const waiting = lights.filter((light) => light === 'waiting').length;
  const working = lights.filter((light) => light === 'working').length;
  if (waiting > 0) {
    return waiting === 1 ? '1 needs you' : `${waiting} need you`;
  }
  if (working > 0) {
    return `${working} working`;
  }
  const done = lights.filter((light) => light === 'done').length;
  if (done > 0) {
    return `${done} done`;
  }
  return sessions.length === 1 ? '1 session' : `${sessions.length} sessions`;
}
