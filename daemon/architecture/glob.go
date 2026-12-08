package architecture

import (
	"path"
	"slices"
	"sort"
	"strings"
)

// expandGlobs are the imports of a file with each glob (`import.meta.glob('./pages/**/*.doc.ts')`) replaced by the
// files of the scan it matches, so a glob reaches every folder it loads from, the ones `**` goes down into too.
func expandGlobs(own string, imports []string, scanned map[string]string) []string {
	expanded := make([]string, 0, len(imports))
	for _, spec := range imports {
		if !strings.HasPrefix(spec, ".") || !strings.Contains(spec, "*") {
			expanded = append(expanded, spec)
			continue
		}
		expanded = append(expanded, globMatches(own, spec, scanned)...)
	}
	return expanded
}

// withGlobsLoaded are a source file's imports with its globs expanded; the folders a glob loads from remember the
// folder that loads them.
func (s *scanState) withGlobsLoaded(own string, imports []string) []string {
	expanded := expandGlobs(own, imports, s.scanned)
	for _, spec := range expanded {
		if slices.Contains(imports, spec) {
			continue
		}
		// A match is a file of the scan, its extension written: its folder is where its path says.
		if loaded := dirOf(joinIn(own, spec)); loaded != own {
			s.loadedBy[loaded] = own
		}
	}
	return expanded
}

// globMatches are the files a glob written in a folder matches, as imports from that folder, in name order.
func globMatches(own, spec string, scanned map[string]string) []string {
	pattern := joinIn(own, spec)
	if strings.HasPrefix(pattern, "..") {
		return nil
	}
	up := ""
	if own != "" {
		up = strings.Repeat("../", strings.Count(own, "/")+1)
	}
	found := []string{}
	for name := range scanned {
		if globMatch(strings.Split(pattern, "/"), strings.Split(name, "/")) {
			found = append(found, "./"+up+name)
		}
	}
	sort.Strings(found)
	return found
}

// globMatch tells whether a path's parts match a glob's: `**` stands for any number of folders, the other parts
// match one part each as path.Match reads them.
func globMatch(pattern, parts []string) bool {
	if len(pattern) == 0 {
		return len(parts) == 0
	}
	if pattern[0] == "**" {
		for skipped := 0; skipped <= len(parts); skipped++ {
			if globMatch(pattern[1:], parts[skipped:]) {
				return true
			}
		}
		return false
	}
	if len(parts) == 0 {
		return false
	}
	matched, err := path.Match(pattern[0], parts[0])
	return err == nil && matched && globMatch(pattern[1:], parts[1:])
}
