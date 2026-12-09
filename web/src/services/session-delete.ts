import { confirmDialog } from '@syware/jlib';

import { deleteQuestion } from '../lib/core/session-delete';
import { daemon } from './daemon';

import type { SessionSummary } from '../../../shared/protocol/session.schema';

/** Deletes sessions once the person confirms, in one question however many: whether they go. */
export async function deleteSessions(sessions: readonly SessionSummary[]): Promise<boolean> {
  if (sessions.length === 0) {
    return false;
  }
  const confirmed = await confirmDialog({ confirmLabel: 'Delete', ...deleteQuestion(sessions), tone: 'danger' });
  if (!confirmed) {
    return false;
  }
  for (const session of sessions) {
    daemon.send({ sessionId: session.id, type: 'deleteSession' });
  }
  return true;
}

/** Deletes a session once the person confirms, its conversation for good: whether it goes. */
export const deleteSession = (session: SessionSummary): Promise<boolean> => deleteSessions([session]);
