import { z } from 'zod';

/**
 * What the person made of a problem the report found. None of them is a rule the tool enforces: the person decides,
 * and the agent follows what they decided.
 */
export const ARCHITECTURE_DECISIONS = ['agreed', 'refused'] as const;
export const ArchitectureDecisionSchema = z.enum(ARCHITECTURE_DECISIONS);
export type ArchitectureDecision = z.infer<typeof ArchitectureDecisionSchema>;

/** One part of the project: a folder that holds source files of its own, and what reaches into what. */
export const ArchitectureFolderSchema = z.object({
  path: z.string(),
  usedBy: z.array(z.string()).default([]),
  uses: z.array(z.string()).default([]),
});
export type ArchitectureFolder = z.infer<typeof ArchitectureFolderSchema>;

/** One of the analyses the scan makes of a project's structure: what it looks for, and whether the project reads it. */
export const ArchitectureRuleSchema = z.object({
  id: z.string(),
  label: z.string(),
  on: z.boolean(),
  said: z.string(),
});
export type ArchitectureRule = z.infer<typeof ArchitectureRuleSchema>;

/**
 * Something in the structure the person may want to change: the analysis that found it, why it is a problem, what
 * could be done about it, and what the person made of it.
 */
export const ArchitectureProblemSchema = z.object({
  decided: ArchitectureDecisionSchema.optional(),
  id: z.string(),
  rule: z.string(),
  said: z.string(),
  suggest: z.string(),
});
export type ArchitectureProblem = z.infer<typeof ArchitectureProblemSchema>;

/**
 * One thing the analyses found in the structure a turn left, as the conversation shows it: which analysis found it,
 * why it is a problem, and what could be done about it. The person has decided of none of them — a problem they made
 * a decision on is not a warning. `id` is the problem's own, which keeps it across the code changing around it, so a
 * session knows which of them it has already told the person of.
 */
export const ArchitectureFindingSchema = z.object({
  id: z.string(),
  label: z.string(),
  said: z.string(),
  suggest: z.string(),
});
export type ArchitectureFinding = z.infer<typeof ArchitectureFindingSchema>;

/**
 * `GET /api/architecture?project=<id>`: what the project keeps of its structure — the folders and what each reaches
 * into, the analyses it reads and what each one found, and when the code was read. `POST` reads the code again and
 * keeps it. `problem` is why the structure could not be read or kept.
 */
export const ArchitectureViewSchema = z.object({
  derived: z.iso.datetime().optional(),
  folders: z.array(ArchitectureFolderSchema).default([]),
  // The dependencies the project forbade, as it wrote them: one `from -> to` per line, each a folder or a prefix.
  forbidden: z.array(z.string()).default([]),
  // The order of the layers the project declares, as it wrote them: one layer per line.
  layers: z.array(z.string()).default([]),
  // Whether the structure has more problems than the report lists.
  more: z.boolean().default(false),
  problem: z.string().optional(),
  problems: z.array(ArchitectureProblemSchema).default([]),
  // How many source files the scan read of each language, by the language's name in the report.
  read: z.record(z.string(), z.number().int()).default({}),
  rules: z.array(ArchitectureRuleSchema).default([]),
  // How many files it could not read, such as one too big for a scan.
  skipped: z.number().int().default(0),
});
export type ArchitectureView = z.infer<typeof ArchitectureViewSchema>;

/** `POST /api/architecture/decision?project=<id>`: what the person made of one problem the report found. */
export const ArchitectureDecisionAskedSchema = z.object({
  decision: ArchitectureDecisionSchema,
  problemId: z.string(),
});
export type ArchitectureDecisionAsked = z.infer<typeof ArchitectureDecisionAskedSchema>;

/**
 * `POST /api/architecture/choice?project=<id>`: one analysis the project reads, the order of the layers it declares,
 * one layer per line with the folders of a layer by commas, or the dependencies it forbids, one `from -> to` per line.
 */
export const ArchitectureChoiceAskedSchema = z.object({
  forbidden: z.array(z.string()).optional(),
  layers: z.array(z.string()).optional(),
  on: z.boolean().optional(),
  ruleId: z.string().optional(),
});
export type ArchitectureChoiceAsked = z.infer<typeof ArchitectureChoiceAskedSchema>;
