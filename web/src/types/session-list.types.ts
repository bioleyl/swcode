import type { SessionSummary } from '../../../shared/protocol/session.schema';

/** Sessions shown together in a list, under a heading or, for a list of one group, none. */
export interface SessionGroup {
  heading?: string;
  sessions: readonly SessionSummary[];
}
