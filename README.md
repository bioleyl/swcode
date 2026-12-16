# swcode

A coding agent for local models. It runs an LLM agent with file, terminal and web tools in your project, and you follow along or steer it from a web app on your computer or phone.

```
 web app (computer, phone) ──socket──▶ swcode daemon ──HTTP──▶ llm-server
                                       sessions, agent loop,      the model(s)
                                       tools, permissions
```

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/screenshot-code-dark.png">
  <img alt="swcode in a project: the agent ran the tests it wrote, all four pass, and it sums up its fix; the projects and their sessions beside it" src="docs/screenshot-code-light.png">
</picture>

## Features

- **Local-first**: works with [llama.cpp's llm-server](https://github.com/ggml-org/llama.cpp/tree/master/tools/server), vLLM, or any OpenAI-compatible API. Runs on your machine, stays on your machine.
- **Code and Chat**: a Code session puts the agent to work in a project; a Chat is a conversation with the model in no project, which searches and reads the web and draws pictures, but touches no files and runs no commands.
- **Agent with tools**: reads, writes and edits files, runs commands (foreground and background, their output shown as it comes), searches code with grep/glob, browses the web, takes screenshots, draws images. Reads of one reply run together, an edit forgives a difference of indentation, and a project can run a formatter or a linter after each edit, whose findings go back to the agent.
- **Plans and questions**: for a task of several steps the agent keeps a plan you watch it work through; it asks you multiple-choice questions when a decision is yours, and a command that asks for a password (`sudo`, ssh) runs in a terminal of the app, where you type it while the agent waits for the result.
- **Subagents**: the agent can spin up parallel explore subagents to search the codebase or the web while it keeps working, on a smaller model if you give them one. You define agents of your own too, with the tools you give them — writing and running commands included.
- **Worktrees**: a session can work in a git worktree of its own, on a branch of its own beside the repository, so several sessions change the same project without stepping on each other.
- **Workflows**: a team of agents drawn once in an editor (a PO, a developer, a reviewer…), each step a session of its own with its role, task and preset, handing a report to the next; a step can go several ways and loop back (Review sends the work to Dev until it holds), and the agent can propose one for you to confirm.
- **Schedules**: a project starts a session on a prompt by itself, every hour, day or week, from its Config tab.
- **Review and commit**: a session's Changes button shows what its folder has uncommitted, file by file, and commits it with your message.
- **Code health**: swcode reads a project's code and its git history and tells you only what costs — files that keep changing together, files that use each other, hotspots, complex functions, the layers and dependencies you declare. Each edit tells the agent what it did to them; **Fix it** starts a session on a problem, **Accept** keeps it with your reason.
- **Permissions**: choose how much the agent can do without asking — run everything, ask before commands, or ask for everything. A request is answered for this call, for the session, or for the project: its Config tab lists what its sessions do without asking.
- **Trust**: a folder you add as a project speaks for itself only once you trust it: until then its `AGENTS.md` and its skills are kept from the agent, and its commands keep their sandbox.
- **Sandbox**: on Linux (this computer, WSL, a server over SSH) the agent's commands run in a [bubblewrap](https://github.com/containers/bubblewrap) sandbox: they write only in the project, and your keys are not there. What must leave it asks first.
- **Projects**: sessions are grouped by project; a project's page lists its sessions, sets what its new sessions start with, and turns its skills on and off.
- **Skills**: reusable instructions for recurring tasks, loaded from your home folder or the project, and run as `/<skill>`.
- **MCP servers**: give a project [Model Context Protocol](https://modelcontextprotocol.io) servers in its Config tab and the agent of its sessions has their tools beside its own, asking before it calls one. A server's headers can carry a token, `${NAME}`: the password git keeps for an address in your `~/.git-credentials`, which swcode reads there each time, and which the project's sandboxed commands may use for that address too, so the agent pushes where you do.
- **Headless runs**: `swcode run "<prompt>"` starts a session from the command line and waits for its turn, for scripts and CI; the session stays in the app.
- **Setup links**: a server such as Sevens gives a link to one of its projects; paste it in New project → From a link, or press its button on Windows, and swcode clones the project, has git keep your token and connects the project's MCP server.
- **Evals**: a dozen small tasks in `evals/`, scored on success, steps, tokens and time against your own llm-server, to judge a change of prompt, tool or model (`npm run eval`).
- **Slash commands**: `/new` starts a session with the same settings, `/compact` summarizes the conversation now, `/peek` asks the agent something beside its work without entering the conversation, `/help` lists them all.
- **Composer**: paste, drop or pick pictures (the paperclip, which a phone opens on its camera and photos) for models that see them, dictate your message with the microphone (your browser's speech recognition), and queue messages while a turn runs. What you were typing is still there when you come back to a page.
- **Models and presets**: several llm-servers and models side by side, presets that pick the main agent's model and the subagents', a thinking level per session, and a token economy mode that asks for shorter answers.
- **Prompt cache**: each agent keeps its own llm-server slot, so a long conversation only processes what is new; the side panel shows how much of the prompt the cache served, and the model's speed.
- **Restore points**: each turn keeps the files it changes as they were, to show what it changed and put it back — the files its tools wrote, and in a git repository those its commands changed too.
- **Context management**: automatic conversation compaction when approaching the model's context limit.
- **Search**: `Ctrl K` finds sessions, projects and settings, and searches inside the conversations.
- **Markdown**: answers are drawn with highlighted code blocks, each copied with a press, tables, quotes and nested lists.
- **Web app**: follow what the agent does in real time, answer its questions, approve commands, chat with it. Works on desktop and phone, in light or dark.
- **Phones**: open swcode's address on a phone (Settings → Phone shows it as a QR code), then run `swcode pair <number>` here with the number its page shows, and follow and steer your sessions from it, on your network or over a tailnet (one press has Tailscale serve swcode over HTTPS). swcode installs on the phone as an app, notifies it when a session waits for you or its turn ends (Web Push, over HTTPS), and a browser or the phone app adds other computers' swcode the same way, by a number.
- **Every computer, one app**: run swcode on each machine that has a model or a project; the Windows app, a browser or the phone app pairs them all by a number and switches between them, each with its own LLM servers, projects and sessions, and a colour that tints the app. The Windows app notifies you of every computer it knows.
- **Remote projects**: work on projects over SSH or in WSL without moving the daemon.
- **Windows desktop app**: the daemon inside a window, in the Start menu and the tray, for projects in Windows or in WSL; it pairs other computers' swcode and switches between them.
- **Updates**: swcode looks for new releases and, on a computer, offers to install them.
- **Games while it works**: a space shooter, vim motion drills and touch typing, a click away while a turn runs.

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/screenshot-chat-dark.png">
    <img alt="A chat: a table comparing ETag and Last-Modified, then a Go handler written on request" src="docs/screenshot-chat-light.png" width="68%">
  </picture>
  &nbsp;
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/screenshot-phone-dark.png">
    <img alt="The same coding session on a phone, with the agent's summary and the composer" src="docs/screenshot-phone-light.png" width="19.5%">
  </picture>
</p>

## Install

swcode needs an LLM server that supports tool calls. Set that up first, then install swcode.

### From the release

Each release carries one program for each platform, and these to install it with:

- **Windows**: `swcode-desktop.exe` — open it once and it installs itself in `%LOCALAPPDATA%\Programs\swcode` with its shortcuts and its icon in the notification area; Settings → Startup has it start at logon.
- **Ubuntu / Debian**: `swcode_<version>_amd64.deb` (or `_arm64`) — `sudo apt install ./swcode_0.13.1_amd64.deb`, then `swcode`.
- **Android**: `swcode-android.apk` — open it on the phone, allow this source in Android’s settings for that one install; the app then takes its next releases itself, once swcode is allowed to install them (Android asks at the first one).

Or, from a terminal:

```bash
# Linux / WSL: the program in ~/.local/bin/swcode
curl -fsSL https://raw.githubusercontent.com/bioleyl/swcode/main/install.sh | sh
```

The script installs `swcode` to `~/.local/bin/swcode`; on Windows, `swcode-desktop.exe` installs itself the first time it opens.

### From source

Requires Node 24+ and Go 1.27 (any Go from 1.21 fetches it by itself, from `go.mod`'s toolchain line).

```bash
git clone https://github.com/bioleyl/swcode.git && cd swcode
npm install
npm run install:binary
```

## Quick start

1. Start your LLM server (example with llama.cpp):
   ```bash
   llama-server -m /path/to/model.gguf -c 131072 --host 0.0.0.0 --port 8080
   ```

2. Start swcode:
   ```bash
   swcode
   ```
   This starts the daemon in the background and opens the web app in your browser.

3. In the app, go to **Settings → Models** and add your LLM server (address and API key if it has one).

4. Create a new session, pick your project folder, and ask the agent to do something.

## Configuration

Settings are stored in `~/.swcode/settings.env` (key=value lines). The settings page in the app writes to this file.

### Environment variables

| Variable | Default | Description |
| --- | --- | --- |
| `LLAMA_URL` | `http://127.0.0.1:8080` | Address of your LLM server |
| `LLAMA_API_KEY` | — | API key for the LLM server |
| `LLAMA_MODEL` | — | Model name for the main agent |
| `SWCODE_WORKSPACE` | current folder | Default folder for new projects |
| `SWCODE_HOST` | `127.0.0.1` | Address the daemon listens on: `0.0.0.0` opens it to the network, over plain HTTP |
| `SWCODE_PORT` | `4500` | Port the daemon listens on |
| `SWCODE_DATA_DIR` | `~/.swcode` | Where sessions and settings are stored |
| `SWCODE_THINKING` | `full` | Reasoning effort for new sessions (`full`, `medium`, `low`, `off`) |
| `SWCODE_MAX_STEPS` | `300` | Maximum tool calls per turn before the main agent stops |
| `SWCODE_SUBAGENT_MAX_STEPS` | `150` | Maximum tool calls of a subagent before it stops and reports |
| `SWCODE_IMAGE_URL` | — | Address of a stable-diffusion.cpp server for image generation |
| `SWCODE_BROWSER_HEADFUL` | off | `on` shows the agent's browser window instead of running it headless |
| `SWCODE_SSH_ENDPOINTS` | — | Comma-separated SSH hosts for remote projects |
| `SWCODE_SANDBOX` | `on` | `off` runs every project's commands without a sandbox |

### Skills

Skills are instructions for recurring tasks. swcode reads them from two places on the machine where the project lives:

1. **Personal skills**: `~/.agents/skills/<name>/SKILL.md`
2. **Project skills**: `.agents/skills/<name>/SKILL.md` (in the project folder or any parent up to the repo root)

Each skill is a folder with a `SKILL.md` file containing a YAML frontmatter with `name` and `description`, followed by the instructions. The agent is told about available skills and loads them with the `skill` tool when a task matches.

You can also trigger a skill directly from the composer with `/<skill-name>`.

### Agents

An agent of your own is a file `<name>.md` in `.agents/agents/` of your home or of the project (a project's own only once you trust its folder):

```markdown
---
name: test-writer
description: Writes the tests of a change. Use after a function was added or changed.
tools: [read, grep, glob, write, edit, bash]
---

Write the tests beside the code, in the project's own test style, and run them.
```

`tools` are among read, grep, glob, websearch, webfetch, write, edit and bash (the reading ones when left out); the body is the agent's instructions. The main agent is told of your agents and starts one with its `agent` tool. An agent works under the session's permissions with nobody to ask: what the session's mode, its grants and the project's rules let through runs (commands in the sandbox), and a call that would have asked ends its task, which its report says. Its writes are in no restore point, and the project's check after an edit does not run for them.

### Sandbox

Where a project's host is Linux and has bubblewrap (`sudo apt install bubblewrap`), the commands of its sessions run in a sandbox, and the model is told so:

- the whole system is read-only, but the project's folder, the session's scratch folder, a `/tmp` of the session's own, and the caches of package managers and compilers (`~/.cache`, `~/.npm`, `~/go/pkg`, `~/.cargo/registry`…);
- your keys are not there at all: `~/.ssh`, `~/.gnupg`, `~/.aws`, `~/.azure`, `~/.kube`, `~/.docker`, `~/.config/gh`, `~/.config/gcloud`, `~/.netrc`, `~/.git-credentials` and swcode's own data — on WSL, those of the Windows users too;
- the repository's `.git/hooks` and `.git/config` are read-only, since git runs them later in your name;
- the network stays, for installs and tests. `~/.npmrc` stays readable too, or no private package would install.

A command that needs more (a `git push` over ssh, an install outside the project) is run again by the agent with `unsandboxed`, and that always asks first, even in a session that runs everything; a command in a terminal of the app is outside the sandbox too. A project turns its sandbox off in its Config tab, and `SWCODE_SANDBOX=off` turns it off everywhere. Windows hosts have none, and the project's page says so where a host cannot make one.

### MCP servers

The agent of a Code session also has the tools of its project's [MCP](https://modelcontextprotocol.io) servers. They are added, changed and removed in the project's Config → MCP servers, which lists them with where each stands (starting, ready with its tools, or failed and why) and starts them all again on a press. A server is one of two kinds, as servers' documentation gives them:

- a **program** (a command, its arguments one a line, its environment as `NAME=value` lines), which swcode starts **on the project's host, in the project's folder**: this computer, a WSL distribution or a machine over SSH, so a project in WSL runs `npx` there and needs nothing installed on Windows;
- an **address** (`https://…`, its headers as `Name: value` lines), reached over HTTP from the computer swcode runs on.

They are kept with the project in `~/.swcode/projects.json` (the data folder is yours alone), never in the project's folder. A project's servers start when one of its sessions is opened or runs, and a turn waits up to 20 seconds for those still starting. The model calls a tool as `mcp_<server>_<tool>`; swcode asks before each call unless the session runs everything, and "for this session" allows every tool of that server. Tools only: resources, prompts and a server's own requests to the model are not used. Chats and subagents do not get these tools.

### Setup links

A setup link sets a project up in one go. It is an address of the project's server, `https://<server>/api/connect/<code>`, pasted in New project → From a link; the Windows app also opens `swcode://connect?link=<the link>`, which a web page's button can hold. swcode shows whose server it is and which project, and does nothing until you choose the folder and agree. It then:

1. has git keep the token the server gives, in your `~/.git-credentials`, and look there for that server (`credential.<server>.helper store`), unless git signs in there as you already;
2. clones the repository into the folder, or takes the clone that is there;
3. gives the project the token's name and the MCP server, and puts the first message the server proposes in the composer, for you to send or not.

Everything happens on the project's host. A link can only name paths on its own server: it starts no program, and adds no server that is one. `GET` on the link answers the setup, and can be asked again:

```json
{
  "version": 1, "service": "Sevens", "project": "Shop", "description": "…", "folder": "SHOP",
  "person": "Ada", "login": "ada", "git": "/git/SHOP.git", "tokenName": "AILAB_TOKEN",
  "mcp": { "name": "sevens-shop", "path": "/mcp/SHOP" }, "prompt": "…", "connected": ""
}
```

`POST <link>/token { machine }` gives `{ "secret": "…" }` once, git's password and the MCP server's bearer token; `POST <link>/done { machine }` says the project is set up, and `connected` then names the machine. A refusal is `{ "message": "…" }`, shown as it is.

### Code health

A project's **Code health** tab reads its code (Go, JavaScript/TypeScript, Python, Rust, Java, C, C++, C#, Ruby and PHP) and, in a git repository, its history, and finds a problem only where something costs. Which folder uses which is shown as a map, never as a problem by itself.

| Analysis | What it finds | On at first |
| --- | --- | --- |
| Files that change together | Two files in different folders that change in the same commit most of the time (5 commits, 70% of the one that changes less), though neither only uses the other | yes |
| Files that use each other | Files that import each other, directly or through others, types included; with the import whose removal breaks the circle best | yes |
| Hotspots | A file that changes often (8 commits) and makes many decisions (20); one no test reaches asks for a test first | yes |
| Layers | An import against the order of the layers you declare | yes |
| Forbidden dependencies | A folder reaching into one you forbade | yes |
| Complex functions | A function making more than 15 decisions | yes |
| Long functions | Over 40 lines | no |
| Many parameters | Over 4 | no |
| Deep nesting | Over 3 nested blocks | no |
| Clones | Functions holding the same code (10 lines, 80 tokens) | no |
| Knowledge concentration | A file one author made 80% of the 10 or more commits of | no |

The preset (Recommended, Strict, Custom) turns them on and off, and every threshold above is changed per project beside its analysis. Layers are written one per line, the first the layer that uses no other, the folders of a layer by commas; forbidden dependencies are `from -> to` lines. Tests, test helpers and generated files (a first line saying so, in any language) are left out.

The agent reads the report with its `codehealth` tool, and asks it why a problem is there: the imports that join two files and the latest commits that changed them. After each `edit` or `write` it is told what that edit brought or fixed, and an edit that only moved a problem is told so, to undo it or tell you rather than chase it; a turn that changed files is read again, and what it brought shows in the conversation. It is asked to fix what is small and in the code it is writing, tell you the rest, and stop when the count stops going down. A false positive is accepted with a reason — by you, or by the agent with `acceptproblem`, which the Accepted problems list marks. **Fix it** starts a session on a problem. The report and your decisions are kept in `~/.swcode/architecture/`, never in the project, and the tab's switch turns it all off for the project: the agent then neither has the tools nor hears of it.

### swcode-base

swcode has a skill of its own, `swcode-base`: coding rules for any project and language, with a check of the agent's own changes before it hands them over, and the project's `AGENTS.md` kept without being asked. A project's page installs it in the project or in your home, on the machine the project is on, and takes it out again; the app offers it once when your home doesn't have it. swcode does it with the [skills.sh](https://skills.sh) CLI, which needs Node.js 22.20 or later on that machine:

```bash
npx --yes skills add bioleyl/swcode --skill swcode-base --agent universal -y        # in the project's .agents/skills
npx --yes skills add bioleyl/swcode --skill swcode-base --agent universal -y -g     # in ~/.agents/skills, for every project
npx --yes skills remove swcode-base --agent universal -y                            # -g for the home's
```

Other coding agents can use it too:

- **Claude Code**, as a plugin that updates with each release:

  ```
  /plugin marketplace add bioleyl/swcode
  /plugin install swcode-base@swcode
  ```

- **Any agent** (Codex, Cursor, Gemini CLI, GitHub Copilot, OpenCode…), with skills.sh, which asks which agents:

  ```bash
  npx --yes skills add bioleyl/swcode
  ```

The skill is in [plugins/swcode-base](plugins/swcode-base/skills/swcode-base/SKILL.md).

## Command line

```bash
swcode              # open the web app (starts daemon if not running)
swcode start        # start the daemon in the background
swcode stop         # stop the daemon
swcode serve        # run the daemon in the foreground
swcode pair <number>  # wait for the app that shows this number to pair with this swcode
swcode install      # install the binary and create shortcuts
swcode service install    # run swcode as a service, started when you log in
swcode service uninstall  # remove the service, keeping settings and sessions
swcode --update     # install the latest release and restart the running daemon
swcode run "Fix the failing test"   # one turn of a new session in this folder, without the app
```

`swcode run [--cwd <folder>] [--mode auto|acceptEdits|ask] [--json] [--timeout <duration>] "<prompt>"` starts the daemon when it does not run, starts a coding session on the prompt and waits for its turn. It prints the tool calls on stderr and the agent's last message on stdout, or with `--json` every event of the session, a line each, then `{"kind":"runFinished","outcome":…,"steps":…,"toolCalls":…,"promptTokens":…,"completionTokens":…,"seconds":…}`. It exits 0 when the turn is done, 1 otherwise, 2 when its arguments were not understood. Nobody is there to ask: a request the mode would ask about is declined, and a question is answered "decide by yourself".

## Architecture

- **Daemon** (Go): runs the agent loop, executes tools, manages sessions, serves the web app
- **Web app** (TypeScript/Jadis): browser UI for following and steering sessions
- **Protocol**: shared schemas in `shared/protocol/` (zod), used by both sides

## License

MIT — see [LICENSE](LICENSE).
