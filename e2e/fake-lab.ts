import { execFileSync } from 'node:child_process';
import { once } from 'node:events';
import { existsSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from 'node:fs';
import { createServer } from 'node:http';
import { tmpdir } from 'node:os';
import { join, normalize } from 'node:path';

import type { IncomingMessage, ServerResponse } from 'node:http';
import type { FakeLab } from './types/fake-lab.types.js';

const HOST = '127.0.0.1';
const LOGIN = 'ada';
const SECRET = 'lab_s3cr3t-token';
const LINK_PATH = '/api/connect/0123456789abcdefghij';
const GIT_PATH = '/git/';
const MCP_PATH = '/mcp/SHOP';
const OK = 200;
const NO_CONTENT = 204;
const UNAUTHORIZED = 401;
const NOT_FOUND = 404;

const SETUP = {
  connected: '',
  description: 'Sells things.',
  folder: 'SHOP',
  git: `${GIT_PATH}SHOP.git`,
  login: LOGIN,
  mcp: { name: 'lab-shop', path: MCP_PATH },
  person: 'Ada',
  project: 'The shop',
  prompt: 'Take the next ticket and show me your plan.',
  service: 'Lab',
  tokenName: 'LAB_TOKEN',
  version: 1,
};

const bodyOf = async (request: IncomingMessage): Promise<Record<string, unknown>> => {
  const chunks: Buffer[] = [];
  for await (const chunk of request) {
    chunks.push(chunk as Buffer);
  }
  const text = Buffer.concat(chunks).toString('utf8');
  return text === '' ? {} : (JSON.parse(text) as Record<string, unknown>);
};

const json = (response: ServerResponse, body: unknown): void => {
  response.setHeader('content-type', 'application/json');
  response.end(JSON.stringify(body));
};

/** A bare repository with one commit, in the files git's plain HTTP reads. */
const makeRepository = (): string => {
  const root = mkdtempSync(join(tmpdir(), 'swcode-e2e-lab-'));
  const git = (...args: string[]): void => {
    execFileSync('git', ['-c', 'user.name=Ada', '-c', 'user.email=ada@example.com', ...args], {
      cwd: root,
      stdio: 'ignore',
    });
  };
  git('init', 'work');
  writeFileSync(join(root, 'work', 'README.md'), 'The shop.\n');
  git('-C', 'work', 'add', '.');
  git('-C', 'work', 'commit', '-m', 'First');
  git('clone', '--bare', 'work', 'SHOP.git');
  git('-C', 'SHOP.git', 'update-server-info');
  return root;
};

/** The server of a project: its setup link, which gives a token, and what the token opens. */
export async function startFakeLab(): Promise<FakeLab> {
  const root = makeRepository();
  const machines: string[] = [];
  const basic = `Basic ${Buffer.from(`${LOGIN}:${SECRET}`).toString('base64')}`;

  const serveFile = (path: string, request: IncomingMessage, response: ServerResponse): void => {
    if (request.headers.authorization !== basic) {
      response.writeHead(UNAUTHORIZED, { 'www-authenticate': 'Basic realm="Lab"' }).end();
      return;
    }
    const file = join(root, normalize(path.slice(GIT_PATH.length)));
    if (!existsSync(file)) {
      response.writeHead(NOT_FOUND).end();
      return;
    }
    response.writeHead(OK).end(readFileSync(file));
  };

  const serveMcp = async (request: IncomingMessage, response: ServerResponse): Promise<void> => {
    if (request.headers.authorization !== `Bearer ${SECRET}`) {
      response.writeHead(UNAUTHORIZED).end();
      return;
    }
    const asked = await bodyOf(request);
    const results: Readonly<Record<string, unknown>> = {
      initialize: { capabilities: {}, protocolVersion: '2025-06-18' },
      'tools/list': { tools: [{ inputSchema: { type: 'object' }, name: 'next_ticket' }] },
    };
    json(response, { id: asked.id, jsonrpc: '2.0', result: results[String(asked.method)] ?? {} });
  };

  const serve = async (request: IncomingMessage, response: ServerResponse): Promise<void> => {
    const path = new URL(request.url ?? '/', `http://${HOST}`).pathname;
    if (path.startsWith(GIT_PATH)) {
      serveFile(path, request, response);
      return;
    }
    if (path === MCP_PATH) {
      await serveMcp(request, response);
      return;
    }
    if (path === LINK_PATH) {
      json(response, SETUP);
      return;
    }
    if (path === `${LINK_PATH}/token`) {
      json(response, { secret: SECRET });
      return;
    }
    if (path === `${LINK_PATH}/done`) {
      machines.push(String((await bodyOf(request)).machine));
      response.writeHead(NO_CONTENT).end();
      return;
    }
    response.writeHead(NOT_FOUND).end();
  };

  const server = createServer((request, response) => void serve(request, response));
  server.listen(0, HOST);
  await once(server, 'listening');
  const address = server.address();
  const url = `http://${HOST}:${typeof address === 'object' && address !== null ? address.port : 0}`;
  return {
    link: `${url}${LINK_PATH}`,
    machines,
    stop: async () => {
      server.closeAllConnections();
      server.close();
      await once(server, 'close');
      rmSync(root, { force: true, recursive: true });
    },
    url,
  };
}
