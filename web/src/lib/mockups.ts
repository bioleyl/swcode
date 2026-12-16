const MOCKUPS_FOLDER = 'mockups/';
const MOCKUP_EXTENSION = '.html';
const PROPOSAL_NAME = /^[\w-]+$/;

/**
 * The proposal a changed file is, when it is one of the agent's: its page under `mockups/`, whose name is how the
 * panel lists it. A path of another file, or one nested deeper, is no proposal.
 */
export const mockupOf = (path: string): string | undefined => {
  const normalized = path.replaceAll('\\', '/');
  if (!normalized.startsWith(MOCKUPS_FOLDER) || !normalized.endsWith(MOCKUP_EXTENSION)) {
    return undefined;
  }
  const name = normalized.slice(MOCKUPS_FOLDER.length, -MOCKUP_EXTENSION.length);
  return PROPOSAL_NAME.test(name) ? name : undefined;
};
