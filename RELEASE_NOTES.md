# swcode 0.21.0

Released 2026-12-09.

**Code health says less, and only where something costs.** The folder analyses — circles, hubs, instability, orphans, chains, twins, big and untested folders — are gone: each needed exemption after exemption and found nothing worth a change. What is left is what costs: files that keep changing together in git, files that use each other (types included), hotspots, and your own rules and function limits. A pair of files is explained by the imports that join them and the commits that changed both, so you and the agent see what a better structure would make small. Code health is now a tab of the project, with a preset, each analysis's thresholds beside it, and your layers and forbidden dependencies.

**What needs you, at a glance.** The nav's new **Now** section lists the sessions waiting for you, then those working, then those done and not yet seen. The sessions you open are tabs above the page (`Alt+1…9`, and `Alt+N` for the next one waiting). On a phone, a chip in the top bar opens the same list, and a swipe steps between sessions. Projects get a colour, two initials and a pin; the quiet ones fold away.

**A calmer session page.** The side panel opens on a summary — how much context is used, the model and its server, git, the speed — and parts for activity, terminals, pins and Code health. The llm-servers moved to a status bar, a project's Config is one page with an outline, and the workflow editor is a canvas with one inspector.

Also: jlib 0.20.1, faster scans (a WSL project's re-read from 21 s to under 2), generated files left out in every language, and the Review button's count now follows commits the agent makes mid-turn. swcode has a website too, built from the same components, and its guide and the README now explain Code health: each analysis, its defaults, and what the agent does with it.
