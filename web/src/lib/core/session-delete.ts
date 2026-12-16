import { canDeleteSession } from './session-status';

import type { SessionKind, SessionSummary } from '../../../../shared/protocol/session.schema';
import type { DeletedKinds, DeleteQuestion, SelectAllState } from '../../types/session-delete.types';

/** What deleting a session takes, said in the dialog that asks first: a coding session leaves its project behind. */
const DELETE_CONSEQUENCES: Readonly<Record<SessionKind, string>> = {
  chat: 'Its conversation and its pictures go for good.',
  code: 'Its conversation goes for good. Its project and files stay.',
};
const WORKFLOW_RUN_CONSEQUENCE =
  'Its conversation, its run and every step session under it go for good. Its project and files stay.';

/** The same, for several sessions at once. */
const MANY_CONSEQUENCES: Readonly<Record<DeletedKinds, string>> = {
  chats: 'Their conversations and their pictures go for good.',
  code: 'Their conversations go for good. Their projects and files stay.',
  mixed: 'Their conversations and the chats’ pictures go for good. Projects and files stay.',
};
const MANY_RUNS_CONSEQUENCE = 'A workflow run takes every step session under it.';

/** A workflow's run session: deleting it deletes its steps' sessions too. */
const isWorkflowRun = (session: SessionSummary): boolean =>
  session.workflowRunId !== undefined && session.workflowStepId === undefined;

const consequenceOf = (session: SessionSummary): string =>
  isWorkflowRun(session) ? WORKFLOW_RUN_CONSEQUENCE : DELETE_CONSEQUENCES[session.kind];

const kindsOf = (sessions: readonly SessionSummary[]): DeletedKinds => {
  const chats = sessions.filter((session) => session.kind === 'chat').length;
  if (chats === sessions.length) {
    return 'chats';
  }
  return chats === 0 ? 'code' : 'mixed';
};

const manyConsequence = (sessions: readonly SessionSummary[]): string => {
  const kept = MANY_CONSEQUENCES[kindsOf(sessions)];
  return sessions.some(isWorkflowRun) ? `${kept} ${MANY_RUNS_CONSEQUENCE}` : kept;
};

/** What the dialog asks before deleting sessions: one is named, several are counted. */
export function deleteQuestion(sessions: readonly SessionSummary[]): DeleteQuestion {
  const [only] = sessions;
  if (sessions.length === 1 && only !== undefined) {
    return { heading: `Delete “${only.title}”?`, text: consequenceOf(only) };
  }
  return { heading: `Delete ${sessions.length} sessions?`, text: manyConsequence(sessions) };
}

/** Whether a workflow run has a step session at work: the run cannot be deleted until it stops. */
export const runWorking = (session: SessionSummary, sessions: readonly SessionSummary[]): boolean =>
  isWorkflowRun(session)
  && sessions.some(
    (other) =>
      other.workflowRunId === session.workflowRunId
      && other.workflowStepId !== undefined
      && !canDeleteSession(other)
  );

/** Whether a session can be deleted now: it is idle, and so is every step of its run when it is one. */
export const deletableNow = (session: SessionSummary, sessions: readonly SessionSummary[]): boolean =>
  canDeleteSession(session) && !runWorking(session, sessions);

/** What stays selected once the list changed: the sessions still shown that can still be deleted. */
export const keptSelection = (selected: ReadonlySet<string>, deletable: readonly SessionSummary[]): Set<string> =>
  new Set(deletable.filter((session) => selected.has(session.id)).map((session) => session.id));

/** How the select-all box shows, from how many rows are ticked of those that can be. */
export function selectAllState(selected: number, deletable: number): SelectAllState {
  if (selected === 0) {
    return 'none';
  }
  return selected < deletable ? 'some' : 'all';
}

/** The delete button's words while sessions are selected. */
export const deleteSelectedLabel = (count: number): string =>
  count === 1 ? 'Delete 1 session' : `Delete ${count} sessions`;
