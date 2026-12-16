import { describe, expect, it } from 'vitest';

import { pathParts, problemPieces } from '../src/lib/view/problem-text';

describe('problemPieces', () => {
  it('takes a quoted name and a word with a slash for paths, and keeps the punctuation after one out', () => {
    expect(problemPieces('`Service.run` in daemon/sessions/turn.go:170 is long.')).toEqual([
      { kind: 'path', text: 'Service.run' },
      { kind: 'text', text: ' in ' },
      { kind: 'path', text: 'daemon/sessions/turn.go:170' },
      { kind: 'text', text: ' is long.' },
    ]);
    expect(problemPieces('web/src and web/lib, both.')).toEqual([
      { kind: 'path', text: 'web/src' },
      { kind: 'text', text: ' and ' },
      { kind: 'path', text: 'web/lib' },
      { kind: 'text', text: ', both.' },
    ]);
  });

  it('leaves a sentence without paths one piece of text', () => {
    expect(problemPieces('Nothing uses it.')).toEqual([{ kind: 'text', text: 'Nothing uses it.' }]);
  });
});

describe('pathParts', () => {
  it('ends each part with its slash but the last', () => {
    expect(pathParts('web/src/lib')).toEqual(['web/', 'src/', 'lib']);
  });
});
