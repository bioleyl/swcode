import type { PageKey } from './site.constants';
import type { PageMeta } from './types/page-meta.types';

/** Each page's title and description: the head of its HTML, and the tab's title as the router shows it. */
export const PAGE_META = {
  features: {
    description:
      'Everything swcode does: real tools, plans and questions, subagents, permissions and a sandbox, restore points, review and commit, worktrees, workflows, skills, MCP servers, code health and your phone.',
    title: 'Features · swcode',
  },
  guide: {
    description:
      'Install swcode, connect your LLM server, and put the agent to work: sessions, permissions, the sandbox, your phone, skills, MCP servers and the command line.',
    title: 'Guide · swcode',
  },
  home: {
    description:
      'swcode is an open-source coding agent for the models you run yourself. It reads, edits and tests your code with llama.cpp, vLLM or any OpenAI-compatible server, and you follow it from your computer or your phone.',
    title: 'swcode · a coding agent for local models',
  },
  notFound: {
    description: 'This page of the swcode site does not exist.',
    title: 'Page not found · swcode',
  },
} as const satisfies Record<PageKey, PageMeta>;
