// The marks of a command that does more than run a list of programs, outside its quotes: a substitution, a
// redirection, a subshell, a background job or a second line. A rule about programs cannot vouch for those, so they
// are always asked about.
const OPAQUE_MARKS: ReadonlySet<string> = new Set(['`', '>', '<', '(', ')', '\n']);
// What a new word may follow: a `#` after one of them starts a comment.
const WORD_BREAKS: ReadonlySet<string> = new Set([' ', '\t', ';', '|', '&']);
// What makes a `$` more than a variable: a substitution, or bash's `$'…'` and `$"…"` quotes.
const AFTER_DOLLAR: ReadonlySet<string> = new Set(['(', "'", '"']);
const COMMENT = '#';
const SINGLE_QUOTE = "'";
const DOUBLE_QUOTE = '"';
const BACKSLASH = '\\';
const WHITESPACE = /\s+/;
const ENVIRONMENT_ASSIGNMENT = /^[A-Za-z_][A-Za-z0-9_]*=/;
// ssh's options whose value is a word of its own (`-p 2222`): skipping the option alone would make its value look
// like the host.
const SSH_OPTIONS_WITH_A_WORD: ReadonlySet<string> = new Set([
  'b',
  'c',
  'D',
  'E',
  'e',
  'F',
  'I',
  'i',
  'J',
  'L',
  'l',
  'm',
  'O',
  'o',
  'p',
  'Q',
  'R',
  'S',
  'W',
  'w',
]);
// Programs that run what their words say rather than a thing of their own: allowing one by its name would allow
// anything after it.
const RUNNERS: ReadonlySet<string> = new Set([
  'bash',
  'bunx',
  'command',
  'dash',
  'doas',
  'env',
  'eval',
  'exec',
  'find',
  'fish',
  'nice',
  'nohup',
  'npx',
  'parallel',
  'pnpx',
  'sh',
  'ssh',
  'sudo',
  'time',
  'timeout',
  'watch',
  'xargs',
  'zsh',
]);
// The shell's own words that begin a statement without being its program (`do rm -rf x`), or that run a file's
// lines (`source`): allowing one by its name would allow anything after it.
const SHELL_WORDS: ReadonlySet<string> = new Set([
  '!',
  '.',
  '[[',
  'builtin',
  'case',
  'coproc',
  'do',
  'done',
  'elif',
  'else',
  'esac',
  'fi',
  'for',
  'function',
  'if',
  'in',
  'select',
  'source',
  'then',
  'until',
  'while',
  '{',
  '}',
]);
// The words that make a program named for itself run something else: git's own settings name programs it runs, and
// npm runs any package's.
const RUNNING_WORDS: Readonly<Record<string, readonly string[]>> = {
  git: ['-c', '--config-env', '--exec-path'],
  npm: ['exec', 'x'],
};

const runsItsWords = (program: string, words: readonly string[]): boolean =>
  RUNNERS.has(program)
  || SHELL_WORDS.has(program)
  || (RUNNING_WORDS[program] ?? []).some((marker) =>
    words.some((word) => word === marker || word.startsWith(`${marker}=`))
  );

/**
 * What an ssh command reaches: its host, which is the unit a person allows, since what runs there is that host's own
 * shell and no list of programs can tell it. `ssh marvin 'cd x && ls'` names `ssh marvin`.
 */
const sshTarget = (words: readonly string[]): string | undefined => {
  if (words[0] !== 'ssh') {
    return undefined;
  }
  for (let index = 1; index < words.length; index += 1) {
    const word = words[index] ?? '';
    if (word === '--') {
      continue;
    }
    if (word.startsWith('-') && word.length > 1) {
      if (word.length === 2 && SSH_OPTIONS_WITH_A_WORD.has(word.slice(1))) {
        index += 1;
      }
      continue;
    }
    return `ssh ${word}`;
  }
  return undefined;
};

/**
 * The program a part of a command runs, when its name says what runs: not after a variable set for it (PATH,
 * LD_PRELOAD and git's own change what a name means), and not a program that runs what its words say, unless its
 * words name the host it reaches.
 */
const programOf = (part: string): string | undefined => {
  const [program, ...words] = part.split(WHITESPACE).filter((word) => word !== '');
  if (program === undefined || ENVIRONMENT_ASSIGNMENT.test(program)) {
    return undefined;
  }
  return runsItsWords(program, words) ? sshTarget([program, ...words]) : program;
};

const isDefined = (value: string | undefined): value is string => value !== undefined;

/** One reading of a command: the statements found, the one being read, and the quote it is in. */
class StatementReader {
  private _statements: string[] = [];
  private _current = '';
  private _quote: string | undefined;

  /** The statements of the command, or undefined when it does more than a list of programs can tell. */
  read(command: string): string[] | undefined {
    for (let index = 0; index < command.length; index += 1) {
      const skip = this._step(command, index);
      if (skip === undefined) {
        return undefined;
      }
      index += skip;
    }
    if (this._quote !== undefined) {
      return undefined;
    }
    this._flush();
    return this._statements;
  }

  /** Reads one character, and answers how many characters after it belong to it too. */
  private _step(command: string, index: number): number | undefined {
    const char = command[index] ?? '';
    if (this._quote === SINGLE_QUOTE) {
      this._inSingle(char);
      return 0;
    }
    if (this._quote === DOUBLE_QUOTE) {
      return this._inDouble(char, command[index + 1]);
    }
    return this._plain(command, index);
  }

  private _inSingle(char: string): void {
    if (char === SINGLE_QUOTE) {
      this._quote = undefined;
    } else {
      this._current += char;
    }
  }

  private _inDouble(char: string, next: string | undefined): number | undefined {
    if (char === DOUBLE_QUOTE) {
      this._quote = undefined;
      return 0;
    }
    if (char === BACKSLASH && next !== undefined) {
      this._current += next;
      return 1;
    }
    if (char === '`' || (char === '$' && next === '(')) {
      return undefined;
    }
    this._current += char;
    return 0;
  }

  private _plain(command: string, index: number): number | undefined {
    const char = command[index] ?? '';
    const next = command[index + 1];
    if (char === SINGLE_QUOTE || char === DOUBLE_QUOTE) {
      this._quote = char;
      return 0;
    }
    if (char === BACKSLASH && next !== undefined) {
      this._current += next;
      return 1;
    }
    if (this._refused(command, index, char, next)) {
      return undefined;
    }
    return this._separated(char, next);
  }

  /** Whether what follows this character runs more than a list of programs can tell. */
  private _refused(command: string, index: number, char: string, next: string | undefined): boolean {
    if (char === '$' && next !== undefined && AFTER_DOLLAR.has(next)) {
      return true;
    }
    if (char === COMMENT && (index === 0 || WORD_BREAKS.has(command[index - 1] ?? ''))) {
      return true;
    }
    return OPAQUE_MARKS.has(char);
  }

  /** Reads a separator, which ends a statement, and answers how many characters after it belong to it too. */
  private _separated(char: string, next: string | undefined): number | undefined {
    if (char === ';' || char === '|') {
      this._flush();
      return 0;
    }
    if (char === '&') {
      if (next !== '&') {
        return undefined;
      }
      this._flush();
      return 1;
    }
    this._current += char;
    return 0;
  }

  private _flush(): void {
    const part = this._current.trim();
    if (part !== '') {
      this._statements.push(part);
    }
    this._current = '';
  }
}

/**
 * The statements of a command, split at its separators (`;`, `|`, `&&`, `||`) and not inside its quotes, or
 * `undefined` when the command does more than a list of programs can tell: a substitution the shell runs (not one in
 * single quotes, which quotes it), a redirection, a subshell, a background job or a second line. A separator inside
 * quotes belongs to the argument, so `ssh marvin 'cd x && ls'` is one statement. The quotes understood are the plain
 * two: bash's `$'…'` (where `\'` does not end it) and a `#` comment (where a quote is no quote) would make this
 * reading and the shell's differ on where a quote ends, so a command with either is not known.
 */
const statementsOf = (command: string): string[] | undefined => new StatementReader().read(command);

/**
 * The programs a shell command runs, one per statement (`npm test && git status` gives npm and git), or `undefined`
 * when the command does more than that list can tell: it sets a variable first, one of its programs runs what its
 * words say (except ssh, which is named by the host it reaches), or it does something a list of programs cannot
 * describe. daemon/permissions decides with the same rule, in Go: the tests of both hold the same cases.
 */
export function commandPrograms(command: string): string[] | undefined {
  const statements = statementsOf(command);
  if (statements === undefined) {
    return undefined;
  }
  const programs = statements.map(programOf);
  return programs.length > 0 && programs.every(isDefined) ? programs : undefined;
}
