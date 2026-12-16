import type { DiagramComputer } from '../types/computers-diagram.types';

/** The devices the one app runs on, as the diagram's left side shows them. */
export const COMPUTERS_DIAGRAM_DEVICES = [
  { icon: 'monitor', name: 'Windows app' },
  { icon: 'globe', name: 'Browser' },
  { icon: 'smartphone', name: 'Phone' },
] as const;

/** The computers the diagram's app holds: each its own swcode, its own model and its own sessions. */
export const COMPUTERS_DIAGRAM_COMPUTERS: ReadonlyArray<DiagramComputer> = [
  { model: 'Qwen3-Coder 30B · llama.cpp', name: 'Workstation', state: '2 working', tone: 'accent' },
  { model: 'gpt-oss-120b · vLLM', name: 'Mini PC', state: 'Needs you', tone: 'warn' },
  { model: 'DeepSeek · hosted API', name: 'Laptop', state: 'Done', tone: 'ok' },
];
