package architecture

import (
	"context"
	"encoding/json"
	"path"
	"regexp"
	"strings"

	"swcode/daemon/hosts"
)

// packageFields are the fields of a package.json that name the files an app imports from the package.
var packageFields = []string{"main", "module", "types", "exports"}

// buildFolders are where a package's build writes what package.json names; its sources are under `src/`.
var buildFolders = []string{"dist/", "build/", "out/"}

// builtExtensions are what a build writes for a source file, longest first: `index.d.ts` is `index.ts`.
var builtExtensions = []string{".d.ts", ".js", ".mjs", ".cjs"}

// packageEntries are the source files a package.json gives apps, which are its ways in although nothing in the
// project imports them: the files it names, or the sources of what its build writes (`./dist/index.js` is
// `src/index.ts`). A pattern (`./dist/atoms/*.js`) names no file of its own and is left out.
func packageEntries(ctx context.Context, host hosts.Host, folder string, scanned map[string]string) map[string]bool {
	entries := map[string]bool{}
	data, err := host.ReadFile(ctx, host.Paths().Join(folder, "package.json"))
	if err != nil {
		return entries
	}
	var manifest map[string]any
	if json.Unmarshal(data, &manifest) != nil {
		return entries
	}
	for _, field := range packageFields {
		for _, named := range packagePaths(manifest[field]) {
			if source := packageSource(named, scanned); source != "" {
				entries[source] = true
			}
		}
	}
	return entries
}

// packagePaths are the paths a package.json field holds: a path, or the paths of its conditions and subpaths.
func packagePaths(value any) []string {
	switch typed := value.(type) {
	case string:
		return []string{typed}
	case map[string]any:
		found := []string{}
		for _, each := range typed {
			found = append(found, packagePaths(each)...)
		}
		return found
	}
	return nil
}

// packageSource is the scanned file a package path names, itself or the source of what the build wrote there;
// empty for a pattern or a file the scan did not read.
func packageSource(named string, scanned map[string]string) string {
	file := strings.TrimPrefix(named, "./")
	if strings.Contains(file, "*") {
		return ""
	}
	if _, ok := scanned[file]; ok {
		return file
	}
	for _, build := range buildFolders {
		rest, built := strings.CutPrefix(file, build)
		if !built {
			continue
		}
		if source := builtSource("src/"+rest, scanned); source != "" {
			return source
		}
	}
	return ""
}

// builtSource is the scanned source a built file was made from: the same path with a source extension.
func builtSource(built string, scanned map[string]string) string {
	for _, extension := range builtExtensions {
		stem, cut := strings.CutSuffix(built, extension)
		if !cut {
			continue
		}
		for _, candidate := range candidates(stem) {
			if _, ok := scanned[candidate]; ok {
				return candidate
			}
		}
	}
	return ""
}

// androidManifest is the file an Android app declares its components in: the system starts them, nothing imports them.
const androidManifest = "AndroidManifest.xml"

// manifestNames are the classes a manifest names (`android:name=".MainActivity"`), its components among them.
var manifestNames = regexp.MustCompile(`android:name\s*=\s*"([^"]+)"`)

// manifestEntries are the source files beside an Android manifest whose class it names: an activity, a service or a
// receiver the system starts, which are ways into the app although nothing in the project imports them. A name that
// is no class of the project (a permission, an intent's action, a library's provider) matches no file.
func manifestEntries(ctx context.Context, host hosts.Host, manifests map[string]string, scanned map[string]string) map[string]bool {
	entries := map[string]bool{}
	for name, file := range manifests {
		data, err := host.ReadFile(ctx, file)
		if err != nil {
			continue
		}
		under := dirOf(name)
		for _, match := range manifestNames.FindAllStringSubmatch(string(data), -1) {
			class := match[1][strings.LastIndex(match[1], ".")+1:]
			for source := range scanned {
				if underFolder(dirOf(source), under) && strings.TrimSuffix(path.Base(source), path.Ext(source)) == class {
					entries[source] = true
				}
			}
		}
	}
	return entries
}
