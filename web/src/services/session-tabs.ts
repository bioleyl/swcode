import { Bus } from '@jadis/core';
import { z } from 'zod';

import { tabsOf, withoutTab, withTab } from '../lib/project/session-tabs';
import { readStored, writeStored } from './device-store';
import { allSessions, sessionListBus } from './session-list';

const STORAGE_KEY = 'swcode.session-tabs';

// The list lives as long as the page: its bus listener never needs to stop.
const forever = new AbortController().signal;

/** The sessions open as tabs changed: one opened or closed, or a deleted session took its tab. */
export const sessionTabsBus = new Bus<{ changed: undefined }>();

// Without storage, the tabs last as long as the page.
const memory = { tabs: readStored(STORAGE_KEY, z.array(z.string()), []) };

/** The sessions open as tabs on this device, in the order they were opened. */
export const sessionTabIds = (): readonly string[] => memory.tabs;

const keep = (tabs: string[]): void => {
  if (tabs.length === memory.tabs.length && tabs.every((tab, index) => tab === memory.tabs[index])) {
    return;
  }
  memory.tabs = tabs;
  writeStored(STORAGE_KEY, tabs);
  sessionTabsBus.emit('changed');
};

/** A session shown gets its tab, at the end, kept for the next visit. */
export const openSessionTab = (id: string): void => keep(withTab(memory.tabs, id));

/** Closes a session's tab: the session itself goes on as it was. */
export const closeSessionTab = (id: string): void => keep(withoutTab(memory.tabs, id));

sessionListBus.register(
  'changed',
  () => keep(tabsOf(memory.tabs, new Set(allSessions().map((session) => session.id)))),
  forever
);
