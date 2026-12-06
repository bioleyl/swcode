# swcode 0.18.0

Released 2026-12-06.

The agent's browser now reaches controls inside a page's shadow DOM. A CSS selector given to `browser_click` or `browser_type` is looked up in the page and in every open shadow root under it, so it can open a FAQ built with `<details>` inside a custom element instead of refusing the call.

A wait on a command now says its terminal closed when it did, even when the shell had already printed the command's end.

The skill offer no longer sits over a dialog's buttons: it leaves by itself after 20 seconds, and the Skills tab installs the skill too.

The pin on a message now sits inside its corner, no longer hanging past the message's edge.

The red alert over every page no longer appears when only an llm-server is unreachable: the side panel already names the server that does not answer. Other daemon problems still show it.

A lost connection no longer puts the pairing page in place of the app: a device already paired with swcode keeps its page, and the alert over it says the daemon does not answer.

The agent now reads a project's structure from its code. A new `architecture` tool lists the folders and what each uses, and what twelve analyses find: folders that use each other, the same between files, unstable folders, hubs, imports that break the layers a project declares, orphans, long chains, near-twins, big folders, untested folders, complex functions, and folders that change together in git — each with what could be done about it. The agent is told to call it before it adds a folder or makes one folder reach into another, and the project keeps the report in `.swcode/architecture.json` with what you decided about each problem. The project's Config has an Architecture tab: it turns each analysis on or off, declares the order of the layers, and reads the code again. A project can turn the whole report off.

A session's side panel has an Architecture section when its project reads it. After a turn that changed files the structure is read again, and what the analyses find that you have not decided shows as a folded warning in the conversation, with a Fix it button that asks the agent in that session to do what is suggested. A problem you leave alone is named again after five turns that changed files.

The header's folder and git facts moved into an info button: it opens "This session" with the git state, the project's name, the computer it runs on, its folder, and whether it works in a worktree of its own.

The decision map is gone, with the agent's `decision` tool and the replay from a recorded decision.

On a phone, or any window narrower than 1100 pixels, the session's side panel now opens from the header in a drawer instead of being unavailable. The new-session page shows the same panel beside the form, with the chosen project's structure and the chosen model's context, and opens it in the same drawer on a narrow screen.
