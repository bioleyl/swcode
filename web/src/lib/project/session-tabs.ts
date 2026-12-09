import { sessionPlaceName } from './session-kinds';
import { LIGHT_LABELS, litIcon, SESSION_ICON, sessionLight } from './session-lights';

import type { TabStripItem } from '@syware/jlib';
import type { SessionSummary } from '../../../../shared/protocol/session.schema';
import type { NavLists } from '../../types/nav.types';
import type { SessionTabKey } from '../../types/session-tabs.types';

// The digit keys that pick a tab with Alt, by their key's place: Alt+1 is the first tab on any keyboard layout.
const DIGIT_CODE = /^Digit([1-9])$/;
// Alt+N: the next session that needs the person.
const NEXT_NEEDING_YOU_CODE = 'KeyN';
// The tabs a digit reaches: Alt+1 to Alt+9.
const KEYED_TABS = 9;
const HINT_SEPARATOR = ' · ';

/** The tabs with a session opened: added at the end, once. */
export const withTab = (tabs: readonly string[], id: string): string[] =>
  tabs.includes(id) ? [...tabs] : [...tabs, id];

/** The tabs without a session's: closing a tab leaves its session as it is. */
export const withoutTab = (tabs: readonly string[], id: string): string[] => tabs.filter((tab) => tab !== id);

/** The tabs whose sessions still exist: a session deleted, on any device, takes its tab with it. */
export const tabsOf = (tabs: readonly string[], sessionIds: ReadonlySet<string>): string[] =>
  tabs.filter((tab) => sessionIds.has(tab));

/** The tab to show once the shown one closes: the one after it, else the one before; none when it was the last. */
export function tabAfterClosing(tabs: readonly string[], id: string): string | undefined {
  const index = tabs.indexOf(id);
  return tabs[index + 1] ?? tabs[index - 1];
}

/** What `Alt+1`…`Alt+9` names on a tab: its place, while it has one of the nine. */
export const tabKeyLabel = (index: number): string | undefined =>
  index < KEYED_TABS ? `Alt+${index + 1}` : undefined;

/**
 * What a key press asks of the tabs: a tab by its place (Alt and a digit), or the next session that needs the person
 * (Alt+N). Any other modifier makes it another key: AltGr is Ctrl+Alt on Windows, and types characters.
 */
export function sessionTabKey(
  press: Pick<KeyboardEvent, 'altKey' | 'code' | 'ctrlKey' | 'metaKey' | 'shiftKey'>
): SessionTabKey | undefined {
  if (!press.altKey || press.ctrlKey || press.metaKey || press.shiftKey) {
    return undefined;
  }
  if (press.code === NEXT_NEEDING_YOU_CODE) {
    return { kind: 'nextNeedingYou' };
  }
  const digit = DIGIT_CODE.exec(press.code)?.[1];
  return digit === undefined ? undefined : { index: Number(digit) - 1, kind: 'tab' };
}

/**
 * The tabs as the strip draws them, in their order: each session's title, where it works, its light, and a hint that
 * says all of it with its state in words and its key; `link` is its address. A tab whose session the list does not
 * hold (not listed yet) is left out until it is.
 */
export function sessionTabs(
  tabs: readonly string[],
  lists: Pick<NavLists, 'seen' | 'sessions'>,
  link: (id: string) => string
): TabStripItem[] {
  const listed = tabs.flatMap((id) => lists.sessions.filter((session) => session.id === id));
  return listed.map((session, index) => tabOf(session, lists.seen[session.id], { key: tabKeyLabel(index), link }));
}

const tabOf = (
  session: SessionSummary,
  seenAt: string | undefined,
  at: { key: string | undefined; link: (id: string) => string }
): TabStripItem => {
  const light = sessionLight(session, seenAt);
  const place = sessionPlaceName(session);
  const said = [session.title, place, LIGHT_LABELS[light], at.key].filter(
    (part) => part !== undefined && part !== ''
  );
  return {
    description: place,
    hint: said.join(HINT_SEPARATOR),
    href: at.link(session.id),
    icon: litIcon(SESSION_ICON, light),
    id: session.id,
    label: session.title,
  };
};
