import { McpServerNameSchema } from '../../../../shared/protocol/project.schema';

import type { SegmentedOption, Tone } from '@syware/jlib';
import type {
  McpServer,
  McpServerConfig,
  McpServerState,
  McpStatus,
} from '../../../../shared/protocol/project.schema';
import type { EntriesRead, McpServerForm, McpServerKind, McpServerRead } from '../../types/mcp.types';

/** How each state of a server shows beside its name: a new state does not compile until it is here. */
export const SERVER_STATES: Readonly<Record<McpServerState, { label: string; tone: Tone }>> = {
  failed: { label: 'Failed', tone: 'danger' },
  ready: { label: 'Ready', tone: 'ok' },
  starting: { label: 'Starting', tone: 'info' },
};

/** The kinds the dialog offers. */
export const SERVER_KINDS: SegmentedOption<McpServerKind>[] = [
  { label: 'Program', value: 'program' },
  { label: 'Address', value: 'address' },
];

/** How a variable or a header is written a line: what splits it, and what joins it back. */
const ENTRY_LINES = {
  env: { joiner: '=', separator: '=' },
  headers: { joiner: ': ', separator: ':' },
} as const;

const LINE = '\n';
const ONE = 1;
const WEB_PROTOCOLS = ['http:', 'https:'];
// The names a shell takes for a variable.
const VARIABLE_NAME = /^[A-Za-z_][A-Za-z0-9_]*$/;

const NAME_PROBLEM = 'The name is letters, digits, - and _, 32 at most: it names the server’s tools.';
const NAME_TAKEN = 'This project already has a server of that name.';
const NO_COMMAND = 'A program needs its command: npx, uvx, or a path.';
const NOT_AN_ADDRESS = 'The address starts with http:// or https://.';
const ENV_LINE = 'Write each variable as NAME=value on its own line: ';
const ENV_NAME = 'A variable’s name is letters, digits and _, not starting with a digit: ';
const HEADER_LINE = 'Write each header as Name: value on its own line: ';

const toolsLine = (count: number): string => (count === ONE ? '1 tool' : `${count} tools`);

/** What a server's row says under its name: its command or address, then its tools, or why it has none. */
export const serverLine = (server: McpServer): string => {
  if (server.state === 'failed') {
    return `${server.target} · ${server.problem ?? 'It did not start.'}`;
  }
  if (server.state === 'starting') {
    return server.target;
  }
  return `${server.target} · ${toolsLine(server.tools)}`;
};

/** What a server is, in a line, before the daemon says where it stands: its address, or its command. */
export const configLine = (server: McpServerConfig): string =>
  server.url ?? [server.command ?? '', ...(server.args ?? [])].join(' ');

/** Where a server of the project stands, by its name: nothing when the daemon did not say yet. */
export const statusOf = (status: McpStatus | undefined, name: string): McpServer | undefined =>
  status?.servers.find((server) => server.name === name);

/** Whether any server is still being reached: the list is then read again shortly. */
export const anyStarting = (servers: readonly McpServer[]): boolean =>
  servers.some((server) => server.state === 'starting');

const linesOf = (text: string): string[] =>
  text
    .split(LINE)
    .map((line) => line.trim())
    .filter((line) => line !== '');

const entryOf = (line: string, separator: string): [string, string] | undefined => {
  const at = line.indexOf(separator);
  return at <= 0 ? undefined : [line.slice(0, at).trim(), line.slice(at + separator.length).trim()];
};

/** Lines of variables or headers read as entries, or the first line that is not one. */
export const entriesOf = (text: string, kind: keyof typeof ENTRY_LINES): EntriesRead => {
  const entries: Record<string, string> = {};
  for (const line of linesOf(text)) {
    const entry = entryOf(line, ENTRY_LINES[kind].separator);
    if (entry === undefined) {
      return { line, ok: false };
    }
    entries[entry[0]] = entry[1];
  }
  return { entries, ok: true };
};

/** Variables or headers as the dialog writes them, a line each. */
const entriesText = (
  entries: Readonly<Record<string, string>> | undefined,
  kind: keyof typeof ENTRY_LINES
): string =>
  Object.entries(entries ?? {})
    .map(([name, value]) => `${name}${ENTRY_LINES[kind].joiner}${value}`)
    .join(LINE);

/** The dialog's fields for a server, or empty ones for a new one. */
export const formOf = (server: McpServerConfig | undefined): McpServerForm => ({
  args: (server?.args ?? []).join(LINE),
  command: server?.command ?? '',
  env: entriesText(server?.env, 'env'),
  headers: entriesText(server?.headers, 'headers'),
  kind: server?.url === undefined || server.url === '' ? 'program' : 'address',
  name: server?.name ?? '',
  url: server?.url ?? '',
});

const isWebAddress = (text: string): boolean =>
  URL.canParse(text) && WEB_PROTOCOLS.includes(new URL(text).protocol);

const programOf = (name: string, form: McpServerForm): McpServerRead => {
  const command = form.command.trim();
  if (command === '') {
    return { ok: false, problem: NO_COMMAND };
  }
  const env = entriesOf(form.env, 'env');
  if (!env.ok) {
    return { ok: false, problem: `${ENV_LINE}${env.line}` };
  }
  const badName = Object.keys(env.entries).find((each) => !VARIABLE_NAME.test(each));
  if (badName !== undefined) {
    return { ok: false, problem: `${ENV_NAME}${badName}` };
  }
  // An argument a line: one may hold spaces.
  const args = linesOf(form.args);
  return {
    ok: true,
    server: {
      command,
      name,
      ...(args.length > 0 ? { args } : {}),
      ...(Object.keys(env.entries).length > 0 ? { env: env.entries } : {}),
    },
  };
};

const addressOf = (name: string, form: McpServerForm): McpServerRead => {
  const url = form.url.trim();
  if (!isWebAddress(url)) {
    return { ok: false, problem: NOT_AN_ADDRESS };
  }
  const headers = entriesOf(form.headers, 'headers');
  if (!headers.ok) {
    return { ok: false, problem: `${HEADER_LINE}${headers.line}` };
  }
  return {
    ok: true,
    server: { name, url, ...(Object.keys(headers.entries).length > 0 ? { headers: headers.entries } : {}) },
  };
};

const READERS: Readonly<Record<McpServerKind, (name: string, form: McpServerForm) => McpServerRead>> = {
  address: addressOf,
  program: programOf,
};

/** The dialog's fields as the server to keep (`taken`: the names of the project's other servers), or why not. */
export const serverOf = (form: McpServerForm, taken: readonly string[]): McpServerRead => {
  const name = McpServerNameSchema.safeParse(form.name);
  if (!name.success) {
    return { ok: false, problem: NAME_PROBLEM };
  }
  if (taken.includes(name.data)) {
    return { ok: false, problem: NAME_TAKEN };
  }
  return READERS[form.kind](name.data, form);
};
