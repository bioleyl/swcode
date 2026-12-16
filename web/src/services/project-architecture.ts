import { Bus } from '@jadis/core';

import { ArchitectureViewSchema } from '../../../shared/protocol/architecture.schema';
import { ENDPOINTS, PROJECT_PARAM } from '../../../shared/protocol/endpoints';
import { appDefaults, startingChoices } from '../lib/new-session';
import { jsonOf, request } from './api';
import { daemon, daemonBus } from './daemon';
import { daemonState } from './daemon-status';

import type {
  ArchitectureAnswer,
  ArchitectureChoiceAsked,
  ArchitectureProblem,
  ArchitectureView,
} from '../../../shared/protocol/architecture.schema';
import type { Project } from '../../../shared/protocol/project.schema';

/** Whether the project's sessions are told of its structure and may read it: the daemon sends the projects back changed. */
export const setProjectArchitecture = (projectId: string, on: boolean): void =>
  daemon.send({ on, projectId, type: 'setProjectArchitecture' });

/** What the page holds of each project's structure, as last read; nothing before it was read. */
const kept = new Map<string, ArchitectureView>();

/** What the project keeps of its structure, as last read; nothing before it was read. */
export const keptArchitecture = (projectId: string): ArchitectureView | undefined => kept.get(projectId);

/**
 * A project's structure read anew, by its id: the daemon says when a project kept it again (a turn's end, the agent's
 * codehealth or acceptproblem, a decision made elsewhere), and the page holding it reads it, so the side panel and
 * the Code health tab show the counts the project has now.
 */
export const architectureBus = new Bus<{ changed: string }>();

// The structure lives as long as the page: its bus listener never needs to stop.
const forever = new AbortController().signal;

daemonBus.register(
  'message',
  (message) => {
    // Only a project the page already read is read again: one no page showed yet is read when one shows it.
    if (message.type !== 'architectureChanged' || !kept.has(message.projectId)) {
      return;
    }
    const projectId = message.projectId;
    void readArchitecture(projectId).then((view) => {
      if (view !== undefined) {
        architectureBus.emit('changed', projectId);
      }
    });
  },
  forever
);

/**
 * Reads what the project keeps of its structure; `again` reads the code first and keeps it, which takes as long as
 * the scan. Nothing when the daemon does not answer.
 */
export async function readArchitecture(projectId: string, again = false): Promise<ArchitectureView | undefined> {
  const query = new URLSearchParams({ [PROJECT_PARAM]: projectId });
  const parsed = ArchitectureViewSchema.safeParse(
    await jsonOf(await request(again ? 'POST' : 'GET', `${ENDPOINTS.architecture}?${query}`))
  );
  if (!parsed.success) {
    return undefined;
  }
  kept.set(projectId, parsed.data);
  return parsed.data;
}

/**
 * Says what the person made of one problem the report found: accepted with its reason, or undecided again. The
 * project keeps it from then on.
 */
export async function decideArchitecture(
  projectId: string,
  problemId: string,
  decision: ArchitectureAnswer,
  reason?: string
): Promise<ArchitectureView | undefined> {
  const query = new URLSearchParams({ [PROJECT_PARAM]: projectId });
  const parsed = ArchitectureViewSchema.safeParse(
    await jsonOf(
      await request('POST', `${ENDPOINTS.architectureDecision}?${query}`, { decision, problemId, reason })
    )
  );
  if (!parsed.success) {
    return undefined;
  }
  kept.set(projectId, parsed.data);
  return parsed.data;
}

/**
 * Says which analyses the project reads, the order of the layers it declares, the dependencies it forbids, or the
 * thresholds it changes: the report once it is chosen. Only a threshold reads the code again, since a few of them
 * decide what a scan keeps.
 */
export async function chooseArchitecture(
  projectId: string,
  choice: ArchitectureChoiceAsked
): Promise<ArchitectureView | undefined> {
  const query = new URLSearchParams({ [PROJECT_PARAM]: projectId });
  const parsed = ArchitectureViewSchema.safeParse(
    await jsonOf(await request('POST', `${ENDPOINTS.architectureChoice}?${query}`, choice))
  );
  if (!parsed.success) {
    return undefined;
  }
  kept.set(projectId, parsed.data);
  return parsed.data;
}

/**
 * Starts a session in the project that does what one problem's suggestion says, on the project's own defaults. The app
 * opens the session once the daemon made it.
 */
export function fixArchitectureProblem(project: Project, problem: ArchitectureProblem): void {
  const state = daemonState();
  const choices = startingChoices(
    appDefaults(state.kind === 'ready' ? state.status.thinking : undefined),
    project.defaults,
    {}
  );
  daemon.send({
    concise: choices.concise,
    host: project.host,
    mode: choices.mode,
    prompt: architectureFixPrompt(problem),
    thinking: choices.thinking,
    type: 'createSession',
    workspace: project.path,
    ...(choices.preset === '' ? {} : { preset: choices.preset }),
  });
}

/**
 * What the agent is asked to do about one problem of the project's structure: the problem, and what could be done
 * about it. The same words go to a session of its own and to the session that found it.
 */
export const architectureFixPrompt = (problem: { said: string; suggest: string }): string =>
  `Fix this code health problem: ${problem.said} What could be done about it: ${problem.suggest}`;
