import { commandPrograms } from '../../../../shared/permissions/command-programs';

import type { ToolName } from '../../../../shared/protocol/session.schema';
import type { ToolLabel } from '../../types/labels.types';

const TOOL_LABELS: Readonly<Record<ToolName, ToolLabel>> = {
  acceptproblem: {
    doing: 'Accepting',
    icon: 'check',
    name: 'Accept problem',
    question: 'Accept this problem?',
    writing: 'Accepting a problem',
  },
  agent: {
    doing: 'Running an agent:',
    icon: 'bot',
    name: 'Agent',
    question: 'Start this agent?',
    writing: 'Briefing an agent',
  },
  architecture: {
    doing: 'Checking',
    icon: 'heart-pulse',
    name: 'Code health',
    question: 'Check the code’s health?',
    writing: 'Checking the code',
  },
  bash: {
    doing: 'Running',
    icon: 'terminal',
    name: 'Bash',
    question: 'Run this command?',
    writing: 'Writing a command',
  },
  browserclick: {
    doing: 'Clicking',
    icon: 'corner-left-up',
    name: 'Browser click',
    question: 'Click this element?',
    writing: 'Clicking an element',
  },
  browserdiagnostics: {
    doing: 'Reading the page’s errors',
    icon: 'circle-alert',
    name: 'Browser diagnostics',
    question: 'Read the page’s errors?',
    writing: 'Reading the page’s errors',
  },
  browseropen: {
    doing: 'Opening',
    icon: 'globe',
    name: 'Browser open',
    question: 'Open this page?',
    writing: 'Opening a page',
  },
  browserscreenshot: {
    doing: 'Capturing',
    icon: 'camera',
    name: 'Browser screenshot',
    question: 'Capture this page?',
    writing: 'Capturing a page',
  },
  browsersnapshot: {
    doing: 'Inspecting',
    icon: 'search',
    name: 'Browser snapshot',
    question: 'Inspect this page?',
    writing: 'Inspecting a page',
  },
  browsertype: {
    doing: 'Typing into',
    icon: 'keyboard',
    name: 'Browser type',
    question: 'Type into this field?',
    writing: 'Typing into a field',
  },
  closetodo: {
    doing: 'Closing',
    icon: 'check',
    name: 'Close todo',
    question: 'Close this todo?',
    writing: 'Closing a todo',
  },
  draw: {
    doing: 'Drawing',
    icon: 'image',
    name: 'Draw',
    question: 'Draw this picture?',
    writing: 'Describing a picture',
  },
  edit: {
    doing: 'Editing',
    icon: 'pencil',
    name: 'Edit',
    question: 'Edit this file?',
    writing: 'Writing an edit',
  },
  glob: {
    doing: 'Listing',
    icon: 'folder-search',
    name: 'Glob',
    question: 'List these files?',
    writing: 'Listing files',
  },
  grep: {
    doing: 'Searching for',
    icon: 'search',
    name: 'Grep',
    question: 'Search these files?',
    writing: 'Searching the files',
  },
  handoff: {
    doing: 'Handing off',
    icon: 'workflow',
    name: 'Handoff',
    question: 'Hand off this step?',
    writing: 'Writing the handoff',
  },
  image: {
    doing: 'Making',
    icon: 'image',
    name: 'Image',
    question: 'Make this picture?',
    writing: 'Describing a picture',
  },
  kill: {
    doing: 'Stopping',
    icon: 'stop',
    name: 'Kill',
    question: 'Stop this command?',
    writing: 'Stopping a command',
  },
  mcp: {
    doing: 'Calling',
    icon: 'plug',
    name: 'MCP',
    question: 'Call this tool of an MCP server?',
    writing: 'Calling an MCP server',
  },
  mockup: {
    doing: 'Drawing a proposal',
    icon: 'image',
    name: 'Mockup',
    question: 'Draw this proposal?',
    writing: 'Drawing a proposal',
  },
  notes: {
    doing: 'Noting',
    icon: 'book-plus',
    name: 'Notes',
    question: 'Add these notes to AGENTS.md?',
    writing: 'Writing notes',
  },
  output: {
    doing: 'Reading the output of',
    icon: 'terminal',
    name: 'Output',
    question: 'Read this output?',
    writing: 'Reading a command’s output',
  },
  plan: {
    doing: 'Updating the plan:',
    icon: 'list-checks',
    name: 'Plan',
    question: 'Update the plan?',
    writing: 'Updating the plan',
  },
  question: {
    doing: 'Asking:',
    icon: 'circle-question',
    name: 'Question',
    question: 'Ask these questions?',
    writing: 'Writing questions',
  },
  read: {
    doing: 'Reading',
    icon: 'file-text',
    name: 'Read',
    question: 'Read this file?',
    writing: 'Reading a file',
  },
  readterminal: {
    doing: 'Reading the terminal',
    icon: 'terminal',
    name: 'Terminal output',
    question: 'Read this terminal?',
    writing: 'Reading a terminal’s output',
  },
  saveskill: {
    doing: 'Saving the skill',
    icon: 'book-plus',
    name: 'Save skill',
    question: 'Save this skill?',
    writing: 'Writing a skill',
  },
  screenshot: {
    doing: 'Looking at',
    icon: 'camera',
    name: 'Screenshot',
    question: 'Look at this page?',
    writing: 'Looking at a page',
  },
  skill: {
    doing: 'Loading the skill',
    icon: 'book-open',
    name: 'Skill',
    question: 'Load this skill?',
    writing: 'Loading a skill',
  },
  terminal: {
    doing: 'Running in a terminal',
    icon: 'terminal',
    name: 'Terminal',
    question: 'Run this in a terminal?',
    writing: 'Opening a terminal',
  },
  todo: {
    doing: 'Opening',
    icon: 'list-checks',
    name: 'Todo',
    question: 'Open this todo?',
    writing: 'Opening a todo',
  },
  webfetch: {
    doing: 'Reading',
    icon: 'link',
    name: 'Fetch',
    question: 'Read this page?',
    writing: 'Reading a web page',
  },
  websearch: {
    doing: 'Searching the web for',
    icon: 'globe',
    name: 'Search',
    question: 'Search the web?',
    writing: 'Searching the web',
  },
  workflow: {
    doing: 'Proposing',
    icon: 'workflow',
    name: 'Workflow',
    question: 'Propose this workflow?',
    writing: 'Proposing a workflow',
  },
  write: {
    doing: 'Writing',
    icon: 'file-plus',
    name: 'Write',
    question: 'Write this file?',
    writing: 'Writing a file',
  },
};

const UNKNOWN_TOOL: ToolLabel = {
  doing: 'Calling',
  icon: 'circle-alert',
  name: 'Tool',
  question: 'Run this tool?',
  writing: 'Calling a tool',
};

export const toolLabel = (tool: ToolName | undefined): ToolLabel => (tool ? TOOL_LABELS[tool] : UNKNOWN_TOOL);

const ALL_EDITS = 'Allow all edits in this session';
const never = (): undefined => undefined;

/**
 * What an answer for more than one call covers: every edit, which a session can allow and a project cannot (its
 * sessions start in the mode that accepts edits when it says so), or the calls these words name ("git", "git outside
 * the sandbox", "github’s tools"), which either can.
 */
type Grant = { kind: 'edits' } | { kind: 'named'; what: string };

const EDITS: Grant = { kind: 'edits' };
const edits = (): Grant => EDITS;

// A call to an MCP server's tool is summed up as "<server> · <tool> <arguments>" (`ServerTool` in the daemon).
const SERVER_MARK = ' · ';

const serverGrant = (summary: string): Grant | undefined => {
  const end = summary.indexOf(SERVER_MARK);
  return end > 0 ? { kind: 'named', what: `${summary.slice(0, end)}’s tools` } : undefined;
};

const programsGrant = (command: string, outside: boolean): Grant | undefined => {
  const programs = commandPrograms(command);
  if (!programs) {
    return undefined;
  }
  const names = [...new Set(programs)].join(', ');
  return { kind: 'named', what: outside ? `${names} outside the sandbox` : names };
};

// A terminal's call is summed up as "<title>: <command>" (`terminalTool` in the daemon).
const TITLE_MARK = ': ';

const terminalGrant = (summary: string, outside: boolean): Grant | undefined => {
  const start = summary.indexOf(TITLE_MARK);
  return programsGrant(start < 0 ? summary : summary.slice(start + TITLE_MARK.length), outside);
};

// What an answer for more than this call covers, as the daemon grants it (`GrantForSession`, `AllowedBy`).
const GRANTS: Readonly<Record<ToolName, (summary: string, outside: boolean) => Grant | undefined>> = {
  acceptproblem: never,
  agent: never,
  architecture: never,
  bash: programsGrant,
  browserclick: never,
  browserdiagnostics: never,
  browseropen: never,
  browserscreenshot: never,
  browsersnapshot: never,
  browsertype: never,
  closetodo: never,
  draw: never,
  edit: edits,
  glob: never,
  grep: never,
  handoff: never,
  image: edits,
  kill: never,
  mcp: serverGrant,
  mockup: edits,
  notes: edits,
  output: never,
  plan: never,
  question: never,
  read: never,
  readterminal: never,
  saveskill: edits,
  screenshot: never,
  skill: never,
  terminal: terminalGrant,
  todo: never,
  webfetch: never,
  websearch: never,
  workflow: never,
  write: edits,
};

const grantOf = (tool: ToolName | undefined, summary: string, outside: boolean): Grant | undefined =>
  tool ? GRANTS[tool](summary, outside) : undefined;

/**
 * The label of the "for this session" button, or `undefined` when such a grant would not cover the call. `outside`:
 * the command leaves the sandbox the session's commands run in, and the grant is for that.
 */
export const sessionGrantLabel = (
  tool: ToolName | undefined,
  summary: string,
  outside = false
): string | undefined => {
  const grant = grantOf(tool, summary, outside);
  if (grant?.kind === 'named') {
    return `Always allow ${grant.what} in this session`;
  }
  return grant ? ALL_EDITS : undefined;
};

/**
 * The label of the "in this project" button, which every session of the project then goes by; `undefined` for a
 * call the project keeps no rule about.
 */
export const projectGrantLabel = (
  tool: ToolName | undefined,
  summary: string,
  outside = false
): string | undefined => {
  const grant = grantOf(tool, summary, outside);
  return grant?.kind === 'named' ? `Always allow ${grant.what} in this project` : undefined;
};
