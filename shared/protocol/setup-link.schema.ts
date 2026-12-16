import { z } from 'zod';

import { HostRefSchema, NewFolderNameSchema, ProjectSchema } from './project.schema.js';

/** The longest link read: an address and its code. */
export const MAX_SETUP_LINK = 500;
/** A setup link is an address with this in its path, its code after it: swcode asks no other for a setup. */
export const SETUP_LINK_PATH = '/api/connect/';
export const SetupLinkSchema = z.string().trim().min(1).max(MAX_SETUP_LINK);

/**
 * What a setup link sets up, as the server it is on says it, for the person to see before anything is done: the
 * server's address and what it calls itself, the project, whose login it is, and the folder the project would go in.
 */
export const SetupViewSchema = z.object({
  description: z.string(),
  folder: z.string(),
  person: z.string(),
  project: z.string(),
  server: z.string(),
  service: z.string(),
});
export type SetupView = z.infer<typeof SetupViewSchema>;

/** `POST /api/setup-link`: reads a link, which stays good. */
export const SetupReadRequestSchema = z.object({ link: SetupLinkSchema });
export const SetupReadSchema = z.discriminatedUnion('ok', [
  z.object({ ok: z.literal(true), setup: SetupViewSchema }),
  z.object({ ok: z.literal(false), problem: z.string() }),
]);
export type SetupRead = z.infer<typeof SetupReadSchema>;

/**
 * `POST /api/setup-link/use`: sets the project up in a folder of this name inside another, on a host. Its repository
 * is cloned there, unless the folder is a clone of it already; git keeps the login; the project gets the server's
 * token and MCP server.
 */
export const SetupUseRequestSchema = z.object({
  folder: z.string().trim().min(1),
  host: HostRefSchema,
  link: SetupLinkSchema,
  name: NewFolderNameSchema,
});
export type SetupUseRequest = z.infer<typeof SetupUseRequestSchema>;

/**
 * The project set up, with the first message its server proposes; `warning` says what does not work yet (its MCP
 * server does not answer).
 */
export const SetupUsedSchema = z.discriminatedUnion('ok', [
  z.object({ ok: z.literal(true), project: ProjectSchema, prompt: z.string(), warning: z.string().optional() }),
  z.object({ ok: z.literal(false), problem: z.string() }),
]);
export type SetupUsed = z.infer<typeof SetupUsedSchema>;
