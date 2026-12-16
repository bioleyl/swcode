import type { IconName } from '../../types/icons.types';

/** A project page's tabs, in the order it shows them. */
export const PROJECT_TABS = ['sessions', 'todos', 'health', 'skills', 'config'] as const;
export type ProjectTab = (typeof PROJECT_TABS)[number];

export const DEFAULT_PROJECT_TAB: ProjectTab = 'sessions';

/** How each tab shows: a new tab does not compile until it is here. */
export const PROJECT_TAB_LABELS: Readonly<Record<ProjectTab, { label: string; icon: IconName }>> = {
  config: { icon: 'sliders-horizontal', label: 'Config' },
  health: { icon: 'heart-pulse', label: 'Code health' },
  sessions: { icon: 'terminal', label: 'Sessions' },
  skills: { icon: 'book-open', label: 'Skills' },
  todos: { icon: 'list-checks', label: 'Todos' },
};

export const isProjectTab = (value: string | null | undefined): value is ProjectTab =>
  PROJECT_TABS.some((tab) => tab === value);

/**
 * The Config tab's sections, in the order its one page shows them; each has its address
 * (`/projects/:id/config/<section>`), which scrolls to it.
 */
export const CONFIG_SECTIONS = [
  'sessions',
  'after-edit',
  'look',
  'trust',
  'allowed',
  'mcp',
  'schedules',
  'notifications',
] as const;
export type ConfigSection = (typeof CONFIG_SECTIONS)[number];

/** What each section's outline entry says: a new one does not compile until it is here. */
export const CONFIG_SECTION_LABELS: Readonly<Record<ConfigSection, string>> = {
  'after-edit': 'After each edit',
  allowed: 'Allowed without asking',
  look: 'In the nav',
  mcp: 'MCP servers',
  notifications: 'Notifications',
  schedules: 'Schedules',
  sessions: 'New sessions',
  trust: 'Trust and sandbox',
};

export const isConfigSection = (value: string | null | undefined): value is ConfigSection =>
  CONFIG_SECTIONS.some((section) => section === value);
