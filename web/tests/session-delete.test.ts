import { describe, expect, it } from 'vitest';

import {
  deletableNow,
  deleteQuestion,
  deleteSelectedLabel,
  keptSelection,
  selectAllState,
} from '../src/lib/core/session-delete';

import type { SessionSummary } from '../../shared/protocol/session.schema';

const session = (id: string, more: Partial<SessionSummary> = {}): SessionSummary => ({
  concise: false,
  host: { kind: 'local' },
  id,
  jobs: [],
  kind: 'code',
  mode: 'auto',
  pins: [],
  queued: [],
  queuedNow: false,
  status: 'idle',
  subagents: 0,
  thinking: 'full',
  title: `Session ${id}`,
  updatedAt: '2026-12-01T10:00:00.000Z',
  workspace: '/work',
  ...more,
});

describe('the question before deleting sessions', () => {
  it('names a lone session, and says what it takes', () => {
    expect(deleteQuestion([session('a', { title: 'Fix the login' })])).toEqual({
      heading: 'Delete “Fix the login”?',
      text: 'Its conversation goes for good. Its project and files stay.',
    });
    expect(deleteQuestion([session('a', { kind: 'chat' })]).text).toBe(
      'Its conversation and its pictures go for good.'
    );
  });

  it('counts several, saying what goes by their kinds', () => {
    expect(deleteQuestion([session('a'), session('b')])).toEqual({
      heading: 'Delete 2 sessions?',
      text: 'Their conversations go for good. Their projects and files stay.',
    });
    expect(deleteQuestion([session('a', { kind: 'chat' }), session('b', { kind: 'chat' })]).text).toBe(
      'Their conversations and their pictures go for good.'
    );
    expect(deleteQuestion([session('a', { kind: 'chat' }), session('b')]).text).toBe(
      'Their conversations and the chats’ pictures go for good. Projects and files stay.'
    );
  });

  it('warns that a workflow run takes its step sessions', () => {
    const run = session('r', { workflowRunId: 'run-1' });
    expect(deleteQuestion([run]).text).toContain('every step session under it');
    expect(deleteQuestion([run, session('b')]).text).toBe(
      'Their conversations go for good. Their projects and files stay. A workflow run takes every step session under it.'
    );
  });
});

describe('what can be selected for deletion', () => {
  it('leaves out a session at work, and a run whose step works', () => {
    const run = session('r', { workflowRunId: 'run-1' });
    const step = session('s', { status: 'working', workflowRunId: 'run-1', workflowStepId: 'dev' });
    const everyone = [run, step, session('w', { status: 'waiting' }), session('i')];
    expect(everyone.filter((one) => deletableNow(one, everyone)).map((one) => one.id)).toEqual(['i']);
    const stepDone = { ...step, status: 'idle' as const };
    expect(deletableNow(run, [run, stepDone])).toBe(true);
  });

  it('keeps ticked only what is still shown and can still be deleted', () => {
    expect([...keptSelection(new Set(['a', 'b', 'gone']), [session('a'), session('c')])]).toEqual(['a']);
    expect(keptSelection(new Set(), [session('a')]).size).toBe(0);
  });

  it('shows the select-all box as none, some or all of what can be ticked', () => {
    expect(selectAllState(0, 0)).toBe('none');
    expect(selectAllState(0, 3)).toBe('none');
    expect(selectAllState(1, 3)).toBe('some');
    expect(selectAllState(3, 3)).toBe('all');
  });

  it('counts the sessions on the delete button', () => {
    expect(deleteSelectedLabel(1)).toBe('Delete 1 session');
    expect(deleteSelectedLabel(4)).toBe('Delete 4 sessions');
  });
});
