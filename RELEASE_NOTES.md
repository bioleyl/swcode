# swcode 0.19.0

Released 2026-12-07.

The architecture scan now reads twelve languages instead of Go and TypeScript/JavaScript: Go, JavaScript/JSX, TypeScript/TSX, Python, Rust, Java, C, C++, C#, Ruby and PHP. Each is read by its own tree-sitter grammar, so imports, entry points and functions are read from the syntax rather than from patterns, and a project in Python, Rust or Java has a structure in the report at all.

Every function now tells how many parameters it takes, how many lines it holds and how deep it nests. Three analyses use that: long functions (markup lines left out, as the project's rules count them), many parameters and deep nesting. Like every analysis past the first three, they are off until the person turns them on, and each finding says what could be done about it.

The "This session" dialog, behind the header's info button, now lists the languages the project's code is in with the number of files of each.

The Go parser and JavaScript regexes that used to read files are gone: only a grammar reads a file. A scan of swcode itself takes about a second instead of a third of one, and the daemon grows by about fourteen megabytes for the grammars it links.
