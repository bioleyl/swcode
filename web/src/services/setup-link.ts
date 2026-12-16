import { ENDPOINTS } from '../../../shared/protocol/endpoints';
import { SetupReadSchema, SetupUsedSchema } from '../../../shared/protocol/setup-link.schema';
import { jsonOf, request } from './api';

import type { SetupRead, SetupUsed, SetupUseRequest } from '../../../shared/protocol/setup-link.schema';

const NO_ANSWER = { ok: false, problem: 'The daemon did not answer.' } as const;

/** What a setup link sets up, asked of the server it is on. The link stays good. */
export const readSetupLink = async (link: string): Promise<SetupRead> => {
  const parsed = SetupReadSchema.safeParse(await jsonOf(await request('POST', ENDPOINTS.setupLink, { link })));
  return parsed.success ? parsed.data : NO_ANSWER;
};

/** Has the daemon set the link's project up in a folder: it clones it, so the answer may take minutes. */
export const useSetupLink = async (asked: SetupUseRequest): Promise<SetupUsed> => {
  const parsed = SetupUsedSchema.safeParse(await jsonOf(await request('POST', ENDPOINTS.setupLinkUse, asked)));
  return parsed.success ? parsed.data : NO_ANSWER;
};
