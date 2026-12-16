import type { Project } from '../../../shared/protocol/project.schema';
import type { SessionSummary } from '../../../shared/protocol/session.schema';
import type { ProjectGroup } from './conversation.types';

/**
 * What the navigation lists from: the projects, the sessions, when the person last saw each session, the time its
 * ages count from, the page shown (whose rows always show), and the projects whose older sessions the person opened.
 */
export interface NavLists {
  projects: readonly Project[];
  sessions: readonly SessionSummary[];
  seen: Readonly<Record<string, string>>;
  now: Date;
  shown: { sessionId?: string; projectId?: string };
  expanded: ReadonlySet<string>;
}

/** The projects as the nav groups them: the pinned ones, the others worked in lately, and the quiet rest. */
export interface NavProjects {
  pinned: ProjectGroup[];
  active: ProjectGroup[];
  quiet: ProjectGroup[];
}
