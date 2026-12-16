import { describe, expect, it } from 'vitest';

import {
  anyStarting,
  configLine,
  entriesOf,
  formOf,
  SERVER_STATES,
  serverLine,
  serverOf,
  statusOf,
} from '../src/lib/mcp-view';
import { ALLOWED_RULE_LABELS, allowedRows } from '../src/lib/project-allowed';
import { projectGrantLabel, sessionGrantLabel, toolLabel } from '../src/lib/tool-labels';

import type { McpServer, McpServerConfig, Project } from '../../shared/protocol/project.schema';
import type { McpServerForm } from '../src/types/mcp.types';

const server = (changes: Partial<McpServer>): McpServer => ({
  name: 'files',
  state: 'ready',
  target: 'npx -y server-files .',
  tools: 3,
  ...changes,
});

describe('an MCP server’s row', () => {
  it('says its command or address, then its tools once it is ready', () => {
    expect(serverLine(server({}))).toBe('npx -y server-files . · 3 tools');
    expect(serverLine(server({ target: 'https://example.com/mcp', tools: 1 }))).toBe(
      'https://example.com/mcp · 1 tool'
    );
    expect(serverLine(server({ state: 'starting', tools: 0 }))).toBe('npx -y server-files .');
  });

  it('says why a server has no tools when it failed', () => {
    expect(serverLine(server({ problem: 'exec: "npx": not found', state: 'failed', tools: 0 }))).toBe(
      'npx -y server-files . · exec: "npx": not found'
    );
    expect(serverLine(server({ state: 'failed', tools: 0 }))).toBe('npx -y server-files . · It did not start.');
  });

  it('has a badge for each state, and is read again while one starts', () => {
    expect(SERVER_STATES.ready).toEqual({ label: 'Ready', tone: 'ok' });
    expect(SERVER_STATES.failed.tone).toBe('danger');
    expect(anyStarting([server({}), server({ state: 'starting' })])).toBe(true);
    expect(anyStarting([server({}), server({ state: 'failed' })])).toBe(false);
  });

  it('says what a server is before the daemon says where it stands', () => {
    expect(configLine({ args: ['-y', 'server-files', '.'], command: 'npx', name: 'files' })).toBe(
      'npx -y server-files .'
    );
    expect(configLine({ name: 'docs', url: 'https://example.com/mcp' })).toBe('https://example.com/mcp');
    expect(statusOf({ servers: [server({})] }, 'files')).toEqual(server({}));
    expect(statusOf({ servers: [server({})] }, 'docs')).toBeUndefined();
    expect(statusOf(undefined, 'files')).toBeUndefined();
  });
});

const PROGRAM: McpServerConfig = {
  args: ['-y', '@modelcontextprotocol/server-filesystem', 'my folder'],
  command: 'npx',
  // biome-ignore lint/style/useNamingConvention: environment variables are named as the program reads them
  env: { API_KEY: 'a=b', DEBUG: '1' },
  name: 'files',
};
const ADDRESS: McpServerConfig = {
  // biome-ignore lint/style/useNamingConvention: headers are named as HTTP names them
  headers: { Authorization: 'Bearer: x' },
  name: 'docs',
  url: 'https://example.com/mcp',
};

const form = (changes: Partial<McpServerForm>): McpServerForm => ({ ...formOf(undefined), ...changes });

describe('an MCP server’s dialog', () => {
  it('gives back the server it was opened on, a line per argument, variable and header', () => {
    expect(formOf(PROGRAM)).toMatchObject({
      args: '-y\n@modelcontextprotocol/server-filesystem\nmy folder',
      env: 'API_KEY=a=b\nDEBUG=1',
      kind: 'program',
    });
    expect(formOf(ADDRESS)).toMatchObject({ headers: 'Authorization: Bearer: x', kind: 'address' });
    expect(serverOf(formOf(PROGRAM), [])).toEqual({ ok: true, server: PROGRAM });
    expect(serverOf(formOf(ADDRESS), [])).toEqual({ ok: true, server: ADDRESS });
  });

  it('keeps only what the kind it is has, and nothing empty', () => {
    expect(
      serverOf(form({ args: '\n', command: ' uvx ', env: '', headers: 'X: y', name: 'git', url: 'https://x' }), [])
    ).toEqual({
      ok: true,
      server: { command: 'uvx', name: 'git' },
    });
    expect(
      serverOf(form({ args: 'a', headers: '', kind: 'address', name: 'web', url: 'https://x.dev/mcp' }), [])
    ).toEqual({
      ok: true,
      server: { name: 'web', url: 'https://x.dev/mcp' },
    });
  });

  it('refuses a server the project cannot keep, and says why', () => {
    const refused = (changes: Partial<McpServerForm>, taken: string[] = []): string => {
      const read = serverOf(form({ command: 'npx', name: 'files', ...changes }), taken);
      return read.ok ? '' : read.problem;
    };
    expect(refused({ name: '' })).toContain('letters, digits');
    expect(refused({ name: 'my files' })).toContain('letters, digits');
    expect(refused({ name: 'x'.repeat(33) })).toContain('32 at most');
    expect(refused({}, ['files'])).toContain('already has');
    expect(refused({ command: ' ' })).toContain('needs its command');
    expect(refused({ env: 'TOKEN' })).toContain('TOKEN');
    expect(refused({ env: '1TOKEN=x' })).toContain('1TOKEN');
    expect(refused({ kind: 'address', url: 'example.com/mcp' })).toContain('http');
    expect(refused({ kind: 'address', url: 'ftp://example.com' })).toContain('http');
    expect(refused({ headers: 'Bearer x', kind: 'address', url: 'https://example.com' })).toContain('Bearer x');
  });

  it('reads variables and headers by their first separator', () => {
    expect(entriesOf(' a = 1 \n\nb=x=y', 'env')).toEqual({ entries: { a: '1', b: 'x=y' }, ok: true });
    expect(entriesOf('=nameless', 'env')).toEqual({ line: '=nameless', ok: false });
    expect(entriesOf('Authorization: Bearer a:b', 'headers')).toEqual({
      // biome-ignore lint/style/useNamingConvention: headers are named as HTTP names them
      entries: { Authorization: 'Bearer a:b' },
      ok: true,
    });
  });
});

describe('a call to an MCP server’s tool', () => {
  it('is asked about as one, and allowed for the session by its server', () => {
    expect(toolLabel('mcp').question).toBe('Call this tool of an MCP server?');
    expect(sessionGrantLabel('mcp', 'github · create_issue {"title":"Bug"}')).toBe(
      'Always allow github’s tools in this session'
    );
    expect(sessionGrantLabel('mcp', 'no server here')).toBeUndefined();
  });
});

describe('a command that leaves the sandbox', () => {
  it('is allowed for the session as such, by its programs', () => {
    expect(sessionGrantLabel('bash', 'git push', true)).toBe(
      'Always allow git outside the sandbox in this session'
    );
    expect(sessionGrantLabel('bash', 'git push')).toBe('Always allow git in this session');
    expect(sessionGrantLabel('bash', 'echo $(date)', true)).toBeUndefined();
  });

  it('names ssh by the host it reaches, whatever it runs there', () => {
    const reach =
      "ssh marvin 'cd ~/tts/kokoro && curl -sL -o model.onnx https://example.com/model.onnx && ls -lh'";
    expect(sessionGrantLabel('bash', reach, true)).toBe(
      'Always allow ssh marvin outside the sandbox in this session'
    );
    expect(projectGrantLabel('bash', reach, true)).toBe(
      'Always allow ssh marvin outside the sandbox in this project'
    );
    expect(sessionGrantLabel('bash', 'ssh -p 2222 marvin ls', true)).toBe(
      'Always allow ssh marvin outside the sandbox in this session'
    );
    expect(sessionGrantLabel('bash', 'ssh', true)).toBeUndefined();
  });

  it('is named by its command in a terminal, not by the terminal’s title', () => {
    expect(sessionGrantLabel('terminal', 'setup: sudo apt install jq', true)).toBeUndefined();
    expect(sessionGrantLabel('terminal', 'dev server: npm run dev', true)).toBe(
      'Always allow npm outside the sandbox in this session'
    );
    expect(sessionGrantLabel('terminal', 'dev server: npm run dev')).toBe('Always allow npm in this session');
  });
});

describe('an answer for the whole project', () => {
  it('is offered for programs and MCP servers, never for edits', () => {
    expect(projectGrantLabel('bash', 'npm test && git status')).toBe('Always allow npm, git in this project');
    expect(projectGrantLabel('bash', 'git push', true)).toBe(
      'Always allow git outside the sandbox in this project'
    );
    expect(projectGrantLabel('mcp', 'github · create_issue {}')).toBe(
      'Always allow github’s tools in this project'
    );
    expect(projectGrantLabel('edit', 'src/a.ts')).toBeUndefined();
    expect(projectGrantLabel('bash', 'echo $(date)')).toBeUndefined();
    expect(sessionGrantLabel('edit', 'src/a.ts')).toBe('Allow all edits in this session');
  });

  it('is listed in the project’s Config, programs first', () => {
    const project: Project = {
      allowed: { outside: ['git'], programs: ['git', 'npm'], servers: ['github'] },
      createdAt: '2026-11-13T00:00:00.000Z',
      host: { kind: 'local' },
      id: 'p1',
      name: 'app',
      path: '/home/someone/app',
      skillsOff: [],
      todos: [],
    };
    expect(allowedRows(project)).toEqual([
      { name: 'git', rule: 'program' },
      { name: 'npm', rule: 'program' },
      { name: 'git', rule: 'outside' },
      { name: 'github', rule: 'server' },
    ]);
    expect(allowedRows({ ...project, allowed: undefined })).toEqual([]);
    expect(ALLOWED_RULE_LABELS.server.icon).toBe('plug');
  });
});
