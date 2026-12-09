/** A piece of a Code health sentence: words, or a path the page may break only at its slashes. */
export type ProblemPiece = { kind: 'text' | 'path'; text: string };
