// biome-ignore-all lint/style/useNamingConvention: headers and variables are named as servers want them
// biome-ignore-all lint/suspicious/noTemplateCurlyInString: ${NAME} is what a header writes, not a template
import { describe, expect, it } from 'vitest';

import { tokenFormOf, tokenLine, tokenOf } from '../src/lib/tokens-view';

import type { McpServerConfig, ProjectToken } from '../../shared/protocol/project.schema';

const TOKEN: ProjectToken = { address: 'http://localhost:5173', name: 'AILAB_TOKEN' };

describe('a token’s dialog', () => {
  it('gives back the token it opened on', () => {
    expect(tokenOf(tokenFormOf(TOKEN), [])).toEqual({ ok: true, token: TOKEN });
    expect(tokenFormOf(undefined)).toEqual({ address: '', name: '' });
  });

  it('trims what was typed', () => {
    expect(tokenOf({ address: ' https://git.example.com/x.git ', name: ' GIT ' }, [])).toEqual({
      ok: true,
      token: { address: 'https://git.example.com/x.git', name: 'GIT' },
    });
  });

  it('refuses a token the project cannot keep, and says why', () => {
    const refused = (name: string, address: string, taken: string[] = []): string => {
      const read = tokenOf({ address, name }, taken);
      return read.ok ? '' : read.problem;
    };
    expect(refused('', TOKEN.address)).toContain('letters, digits');
    expect(refused('1TOKEN', TOKEN.address)).toContain('not starting with a digit');
    expect(refused('MY-TOKEN', TOKEN.address)).toContain('letters, digits');
    expect(refused('AILAB_TOKEN', TOKEN.address, ['AILAB_TOKEN'])).toContain('already has');
    expect(refused('GIT', 'ssh://git@example.com')).toContain('http://');
    expect(refused('GIT', 'localhost:5173')).toContain('http://');
    expect(refused('GIT', '')).toContain('http://');
  });
});

describe('a token’s row', () => {
  const server = (name: string, changes: Partial<McpServerConfig>): McpServerConfig => ({ name, ...changes });

  it('says whose login it is, and the servers whose headers or environment name it', () => {
    expect(tokenLine(TOKEN, [])).toBe('git’s login for http://localhost:5173');
    expect(
      tokenLine(TOKEN, [
        server('ailab-cb', {
          headers: { Authorization: 'Bearer ${AILAB_TOKEN}' },
          url: 'http://localhost:5173/mcp/CB',
        }),
        server('files', { command: 'npx', env: { KEY: '${OTHER}' } }),
        server('tool', { command: 'npx', env: { KEY: 'x-${AILAB_TOKEN}' } }),
      ])
    ).toBe('git’s login for http://localhost:5173 · ailab-cb, tool');
  });
});
