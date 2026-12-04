# swcode 0.17.2

Released 2026-12-03.

The agent's browser now reaches controls inside a page's shadow DOM. A CSS selector given to `browser_click` or `browser_type` is looked up in the page and in every open shadow root under it, so it can open a FAQ built with `<details>` inside a custom element instead of refusing the call.

A wait on a command now says its terminal closed when it did, even when the shell had already printed the command's end.

The skill offer no longer sits over a dialog's buttons: it leaves by itself after 20 seconds, and the Skills tab installs the skill too.

The pin on a message now sits inside its corner, no longer hanging past the message's edge.

The red alert over every page no longer appears when only an llm-server is unreachable: the side panel already names the server that does not answer. Other daemon problems still show it.

A lost connection no longer puts the pairing page in place of the app: a device already paired with swcode keeps its page, and the alert over it says the daemon does not answer.
