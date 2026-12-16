import type { ArchitectureRule } from '../../../shared/protocol/architecture.schema';

/** A set of analyses the Code health tab turns on at once: those a project starts on, all of them, or the person's. */
export type CodeHealthPreset = 'recommended' | 'strict' | 'custom';

/** A group of analyses as the Code health tab lists them, under its heading. */
export interface CodeHealthGroup {
  label: string;
  rules: ArchitectureRule[];
}
