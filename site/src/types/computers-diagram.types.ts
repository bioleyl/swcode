/** The colour a computer of the diagram is tinted with, as swcode tints the app for the computer in use. */
export type ComputerTone = 'accent' | 'warn' | 'ok';

/** A computer of the diagram: its name, the model it runs and where its sessions stand. */
export interface DiagramComputer {
  model: string;
  name: string;
  state: string;
  tone: ComputerTone;
}
