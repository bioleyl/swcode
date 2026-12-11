import type { ProgressTone, SegmentedOption } from '@syware/jlib';
import type { PresetStatus } from '../../../../shared/protocol/models.schema';
import type { DaemonState } from '../../types/daemon.types';
import type { PanelPart } from '../../types/inspector.types';

/** The side panel's parts, in the order its segments show them. */
export const PANEL_PARTS: readonly PanelPart[] = ['activity', 'terminals', 'pins', 'preview', 'health'];

const PART_LABELS: Readonly<Record<PanelPart, string>> = {
  activity: 'Activity',
  health: 'Health',
  pins: 'Pins',
  preview: 'Preview',
  terminals: 'Terminals',
};

// How full the context may get before its ring warns, then alarms: a compaction comes near.
const WARN_SHARE = 0.75;
const DANGER_SHARE = 0.9;

/**
 * The segments of the parts the panel has, each saying how much it holds; a part with nothing to offer (`undefined`:
 * the terminals of a chat, the code health of a project without it, pins nobody made) is left out, the activity never.
 */
export const partOptions = (held: Readonly<Record<PanelPart, number | undefined>>): SegmentedOption<PanelPart>[] =>
  PANEL_PARTS.filter(
    (part) => part === 'activity' || (held[part] !== undefined && (part !== 'pins' || held[part] > 0))
  ).map((part) => {
    const count = held[part] ?? 0;
    return { label: count === 0 ? PART_LABELS[part] : `${PART_LABELS[part]} ${count}`, value: part };
  });

/** The ring's tone: the accent, then a warning past three quarters of the context, then danger past nine tenths. */
export function contextTone(used: number, capacity: number | undefined): ProgressTone {
  if (!capacity) {
    return 'accent';
  }
  const share = used / capacity;
  if (share >= DANGER_SHARE) {
    return 'danger';
  }
  return share >= WARN_SHARE ? 'warn' : 'accent';
}

/** The model the session asks, and the llm-server that serves it when the daemon says: `qwen3-coder on garfield`. */
export function modelLine(main: PresetStatus | undefined, state: DaemonState): string {
  const model = main?.model;
  if (model === undefined) {
    return '';
  }
  const sources = state.kind === 'ready' ? state.status.llama.sources : [];
  const source = sources.find((each) => each.models.includes(model));
  return source === undefined ? model : `${model} on ${source.name}`;
}
