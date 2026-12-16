import { daemon } from './daemon';

import type { ProjectToken } from '../../../shared/protocol/project.schema';

/**
 * Adds a token to the project, or changes the one named `replaces`. The daemon keeps its address as git keeps the
 * login (`scheme://host[:port]`) and sends the projects back changed, or a problem.
 */
export const setProjectToken = (projectId: string, token: ProjectToken, replaces?: string): void =>
  daemon.send({ projectId, token, type: 'setProjectToken', ...(replaces === undefined ? {} : { replaces }) });

/** Takes a token out of the project: its servers no longer get it, and its sessions' commands no longer see its login. */
export const removeProjectToken = (projectId: string, name: string): void =>
  daemon.send({ name, projectId, type: 'removeProjectToken' });
