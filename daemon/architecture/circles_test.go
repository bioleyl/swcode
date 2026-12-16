package architecture

import (
	"context"
	"maps"
	"slices"
	"strings"
	"testing"
	"time"

	"swcode/daemon/hosts"
)

func TestFilesThatUseEachOtherAreACircle(t *testing.T) {
	host, folder := project(t, map[string]string{
		"src/routes/routes.ts": "import { View } from '../views/view';\nimport { go } from '../nav/nav';\nexport const ROUTES = [View, go];\n",
		"src/views/view.ts":    "import { go } from '../nav/nav';\nexport const View = () => go('/');\n",
		"src/nav/nav.ts":       "import { ROUTES } from '../routes/routes';\nexport const go = (to: string) => ROUTES.length + to.length;\n",
		"src/main.ts":          "import './routes/routes';\n",
	})
	facts := scan(t, host, folder)
	if len(facts.FileCircles) != 1 {
		t.Fatalf("the circles read %+v", facts.FileCircles)
	}
	circle := facts.FileCircles[0]
	if strings.Join(circle.Files, ",") != "src/nav/nav.ts,src/routes/routes.ts,src/views/view.ts" || circle.Loads != 3 || circle.AtLoad != 3 {
		t.Fatalf("the circle read %+v", circle)
	}
	if strings.Join(circle.Break, "->") != "src/nav/nav.ts->src/routes/routes.ts" || circle.Left != 0 {
		t.Fatalf("the cheapest break of %+v", circle)
	}
	problems := facts.problems(reading(FileCircleRule))
	if len(problems) != 1 || !strings.Contains(problems[0].Said, "use each other") || !strings.Contains(problems[0].Said, "load each other as they load") || !strings.Contains(problems[0].Suggest, "no circle is left") {
		t.Fatalf("the circle was told:\n%s", said(problems))
	}
	explained := facts.Explain(problems[0])
	if !strings.Contains(explained, "src/nav/nav.ts:1 imports src/routes/routes.ts (the cheapest to break)") {
		t.Fatalf("the explanation names no import of the circle:\n%s", explained)
	}
}

func TestACircleThroughTypesOrALaterLoadIsACircleThatLoadsNothing(t *testing.T) {
	host, folder := project(t, map[string]string{
		"src/routes/routes.ts":      "import { View } from '../views/view';\nexport const ROUTES = [View];\n",
		"src/views/view.ts":         "import type { Routes } from '../types/routes.types';\nexport const View = (r?: Routes) => r;\n",
		"src/types/routes.types.ts": "import type { ROUTES } from '../routes/routes';\nexport type Routes = typeof ROUTES;\n",
		"src/lazy/one.ts":           "import { two } from './two';\nexport const one = () => two;\n",
		"src/lazy/two.ts":           "export const two = () => import('./one');\n",
		"src/named/a.ts":            "import { type B } from '../named/b';\nexport const a = (b?: B) => b;\n",
		"src/named/b.ts":            "import { a } from './a';\nexport type B = typeof a;\n",
	})
	facts := scan(t, host, folder)
	if len(facts.FileCircles) != 3 {
		t.Fatalf("the circles read %+v", facts.FileCircles)
	}
	for _, circle := range facts.FileCircles {
		if circle.AtLoad != 0 {
			t.Fatalf("a circle through types or a dynamic import loads: %+v", circle)
		}
	}
	problems := facts.problems(reading(FileCircleRule))
	if strings.Contains(said(problems), "as they load") {
		t.Fatalf("a circle that loads nothing was told it loads:\n%s", said(problems))
	}
	explained := facts.Explain(problems[0])
	if !strings.Contains(explained, "(types only, or loaded later)") {
		t.Fatalf("the explanation does not tell the imports of types:\n%s", explained)
	}
}

func TestTheCheapestBreakIsTheImportWhoseRemovalLeavesTheSmallestCircle(t *testing.T) {
	graph := map[string][]string{
		"a": {"b"}, "b": {"c", "a"}, "c": {"a", "d"}, "d": {"c"},
	}
	circles := fileCircles(graph, nil)
	if len(circles) != 1 || len(circles[0].Files) != 4 {
		t.Fatalf("the circles read %+v", circles)
	}
	// Without b->c, a and b still load each other, and so do c and d: two files at most are left in one circle.
	if circles[0].Left != 2 {
		t.Fatalf("the break of %+v", circles[0])
	}
}

func TestAHotspotNoTestImportsSaysSo(t *testing.T) {
	facts := Facts{Files: []File{{Path: "src/busy.ts", Changes: hotspotChanges, Points: hotspotPoints, Untested: true}}}
	problems := facts.problems(reading(HotspotRule))
	if len(problems) != 1 || !strings.Contains(problems[0].Said, "no test imports it") || !strings.HasPrefix(problems[0].Suggest, "Test it first") {
		t.Fatalf("the hotspot was told:\n%s", said(problems))
	}
}

func TestAScriptATestImportsThroughAnotherIsTested(t *testing.T) {
	host, folder := project(t, map[string]string{
		"src/a.ts":          "import { b } from './b';\nexport const a = () => b;\n",
		"src/b.ts":          "export const b = 1;\n",
		"src/c.ts":          "export const c = 2;\n",
		"tests/a.test.ts":   "import { a } from '../src/a';\nexport const seen = a;\n",
		"tool/work.go":      "package tool\n\nfunc Work() {}\n",
		"tool/work_test.go": "package tool\n\nimport \"testing\"\n\nfunc TestWork(t *testing.T) { Work() }\n",
		"other/alone.go":    "package other\n\nfunc Alone() {}\n",
		"go.mod":            "module example.test\n\ngo 1.27\n",
	})
	state := scanStateFor(t, host, folder)
	untested := map[string]bool{}
	files := []File{{Path: "src/a.ts"}, {Path: "src/b.ts"}, {Path: "src/c.ts"}, {Path: "tool/work.go"}, {Path: "other/alone.go"}}
	state.state.markUntested(files, state.tests)
	for _, file := range files {
		untested[file.Path] = file.Untested
	}
	want := map[string]bool{"src/a.ts": false, "src/b.ts": false, "src/c.ts": true, "tool/work.go": false, "other/alone.go": true}
	for name, expected := range want {
		if untested[name] != expected {
			t.Fatalf("%s untested %v, want %v (all: %v)", name, untested[name], expected, untested)
		}
	}
}

// readState is a scan's state once it read the files and the tests, with the tests counted per folder.
type readState struct {
	state *scanState
	tests map[string]int
}

func scanStateFor(t *testing.T, host *hosts.LocalHost, folder string) readState {
	t.Helper()
	read, err := sourceFiles(context.Background(), host, folder)
	if err != nil {
		t.Fatal(err)
	}
	state := newScanState(read, "", Choices{})
	sources := parseAll(context.Background(), host, fileParse{texts: read.files, names: read.order, choices: Choices{}})
	for _, name := range read.order {
		state.read(name, sources[name])
	}
	state.readTests(parseAll(context.Background(), host, fileParse{
		texts: read.testFiles, names: slices.Sorted(maps.Keys(read.testFiles)), choices: Choices{},
	}))
	return readState{state: state, tests: read.tests}
}

func TestAReportAnOlderVersionOfTheAnalysesKeptIsStale(t *testing.T) {
	if !(Kept{}).Stale() {
		t.Fatal("a report kept before the analyses had a version is not stale")
	}
	if Keep(Facts{}, Kept{}, time.Now()).Stale() {
		t.Fatal("a report just read is stale")
	}
}

func TestThePageListsEveryProblemTheAnalysesFindSoBothCountsAgree(t *testing.T) {
	source := "package main\n\n"
	for index := 0; index <= listedFunctions+2; index++ {
		source += deciding("f"+strings.Repeat("x", index), complexPoints+index)
	}
	files := map[string]string{"go.mod": "module example.test\n\ngo 1.27\n", "main.go": source}
	kept := keptOf(t, files, reading(ComplexityRule))
	kept.Accept("complexity:main.go:f", "a table", ByPerson)
	shown := kept.Shown()
	if len(shown) != listedFunctions+3 || kept.More() {
		t.Fatalf("the page lists %d of %d problems (more: %v)", len(shown), listedFunctions+3, kept.More())
	}
	if last := shown[len(shown)-1]; last.ID != "complexity:main.go:f" {
		t.Fatalf("the accepted problem is not listed after the undecided ones: %s", last.ID)
	}
}

func TestAReportReadByOlderAnalysesBringsNothing(t *testing.T) {
	files := map[string]string{"go.mod": "module example.test\n\ngo 1.27\n", "main.go": "package main\n\n" + deciding("f", complexPoints+1)}
	kept := keptOf(t, files, reading(ComplexityRule))
	before := Kept{Choices: kept.Choices}
	if found := kept.NewSince(before); len(found) != 0 {
		t.Fatalf("a newer analysis's problems were told as the change's: %d", len(found))
	}
	text := kept.Text(Scope{Root: "x", Before: before, Had: true})
	if !strings.Contains(text, "The analyses changed since the code was last read") || strings.Contains(text, "new.") {
		t.Fatalf("the report counts a newer analysis's problems as new:\n%s", text)
	}
}
