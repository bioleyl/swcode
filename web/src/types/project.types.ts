import type { ServerMessage } from '../../../shared/protocol/messages.schema';
import type { Project } from '../../../shared/protocol/project.schema';

/** A folder as the daemon listed it: its subfolders by name, the way up, or why it cannot be read. */
export type FolderView = Omit<Extract<ServerMessage, { type: 'folders' }>, 'type'>;

/**
 * How a project is made: of a folder that exists, of a new folder made inside one, or of what a setup link names,
 * cloned into a new folder.
 */
export type ProjectSource = 'existing' | 'fresh' | 'link';

/** A project just made; one from a setup link comes with a first message to write, and what does not work yet. */
export interface NewProject {
  project: Project;
  prompt?: string;
  warning?: string;
}

/** What the dialog says and offers for each way of making a project. */
export interface SourceView {
  lead: string;
  confirm: (folder: string, name: string) => string;
}
