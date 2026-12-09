package architecture

import "strings"

// Import is one import a source file makes into another file or folder: what the explanation of a problem shows, so the model
// sees what each arrow is made of rather than taking the arrow on trust.
type Import struct {
	// From is the importing file; To the file it imports, or the folder when the import names a package (Go).
	From string
	To   string
	// Folder is the folder To lies in: the arrow's head.
	Folder string
	// Line is where the import is written in From; 0 when it could not be told.
	Line int
	// Loaded tells whether From runs To as it loads: not an import of types alone, nor a module loaded later.
	Loaded bool
}

// lineOf is the line a module path is first written on, quoted, when no statement told it: a Go import, a require.
func lineOf(text, spec string) int {
	for _, quote := range []string{`"`, `'`, "`"} {
		if at := strings.Index(text, quote+spec+quote); at >= 0 {
			return 1 + strings.Count(text[:at], "\n")
		}
	}
	return 0
}
