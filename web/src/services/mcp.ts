import { ENDPOINTS, PROJECT_PARAM } from '../../../shared/protocol/endpoints';
import { McpStatusSchema } from '../../../shared/protocol/project.schema';
import { jsonOf, request } from './api';
import { daemon } from './daemon';

import type { McpServerConfig, McpStatus } from '../../../shared/protocol/project.schema';

const statusOf = async (response: Response | undefined): Promise<McpStatus | undefined> => {
  const parsed = McpStatusSchema.safeParse(await jsonOf(response));
  return parsed.success ? parsed.data : undefined;
};

const serversAddress = (projectId: string): string =>
  `${ENDPOINTS.mcp}?${new URLSearchParams({ [PROJECT_PARAM]: projectId })}`;

/**
 * The project's MCP servers and where each stands; asking starts those not started yet. Nothing when the daemon does
 * not answer.
 */
export const readServers = async (projectId: string): Promise<McpStatus | undefined> =>
  statusOf(await request('GET', serversAddress(projectId)));

/** Has the daemon let every server of the project go and reach them all again. */
export const reachServersAgain = async (projectId: string): Promise<McpStatus | undefined> =>
  statusOf(await request('POST', serversAddress(projectId)));

/**
 * Adds a server to the project, or changes the one named `replaces`. The daemon sends the projects back changed, or a
 * problem.
 */
export const setProjectMcpServer = (projectId: string, server: McpServerConfig, replaces?: string): void =>
  daemon.send({ projectId, server, type: 'setProjectMcpServer', ...(replaces === undefined ? {} : { replaces }) });

/** Takes a server out of the project, with what the project allowed it. */
export const removeProjectMcpServer = (projectId: string, name: string): void =>
  daemon.send({ name, projectId, type: 'removeProjectMcpServer' });
