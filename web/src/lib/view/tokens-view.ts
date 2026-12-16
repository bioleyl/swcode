import { TokenNameSchema } from '../../../../shared/protocol/project.schema';

import type { McpServerConfig, ProjectToken } from '../../../../shared/protocol/project.schema';
import type { TokenForm, TokenRead } from '../../types/tokens.types';

const WEB_PROTOCOLS = ['http:', 'https:'];
// How a server's header or variable names a token: ${NAME}.
const TOKEN_REFERENCE = /\$\{([A-Za-z_][A-Za-z0-9_]*)\}/g;

/** How a server's header or variable writes a token, for the words that say so. */
// biome-ignore lint/suspicious/noTemplateCurlyInString: what the person types in a header, not a template
export const TOKEN_WRITTEN = '${NAME}';

const NAME_PROBLEM = `The name is letters, digits and _, not starting with a digit: servers write it ${TOKEN_WRITTEN}.`;
const NAME_TAKEN = 'This project already has a token of that name.';
const NOT_AN_ADDRESS = 'The address is the one git keeps the login for, starting with http:// or https://.';

/** The tokens a server's headers and environment name. */
const namedTokens = (server: McpServerConfig): string[] =>
  [...Object.values(server.headers ?? {}), ...Object.values(server.env ?? {})].flatMap((text) =>
    [...text.matchAll(TOKEN_REFERENCE)].map((found) => found[1] ?? '')
  );

/** What a token's row says under its name: whose login it is, and the servers that name it. */
export const tokenLine = (token: ProjectToken, servers: readonly McpServerConfig[]): string => {
  const users = servers.filter((server) => namedTokens(server).includes(token.name)).map((server) => server.name);
  const login = `git’s login for ${token.address}`;
  return users.length === 0 ? login : `${login} · ${users.join(', ')}`;
};

/** The dialog's fields for a token, or empty ones for a new one. */
export const tokenFormOf = (token: ProjectToken | undefined): TokenForm => ({
  address: token?.address ?? '',
  name: token?.name ?? '',
});

const isWebAddress = (text: string): boolean =>
  URL.canParse(text) && WEB_PROTOCOLS.includes(new URL(text).protocol) && new URL(text).host !== '';

/** The dialog's fields as the token to keep (`taken`: the names of the project's other tokens), or why not. */
export const tokenOf = (form: TokenForm, taken: readonly string[]): TokenRead => {
  const name = TokenNameSchema.safeParse(form.name);
  if (!name.success) {
    return { ok: false, problem: NAME_PROBLEM };
  }
  if (taken.includes(name.data)) {
    return { ok: false, problem: NAME_TAKEN };
  }
  const address = form.address.trim();
  if (!isWebAddress(address)) {
    return { ok: false, problem: NOT_AN_ADDRESS };
  }
  return { ok: true, token: { address, name: name.data } };
};
