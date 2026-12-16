import { z } from 'zod';

import { SessionDefaultsSchema } from './choices.schema.js';
import { ComputerColorSchema } from './desktop.schema.js';

/** Where a folder is: this computer, a WSL distribution of it, or a machine reached over SSH. */
export const HostRefSchema = z.discriminatedUnion('kind', [
  z.object({ kind: z.literal('local') }),
  z.object({ distro: z.string().trim().min(1), kind: z.literal('wsl') }),
  z.object({ endpoint: z.string().trim().min(1), kind: z.literal('ssh') }),
]);
export type HostRef = z.infer<typeof HostRefSchema>;
export const LOCAL_HOST: HostRef = { kind: 'local' };

/** A host to offer for a new project, as people read it. */
export const HostOptionSchema = z.object({ label: z.string(), ref: HostRefSchema });
export type HostOption = z.infer<typeof HostOptionSchema>;

/** How much a project's todo may say, and how many a new session may pin. */
export const MAX_TODO_TEXT = 500;
export const MAX_PINNED_TODOS = 20;
export const TodoTextSchema = z.string().trim().min(1).max(MAX_TODO_TEXT);

/** A todo of a project: what it has to do, whether it is done, and the session it was pinned to. */
export const ProjectTodoSchema = z.object({
  createdAt: z.iso.datetime(),
  done: z.boolean().default(false),
  id: z.string(),
  // The session whose first message this todo was pinned to, once one started on it.
  sessionId: z.string().optional(),
  text: TodoTextSchema,
});
export type ProjectTodo = z.infer<typeof ProjectTodoSchema>;

/**
 * What a project's sessions do without asking, as people answered “in this project”: programs by name, in the
 * sandbox and outside it, and MCP servers by name.
 */
export const ALLOWED_RULES = ['program', 'outside', 'server'] as const;
export const AllowedRuleSchema = z.enum(ALLOWED_RULES);
export type AllowedRule = z.infer<typeof AllowedRuleSchema>;

export const ProjectAllowedSchema = z.object({
  outside: z.array(z.string()).default([]),
  programs: z.array(z.string()).default([]),
  servers: z.array(z.string()).default([]),
});
export type ProjectAllowed = z.infer<typeof ProjectAllowedSchema>;

/** How often a schedule starts a session: every hour, every day, or every week on a weekday. */
export const ScheduleEverySchema = z.enum(['hour', 'day', 'week']);
export type ScheduleEvery = z.infer<typeof ScheduleEverySchema>;

/** How much a schedule's prompt may say, and how many schedules a project keeps. */
export const MAX_SCHEDULE_PROMPT = 2000;
export const MAX_SCHEDULES = 50;
export const SchedulePromptSchema = z.string().trim().min(1).max(MAX_SCHEDULE_PROMPT);
/** A time of the day, in the daemon's own time: `08:00`. Every hour, its minute alone counts. */
export const ScheduleTimeSchema = z
  .string()
  .regex(/^([01]\d|2[0-3]):[0-5]\d$/, 'a time of the day, such as 08:00');
/** A day of the week, Sunday being 0: for a schedule that runs every week. */
export const ScheduleWeekdaySchema = z.number().int().min(0).max(6);

/**
 * A session a project starts by itself: on this prompt, every hour, day or week at that time, while it is on. The
 * daemon notes when it last ran it and the session it started.
 */
export const ProjectScheduleSchema = z.object({
  at: ScheduleTimeSchema,
  every: ScheduleEverySchema,
  id: z.string(),
  lastRunAt: z.iso.datetime().optional(),
  lastSessionId: z.string().optional(),
  on: z.boolean().default(true),
  prompt: SchedulePromptSchema,
  // From when its times count: when it was added, or last turned on. A time that passed before is not made up for.
  since: z.iso.datetime(),
  weekday: ScheduleWeekdaySchema.default(0),
});
export type ProjectSchedule = z.infer<typeof ProjectScheduleSchema>;

/** How many MCP servers a project lists, and how long a server's name may be: it names the server's tools. */
export const MAX_MCP_SERVERS = 30;
export const MAX_MCP_SERVER_NAME = 32;
/** A server's name: letters, digits, `-` and `_`, since the model calls its tools `mcp_<server>_<tool>`. */
export const McpServerNameSchema = z
  .string()
  .trim()
  .min(1)
  .max(MAX_MCP_SERVER_NAME)
  .regex(/^[A-Za-z0-9_-]+$/, 'letters, digits, - and _');

/**
 * An MCP server of a project: a program started on the project's host, in its folder, and talked to over its
 * standard streams, with its arguments and environment; or an address the daemon reaches over HTTP, with its
 * headers. Exactly one of `command` and `url`.
 */
export const McpServerConfigSchema = z.object({
  args: z.array(z.string()).optional(),
  command: z.string().trim().optional(),
  env: z.record(z.string(), z.string()).optional(),
  headers: z.record(z.string(), z.string()).optional(),
  name: McpServerNameSchema,
  url: z.string().trim().optional(),
});
export type McpServerConfig = z.infer<typeof McpServerConfigSchema>;

/** Where an MCP server stands: being reached, ready with its tools, or failed, with why. */
export const McpServerStateSchema = z.enum(['starting', 'ready', 'failed']);
export type McpServerState = z.infer<typeof McpServerStateSchema>;

/** One MCP server of a project as the daemon holds it: its name, its command or address, and where it stands. */
export const McpServerSchema = z.object({
  name: z.string(),
  problem: z.string().optional(),
  state: McpServerStateSchema,
  target: z.string(),
  tools: z.number().int().min(0),
});
export type McpServer = z.infer<typeof McpServerSchema>;

/**
 * `GET /api/mcp?project=<id>`, and `POST` to reach them all again: where each of the project's MCP servers stands.
 * Asking starts those not started yet.
 */
export const McpStatusSchema = z.object({ servers: z.array(McpServerSchema) });
export type McpStatus = z.infer<typeof McpStatusSchema>;

/** How many tokens a project names, and how long a token's name may be. */
export const MAX_PROJECT_TOKENS = 10;
export const MAX_TOKEN_NAME = 64;
/** A token's name: a shell variable's, since an MCP server's headers and environment write it `${NAME}`. */
export const TokenNameSchema = z
  .string()
  .trim()
  .min(1)
  .max(MAX_TOKEN_NAME)
  .regex(/^[A-Za-z_][A-Za-z0-9_]*$/, 'letters, digits and _, not starting with a digit');

/**
 * A token of a project: the password git keeps in the person's ~/.git-credentials for an address, kept there by git
 * (swcode reads it there each time). `${name}` in the project's MCP servers' headers and environment stands for it, and its
 * sessions' sandboxed commands see that login in their ~/.git-credentials. The address is `http(s)://host[:port]`.
 */
export const ProjectTokenSchema = z.object({ address: z.string().trim(), name: TokenNameSchema });
export type ProjectToken = z.infer<typeof ProjectTokenSchema>;

/** A folder sessions work in, on a host, with a name for people: the folder's, at first. */
// The most a project's check after an edit is: a command line.
export const MAX_AFTER_EDIT = 500;

export const ProjectSchema = z.object({
  // A command run in the project's folder after each file the agent writes or edits, `{file}` standing for the
  // file: a formatter, a linter, a type check. What it says goes back to the agent with the edit's result.
  afterEdit: z.string().optional(),
  // What its sessions do without asking.
  allowed: ProjectAllowedSchema.optional(),
  // Whether its sessions are told of the project's structure and may read it: they are, unless turned off here.
  architectureOff: z.boolean().optional(),
  // The colour of its mark in the nav and its tabs, one of the computers' colours; one picked from its id when left out.
  color: ComputerColorSchema.optional(),
  createdAt: z.iso.datetime(),
  // What its new sessions start with; the app's own defaults when it has none.
  defaults: SessionDefaultsSchema.optional(),
  // Projects from before hosts are on this computer.
  host: HostRefSchema.default(LOCAL_HOST),
  id: z.string(),
  // The MCP servers whose tools its sessions' main agent has beside its own.
  mcpServers: z.array(McpServerConfigSchema).max(MAX_MCP_SERVERS).optional(),
  name: z.string(),
  // Its sessions tell the person on the device that shows them, unless turned off here: the device's own setting
  // decides for it.
  notificationsOff: z.boolean().optional(),
  path: z.string(),
  // Kept among the pinned projects at the top of the nav, however long it has been quiet.
  pinned: z.boolean().optional(),
  // Its sessions' commands run in a sandbox where its host can make one, unless turned off here.
  sandboxOff: z.boolean().optional(),
  // The sessions it starts by itself, each on its prompt at its time.
  schedules: z.array(ProjectScheduleSchema).max(MAX_SCHEDULES).optional(),
  // The skills its sessions are neither told of nor can run, by name: every skill found is on until turned off here.
  skillsOff: z.array(z.string()).default([]),
  // What is left to do in the project, in the order it was added.
  todos: z.array(ProjectTodoSchema).default([]),
  // The logins of ~/.git-credentials its MCP servers and its sessions' sandboxed commands may use.
  tokens: z.array(ProjectTokenSchema).max(MAX_PROJECT_TOKENS).optional(),
  // Added from a folder that was already there, and not trusted yet: its notes (AGENTS.md) and its own skills are
  // kept from the agent, which follows them as the person's words, and its commands keep their sandbox.
  untrusted: z.boolean().optional(),
});
export type Project = z.infer<typeof ProjectSchema>;

/**
 * `GET /api/sandbox?project=<id>`: whether the project's host can run commands in a sandbox (bubblewrap, on Linux),
 * and why not when it cannot.
 */
export const SandboxViewSchema = z.object({ available: z.boolean(), problem: z.string().optional() });
export type SandboxView = z.infer<typeof SandboxViewSchema>;

// A folder made for a new project: one name, not a path.
const FOLDER_NAME = /^[^/\\]+$/;
const MAX_FOLDER_NAME = 255;

export const NewFolderNameSchema = z
  .string()
  .trim()
  .min(1)
  .max(MAX_FOLDER_NAME)
  .regex(FOLDER_NAME, 'a folder name, without / or \\');
