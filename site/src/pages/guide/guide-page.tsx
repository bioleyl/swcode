import { Jadis } from '@jadis/core';
import { JlAlert, JlButton, JlCodeBlock, JlKbd, JlSteps, JlTabPanel, JlTabs } from '@syware/jlib';

import '../../icons';

import { followHash } from '../../lib/section-scroll';
import { EXTERNAL_URL, INSTALL_COMMAND, PAGE_SELECTOR } from '../../site.constants';
import { siteHref } from '../../site-paths';
import pageStyles from '../../styles/page.css?inline';
import {
  AGENT_EXAMPLE,
  CLAUDE_CODE_PLUGIN,
  CLI_COMMANDS,
  DEB_INSTALL,
  ENVIRONMENT,
  FIRST_RUN_STEPS,
  GUIDE_SECTION_LABEL,
  GUIDE_SECTIONS,
  HEALTH_ANALYSES,
  HEALTH_RULES,
  LLAMA_SERVER_COMMAND,
  PERMISSION_MODES,
  RUN_EXAMPLE,
  SKILL_EXAMPLE,
  SLASH_COMMANDS,
  SOURCE_INSTALL,
  SWCODE_BASE_INSTALL,
} from './guide-page.constants';
import styles from './guide-page.css?inline';

import type { GuideSection } from './guide-page.constants';

/** How far below the window's top a section counts as the one read: under the sticky header. */
const READ_LINE_MARGIN = '-20% 0px -70% 0px';

/** A section of the guide: its address is its id, its heading the outline's label. */
const section = (id: GuideSection, ...content: Array<Node | string>): Node => (
  <section id={id} data-section>
    <h2>
      <a class="anchor" href={`#${id}`} aria-label={`Link to ${GUIDE_SECTION_LABEL[id]}`} tabIndex={-1}>
        #
      </a>
      {GUIDE_SECTION_LABEL[id]}
    </h2>
    {content}
  </section>
);

const code = (text: string, heading = ''): Node => (
  <JlCodeBlock language={text.trimStart().startsWith('{') ? 'ts' : 'bash'} heading={heading} code={text} />
);

const markdown = (text: string, heading: string): Node => (
  <JlCodeBlock language="text" heading={heading} code={text} />
);

/** The guide: from installing swcode to the settings file, one page with its outline beside it. */
export default class GuidePage extends Jadis {
  static readonly selector = PAGE_SELECTOR.guide;

  private readonly _refs = this.useRefs((ref) => ({
    outline: ref<HTMLElement>('.outline'),
  }));

  templateHtml(): Node {
    return (
      <>
        <header class="intro">
          <div class="container">
            <p class="eyebrow">Guide</p>
            <h1>Using swcode</h1>
            <p class="lead">
              From an LLM server to an agent at work in your project: install, first run, and everything you can
              tune after.
            </p>
          </div>
        </header>
        <div class="container layout">
          {/* jlib's jl-outline does this once it is released (it is in jlib's main, not in 0.19.2). */}
          <nav class="outline" aria-label="On this page">
            <p class="outline-title">On this page</p>
            <ul>
              {GUIDE_SECTIONS.map((id) => (
                <li>
                  <a href={`#${id}`} data-target={id}>
                    {GUIDE_SECTION_LABEL[id]}
                  </a>
                </li>
              ))}
            </ul>
          </nav>
          <article>{this.sections()}</article>
        </div>
      </>
    );
  }

  private sections(): Array<Node> {
    return [
      section(
        'start',
        <p>
          swcode is the agent; the model runs in an LLM server of yours. Any server with an OpenAI-compatible API
          that supports <strong>tool calls</strong> works:{' '}
          <a href={EXTERNAL_URL.llamaServer}>llama.cpp’s llm-server</a>, vLLM, or a hosted API. With llama.cpp, a
          model and a long context are all it takes:
        </p>,
        code(LLAMA_SERVER_COMMAND),
        <JlAlert tone="info" heading="Which model?">
          A model trained for agentic coding and tool calls, with at least 64k tokens of context, gives the best
          results. Give subagents a smaller model in a preset to keep the big one free.
        </JlAlert>
      ),
      section(
        'install',
        <p>
          Each <a href={EXTERNAL_URL.releases}>release</a> carries one program per platform. Pick yours:
        </p>,
        <JlTabs label="Platforms">
          <JlTabPanel name="linux" label="Linux and WSL" icon="square-terminal">
            <p>
              The script downloads the program for your machine, checks it, and installs it as ~/.local/bin/swcode.
            </p>
            {code(INSTALL_COMMAND)}
          </JlTabPanel>
          <JlTabPanel name="windows" label="Windows" icon="monitor">
            <p>
              Download <strong>swcode-desktop.exe</strong> and open it: it installs itself in
              %LOCALAPPDATA%\Programs\swcode, with its shortcuts and its icon in the notification area. Settings →
              Startup has it start at logon. It works on projects in Windows and in WSL.
            </p>
            <JlButton variant="primary" icon="download" label="Download for Windows" href={EXTERNAL_URL.windows} />
          </JlTabPanel>
          <JlTabPanel name="debian" label="Ubuntu and Debian" icon="hard-drive">
            <p>
              Take <strong>swcode_&lt;version&gt;_amd64.deb</strong> (or _arm64) from the release, install it, then
              run swcode.
            </p>
            {code(DEB_INSTALL)}
          </JlTabPanel>
          <JlTabPanel name="android" label="Android" icon="smartphone">
            <p>
              Open <strong>swcode-android.apk</strong> on the phone and allow this source for that one install; the
              app takes its next releases by itself. It talks to the swcode of your computer: see{' '}
              <a href="#phone">Your phone</a>.
            </p>
            <JlButton icon="download" label="Download the APK" href={EXTERNAL_URL.android} />
          </JlTabPanel>
          <JlTabPanel name="source" label="From source" icon="code-xml">
            <p>Node 24+ and Go (any Go from 1.21 fetches the version it needs by itself).</p>
            {code(SOURCE_INSTALL)}
          </JlTabPanel>
        </JlTabs>
      ),
      section(
        'first-run',
        <JlSteps orientation="vertical" items={[...FIRST_RUN_STEPS]} current={0} label="First run" />,
        code('swcode'),
        <p>
          The first time you add a folder that was already there, swcode asks whether you <strong>trust</strong>{' '}
          it. Until you do, its AGENTS.md and its own skills are kept from the agent and its commands keep their
          sandbox, whatever the project says: a cloned repository cannot give the agent instructions you did not
          read.
        </p>,
        <p>
          The agent reads the project’s <strong>AGENTS.md</strong> at the start of each session: put there what a
          new colleague should know (how to build, how to test, the conventions). It can add to it as it learns.
        </p>
      ),
      section(
        'sessions',
        <p>
          A <strong>Code</strong> session puts the agent to work in a project. A <strong>Chat</strong> is a
          conversation with the model in no project: it searches and reads the web and draws pictures, but touches
          no files and runs no commands. Switch between them at the bottom of the side navigation.
        </p>,
        <h3>While it works</h3>,
        <ul>
          <li>
            For a task of several steps, it keeps a <strong>plan</strong> you watch it work through.
          </li>
          <li>
            When a decision is yours, it asks a <strong>multiple-choice question</strong> and waits for your
            answer.
          </li>
          <li>
            A command that asks for a password (sudo, ssh) opens in a <strong>terminal</strong> of the app: type it
            there, the agent waits for the result.
          </li>
          <li>
            The <strong>side panel</strong> shows the context used, the model and its speed, the subagents and
            background jobs, the terminals and your pinned messages.
          </li>
        </ul>,
        <h3>The composer</h3>,
        <p>
          Paste, drop or pick pictures with the paperclip for models that see them, dictate with the microphone,
          and keep typing while a turn runs: your messages are queued, and <strong>Send now</strong> stops the turn
          to take them at once. Below it, pick the preset, the permission mode and how much the model thinks.
        </p>,
        <table>
          <thead>
            <tr>
              <th scope="col">Command</th>
              <th scope="col">What it does</th>
            </tr>
          </thead>
          <tbody>
            {SLASH_COMMANDS.map((row) => (
              <tr>
                <td>
                  <code>{row.command}</code>
                </td>
                <td>{row.text}</td>
              </tr>
            ))}
          </tbody>
        </table>,
        <p class="tip">
          <JlKbd keys="ctrl+k" /> finds sessions, projects and settings, and searches inside every conversation.
          Alt+1…9 picks an open tab, Alt+N goes to the next session waiting for you.
        </p>
      ),
      section(
        'control',
        <p>Choose in the composer how much the agent does without asking:</p>,
        <table>
          <tbody>
            {PERMISSION_MODES.map((row) => (
              <tr>
                <th scope="row">{row.mode}</th>
                <td>{row.text}</td>
              </tr>
            ))}
          </tbody>
        </table>,
        <p>
          A request is answered for this call, for the session, or for the project. The project’s Config tab lists
          what its sessions may do without asking, and takes a rule back at once.
        </p>,
        <h3>The sandbox</h3>,
        <p>
          Where the project’s host is Linux (this computer, WSL, a server over SSH) and has{' '}
          <a href={EXTERNAL_URL.bubblewrap}>bubblewrap</a>, the agent’s commands run in a sandbox:
        </p>,
        <ul>
          <li>
            the system is read-only, except the project, a scratch folder, its own /tmp and the package caches;
          </li>
          <li>your keys are not there at all: ~/.ssh, ~/.gnupg, ~/.aws, ~/.config/gh, ~/.git-credentials…;</li>
          <li>the repository’s hooks and git config are read-only, since git runs them later in your name;</li>
          <li>the network stays, for installs and tests.</li>
        </ul>,
        code('sudo apt install bubblewrap'),
        <p>
          A command that needs more (a git push over ssh, an install outside the project) is run again with
          unsandboxed, and that always asks first, even in a session that runs everything. A project turns its
          sandbox off in its Config tab; SWCODE_SANDBOX=off turns it off everywhere. Windows hosts have none.
        </p>
      ),
      section(
        'changes',
        <h3>Restore points</h3>,
        <p>
          Each turn keeps the files it changes as they were: the files its tools wrote and, in a git repository,
          those its commands changed. Under each turn, <strong>Changes</strong> shows the diff and{' '}
          <strong>Restore</strong> puts the files back.
        </p>,
        <h3>Review and commit</h3>,
        <p>
          The session’s <strong>Review</strong> button shows what the folder has uncommitted, file by file, and
          commits it with your message. The header’s git chip says the branch and how far it is ahead or behind.
        </p>,
        <h3>Worktrees</h3>,
        <p>
          Start a session in a <strong>worktree</strong> and it works in a git worktree of its own, on a branch
          swcode/&lt;id&gt; beside the repository. Several sessions then change one project without stepping on
          each other. Deleting the session removes the worktree and keeps the branch.
        </p>
      ),
      section(
        'phone',
        <p>
          swcode listens on this computer only, until you open it. Choose one way to reach it from your phone:
        </p>,
        <ul>
          <li>
            <strong>Over a tailnet</strong> (recommended): with <a href={EXTERNAL_URL.tailscale}>Tailscale</a> on
            both, Settings → Computers has Tailscale serve swcode over HTTPS in one press. It works from anywhere,
            and notifications need HTTPS.
          </li>
          <li>
            <strong>On your network</strong>: Settings → Network → Network opens it to your network, over plain
            HTTP.
          </li>
        </ul>,
        <h3>Pair it</h3>,
        <ol>
          <li>
            Settings → Computers → Connected devices shows swcode’s address as a QR code: open it on the phone.
          </li>
          <li>The phone shows a number.</li>
          <li>
            Type that number in Connected devices, or run <code>swcode pair &lt;number&gt;</code> on the computer.
          </li>
        </ol>,
        <p>
          The phone can then install swcode as an app and get notified when a session waits for you or its turn
          ends. The Android app pairs the same way. A browser or the phone app adds the swcode of your other
          computers in Settings → Computers → Connect a device, and switches between them.
        </p>,
        <JlAlert tone="warn" heading="Keep it private">
          A paired device can do what you can do in the app. Pair only your own devices, and prefer the tailnet to
          opening swcode to a network you do not control.
        </JlAlert>
      ),
      section(
        'computers',
        <p>
          Run swcode on every machine that has a GPU, a model or a project, and drive them all from one app: the
          Windows app, a browser or the phone app. Each computer keeps its own swcode, with its own LLM servers and
          presets, its projects and its sessions; the app only holds where each one is and a token to reach it.
        </p>,
        <h3>Add a computer</h3>,
        <ol>
          <li>
            On that computer, let swcode be reached: over a tailnet (Settings → Computers, one press) or on your
            network (Settings → Network → Network).
          </li>
          <li>
            In the app, Settings → Computers → Connect a device: give it a name, its address and, unless it is
            4500, its port. Get a number.
          </li>
          <li>
            Run the <code>swcode pair &lt;number&gt;</code> the app shows on that computer, or type the number in
            its Connected devices.
          </li>
          <li>The app then asks for the computer’s name and its colour.</li>
        </ol>,
        <p>
          The pill at the top of the side nav switches between computers; the colour of the one shown tints the
          whole app, so you always know which one you steer. A computer that does not answer says so in the list
          instead of opening an error page. The Windows app follows the sessions of every computer it knows and
          notifies you when one needs you or ends its turn, whichever computer it runs on.
        </p>
      ),
      section(
        'remote',
        <p>
          The daemon stays on your computer and works on projects elsewhere: in a <strong>WSL</strong>{' '}
          distribution, or on a server over <strong>SSH</strong>. Add SSH hosts in Settings → Network → SSH (a name
          and user@host), or let swcode list those of ~/.ssh/config. New project then offers each host; files,
          commands, terminals, the sandbox and the skills all live on the project’s host.
        </p>,
        <p>The web tools and the agent’s browser run on the daemon’s computer.</p>
      ),
      section(
        'skills',
        <h3>Skills</h3>,
        <p>
          A skill is instructions for a recurring task, in a folder with a SKILL.md: in{' '}
          <code>~/.agents/skills/&lt;name&gt;/</code> for every project, or{' '}
          <code>.agents/skills/&lt;name&gt;/</code> in the project. The agent is told of them and loads one when a
          task matches; you run one with <code>/&lt;name&gt;</code>. The project’s Skills tab turns them on and
          off.
        </p>,
        markdown(SKILL_EXAMPLE, '.agents/skills/release/SKILL.md'),
        <h3>Your own agents</h3>,
        <p>
          An agent is a file in <code>.agents/agents/</code> of your home or the project. The main agent starts it
          with its task; it works under the session’s permissions with nobody to ask, so a call that would ask ends
          its task.
        </p>,
        markdown(AGENT_EXAMPLE, '.agents/agents/test-writer.md'),
        <p>Tools are among read, grep, glob, websearch, webfetch, write, edit and bash.</p>,
        <h3>swcode-base</h3>,
        <p>
          swcode’s own skill, <a href={EXTERNAL_URL.swcodeBase}>swcode-base</a>, carries coding rules for any
          language and has the agent check its changes before it hands them over. A project’s page installs it; by
          hand, with <a href={EXTERNAL_URL.skillsSh}>skills.sh</a>:
        </p>,
        code(SWCODE_BASE_INSTALL),
        <p>Other agents can use it too. In Claude Code:</p>,
        markdown(CLAUDE_CODE_PLUGIN, 'Claude Code')
      ),
      section(
        'mcp',
        <p>
          A Code session’s agent also has the tools of its project’s{' '}
          <a href={EXTERNAL_URL.mcp}>Model Context Protocol</a> servers. Add them in the project’s Config → MCP
          servers, which shows where each stands: a program, with its arguments and environment, started on the
          project’s host in its folder; or an address, with its headers, reached over HTTP. swcode asks before each
          call unless the session runs everything.
        </p>,
        <p>
          A header can name a token of the project: the password git keeps for an address in your{' '}
          <code>~/.git-credentials</code>, which swcode reads there each time. A setup link does all of it at once:
          paste the one a project’s server gives you in New project → From a link, and swcode clones the project,
          has git keep your token and adds the server.
        </p>
      ),
      section(
        'projects',
        <p>A project’s page has five tabs: Sessions, Todos, Code health, Skills and Config.</p>,
        <ul>
          <li>
            <strong>Todos</strong>: a list for the project. Pin some to a new session and the agent ticks them off.
          </li>
          <li>
            <strong>Code health</strong>: reads the project’s code and git history and finds what costs (see{' '}
            <a href="#health">Code health</a>).
          </li>
          <li>
            <strong>Config</strong>: what new sessions start with, a check to run after each edit (a formatter or a
            linter, whose findings go back to the agent), the trust and the sandbox, the rules allowed without
            asking, schedules that start a session every hour, day or week, and notifications.
          </li>
        </ul>
      ),
      section(
        'health',
        <p>
          A project’s Code health tab reads its code (Go, JavaScript and TypeScript, Python, Rust, Java, C, C++,
          C#, Ruby, PHP) and, in a git repository, its history. It finds a problem only where something costs:
          which folder uses which is shown as a map, never as a problem by itself.
        </p>,
        <table>
          <thead>
            <tr>
              <th scope="col">Analysis</th>
              <th scope="col">What it finds</th>
              <th scope="col">On at first</th>
            </tr>
          </thead>
          <tbody>
            {HEALTH_ANALYSES.map((row) => (
              <tr>
                <th scope="row">{row.analysis}</th>
                <td>{row.text}</td>
                <td>{row.on ? 'Yes' : 'No'}</td>
              </tr>
            ))}
          </tbody>
        </table>,
        <p>
          A preset (Recommended, Strict, Custom) turns them on and off, and each number above is a threshold the
          project changes beside its analysis. Tests, test helpers and generated files are left out. Your own rules
          are written in a dialog:
        </p>,
        markdown(HEALTH_RULES, 'Layers and forbidden dependencies'),
        <h3>What the agent does with it</h3>,
        <ul>
          <li>
            It reads the report with its <code>codehealth</code> tool, and asks why a problem is there: the imports
            that join two files, and the latest commits that changed them.
          </li>
          <li>
            After each edit it is told what that edit brought or fixed. An edit that only moved a problem is told
            so: undo it or tell you, never chase it.
          </li>
          <li>A turn that changed files is read again; what it brought shows in the conversation with Fix it.</li>
          <li>
            It fixes what is small and in the code it is writing, tells you the rest, and stops when the count
            stops going down.
          </li>
        </ul>,
        <h3>Your decisions</h3>,
        <p>
          Fix it starts a session on a problem. Accept keeps it with your reason; the agent can accept a false
          positive too, and the Accepted problems list says which ones it let go. The report and the decisions live
          in <code>~/.swcode/architecture/</code>, never in the project, and the tab’s switch turns it all off for
          the project: the agent then neither has the tools nor hears of it.
        </p>
      ),
      section(
        'workflows',
        <p>
          A workflow is a team of agents you draw once and hand a brief to: a product owner who writes tickets, a
          developer, a reviewer, as many roles as you need. Each step works in a session of its own and hands its
          report to the next.
        </p>,
        <h3>Draw one</h3>,
        <ol>
          <li>
            Open Workflows in the side nav (Teams) and press New workflow, or ask the agent to propose one for your
            project: it drafts it, and you confirm it in the editor.
          </li>
          <li>
            Between Start and End, add a step for each role: its name, its role (who it is, how it works), its
            task, and the preset it runs with.
          </li>
          <li>
            A step that can go several ways gets outputs, each saying when it is taken (Fix needed, Passed). Draw
            an edge from each output to the step it leads to; an edge back makes a loop.
          </li>
          <li>Choose whether it is offered in every project or in one, and save it.</li>
        </ol>,
        <h3>Run one</h3>,
        <p>
          Start a new session in the project, choose the workflow in the composer’s choices, and type the brief.
          The run is one row in the project: its card shows the graph with each step’s state and opens each step’s
          session. Every report is written to <code>.swcode/workflows/&lt;run&gt;/</code> in the project, which the
          next step reads. A step that asks a question or a permission marks the run as waiting for you; a run
          stops after 100 steps.
        </p>
      ),
      section(
        'cli',
        code(CLI_COMMANDS),
        <h3>Headless runs</h3>,
        <p>
          <code>swcode run</code> starts a session on a prompt from a script or CI and waits for its turn. Nobody
          is there to ask: what the mode would ask about is declined, and a question is answered “decide by
          yourself”. It prints the agent’s last message, or every event with --json, and exits 0 when the turn is
          done.
        </p>,
        code(RUN_EXAMPLE),
        <p>
          Options: --cwd &lt;folder&gt;, --mode auto|acceptEdits|ask, --json, --timeout &lt;duration&gt;. The
          session stays in the app afterwards.
        </p>
      ),
      section(
        'config',
        <p>
          Settings live in <code>~/.swcode/settings.env</code>, one key=value per line; the Settings page writes
          the same file.
        </p>,
        <div class="table-scroll">
          <table>
            <thead>
              <tr>
                <th scope="col">Variable</th>
                <th scope="col">Default</th>
                <th scope="col">What it sets</th>
              </tr>
            </thead>
            <tbody>
              {ENVIRONMENT.map((row) => (
                <tr>
                  <td>
                    <code>{row.name}</code>
                  </td>
                  <td class="nowrap">{row.default}</td>
                  <td>{row.text}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      ),
      section(
        'help',
        <p>
          Something does not work, or could work better? Open an issue with what you did and what you saw. The
          changelog says what each release brought.
        </p>,
        <div class="actions">
          <JlButton variant="primary" icon="code-xml" label="Open an issue" href={EXTERNAL_URL.issues} />
          <JlButton icon="book-open" label="Changelog" href={EXTERNAL_URL.changelog} />
          <JlButton variant="ghost" icon="arrow-right" label="Back to the home page" href={siteHref('/')} />
        </div>
      ),
    ];
  }

  templateCss(): string {
    return pageStyles + styles;
  }

  onConnect(): void {
    if (!this.shadowRoot) {
      return;
    }
    followHash(this.shadowRoot, this.killSignal);
    this.markSectionRead(this.shadowRoot);
  }

  /** Marks the outline's entry of the section read as the page scrolls (jl-outline's `watch`, once released). */
  private markSectionRead(root: ShadowRoot): void {
    if (typeof IntersectionObserver === 'undefined') {
      return;
    }
    const links = Array.from(this._refs.outline.querySelectorAll<HTMLAnchorElement>('a[data-target]'));
    const observer = new IntersectionObserver(
      (entries) => {
        const read = entries.find((entry) => entry.isIntersecting)?.target.id;
        if (!read) {
          return;
        }
        for (const link of links) {
          link.toggleAttribute('aria-current', link.dataset.target === read);
        }
      },
      { rootMargin: READ_LINE_MARGIN }
    );
    for (const element of root.querySelectorAll('[data-section]')) {
      observer.observe(element);
    }
    this.killSignal.addEventListener('abort', () => observer.disconnect(), { once: true });
  }
}

GuidePage.register();
