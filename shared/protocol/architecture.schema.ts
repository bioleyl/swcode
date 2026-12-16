import { z } from 'zod';

/**
 * What the person made of a problem the report found. None of it is a rule the tool enforces: the person decides,
 * and the agent follows what they decided. `accepted` means the problem is known, or a false positive, and is not
 * proposed again.
 */
export const ARCHITECTURE_DECISIONS = ['accepted'] as const;
export const ArchitectureDecisionSchema = z.enum(ARCHITECTURE_DECISIONS);
export type ArchitectureDecision = z.infer<typeof ArchitectureDecisionSchema>;

/** What a person may answer about a problem: accept it with a reason, or leave it undecided again. */
export const ARCHITECTURE_ANSWERS = ['accepted', 'undecided'] as const;
export const ArchitectureAnswerSchema = z.enum(ARCHITECTURE_ANSWERS);
export type ArchitectureAnswer = z.infer<typeof ArchitectureAnswerSchema>;

/** Who accepted a problem: the person, or the agent that called it a false positive, which the page shows apart. */
export const ARCHITECTURE_ACCEPTORS = ['person', 'agent'] as const;
export const ArchitectureAcceptorSchema = z.enum(ARCHITECTURE_ACCEPTORS);
export type ArchitectureAcceptor = z.infer<typeof ArchitectureAcceptorSchema>;

/** One part of the project: a folder that holds source files of its own, and what reaches into what. */
export const ArchitectureFolderSchema = z.object({
  path: z.string(),
  usedBy: z.array(z.string()).default([]),
  uses: z.array(z.string()).default([]),
});
export type ArchitectureFolder = z.infer<typeof ArchitectureFolderSchema>;

/** One of the analyses the scan makes of a project's structure: what it looks for, and whether the project reads it. */
export const ArchitectureRuleSchema = z.object({
  // How many undecided problems it finds in the code last read, whether the project reads it or not.
  found: z.number().int().default(0),
  id: z.string(),
  label: z.string(),
  on: z.boolean(),
  // One a project starts on: the page's Recommended set.
  recommended: z.boolean().default(false),
  said: z.string(),
});
export type ArchitectureRule = z.infer<typeof ArchitectureRuleSchema>;

/**
 * Something in the structure the person may want to change: the analysis that found it, why it is a problem, what
 * could be done about it, and what the person made of it.
 */
export const ArchitectureProblemSchema = z.object({
  // Who accepted it; nothing while the problem is undecided.
  acceptedBy: ArchitectureAcceptorSchema.optional(),
  decided: ArchitectureDecisionSchema.optional(),
  id: z.string(),
  // Why the person accepted it; nothing while the problem is undecided.
  reason: z.string().optional(),
  rule: z.string(),
  said: z.string(),
  suggest: z.string(),
});
export type ArchitectureProblem = z.infer<typeof ArchitectureProblemSchema>;

/** One threshold an analysis reads by, as the project's Architecture tab lets its person change it. */
export const ArchitectureThresholdSchema = z.object({
  // Whether it counts something whole (lines, folders, commits) or reads a share from 0 to 1.
  default: z.number(),
  id: z.string(),
  label: z.string(),
  // The analysis that reads by it.
  rule: z.string().default(''),
  said: z.string(),
  value: z.number(),
  whole: z.boolean(),
});
export type ArchitectureThreshold = z.infer<typeof ArchitectureThresholdSchema>;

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
  // The thresholds the analyses read by, with the project's change and their defaults.
  thresholds: z.array(ArchitectureThresholdSchema).default([]),
});
export type ArchitectureView = z.infer<typeof ArchitectureViewSchema>;

/**
 * `POST /api/architecture/decision?project=<id>`: what the person made of one problem the report found. Accepting
 * needs a reason, which the project keeps beside the decision.
 */
export const ArchitectureDecisionAskedSchema = z.object({
  decision: ArchitectureAnswerSchema,
  problemId: z.string(),
  reason: z.string().optional(),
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
  // The thresholds the project changes, by their id; changing one reads the code again.
  thresholds: z.record(z.string(), z.number()).optional(),
});
export type ArchitectureChoiceAsked = z.infer<typeof ArchitectureChoiceAskedSchema>;
