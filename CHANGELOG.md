# Changelog

All notable changes to swcode are documented here.

## [0.21.0] - 2026-12-09

### Added

- **Code health is a project tab of its own**: the switch, what is left to decide and what was accepted, a preset (Recommended, Strict, Custom), the analyses in three groups (History, Your rules, Functions) with each one's thresholds beside it, and the layers and forbidden dependencies written in a dialog.
- Files that change together in git are the one structural problem: a pair is told with the way each file reaches the other through its imports, or as two files not joined at all, and `codehealth { problem }` explains it with the imports and the latest commits that changed both.
- Files that use each other are found through type imports too, with the import whose removal leaves the smallest circle; a hotspot no test reaches asks for a test first.
- The nav has a **Now** section of what needs you (waiting, then working, then done and not seen), the open sessions are tabs above the page (`Alt+1…9`, `Alt+N` for the next waiting), and a phone switches sessions from a sheet or a swipe on its top bar.
- A project has a colour, a mark of two initials and a pin in the nav; quiet projects fold under one row.
- The session's side panel opens on a summary (context ring, model and llm-server, git, speed) with parts for activity, terminals, pins and Code health; the llm-servers and the build moved to a status bar.
- A project's Config is one page of sections with an outline and an address per section.
- The website (`site/`), prerendered from Jadis and jlib pages, with new screenshots of the app.
- The README and the website's guide describe Code health: each analysis, its defaults, your rules and what the agent does with it.

### Changed

- jlib 0.20.1.
- The folder analyses (circles, hubs, instability, orphans, chains, twins, size, untested) are gone: they needed exemption after exemption and found nothing that cost. Which folder uses which is a map, not a problem.
- Generated files of any language are left out of the scan, and a scan reads its files in bulk and parses on every core (a WSL project's re-read went from 21 s to under 2).
- Every save of a project's Code health reaches the open pages, wherever it was made.
- The workflow editor is a canvas and one inspector; a message's pin stands in the margin.

### Fixed

- The Review button's count follows the workspace during a turn and matches what the Changes dialog lists: a commit the agent made mid-turn left it showing files that were already committed.
- The side panel's Code health count matches the Code health tab's.

## [0.20.0] - 2026-12-08

### Added

- The analyses are now called **Code health**, in the app and for the agent, whose tool is `codehealth`.
- Each edit is told what it did to the code's health: the problems it brought, each with its id and what could be done, and how many it fixed. An edit that fixes one problem by bringing another is told it only moved it.
- The agent can accept a false positive with `acceptproblem` and a reason; the Accepted problems tab says which ones the agent accepted.
- Five more analyses: hotspots, copied functions, knowledge held by one author, stable folders that depend on unstable ones, and forbidden dependencies the project declares.
- Every threshold can be changed per project in Config › Code health.

### Changed

- A report reads the whole project even when asked about one folder, says how many problems are left and what changed since the last read, and lists only undecided problems. A circle made smaller is no new problem and keeps its decision.
- The agent fixes what is small and in the code it is writing, tells you the rest, and stops when the count stops going down; at most three edits a turn are told, each problem once. The note at the start of the next turn asks it to report, not to start a fix.
- The kept report and your decisions moved from the project's `.swcode/architecture.json` to swcode's data folder (`~/.swcode/architecture/`). An old one moves over on the first read.
- Function problems are named by file and type (`Service.run` in `daemon/sessions/turn.go`); a decision kept under an older id follows it.
- Pages and views are no hubs, classes an Android manifest names are ways in, and globs, package.json entry points and renamed files are followed.
- The long-chains finding says what a folder depends on, the right way round.

## [0.19.0] - 2026-12-07

### Added

- The architecture scan reads twelve languages through tree-sitter grammars — Go, JavaScript/JSX, TypeScript/TSX, Python, Rust, Java, C, C++, C#, Ruby and PHP — with each language's imports, entry points and functions, and its own module-path resolution.
- Three more analyses join the catalogue: long functions, many parameters and deep nesting, each opt-in and each with what could be done about it.
- The session's "This session" dialog says which languages the project's code is in, with the number of files of each.

### Changed

- The Go parser and the JavaScript regexes are gone: only a grammar reads a file.
- A session's architecture scan is canceled when the session is removed, so its report cannot recreate a removed worktree.

## [0.18.0] - 2026-12-06

### Added

- The agent reads a project's structure from its code with a new `architecture` tool: the folders and what each uses, and twelve analyses — circles between folders and between files, instability, hubs, layering, orphans, long chains, near-twins, big folders, untested folders, complex functions, and folders that change together in git — each with what could be done about it. The report is kept in `.swcode/architecture.json` with the person's decisions, and the agent is told to read it before it adds a folder or makes one folder reach into another.
- A project's Config has an Architecture tab: each analysis on or off, the order of its layers, and a button to read the code again; the project can turn the whole report off.
- A session's side panel has an Architecture section, and a turn that changed files reads the structure again: undecided problems show as a folded warning in the conversation, with **Fix it** to ask the agent in that session.

### Changed

- The session header's folder and git facts moved into an info button and a "This session" dialog.
- The side panel opens from the header in a drawer below 1100 pixels, and the new-session page shows the same panel beside the form.
- The agent's browser reaches controls inside a page's shadow DOM.
- An unreachable llm-server no longer raises the app-wide alert; the side panel names it.
- A paired page keeps its page when the connection is lost.
- The skill offer leaves by itself after 20 seconds, and the Skills tab installs the skill.

### Removed

- The decision map, the `decision` tool and replaying a session from a recorded decision.

### Fixed

- A wait on a command says its terminal closed when it did, even when the shell had already printed the command's end.
- A pinned message's pin sits inside its corner.

## [0.17.1] - 2026-11-27

### Changed

- Settings → Computers says when swcode listens on its computer alone: no QR code and no number field that lead nowhere, and a button to the network settings instead.
- A device asks an address for an answer before it shows a pairing number, and says what to check when nothing answers. Under a number that waits, "Another address" gives the form back.
- The desktop app shows its own notifications switch in Settings → Computers.

### Fixed

- The QR code and the address for a phone no longer stay on localhost when swcode started before the network was up (at logon): the addresses are read when asked.
- Stop reaches a command on an SSH host even when ssh printed a warning before it, and searching on an SSH or WSL host no longer reads through links that leave the project.
- The daemon's data files (sessions, projects, workflows, devices, settings) are written whole or not at all, so a full disk or a crash no longer leaves an empty one.
- A device forgotten at the moment its connection opens no longer keeps it.
- swcode installed from the `.deb` no longer fails an update on a permission error: it says to install the new package.
- The desktop app answers only the pages of computers it knows.
- A first message is put back in the composer when the session it was to start is refused.
- In the new project dialog, a slow host's folders can no longer show under the host picked next.
- Notifications read as on only for the computer that holds the browser's subscription.

## [0.17.0] - 2026-11-27

### Added

- The session's header says whether its folder is a git repository: the branch (or the commit when on none), how many files are uncommitted, and how many commits it is ahead of and behind the branch it follows, as git last fetched it. Outside a repository it says "no git". It is read again after each turn and after a commit.

### Changed

- The swcode-base skill keeps a project's notes in the folder they are about: the root's AGENTS.md is an index within a size, each part has its own, and a `CLAUDE.md` holding `@AGENTS.md` gives Claude Code the same notes. A file is named by its role, and a function with one caller lives in that caller.

### Fixed

- The Android app asks for the microphone before it dictates. The permission was neither declared nor asked, so dictation failed without Android ever showing its question.
- Restoring a turn no longer deletes files git ignored when the turn started (a `.env`, a build folder) after the turn changed `.gitignore`.
- A sandboxed command can no longer move the repository's `.git` aside for one of its own, or plant a hook where the hooks folder was missing: the daemon's own git ran those outside the sandbox. A turn stopped while the sandbox was being looked for no longer leaves the next turns without one.
- A program allowed for a session or a project no longer covers the shell's own words (`for … do`, `if … then`, `!`, `{`, `source`), nor a command whose `$'…'` quotes or `#` comment hide a second command: those are always asked about.
- Pairing counts tries by machine rather than by connection, and 300 wrong numbers while a number waits end the wait: the six digits could be guessed by opening many connections.
- The file tools refuse a file in `.git` reached through a link or written `.GIT`.
- The agent's browser asks before opening an address written as one number or in hex (`http://3232235777/`) or a tailnet's (100.64.0.0/10).
- A settings value holding both kinds of quotes is written so that it reads back whole, instead of ending early and being read as other settings.
- A workflow no longer starts its next step twice when a step used subagents, or when you write in a step's session afterwards.
- The Android app no longer reopens Android's "install unknown apps" screen at every return when it was left without allowing it, and a tapped notification opens its own session instead of the last one notified.
- `swcode service install` on Windows registers a task that starts when the profile folder's name has a space.
- In the desktop app, Settings → Computers no longer asks the app about notifications without end. In the phone app, forgetting the computer on show goes to another one kept. The QR scanner lets the camera go when it was allowed after the dialog closed.
- The Android signing keystore is no longer tracked in the repository.

## [0.16.0] - 2026-11-26

### Added

- The agent has a browser: six tools (`browser_open`, `browser_snapshot`, `browser_click`, `browser_type`, `browser_screenshot`, `browser_diagnostics`) drive one Chromium per session, closed with it. A snapshot lists the page's controls by role and name, so a click or a field is named by its text or label, not a selector. Opening and reading pages is free; clicking and typing ask unless the session runs everything, and password or payment fields, a form sent to another site and a private-network address always ask. Downloads are refused.
- Settings has a Browser topic: **Agent browser** set to **Visible window** (`SWCODE_BROWSER_HEADFUL=on`) runs the agent's Chromium in a real window you can watch and resize, on the computer running swcode, instead of headless.
- A subagent's row in the side panel opens its details: the whole task it was given, its model, its state and every call it made.

### Changed

- An agent's terminal whose command finished leaves the side panel when the turn ends (at once if no turn runs). A server still running and a terminal you typed in stay.
- Deleting a session closes the terminals its agent opened, beside its browser, and no longer holds up the other sessions while it cleans up.
- The swcode-base skill teaches keeping a concept's code together and when to move code rather than rewrite it.

### Fixed

- Stopping a command, a background job or a terminal ends everything it started: on Windows each runs in a Job Object ended as a whole, and on Linux the descendants are stopped too.
- A workflow step's handoff is no longer lost when the step's events come in a burst: the runner handles them in order.
- A peek at a session and the model scheduler can be stopped and honour their timeouts, and a tool that breaks is logged with the stack that caused it.
- Long streamed answers, push notices and terminal waits no longer re-read their whole buffer at every token, which slowed long replies and busy terminals.
- The daemon's records of ended background jobs and of a session's started jobs are capped instead of growing without end.

## [0.15.4] - 2026-11-19

### Added

- A session records the choices that shape the work with the `decision` tool (the question, the options weighed, the one chosen and why). The session page's map shows them as a graph, one node per decision; selecting one reads what was decided, and **Change…** replays the session from that decision with another option.
- A preset's model names the thinking modes its API takes (`thinking.type`, `chat_template_kwargs.reasoning_effort`, a reasoning effort…), so the composer offers only the modes that model has and the preset dialog lets them be edited.

### Changed

- A turn takes 300 steps by default, a subagent 150 (`SWCODE_MAX_STEPS`, `SWCODE_SUBAGENT_MAX_STEPS`).
- The composer's **Send now** sends the waiting messages at once, ending the running step, instead of waiting for it to finish.
- The agent's icon is a bot, so it no longer shares the decision's branching arrows.
- The composer's panel of choices takes the room on the side of its chip that has the most, and scrolls there, so its last group stays reachable in a short window.

## [0.15.3] - 2026-11-18

### Fixed

- Dictation works again in the desktop app: from Edge 153, WebView2 sends speech recognition to Edge's Ceto service, which refuses the app; the window now turns that service off (WebView2 issue 5724).
- The desktop app's first start on a fresh computer no longer fails with “The system cannot find the path specified”: the listen marker's folder is made before it is written.
- A phone's pairing number stays on screen while it waits; a status answer no longer puts the form back.
- A hosted model's vision is read from the flat `input_modalities` some APIs list, so the screenshot tool no longer refuses a seeing model as text-only.

## [0.15.2] - 2026-11-17

### Fixed

- The picture server takes at most 32,000 characters of a prompt: `image` and `draw` now refuse a longer one before asking, and say how long it is.

## [0.15.1] - 2026-11-17

### Fixed

- The Android app builds again, so `swcode-android.apk` and its checksum come with the release: the notifier declares `POST_NOTIFICATIONS` as `@Permission(strings = …)` and asks for it through Capacitor's permission callback while `start` brings the service to Android's front, and the service imports `NotificationChannel` for its channel. v0.15.0's release had no APK.

## [0.15.0] - 2026-11-17

### Added

- **Workflows**: a team of sessions, each a named role with its own preset (model pair), its task, and its outputs with the condition for taking each. A step’s session calls `handoff` with its report and the output it takes, so steps pass reports in `.swcode/workflows/<run>/<step>-<n>.md` and may loop back (QA to Dev for a fix, Dev to QA, PO to Dev for the next ticket). Every workflow has a **Start** (whose next step receives the brief) and an **End** (an output leading there finishes the run). A run session shows the live graph, step sessions, status and Stop; the project lists only the run, and removing it removes its step sessions and handoff files.
- **Workflows page and editor**: create, edit, confirm or remove workflows, global or a project’s, with a `jl-flow` graph; the `workflow` tool lets an agent propose one as a draft, which its person confirms. A new coding session picks a confirmed workflow in its composer, and its first message is the brief.
- **Settings** in second-level tabs: Models has llm-servers, Image server, Presets and Thinking; Network has MCP servers, SSH and the network config. The Android app gets its own **Updates** tab; its computers list keeps remotes only; Computers shows pairing on top, then the device table, then the address and QR.
- **Project Config** tabs: Defaults, Permissions, Schedules and Notifications.
- **Notifications** for the desktop app and the Android app, each on or off per device and per project. The Android app uses a native notification channel and a foreground service so its socket keeps running while the phone sleeps.

### Fixed

- A workflow handoff names an output by its id or its label; the graph keeps each edge on its output, so a step with two outputs shows both connected; a step with outputs must choose one.
- The e2e rig waits for the daemon’s own “ready” line before a health check, with a timeout on a socket that never answers.

## [0.14.0] - 2026-11-16

### Added

- **Every device is paired from Settings → Computers**, in two tabs: *Connected devices* (the phones and computers paired with this swcode, each with Forget, the number a device shows, and the address a phone opens as a QR code) and *Connect a device* (this app's computers and the form that adds one). The Phone topic is gone.
- A Debian package with each release, `swcode_<version>_amd64.deb` and `_arm64`: `/usr/bin/swcode` and its copyright, built by `scripts/build-deb.sh`.
- The Android app reads QR codes with its camera (`android.permission.CAMERA`), and where Android refuses it the scanner says so, and where to allow it.
- The Android app looks for its next release when it comes back to the front, at most every ten minutes; *Look now* under Connected devices asks at once, and says what it found.
- On Windows, `swcode` opens the web app installed in Edge by its app id when the window's profile has one, so the taskbar and the pin carry swcode's icon.

### Changed

- Adding a computer opens its Edit dialog — name and colour — once it is paired, rather than asking the name before.
- A phone's frame keeps its top bar below the status bar and its tab bar above the home indicator (`env(safe-area-inset-*)`).

### Removed

- The Windows installer (`install.ps1`, `swcode-setup.exe`): `swcode-desktop.exe` installs itself again, and the pairing number is typed in its own page.
- The tailnet section of the settings: `tailscale serve` gives swcode an HTTPS address by hand, and the daemon's own route stays for scripts.

## [0.13.1] - 2026-11-16

### Fixed

- The pairing number a page shows no longer changes every fifteen seconds: the shell told the page it was still
  waiting at every status answer, and the page drew a new number each time, so the one typed on the computer never
  matched.

## [0.13.0] - 2026-11-16

### Added

- **An Android app**, published as `swcode-android.apk` with the release: the same pages in a WebView of its own, no store involved. It pairs with the computers it keeps and looks for a newer release at every launch, checks its checksum and hands it to Android's installer. `.github/workflows/android.yml` builds it from the tag and needs the `ANDROID_*` secrets of the signing keystore.
- A page or app whose swcode does not know the device yet shows how to pair: the six-digit number, and the `swcode pair <number>` to run on the computer.

### Changed

- **Pairing is a number, not a minute-long code**: the app shows six digits, `swcode pair 123456` on the computer makes the number wait five minutes for them, and the app trades it once for a token. A number refuses to be guessed (60 tries a minute per client, then a pause). The QR code in Settings → Phone carries the address alone.
- Adding another computer asks for its name, address and port, and shows a number to type on it; the code and link of earlier releases are gone, and so is `swcode-desktop.exe --pair`. `swcode pair` takes the number, and starts the daemon when it is not running.
- A computer's address takes swcode's 4500 over plain HTTP and the link's own port over HTTPS, so a tailnet address needs no port typed.

### Removed

- The pairing code and its QR link (`?pair=`), and the desktop app's `--pair` flag.

## [0.12.1] - 2026-11-16

### Added

- A preset says whether its main model sees pictures ("Sees pictures" in its dialog), for a source that does not report it, as a hosted API such as DeepSeek's usually does not. A preset that says so sends it the pictures; off, what the llm-server says decides.

### Changed

- `screenshot` shows the page in the conversation without a question or a model that sees; with `see` and no vision, it still captures and shows the picture, but keeps it out of the model's context.

## [0.12.0] - 2026-11-16

### Added

- The SSH hosts of the settings can be named, as `buildbox=me@build-box`: the new project dialog and Settings → SSH show the name, and each host added there is changed or removed from its row. The hosts of `~/.ssh/config` are listed too, without buttons.

### Changed

- A permission granted for `ssh` is for the host it reaches (`ssh marvin`), whatever it runs there; `ssh` without a host is asked about every time. A separator inside quotes no longer makes a command unknown, so `ssh marvin 'cd x && ls'` gets the same grant.
- A terminal the agent opened for a command you answer closes itself once the command ends, unless you typed in it. One started without `wait` stays for the agent to read.

### Fixed

- The Phone topic in the desktop app no longer offers "Install on this device" or "Notifications on this device", and a Tailscale inside WSL is told apart from one on Windows: the Windows app cannot use it, and says so.

## [0.11.0] - 2026-11-13

### Added

- MCP servers: the agent of a coding session has the tools of the servers listed in `~/.swcode/mcp.json` (a program over its standard streams, or an address over HTTP), and asks before it calls one. Settings → MCP servers lists them with where each stands.
- A sandbox for the agent's commands on Linux hosts (this computer, WSL, a server over SSH) that have bubblewrap: they write only in the project, its scratch folder and a `/tmp` of their own, and your keys are not there. A command that must leave it asks first, even in a session that runs everything; a project's Config tab turns it off, and `SWCODE_SANDBOX=off` turns it off everywhere.
- Trust: a folder added as a project speaks for itself only once you trust it. Until then its `AGENTS.md` and its own skills are kept from the agent, and its commands keep their sandbox.
- A permission request can be answered for the whole project: its Config tab lists the programs and MCP servers its sessions use without asking, each taken back with a press.
- A restore point also keeps what the turn's commands changed, in a git repository: its diff and its restore cover them as they cover the files the tools wrote.
- A session can work in a git worktree of its own, on a branch of its own beside the repository.
- A session's Changes button shows what its folder has uncommitted, file by file, and commits it with your message.
- Agents of your own: a file in `.agents/agents/` names an agent, its instructions and its tools, writing and running commands included. It works under the session's permissions.
- `swcode run "<prompt>"` starts a session from the command line and waits for its turn, with `--json` for scripts.
- A project starts a session on a prompt by itself, every hour, day or week, from its Config tab.
- An eval suite: a dozen small tasks in `evals/`, scored on success, steps, tokens and time against your own llm-server (`npm run eval`).
- A project runs a command after each file the agent writes or edits (a formatter, a linter, a type check), and the agent reads what it found.
- On a phone: swcode installs as an app, one press has Tailscale serve it over HTTPS on your tailnet, a device is notified when a session waits for you or ends its turn (Web Push), and a browser adds other computers' swcode by their pairing link or QR code, as the desktop app does.
- What a command prints shows while it runs, and the side panel says how fast the model answered and how much of the prompt llm-server had kept.
- Code blocks are highlighted and copied with a press, and Markdown draws italics, strikethrough, quotes, rules and nested lists.

### Changed

- A command that asks for a password (`sudo`, ssh) runs in a terminal of the app, where you type it while the agent waits for the result, instead of a card under the call.
- swcode listens on its own computer (`127.0.0.1`) unless told otherwise. An install that already has paired phones or computers keeps listening on every interface.
- `edit` finds its text by its words when only the indentation differs, and names the nearest lines when it finds nothing.
- The calls of one reply that only read run together.
- A summary is asked at the end of the conversation llm-server already holds, so compacting a long session no longer processes it all again.
- What you were typing in a composer is still there when you come back to the page.
- The web app is lighter: an answer streaming in is drawn once a frame, a long conversation lays out only the rows near the window, the terminal's code loads when a terminal opens, the files travel compressed and stay in the browser's cache, and a session's stream goes only to the pages that show it.

### Fixed

- A session opened again showed the wrong older pages above the end of a long conversation; a page that comes back online now goes on from its last event instead of drawing the conversation again.
- A call's row kept "running" when an older page brought its events after its result.
- Calls whose ids a server repeats from one reply to the next (call-0, call-1…) each keep their own result, for the model and on the page.
- Notes longer than a session reads lost the ones just written; they now lose their oldest.
- Forgetting a phone ends the sockets it had open.
- A project the daemon refuses says why in its dialog, which stayed waiting.
- A todo being edited keeps what was typed when the lists change.

### Security

- The data folder and its files are the person's alone, and the page carries a content security policy.
- A session grant by program name no longer vouches for a command that sets a variable first, runs its words (`sudo`, `env`, `xargs`, `npx`…) or names a program for git or npm to run.
- The file tools stay out of `.git`, and the daemon's own git runs nothing a repository names.
- The web tools read the public web only, redirects included; a notes file that is a link is not read; a background job is its session's.
- Another swcode's page talks to this one only once it paired from there.

### Maintenance

- Pushes to main and pull requests run the check and the app end to end.
- The end-to-end tests give a busy machine the time it needs: a poll waits up to 15 seconds instead of one.

## [0.10.0] - 2026-11-11

### Changed

- A search result in a conversation opens the session on the message that says the words, scrolled to it and marked a moment, instead of at the end of the conversation. It finds a tool call's line and a summarized stretch of the conversation too, even when the message sits many pages up in a long session.

### Maintenance

- jlib 0.14.0: the side nav, the tables, the dialogs and the palette these views are built from keep their inputs, events and methods. Its marked table rows now tell a screen reader with `aria-selected`, and its skeleton rows are hidden from it.

## [0.9.0] - 2026-11-11

### Added

- Pins: hover a message of a session and pin it, and the side panel lists it by its first words. A pin opens the conversation back at that message, even when it sits many pages up, and the message's own pin takes it off again.
- The agent opens and closes the project's todos with `todo` and `closetodo`: ask it to plan the work and the project's Todo tab lists what it wrote, ticked as it goes.
- The command line runs swcode as a service: `swcode service install` registers the daemon to start when you log in — a systemd user unit on Linux, a logon task on Windows — and `swcode service uninstall` takes it out, keeping settings and sessions. `swcode start` and `swcode stop` run the daemon in the background without a service, and `swcode --update` installs the latest release and restarts the running daemon.

### Removed

- `swcode remote`, which ran the daemon on an SSH host for a while: projects on that host still open over SSH from the daemon on this computer.
- The macOS build, which is no longer published: `install.sh` installs on Linux and WSL.

### Fixed

- A project is its host and folder: a WSL or SSH project and a local one at the same path no longer list each other's sessions, in the project's page, the removal dialog or the new-session pick.
- A session opened while it works is never blank: the conversation measures what it drew and asks for older events until they fill the window.
- The desktop app asks a computer's swcode before switching to it, and stays on the one shown, saying which computer did not answer, instead of replacing the app with Edge's own error page.

### Maintenance

- The compaction tests' context sizes and file follow the longer prompt and tool list: the turn compacts after the read, as intended, instead of before it.

## [0.8.0] - 2026-11-10

### Added

- Terminals: a session page's side panel lists the project's terminals, and opens a shell in the project's folder on its host — this computer, a WSL distribution or an SSH endpoint — on a pseudo-terminal of its own, drawn in a dialog with xterm.js. Type in it, rename it in the panel, close it; the scrollback comes back when you open it again, and light and dark follow the page.
- The agent starts a terminal of its own with `terminal { command, title }`, which the person watches beside the session, and reads what any terminal of the workspace printed with `readterminal { terminal, lines }`: the last lines of a build's error, one the person ran included.
- A turn's restore point opens as diffs: "Changes", beside "Restore" on the line saying how many files were saved, shows each file as it was before the turn and as it is now, one dialog with a diff per file.

### Changed

- The system prompt sends a server or a watcher the person should watch to `terminal` with a short title, and a command whose output only the agent needs to `bash` with `background`.

### Maintenance

- Terminals run on `github.com/aymanbagabas/go-pty` (ConPTY on Windows), drawn by `@xterm/xterm`.
- The compaction tests' context sizes follow the longer prompt and tool list.

## [0.7.0] - 2026-11-09

### Added

- A project keeps its todos on its page's Todos tab: add what needs doing, tick it done, change its words or delete it, with a confirmation for the delete. A todo a session started on links back to that session.
- A new session's page lists the project's open todos, which you tick to pin them to its first message. The daemon appends the pinned todos to that message, so the agent reads the request first, and the session lists the todos it started on.
- The composer's `/todo` adds a todo to the folder the session works in: `/todo Write the tests`.

### Changed

- A project inside a WSL distribution shows the folder icon, as a project on this computer does: it is a folder too. Its status light fills that same shape.

### Maintenance

- jlib 0.13.0 keeps the side nav's header and foot in place with the sections scrolling between them, so `sc-nav` no longer patches the side nav's shadow root for its layout.
- The end-to-end tests split by area (`session`, `composer`, `projects`, `settings`, `navigation`, `layout`), with the viewports, flows and page helpers they share in `e2e/support.ts`.

## [0.6.0] - 2026-11-08

### Added

- Subagents have a step limit of their own on the settings page: how many times a subagent may act before it stops and reports what it found (`SWCODE_SUBAGENT_MAX_STEPS`, 30 by default, up to 1000). It used to be a fixed 30 whatever the settings said; `SWCODE_MAX_STEPS` limits the main agent only.

### Changed

- swcode-base is no longer inside the program: swcode's repository publishes it, as a Claude Code plugin (`/plugin marketplace add bioleyl/swcode`, then `/plugin install swcode-base@swcode`) and for skills.sh (`npx skills add bioleyl/swcode`). A project's page installs it and takes it out with the skills CLI, on the project's host, which then needs Node.js 22.20 or later; why the CLI failed shows in a toast.

### Maintenance

- The keyboard help's list drops its workaround: jlib 0.12's dialog body holds the keycaps' spoken words. An e2e test checks that only the dialog's body scrolls in a short window.
- The skills for working on swcode come from skills.sh, locked in `skills-lock.json`.

## [0.5.0] - 2026-11-07

### Added

- swcode comes with a skill of its own, swcode-base: coding rules, with a check of the agent's own changes before it hands them over. A project's page installs it in the project or in your home for all projects, on the project's own host, and takes it out again; the app offers it once when your home has none.
- A session starts from the project's notes: the AGENTS.md files from the repository's root down to the session's folder go to the model with its first message, and again after a compaction. The conversation shows them folded.
- swcode-base has the agent keep the project's AGENTS.md without being asked: it goes by the notes before exploring, writes the first ones of a project that has none, and adds what each task found out.
- A notes tool: the agent adds what it found out to the project's AGENTS.md in one call, each note at the end of its section, and makes the file when there is none. Its description asks for it unasked, so the agent keeps the notes even without swcode-base.

### Changed

- Saving the settings file, from the settings page or the SSH hosts, asks first where swcode restarts by itself on it: the sessions open at that moment can break with the restart. Run in a terminal, where you restart it yourself, swcode saves without asking.

### Fixed

- On a phone, the agent's question, permission and password sheets end above the tab bar, which used to cover their bottom (the question's own answer field among it).
- A session seen on one device shows seen on the others, and stays seen after an update: the daemon keeps what you saw of each session, instead of each browser, where a phone never knew what the computer saw and a lost or empty record turned every session green again.

### Maintenance

- The release workflow publishes `RELEASE_NOTES.md` as the release's notes, which the update offer shows, and stops when they are not the tagged version's.
- The README is a shorter tour of swcode, with screenshots of the app, and swcode is under the MIT license.
- The notes for coding agents working on swcode are in AGENTS.md, which swcode's own agent reads too; CLAUDE.md imports them.

## [0.4.0] - 2026-11-07

### Added

- A command on this computer that stops to ask for a password (`sudo -A`, ssh, an ssh key's passphrase) shows a card where you type it, and waits; the password is never kept in the session.
- The settings page sets how many times the main agent may act in one turn before it stops and reports what it did (`SWCODE_MAX_STEPS`, 150 by default, up to 1000).
- swcode updates itself: it looks for a newer release on GitHub every 10 minutes, asks once on a computer (never on a phone) whether to install it, then puts the checked download in place of the program and restarts on it. Settings → Updates shows the version that runs and what the newer one brings, looks now, and turns the looking off.
- A microphone in the composer dictates the message, through the browser's speech recognition and in the browser's language: the words go where the caret was as they are heard, until you press it again or stop speaking. It shows where the browser recognizes speech (Chrome, Edge, Safari) on a secure page (localhost or https), not on a phone reaching swcode over the network's plain http.

### Fixed

- The game button and the arcade keep going while subagents are still at work after the main agent's turn has ended.
- A turn no longer fails at once when llm-server is out of reach for a moment (502 Bad Gateway from the proxy before it, 503 while it loads its model): the request goes again for about 15 seconds first.
- A daemon that is up but refuses a request, or answers something other than its status, no longer shows as one that does not answer: the page says what it answered and points to its log.
- A pairing code the daemon refuses no longer says the daemon is not running: the phone topic shows what the daemon said.
- A pasted picture the browser cannot draw says which step failed.
- Two pages asking `/peek` at the same moment no longer risk getting each other's answer: each peek has an id of its own.
- A session's own page holds its delete button while the session works, its subagents included, as the project page's list did: the daemon refuses to delete a session at work, and the page used to leave as if it had gone.

### Maintenance

- Permissions and the agent's questions share how a turn waits for you, and sessions have tests of their own.
- `npm run check` runs the Go tests with the race detector.
- The project dialog, the SSH hosts and the phone topic get the daemon's answers through one service instead of each reading its broadcasts, and the side nav's fold is kept by a service like the other preferences.

## [0.3.0] - 2026-11-06

### Added

- Slash commands in the composer: `/new` starts a session with the same settings, `/compact` summarizes the conversation now, `/help` lists the commands, skills and keys, and `/peek` joins the same menu.
- Skills as slash commands: `/<skill>` loads the skill with your message, in a session or a new session's composer.
- A project's page lists the skills its sessions find, each with a switch to turn it off for them.
- A project's page deletes its sessions and sets what its new sessions start with: preset, permissions, thinking and token economy.
- A `+` beside each project in the navigation starts a session there.

### Changed

- Skills are read from the shared `.agents` folders, on the machine the project is on: `~/.agents/skills`, then the project's `.agents/skills` up to the repository's root.
- The agent writes a skill you ask for in the project's `.agents/skills`.

### Removed

- swcode's own skills: the `skills/` folder of the data folder, the Skills settings tab, the `saveskill` tool, and the coding-style and Jadis skills new installs started with.
- Claude Code compatibility: skills, commands and plugins from `~/.claude` and the project's `.claude`, the Plugins settings tab, and Claude Code's skill extras (`$ARGUMENTS`, `${CLAUDE_*}`, `disable-model-invocation`, `` !`command` `` lines).

### Maintenance

- Updated jlib to 0.11.1.

## [0.2.0] - 2026-11-06

### Added

- Chat mode for conversations that can read the web and draw images.
- OpenAI Responses API support, alongside other compatible llm-servers.
- Background subagents with configurable concurrency and models.
- `/peek` for asking an agent a question without changing its conversation.
- Ctrl/Cmd+K search across sessions, projects, settings and conversation text.
- SSH project hosts in their own settings tab.
- Per-model context sizes and token-economy defaults for new sessions.
- Session and project status indicators for working, waiting and unseen completion states.
- Side-panel llm-server status information.

### Changed

- Presets now configure subagent models, context sizes and concurrent subagents.
- The app consistently calls compatible backends llm-servers.
- Navigation keeps projects accessible while moving its actions into a compact footer.
- Phone pairing is available from Settings.

### Maintenance

- Updated release workflow actions for Node 24.
- Added protocol validation for numeric bounds and optional numbers.

[0.7.0]: https://github.com/bioleyl/swcode/compare/v0.6.0...v0.7.0
[0.6.0]: https://github.com/bioleyl/swcode/compare/v0.5.0...v0.6.0
[0.5.0]: https://github.com/bioleyl/swcode/compare/v0.4.0...v0.5.0
[0.4.0]: https://github.com/bioleyl/swcode/compare/v0.3.0...v0.4.0
[0.3.0]: https://github.com/bioleyl/swcode/compare/v0.2.0...v0.3.0
[0.2.0]: https://github.com/bioleyl/swcode/compare/v0.1.0...v0.2.0
