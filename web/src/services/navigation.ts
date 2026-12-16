import type { SessionKind } from '../../../shared/protocol/session.schema';

/** Goes to a page of the app: the router follows the hash. */
export const navigate = (path: string): void => {
  location.hash = `#${path}`;
};

/** Goes to a page in place of the one in the address, which the history forgets: an address that only leads on. */
export const redirect = (path: string): void => {
  location.replace(`#${path}`);
};

export const hrefOf = (path: string): string => `#${path}`;

export const sessionPath = (id: string): string => `/sessions/${encodeURIComponent(id)}`;

/** Every session, those that need the person first: a phone's tab. */
export const SESSIONS_PATH = '/sessions';

/** A project: its sessions, and a new one in it. */
export const projectPath = (id: string): string => `/projects/${encodeURIComponent(id)}`;

/** A tab of the project's page: its sessions, the config of its new sessions, or its skills. */
export const projectTabPath = (id: string, tab: string): string => `${projectPath(id)}/${encodeURIComponent(tab)}`;

/** A section of a project tab's page: the Config tab's schedules, say. */
export const projectSectionPath = (id: string, tab: string, section: string): string =>
  `${projectTabPath(id, tab)}/${encodeURIComponent(section)}`;

export const HOME_PATH = '/';

export const NEW_SESSION_PATH = '/new';

/** The form for a new chat. */
export const NEW_CHAT_PATH = '/chat';

const NEW_PATHS: Readonly<Record<SessionKind, string>> = { chat: NEW_CHAT_PATH, code: NEW_SESSION_PATH };

/** Where a new session of a kind starts: the form for a chat, or for a coding session. */
export const newPathOf = (kind: SessionKind): string => NEW_PATHS[kind];

export const SETTINGS_PATH = '/settings';

/** A topic of the settings page: the models, the SSH hosts, the phones… */
export const settingsPath = (topic: string): string => `${SETTINGS_PATH}/${encodeURIComponent(topic)}`;

/** The workflows of the daemon, global or a project's: the list, and one of them in its editor. */
export const WORKFLOWS_PATH = '/workflows';
export const NEW_WORKFLOW = 'new';
export const workflowPath = (id: string): string => `${WORKFLOWS_PATH}/${encodeURIComponent(id)}`;

/** The form for a new session, its project chosen. */
export const newSessionPath = (projectId: string): string =>
  `${NEW_SESSION_PATH}/${encodeURIComponent(projectId)}`;
