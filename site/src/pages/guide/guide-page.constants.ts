/** The guide's sections, in their order: each one's id is its address (`/guide#install`) and its outline entry. */
export const GUIDE_SECTIONS = [
  'start',
  'install',
  'first-run',
  'sessions',
  'control',
  'changes',
  'phone',
  'computers',
  'remote',
  'skills',
  'mcp',
  'projects',
  'health',
  'workflows',
  'cli',
  'config',
  'help',
] as const;
export type GuideSection = (typeof GUIDE_SECTIONS)[number];

/** Each section's heading, as the page and its outline say it. */
export const GUIDE_SECTION_LABEL = {
  changes: 'Restore, review, commit',
  cli: 'Command line',
  computers: 'Your other computers',
  config: 'Configuration',
  control: 'Permissions and sandbox',
  'first-run': 'First run',
  health: 'Code health',
  help: 'Getting help',
  install: 'Install',
  mcp: 'MCP servers',
  phone: 'Your phone',
  projects: 'Projects',
  remote: 'Remote projects',
  sessions: 'Sessions',
  skills: 'Skills and agents',
  start: 'Before you start',
  workflows: 'Workflows',
} as const satisfies Record<GuideSection, string>;

/** The Code health analyses, as the project's tab names them: what each finds, and whether a project starts on it. */
export const HEALTH_ANALYSES = [
  {
    analysis: 'Files that change together',
    on: true,
    text: 'Two files in different folders that change in the same commit most of the time (5 commits, 70% of the one that changes less), though neither only uses the other.',
  },
  {
    analysis: 'Files that use each other',
    on: true,
    text: 'Files that import each other, directly or through others, types included, with the import whose removal breaks the circle best.',
  },
  {
    analysis: 'Hotspots',
    on: true,
    text: 'A file that changes often (8 commits) and makes many decisions (20). One no test reaches asks for a test first.',
  },
  { analysis: 'Layers', on: true, text: 'An import against the order of the layers you declare.' },
  { analysis: 'Forbidden dependencies', on: true, text: 'A folder reaching into one you forbade.' },
  { analysis: 'Complex functions', on: true, text: 'A function making more than 15 decisions.' },
  { analysis: 'Long functions', on: false, text: 'A function of more than 40 lines.' },
  { analysis: 'Many parameters', on: false, text: 'A function taking more than 4.' },
  { analysis: 'Deep nesting', on: false, text: 'More than 3 nested blocks.' },
  { analysis: 'Clones', on: false, text: 'Functions holding the same code (10 lines, 80 tokens).' },
  {
    analysis: 'Knowledge concentration',
    on: false,
    text: 'A file one author made 80% of the commits of, once it changed in 10.',
  },
] as const;

/** How a project writes its layers and its forbidden dependencies. */
export const HEALTH_RULES = `# Layers: one per line, the first uses no other; the folders of a layer by commas
shared/protocol
daemon/hosts, daemon/llm
daemon/agent
daemon/app

# Forbidden dependencies: from -> to
web/src/types -> web/src/lib`;

/** The first run, step by step. */
export const FIRST_RUN_STEPS = [
  { description: 'Run swcode: it starts its daemon in the background and opens the app.', label: 'Start swcode' },
  {
    description: 'Settings → Models → llm-servers: its address, and its API key if it has one.',
    label: 'Add your LLM server',
  },
  { description: 'New session, then pick the folder of your project.', label: 'Open a project' },
  { description: 'Say what you want changed, and watch it work.', label: 'Ask for a change' },
] as const;

/** The composer's slash commands. */
export const SLASH_COMMANDS = [
  { command: '/new', text: 'Start a new session with the same settings.' },
  { command: '/compact', text: 'Summarize the conversation now, to free the model’s context.' },
  { command: '/peek', text: 'Ask the agent something beside its work, without entering the conversation.' },
  { command: '/<skill>', text: 'Run one of your skills.' },
  { command: '/help', text: 'List every command.' },
] as const;

/** The permission modes, as the composer names them. */
export const PERMISSION_MODES = [
  {
    mode: 'Run everything',
    text: 'The agent edits and runs commands without asking. The default: the sandbox holds it.',
  },
  { mode: 'Ask before commands', text: 'Edits go through; each command waits for your answer.' },
  { mode: 'Ask before edits', text: 'Every edit and every command waits for your answer.' },
] as const;

/** The command line, a line each. */
export const CLI_COMMANDS = `swcode                      # open the web app (starts the daemon if needed)
swcode start                # start the daemon in the background
swcode stop                 # stop the daemon
swcode serve                # run the daemon in the foreground
swcode pair <number>        # pair the app that shows this number
swcode install              # install the program and its shortcuts
swcode service install      # run swcode as a service, started at login
swcode service uninstall    # remove the service, keeping settings and sessions
swcode --update             # install the latest release and restart the daemon
swcode run "Fix the failing test"   # one turn of a new session, without the app`;

/** The settings file's variables: Settings in the app writes the same file. */
export const ENVIRONMENT = [
  { default: 'http://127.0.0.1:8080', name: 'LLAMA_URL', text: 'Address of your LLM server' },
  { default: '—', name: 'LLAMA_API_KEY', text: 'API key for the LLM server' },
  { default: '—', name: 'LLAMA_MODEL', text: 'Model name for the main agent' },
  { default: 'current folder', name: 'SWCODE_WORKSPACE', text: 'Default folder for new projects' },
  {
    default: '127.0.0.1',
    name: 'SWCODE_HOST',
    text: 'Address the daemon listens on; 0.0.0.0 opens it to your network, over plain HTTP',
  },
  { default: '4500', name: 'SWCODE_PORT', text: 'Port the daemon listens on' },
  { default: '~/.swcode', name: 'SWCODE_DATA_DIR', text: 'Where sessions and settings are kept' },
  { default: 'full', name: 'SWCODE_THINKING', text: 'Reasoning for new sessions: full, medium, low or off' },
  { default: '300', name: 'SWCODE_MAX_STEPS', text: 'Tool calls per turn before the main agent stops' },
  { default: '150', name: 'SWCODE_SUBAGENT_MAX_STEPS', text: 'Tool calls of a subagent before it reports' },
  { default: '—', name: 'SWCODE_IMAGE_URL', text: 'A stable-diffusion.cpp server, for pictures' },
  { default: 'off', name: 'SWCODE_BROWSER_HEADFUL', text: 'on shows the agent’s browser window' },
  { default: '—', name: 'SWCODE_SSH_ENDPOINTS', text: 'SSH hosts for remote projects, by commas' },
  { default: 'on', name: 'SWCODE_SANDBOX', text: 'off runs every project’s commands without a sandbox' },
] as const;

export const LLAMA_SERVER_COMMAND = 'llama-server -m /path/to/model.gguf -c 131072 --host 0.0.0.0 --port 8080';

export const SOURCE_INSTALL = `git clone https://github.com/bioleyl/swcode.git && cd swcode
npm install
npm run install:binary`;

export const DEB_INSTALL = 'sudo apt install ./swcode_<version>_amd64.deb';

export const AGENT_EXAMPLE = `---
name: test-writer
description: Writes the tests of a change. Use after a function was added or changed.
tools: [read, grep, glob, write, edit, bash]
---

Write the tests beside the code, in the project's own test style, and run them.`;

export const SKILL_EXAMPLE = `---
name: release
description: Cuts a release. Use when asked to release or tag a version.
---

1. Run the checks and stop if one fails.
2. Raise the version in package.json and write the changelog.
3. Commit as "Release vX.Y.Z" and tag it.`;

export const MCP_EXAMPLE = `{
  "mcpServers": {
    "docs": { "url": "https://example.com/mcp", "headers": { "Authorization": "Bearer …" } },
    "files": {
      "command": "npx",
      "args": ["-y", "@modelcontextprotocol/server-filesystem", "/path/to/folder"]
    }
  }
}`;

export const SWCODE_BASE_INSTALL = `# in the project's .agents/skills
npx --yes skills add bioleyl/swcode --skill swcode-base --agent universal -y
# in ~/.agents/skills, for every project
npx --yes skills add bioleyl/swcode --skill swcode-base --agent universal -y -g`;

export const CLAUDE_CODE_PLUGIN = `/plugin marketplace add bioleyl/swcode
/plugin install swcode-base@swcode`;

export const RUN_EXAMPLE = `swcode run --mode auto --json "Make the failing test pass" > run.jsonl`;
