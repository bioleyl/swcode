import type { ProblemPiece } from '../../types/problem-text.types';

const QUOTED = /`([^`]+)`/g;
const SPACES = /(\s+)/;
const SEPARATOR = '/';
/** What may close a path in a sentence and is not part of it. */
const TRAILING = /[.,;:)]+$/;

/**
 * Splits a sentence into words and paths: what the daemon quotes with backticks, and any word holding a slash.
 * The quotes go; the page draws a path as code that breaks only after a slash.
 */
export function problemPieces(text: string): ProblemPiece[] {
  const pieces: ProblemPiece[] = [];
  let last = 0;
  for (const match of text.matchAll(QUOTED)) {
    pieces.push(...wordPieces(text.slice(last, match.index)));
    pieces.push({ kind: 'path', text: match[1] ?? '' });
    last = match.index + match[0].length;
  }
  pieces.push(...wordPieces(text.slice(last)));
  return joined(pieces);
}

function wordPieces(text: string): ProblemPiece[] {
  return text
    .split(SPACES)
    .filter((word) => word !== '')
    .flatMap((word): ProblemPiece[] => {
      if (!word.includes(SEPARATOR)) {
        return [{ kind: 'text', text: word }];
      }
      const trailing = TRAILING.exec(word)?.[0] ?? '';
      const path = word.slice(0, word.length - trailing.length);
      return trailing === ''
        ? [{ kind: 'path', text: path }]
        : [
            { kind: 'path', text: path },
            { kind: 'text', text: trailing },
          ];
    });
}

/** Neighbouring words make one piece, so the page draws a text node per run of words. */
function joined(pieces: ProblemPiece[]): ProblemPiece[] {
  return pieces.reduce<ProblemPiece[]>((all, piece) => {
    const before = all.at(-1);
    if (before?.kind === 'text' && piece.kind === 'text') {
      before.text += piece.text;
      return all;
    }
    all.push({ ...piece });
    return all;
  }, []);
}

/** A path in the parts the page may break between: each ends with its slash but the last. */
export function pathParts(path: string): string[] {
  return path.split(SEPARATOR).map((part, at, parts) => (at < parts.length - 1 ? part + SEPARATOR : part));
}

/** The sentence as nodes: words as text, paths as code broken only after their slashes. */
export function problemText(text: string): Node[] {
  return problemPieces(text).map((piece) =>
    piece.kind === 'text' ? document.createTextNode(piece.text) : pathNode(piece.text)
  );
}

/** A path as code, with a break allowed after each slash and nowhere else. */
export function pathNode(path: string): HTMLElement {
  const code = document.createElement('code');
  code.className = 'path';
  pathParts(path).forEach((part, at) => {
    if (at > 0) {
      code.append(document.createElement('wbr'));
    }
    code.append(part);
  });
  return code;
}
