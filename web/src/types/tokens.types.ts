import type { ProjectToken } from '../../../shared/protocol/project.schema';

/** A token as the dialog's fields hold it. */
export interface TokenForm {
  name: string;
  address: string;
}

/** The fields read: the token to keep, or why it cannot be kept. */
export type TokenRead = { ok: true; token: ProjectToken } | { ok: false; problem: string };
