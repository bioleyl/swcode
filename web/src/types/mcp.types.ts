import type { McpServerConfig } from '../../../shared/protocol/project.schema';

/** What an MCP server is: a program started on the project's host, or an address the daemon reaches. */
export type McpServerKind = 'program' | 'address';

/** A server as the dialog's fields hold it: text, one argument, variable or header a line. */
export interface McpServerForm {
  name: string;
  kind: McpServerKind;
  command: string;
  /** One argument a line. */
  args: string;
  /** `NAME=value` a line. */
  env: string;
  url: string;
  /** `Name: value` a line. */
  headers: string;
}

/** The fields read: the server to keep, or why it cannot be kept. */
export type McpServerRead = { ok: true; server: McpServerConfig } | { ok: false; problem: string };

/** Lines of `name<separator>value` read: the entries, or the first line that is not one. */
export type EntriesRead = { ok: true; entries: Record<string, string> } | { ok: false; line: string };
