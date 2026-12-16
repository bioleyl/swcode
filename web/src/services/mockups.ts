import { ENDPOINTS } from '../../../shared/protocol/endpoints';
import { MockupListSchema } from '../../../shared/protocol/mockup.schema';
import { authorizedUrl } from './access';
import { jsonOf, request } from './api';

/** A session's UI proposals, newest first; nothing when the daemon does not answer. */
export const readMockups = async (sessionId: string): Promise<string[] | undefined> => {
  const response = await request('GET', `${ENDPOINTS.mockups}/${encodeURIComponent(sessionId)}`);
  const parsed = MockupListSchema.safeParse(await jsonOf(response));
  return parsed.success ? parsed.data.names : undefined;
};

/** Removes one proposal's page from the session's workspace: whether the daemon did. */
export const removeMockup = async (sessionId: string, name: string): Promise<boolean> => {
  const response = await request(
    'DELETE',
    `${ENDPOINTS.mockups}/${encodeURIComponent(sessionId)}/${encodeURIComponent(name)}`
  );
  return response?.ok ?? false;
};

/** The address a proposal's page is shown from: an iframe cannot send the token, so it goes in the query. */
export const mockupUrl = (sessionId: string, name: string): string =>
  authorizedUrl(`${ENDPOINTS.mockups}/${encodeURIComponent(sessionId)}/${encodeURIComponent(name)}`);
