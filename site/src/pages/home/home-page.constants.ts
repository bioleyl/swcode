import { EXTERNAL_URL } from '../../site.constants';

import type { HomeCard, Platform } from '../../types/home-page.types';

/** What the agent does, a card each, under "Features". */
export const HOME_FEATURES: ReadonlyArray<HomeCard> = [
  {
    feature: 'tools',
    heading: 'Real tools, in your project',
    icon: 'wrench',
    text: 'It reads, writes and edits files, runs commands and tests with their output shown as it comes, searches the code, browses the web and draws pictures.',
  },
  {
    feature: 'plans',
    heading: 'Plans and questions',
    icon: 'list-checks',
    text: 'A task of several steps gets a plan you watch it work through. When a decision is yours, it asks a multiple-choice question and waits.',
  },
  {
    feature: 'subagents',
    heading: 'Subagents and your own agents',
    icon: 'users',
    text: 'It sends explorers to search the code or the web while it keeps working, on a smaller model if you give them one. Write agents of your own in a Markdown file.',
  },
  {
    feature: 'worktrees',
    heading: 'Worktrees',
    icon: 'git-branch',
    text: 'A session can work in a git worktree of its own, on its own branch, so several sessions change one project without stepping on each other.',
  },
  {
    feature: 'skills',
    heading: 'Skills and MCP servers',
    icon: 'plug',
    text: 'Reusable instructions run as /skill, from your home or the project, and the tools of any Model Context Protocol server beside the agent’s own.',
  },
  {
    feature: 'review',
    heading: 'Review and commit',
    icon: 'folder-git-2',
    text: 'The Changes button shows what the session left uncommitted, file by file, and commits it with your message.',
  },
  {
    feature: 'cache',
    heading: 'Prompt cache that holds',
    icon: 'zap',
    text: 'Each agent keeps its own server slot and a stable prompt, so a long conversation only processes what is new. The side panel shows the cache and the speed.',
  },
  {
    feature: 'remote',
    heading: 'Remote projects',
    icon: 'server',
    text: 'Work on projects over SSH or inside WSL without moving the daemon. Each project knows its host.',
  },
  {
    feature: 'schedules',
    heading: 'Schedules and headless runs',
    icon: 'clock',
    text: 'A project starts a session by itself every hour, day or week, and the swcode run command does one turn from a script or CI.',
  },
  {
    feature: 'health',
    heading: 'Code health',
    icon: 'layers',
    text: 'It reads the structure and history of your code, tells you what costs (files that change together, files that use each other, hotspots) and fixes what you choose.',
  },
  {
    feature: 'workflows',
    heading: 'Workflows',
    icon: 'network',
    text: 'A team of agents you draw once: a developer, a reviewer, a tester, each step handing its report to the next, and back when a check fails.',
  },
  {
    feature: 'games',
    heading: 'Games while it works',
    icon: 'gamepad-2',
    text: 'A space shooter, vim motion drills and touch typing, a click away while a turn runs.',
  },
];

/** What keeps the agent in its place, under "You stay in control". */
export const HOME_CONTROL: ReadonlyArray<HomeCard> = [
  {
    feature: 'permissions',
    heading: 'Permissions you choose',
    icon: 'key-round',
    text: 'Run everything, ask before commands, or ask for everything. Answer once, for the session, or for the whole project.',
  },
  {
    feature: 'sandbox',
    heading: 'A sandbox for commands',
    icon: 'shield-check',
    text: 'On Linux, WSL and SSH hosts, commands run under bubblewrap: they write only in the project, and your keys are not there.',
  },
  {
    feature: 'trust',
    heading: 'Folders you trust',
    icon: 'hard-drive',
    text: 'A folder you add speaks for itself only once you trust it: until then its instructions and skills stay away from the agent.',
  },
  {
    feature: 'restore',
    heading: 'Restore points',
    icon: 'rotate-ccw',
    text: 'Every turn keeps the files it changed as they were. See what it did, and put it all back with one press.',
  },
];

/** What a workflow does, beside the editor's screenshot. */
export const HOME_WORKFLOW_POINTS: ReadonlyArray<string> = [
  'Each step is a session of its own, with its role, its task and the model it runs on.',
  'A step goes several ways: Review sends the work back to Dev until it holds.',
  'Every report is a file in the project, which the next step reads.',
  'Ask the agent for a team: it drafts the workflow, you confirm it.',
];

/** What one app does with several computers, beside the diagram. */
export const HOME_COMPUTER_POINTS: ReadonlyArray<string> = [
  'Each computer keeps its own models, projects, sessions and agents.',
  'Pair one with a number, then switch from the pill at the top of the side nav.',
  'Each has its colour, which tints the app, so you know which one you steer.',
  'The Windows app tells you when a session needs you, on any of them.',
];

/** What a phone does with swcode, beside its screenshot. */
export const HOME_PHONE_POINTS: ReadonlyArray<string> = [
  'Pair it with a number: no account, no cloud in between.',
  'Installs as an app, with notifications when a session waits for you or its turn ends.',
  'Works on your network, or anywhere over a tailnet, served over HTTPS in one press.',
  'Holds every computer you paired, and switches between them.',
];

/** What a chat is for, beside its screenshot. */
export const HOME_CHAT_POINTS: ReadonlyArray<string> = [
  'Searches and reads the web, and draws pictures with a stable-diffusion server.',
  'Touches no files and runs no commands: a conversation, nothing more.',
  'Paste or pick pictures for models that see, dictate with the microphone, queue messages while it answers.',
];

/** Where swcode runs, with what to download for each. */
export const HOME_PLATFORMS: ReadonlyArray<Platform> = [
  {
    action: 'Download the app',
    heading: 'Windows',
    href: EXTERNAL_URL.windows,
    icon: 'monitor',
    text: 'A desktop app with the daemon inside, in the Start menu and the tray, for projects in Windows or WSL.',
  },
  {
    action: 'See the install',
    heading: 'Linux and WSL',
    href: '/guide#install',
    icon: 'square-terminal',
    text: 'One command, or a Debian package for Ubuntu and Debian, on amd64 and arm64.',
  },
  {
    action: 'Download the APK',
    heading: 'Android',
    href: EXTERNAL_URL.android,
    icon: 'smartphone',
    text: 'An app for your phone that updates itself; or install the web app from the browser, on any phone.',
  },
  {
    action: 'Remote projects',
    heading: 'Servers over SSH',
    href: '/guide#remote',
    icon: 'server',
    text: 'Keep the daemon where you are and work on a project on another machine, sandbox included.',
  },
];
