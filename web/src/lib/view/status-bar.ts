import { liveStatus } from '../core/session-status';

import type { SessionSummary } from '../../../../shared/protocol/session.schema';

const SEPARATOR = ' · ';

/** How many sessions wait for the person, in words; nothing when none does. */
const needsYou = (waiting: number): string => {
  if (waiting === 0) {
    return '';
  }
  return waiting === 1 ? '1 needs you' : `${waiting} need you`;
};

/**
 * What the sessions are doing, as the status bar says it: how many work and how many need the person, each only when
 * there are some; nothing when all is quiet. Workflow steps count through their run.
 */
export function sessionsLine(sessions: readonly SessionSummary[]): string {
  const shown = sessions.filter((session) => session.workflowStepId === undefined);
  const working = shown.filter((session) => liveStatus(session) === 'working').length;
  const waiting = shown.filter((session) => session.status === 'waiting').length;
  return [working === 0 ? '' : `${working} working`, needsYou(waiting)]
    .filter((part) => part !== '')
    .join(SEPARATOR);
}
