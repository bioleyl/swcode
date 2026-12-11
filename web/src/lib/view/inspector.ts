import type { ProgressTone } from '@syware/jlib';
import type { PresetStatus } from '../../../../shared/protocol/models.schema';
import type { DaemonState } from '../../types/daemon.types';
import type { PanelPart } from '../../types/inspector.types';

/** The side panel's parts, in the order it stacks them. */
export const PANEL_PARTS: readonly PanelPart[] = ['activity', 'terminals', 'pins', 'mockup', 'health'];

// How full the context may get before its ring warns, then alarms: a compaction comes near.
const WARN_SHARE = 0.75;
const DANGER_SHARE = 0.9;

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
