# swcode 0.20.0

Released 2026-12-08.

The architecture analyses are now **Code health**: the Config tab, the side panel and the conversation say so, and the agent's tool is `codehealth`. They cover more than folders now — functions, copies, the code's history — and this release is about making the agent use them well.

**Each edit is told what it did.** After every `edit` or `write`, the result names the problems the edit brought, with their ids and what could be done, and how many it fixed. An edit that fixes one problem by bringing another is told it only moved it, and to undo it or tell you rather than chase the new one. A false positive is accepted with `acceptproblem` and a reason, and the Accepted problems tab shows which ones the agent let go.

**No more chasing.** A real session spent a night on 95 reports that always said "8 things worth a decision". Reports now say how many problems are left and what changed since the last read; a folder is reported against the whole project, so its parts are no longer orphans for want of their users; a circle made smaller is no new problem; and pages and views are no hubs. The agent is asked to fix what is small and in the code it is writing, tell you the rest, and stop when the count stops going down. At most three edits a turn are told, each problem once, and the note at the start of the next turn asks it to report, not to start a fix you did not ask for.

**Nothing in your project.** The kept report and your decisions live in swcode's data folder (`~/.swcode/architecture/`), one file per project, instead of `.swcode/architecture.json` in the project. An old one moves over the first time the project is read.

Also: five more analyses (hotspots, copied functions, knowledge held by one author, stable folders depending on unstable ones, forbidden dependencies), every threshold changeable per project, function problems named by file and type, Android manifest classes read as ways in, and globs, package.json entry points and renamed files followed.
