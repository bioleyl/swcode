package architecture

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"swcode/daemon/hosts"
)

// project is a folder with the files it names, and the host that reads it.
func project(t *testing.T, files map[string]string) (*hosts.LocalHost, string) {
	t.Helper()
	folder := t.TempDir()
	for name, text := range files {
		path := filepath.Join(folder, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return hosts.NewLocalHost(hosts.LocalOptions{Home: folder}), folder
}

// scan is what reading the code of a project finds, by the thresholds the project starts with.
func scan(t *testing.T, host *hosts.LocalHost, folder string) Facts {
	t.Helper()
	return scanWith(t, host, folder, Choices{})
}

// scanWith is what reading the code of a project finds, by the choices it is given.
func scanWith(t *testing.T, host *hosts.LocalHost, folder string, choices Choices) Facts {
	t.Helper()
	facts, err := Scan(context.Background(), host, ScanOptions{Workspace: folder, Folder: folder, Choices: choices})
	if err != nil {
		t.Fatal(err)
	}
	return facts
}

// reading is the choices that read the named analyses and none of the others.
func reading(ids ...string) Choices {
	chosen := map[string]bool{}
	for _, rule := range rules {
		chosen[rule.ID] = slices.Contains(ids, rule.ID)
	}
	return Choices{Chosen: chosen}
}

// reaches is what a folder of the facts uses.
func reaches(facts Facts, folder string) []string {
	for _, each := range facts.Folders {
		if each.Path == folder {
			return each.Uses
		}
	}
	return nil
}

// said is the problems one analysis found, as one text, to read them in a failing test.
func said(problems []Problem) string {
	lines := []string{}
	for _, problem := range problems {
		lines = append(lines, problem.Rule+": "+problem.Said+" —— "+problem.Suggest)
	}
	return strings.Join(lines, "\n")
}

func TestAScriptReachesOnlyTheModulesItImportsNotTheStringsItExports(t *testing.T) {
	host, folder := project(t, map[string]string{
		"src/index.ts":         "export const shown = 1;\n",
		"src/lib/number.ts":    "export const decimals = (text: string) => text.split('.')[1] ?? '../view/page';\n",
		"src/shop/reexport.ts": "export { shown } from '../index';\n",
		"src/view/page.ts":     "import type { Rig } from '../types/rig';\n\nexport const load = () => import('../lib/number');\nexport const rig: Rig = {};\n",
		"src/types/rig.ts":     "export interface Rig {}\n",
	})
	facts := scan(t, host, folder)
	if got := reaches(facts, "src/lib"); len(got) > 0 {
		t.Fatalf("src/lib reaches %v, want nothing: its strings are no imports", got)
	}
	if got := reaches(facts, "src/shop"); !slices.Equal(got, []string{"src"}) {
		t.Fatalf("src/shop reaches %v, want src (its re-export)", got)
	}
	if got := reaches(facts, "src/view"); !slices.Equal(got, []string{"src/lib", "src/types"}) {
		t.Fatalf("src/view reaches %v, want src/lib (a dynamic import) and src/types (a type import)", got)
	}
}

func TestAScanReadsTheFoldersAndWhatTheyReachInto(t *testing.T) {
	host, folder := project(t, map[string]string{
		"go.mod":                  "module example.test\n\ngo 1.27\n",
		"main.go":                 "package main\n\nimport (\n\t\"example.test/internal/store\"\n\t\"fmt\"\n)\n\nvar _ = fmt.Sprint\nvar _ = store.Open\n",
		"internal/store/store.go": "package store\n\nimport \"example.test/internal/model\"\n\nvar _ = model.ID(0)\n",
		"internal/model/model.go": "package model\n\ntype ID int\n",
		"web/src/page.ts":         "import { id } from './lib/id';\n\nexport const shown = id;\n",
		"web/src/lib/id.ts":       "export const id = 1;\n",
		"web/src/lib/id.test.ts":  "import { id } from './id';\n\nexport const tested = id;\n",
		"README.md":               "# not a source file\n",
		"node_modules/dep/dep.ts": "import { id } from '../../web/src/lib/id';\n",
	})
	facts := scan(t, host, folder)
	paths := []string{}
	for _, each := range facts.Folders {
		paths = append(paths, each.Path)
	}
	if want := []string{"", "internal/model", "internal/store", "web/src", "web/src/lib"}; !slices.Equal(paths, want) {
		t.Fatalf("the folders are %v", paths)
	}
	if got := reaches(facts, ""); !slices.Equal(got, []string{"internal/store"}) {
		t.Fatalf("the root reaches into %v", got)
	}
	if got := reaches(facts, "internal/store"); !slices.Equal(got, []string{"internal/model"}) {
		t.Fatalf("internal/store reaches into %v", got)
	}
	if got := reaches(facts, "web/src"); !slices.Equal(got, []string{"web/src/lib"}) {
		t.Fatalf("web/src reaches into %v", got)
	}
	if got := reaches(facts, "web/src/lib"); len(got) != 0 {
		t.Fatalf("web/src/lib reaches into %v", got)
	}
	if facts.Read["Go"] != 3 || facts.Read["TypeScript"] != 2 || facts.Skipped != 0 {
		t.Fatalf("read %v, skipped %d", facts.Read, facts.Skipped)
	}
}

// TestAScanCountsWhatEachFolderHolds checks the facts the analyses read beyond the graph: what each folder holds,
// whether it is a way into the project, and how many tests it has.
func TestAScanCountsWhatEachFolderHolds(t *testing.T) {
	host, folder := project(t, map[string]string{
		"go.mod":          "module example.test\n\ngo 1.27\n",
		"main.go":         "package main\n\nvar _ = 0\n",
		"one/one.go":      "package one\n\nvar _ = 0\n",
		"one/one_test.go": "package one\n\nvar _ = 0\n",
		"two/a.go":        "package two\n\nvar _ = 0\n",
		"two/b.go":        "package two\n\nvar _ = 0\n",
	})
	facts := scan(t, host, folder)
	entries := map[string]Folder{}
	for _, each := range facts.Folders {
		entries[each.Path] = each
	}
	if !entries[""].Entry {
		t.Fatal("the root holds main.go and is no way into the project")
	}
	if entries["one"].Tests != 1 || entries["one"].Files != 1 {
		t.Fatalf("one holds %d files and %d tests", entries["one"].Files, entries["one"].Tests)
	}
	if entries["two"].Files != 2 || entries["two"].Tests != 0 {
		t.Fatalf("two holds %d files and %d tests", entries["two"].Files, entries["two"].Tests)
	}
	if entries["two"].Lines < 2 {
		t.Fatalf("two holds %d lines", entries["two"].Lines)
	}
}

func TestATestFileIsNotPartOfTheStructure(t *testing.T) {
	host, folder := project(t, map[string]string{
		"go.mod":          "module example.test\n\ngo 1.27\n",
		"main.go":         "package main\n\nimport \"example.test/one\"\n\nvar _ = one.ID(0)\n",
		"one/one.go":      "package one\n\ntype ID int\n",
		"one/one_test.go": "package one\n\nimport \"example.test/two\"\n\nvar _ = two.ID(0)\n",
		"two/two.go":      "package two\n\ntype ID int\n",
		"page.test.ts":    "import { two } from '../two/two';\n\nexport const tested = two;\n",
	})
	facts := scan(t, host, folder)
	if got := reaches(facts, ""); !slices.Equal(got, []string{"one"}) {
		t.Fatalf("the root reaches into %v", got)
	}
	for _, each := range facts.Folders {
		if each.Path == "two" && len(each.UsedBy) != 0 {
			t.Fatalf("two is reached into by %v: a test file's import counted", each.UsedBy)
		}
	}
}

func TestATestHelperPackageIsNotPartOfTheStructure(t *testing.T) {
	host, folder := project(t, map[string]string{
		"go.mod":           "module example.test\n\ngo 1.27\n",
		"main.go":          "package main\n\nimport \"example.test/core\"\n\nvar _ = core.ID(0)\n",
		"core/core.go":     "package core\n\ntype ID int\n",
		"helper/helper.go": "package helper\n\ntype ID int\n",
		"rig/rig.go": "package rig\n\nimport (\n\t\"testing\"\n\t\"example.test/core\"\n\t\"example.test/helper\"\n)\n\n" +
			"var _ = testing.Short\nvar _ = core.ID(0)\nvar _ = helper.ID(0)\n",
	})
	facts := scan(t, host, folder)
	seen := map[string]bool{}
	for _, each := range facts.Folders {
		seen[each.Path] = true
	}
	if seen["rig"] {
		t.Fatal("the test helper is part of the structure")
	}
	if seen["helper"] {
		t.Fatal("a package only the test helper uses is part of the structure")
	}
	if !seen["core"] {
		t.Fatal("a package the project uses is not part of the structure")
	}
	if got := reaches(facts, ""); !slices.Equal(got, []string{"core"}) {
		t.Fatalf("the root reaches into %v", got)
	}
}

func TestGeneratedCodeIsNotPartOfTheStructure(t *testing.T) {
	host, folder := project(t, map[string]string{
		"go.mod":       "module example.test\n\ngo 1.27\n",
		"main.go":      "package main\n\nvar _ = 0\n",
		"core/core.go": "package core\n\ntype ID int\n",
		"gen/gen.go": "// Code generated by example. DO NOT EDIT.\n\npackage gen\n\n" +
			"import \"example.test/core\"\n\nvar _ = core.ID(0)\n",
	})
	facts := scan(t, host, folder)
	for _, each := range facts.Folders {
		if each.Path == "gen" {
			t.Fatal("a folder of generated code is part of the structure")
		}
	}
	if got := reaches(facts, ""); len(got) != 0 {
		t.Fatalf("the root reaches into %v", got)
	}
}

func TestAScriptTestHelperIsNotPartOfTheStructure(t *testing.T) {
	host, folder := project(t, map[string]string{
		"web/src/lib/id.ts":      "export const id = 1;\n",
		"web/src/page.ts":        "import { id } from './lib/id.js';\n\nexport const shown = id;\n",
		"e2e/support.ts":         "import { rig } from './rig.js';\n\nexport const tested = rig;\n",
		"e2e/rig.ts":             "import type { Rig } from './types/e2e.types.js';\n\nexport const rig: Rig = { id: 1 };\n",
		"e2e/build.ts":           "export const built = 1;\n",
		"e2e/types/e2e.types.ts": "export type Rig = { id: number };\n",
		"e2e/session.test.ts":    "import { tested } from './support.js';\n\nexport const run = tested;\n",
	})
	facts := scan(t, host, folder)
	seen := map[string]bool{}
	for _, each := range facts.Folders {
		seen[each.Path] = true
	}
	if seen["e2e"] || seen["e2e/types"] {
		t.Fatal("the tests' helpers are part of the structure")
	}
	if !seen["web/src/lib"] {
		t.Fatal("a library the project uses is not part of the structure")
	}
}

func TestWhatAPackageGivesAppsIsAWayIn(t *testing.T) {
	host, folder := project(t, map[string]string{
		"package.json":        `{"exports": {".": {"types": "./dist/index.d.ts", "import": "./dist/index.js"}, "./atoms/*": "./dist/atoms/*.js"}}`,
		"src/index.ts":        "export { button } from './atoms/button';\nexport { id } from './lib/id';\n",
		"src/atoms/button.ts": "export const button = 1;\n",
		"src/lib/id.ts":       "export const id = 1;\n",
		"src/unused/old.ts":   "export const old = 1;\n",
	})
	facts := scan(t, host, folder)
	for _, each := range facts.Folders {
		if each.Path == "src" && !each.Entry {
			t.Fatal("src, whose index the package gives apps as dist/index.js, is no way in")
		}
		if each.Path == "src/unused" && each.Entry {
			t.Fatal("a folder the package does not name is a way in")
		}
	}
}

func TestAWayInATestImportsStaysThePackagesOwn(t *testing.T) {
	host, folder := project(t, map[string]string{
		"package.json":           `{"exports": {".": "./dist/index.js"}}`,
		"src/index.ts":           "export { panel } from './organisms/panel';\n",
		"src/organisms/panel.ts": "export const panel = 1;\n",
		"tests/index.test.ts":    "import { panel } from '../src/index';\n\nexport const seen = panel;\n",
	})
	facts := scan(t, host, folder)
	seen := map[string]bool{}
	for _, each := range facts.Folders {
		seen[each.Path] = true
	}
	if !seen["src"] || !seen["src/organisms"] {
		t.Fatalf("the package's way in and what it reaches went with the test that imports it: %v", seen)
	}
}

func TestAGlobImportReachesTheFolderItLoadsFrom(t *testing.T) {
	host, folder := project(t, map[string]string{
		"site/docs/registry.ts":         "export const pages = import.meta.glob('./pages/*.doc.ts', { import: 'doc' });\n",
		"site/docs/pages/button.doc.ts": "export const doc = { name: 'button' };\n",
	})
	facts := scan(t, host, folder)
	if got := reaches(facts, "site/docs"); !slices.Equal(got, []string{"site/docs/pages"}) {
		t.Fatalf("site/docs reaches %v, want site/docs/pages, which its glob loads", got)
	}
}

func TestAGlobGoingDownReachesEveryFolderItLoadsFrom(t *testing.T) {
	host, folder := project(t, map[string]string{
		"site/docs/registry.ts":               "export const pages = import.meta.glob('./pages/**/*.doc.ts', { import: 'doc' });\n",
		"site/docs/pages/forms/button.doc.ts": "export const doc = { name: 'button' };\n",
		"site/docs/pages/layout/stack.doc.ts": "export const doc = { name: 'stack' };\n",
		"site/docs/pages/layout/notes.md.ts":  "export const notes = 1;\n",
		"tests/pages.test.ts":                 "const pages = import.meta.glob('../site/docs/pages/**/*.doc.ts');\nexport default pages;\n",
	})
	facts := scan(t, host, folder)
	want := []string{"site/docs/pages/forms", "site/docs/pages/layout"}
	if got := reaches(facts, "site/docs"); !slices.Equal(got, want) {
		t.Fatalf("site/docs reaches %v, want %v, the folders its glob loads from", got, want)
	}
	for _, each := range facts.Folders {
		if strings.HasPrefix(each.Path, "site/docs/pages/") && !each.Tested {
			t.Fatalf("%s is not tested, although a test loads it through a glob", each.Path)
		}
	}
}

func TestTheFoldersOneGlobLoadsAreNoTwins(t *testing.T) {
	page := "import type { Doc } from '../../types/doc';\nimport { snippet } from '../../lib/snippet';\n\nexport const doc: Doc = { code: snippet };\n"
	host, folder := project(t, map[string]string{
		"site/types/doc.ts":         "export interface Doc { code: string }\n",
		"site/lib/snippet.ts":       "export const snippet = '';\n",
		"site/docs/registry.ts":     "export const pages = import.meta.glob('./**/*.doc.ts');\n",
		"site/docs/forms/a.doc.ts":  page,
		"site/docs/layout/b.doc.ts": page,
	})
	facts := scan(t, host, folder)
	if problems := facts.problems(reading(TwinRule)); len(problems) != 0 {
		t.Fatalf("%d twins:\n%s", len(problems), said(problems))
	}
}

func TestTheFoldersOneGlobLoadsCountOnceInAHub(t *testing.T) {
	files := map[string]string{"site/docs/registry.ts": "export const pages = import.meta.glob('./**/*.doc.ts');\n"}
	for _, group := range []string{"a", "b", "c", "d", "e", "f", "g", "h", "i"} {
		files["site/docs/"+group+"/page.doc.ts"] = "export const doc = 1;\n"
	}
	host, folder := project(t, files)
	if problems := scan(t, host, folder).problems(reading(HubRule)); len(problems) != 0 {
		t.Fatalf("%d hubs:\n%s", len(problems), said(problems))
	}
}

func TestThePartsAPackageGathersAreNoTwins(t *testing.T) {
	part := "import { base } from '../../base/base';\nimport { style } from '../../styles/style';\nimport type { Kind } from '../../types/kind';\n\nexport const kind: Kind = base + style;\n"
	host, folder := project(t, map[string]string{
		"package.json":             `{"main": "./dist/index.js"}`,
		"src/index.ts":             "export * from './parts/forms/field';\nexport * from './parts/menus/menu';\nexport const ready = true;\n",
		"src/base/base.ts":         "export const base = 1;\n",
		"src/styles/style.ts":      "export const style = 1;\n",
		"src/types/kind.ts":        "export type Kind = number;\n",
		"src/parts/forms/field.ts": part,
		"src/parts/menus/menu.ts":  part,
	})
	if problems := scan(t, host, folder).problems(reading(TwinRule)); len(problems) != 0 {
		t.Fatalf("%d twins:\n%s", len(problems), said(problems))
	}
}

func TestATypeTestAndTheTypesOnlyItUsesAreNotPartOfTheStructure(t *testing.T) {
	host, folder := project(t, map[string]string{
		"src/lib/id.ts":          "export const id = 1;\n",
		"src/page.ts":            "import { id } from './lib/id';\n\nexport const shown = id;\n",
		"tests/types/row.ts":     "export interface Row { id: number }\n",
		"tests/table.test-d.tsx": "import type { Row } from './types/row';\n\nexport const row: Row = { id: 1 };\n",
	})
	facts := scan(t, host, folder)
	for _, each := range facts.Folders {
		if each.Path == "tests" || each.Path == "tests/types" {
			t.Fatalf("%s is part of the structure: a type test is a test", each.Path)
		}
	}
}

func TestAProjectsOwnWayInIsNoOrphan(t *testing.T) {
	host, folder := project(t, map[string]string{
		"web/vite.config.ts": "export default {};\n",
		"web/public/sw.js":   "export const worker = 1;\n",
		"scripts/build.mjs":  "export const built = 1;\n",
	})
	facts := scan(t, host, folder)
	problems := facts.problems(reading(OrphanRule))
	if len(problems) != 0 {
		t.Fatalf("%d orphans:\n%s", len(problems), said(problems))
	}
}

func TestATasksFilesAreNoPartOfTheStructure(t *testing.T) {
	host, folder := project(t, map[string]string{
		"tasks/a/task.json":        "{}",
		"tasks/a/files/src/x.ts":   "export const x = 1;\n",
		"tasks/a/files/src/y/z.ts": "export const z = 1;\n",
	})
	facts := scan(t, host, folder)
	for _, each := range facts.Folders {
		if strings.HasPrefix(each.Path, "tasks/") {
			t.Fatalf("%s is a task's files, not the project's structure", each.Path)
		}
	}
}

func TestATestAnywhereCoversItsFolder(t *testing.T) {
	host, folder := project(t, map[string]string{
		"web/src/lib/a.ts":      "export const a = 1;\n",
		"web/src/lib/b.ts":      "export const b = 1;\n",
		"web/src/lib/c.ts":      "export const c = 1;\n",
		"web/tests/lib.test.ts": "import { a } from '../src/lib/a.js';\n\nexport const tested = a;\n",
	})
	facts := scan(t, host, folder)
	entries := map[string]Folder{}
	for _, each := range facts.Folders {
		entries[each.Path] = each
	}
	if !entries["web/src/lib"].Tested {
		t.Fatal("a folder its project's tests import is untested")
	}
	if got := said(facts.problems(reading(UntestedRule))); got != "" {
		t.Fatalf("untested:\n%s", got)
	}
}

func TestNearTwinsShareWhatTheyReachAndWhatReachesThem(t *testing.T) {
	one := Folder{Path: "a", Uses: []string{"p", "q", "r"}, UsedBy: []string{"x", "y"}}
	if !twins(one, Folder{Path: "b", Uses: []string{"p", "q", "r"}, UsedBy: []string{"x", "y"}}, twinShare, twinEdges) {
		t.Fatal("two folders with the same reach are no twins")
	}
	thin := Folder{Path: "d", Uses: []string{"p"}, UsedBy: []string{"x"}}
	if twins(thin, Folder{Path: "e", Uses: []string{"p"}, UsedBy: []string{"x"}}, twinShare, twinEdges) {
		t.Fatal("two leaves with one dependency and one user are twins")
	}
	if twins(one, Folder{Path: "c", Uses: []string{"p", "q", "r"}, UsedBy: []string{"x", "y", "z"}}, twinShare, twinEdges) {
		t.Fatal("folders reached by different folders are twins")
	}
}

func TestALineWithoutCodeIsNoLineOfAFolder(t *testing.T) {
	text := "// a comment\n\nfunc a() {}\n/* a block\n still no code */\nfunc b() {} // after\n"
	if got := codeLines(text); got != 2 {
		t.Fatalf("codeLines = %d, want 2", got)
	}
}

func TestAReexportIsTestedAsWhatItNames(t *testing.T) {
	host, folder := project(t, map[string]string{
		"web/src/lib/foo.ts":       "export * from './group/foo';\n",
		"web/src/lib/group/foo.ts": "export const foo = 1;\n",
		"web/src/page.ts":          "import { foo } from './lib/foo';\n\nexport const shown = foo;\n",
		"web/tests/foo.test.ts":    "import { foo } from '../src/lib/foo';\n\nexport const tested = foo;\n",
	})
	facts := scan(t, host, folder)
	for _, each := range facts.Folders {
		if each.Path == "web/src/lib/group" {
			if !each.Tested {
				t.Fatal("a group a tested re-export names is untested")
			}
			return
		}
	}
	t.Fatal("the group is no folder")
}

func TestAComponentFolderIsTestedByTheBrowser(t *testing.T) {
	host, folder := project(t, map[string]string{
		"web/src/a/one.tsx":   "import { css } from '@jadis/core';\n\nexport const one = css``;\n",
		"web/src/a/two.tsx":   "import { css } from '@jadis/core';\n\nexport const two = css``;\n",
		"web/src/a/three.tsx": "import { css } from '@jadis/core';\n\nexport const three = css``;\n",
	})
	if problems := scan(t, host, folder).problems(reading(UntestedRule)); len(problems) != 0 {
		t.Fatalf("untested:\n%s", said(problems))
	}
}

func TestAFacadeIsNoFolderToTest(t *testing.T) {
	facts := Facts{Folders: []Folder{{Path: "a", Files: 3, Facade: true}}}
	if problems := facts.problems(reading(UntestedRule)); len(problems) != 0 {
		t.Fatalf("untested:\n%s", said(problems))
	}
}

func TestACircleIsAProblemWithWhatCouldBeDone(t *testing.T) {
	host, folder := project(t, map[string]string{
		"go.mod": "module example.test\n\ngo 1.27\n",
		"a/a.go": "package a\n\nimport \"example.test/b\"\n\nvar _ = b.One\n",
		"b/b.go": "package b\n\nimport \"example.test/a\"\n\nvar _ = a.One\n",
		"c/c.go": "package c\n\nimport \"example.test/a\"\n\nvar _ = a.One\n",
	})
	facts := scan(t, host, folder)
	problems := facts.problems(reading(CircleRule))
	if len(problems) != 1 {
		t.Fatalf("%d problems:\n%s", len(problems), said(problems))
	}
	if !strings.Contains(problems[0].Said, "a and b use each other") {
		t.Fatalf("said %q", problems[0].Said)
	}
	if !strings.Contains(problems[0].Suggest, "let a not reach into b") {
		t.Fatalf("the suggestion is %q", problems[0].Suggest)
	}
	if text := Keep(facts, Kept{Choices: reading(CircleRule)}, time.Now()).Text(Scope{Root: folder}); !strings.Contains(text, "a and b use each other") || !strings.Contains(text, "Suggest:") {
		t.Fatalf("the report says:\n%s", text)
	}
}

func TestAProjectCanChangeTheThresholdsItsAnalysesRead(t *testing.T) {
	files := map[string]string{
		"go.mod":       "module example.test\n\ngo 1.27\n",
		"hub/hub.go":   "package hub\n\nimport (\n\t\"example.test/one\"\n\t\"example.test/two\"\n)\n\nvar _ = one.ID\nvar _ = two.ID\n",
		"one/one.go":   "package one\n\ntype ID int\n",
		"two/two.go":   "package two\n\ntype ID int\n",
		"long/long.go": "package long\n\nfunc long(n int) int {\n\ttotal := 0\n\ttotal += n\n\ttotal += n\n\ttotal += n\n\ttotal += n\n\ttotal += n\n\treturn total\n}\n",
	}
	host, folder := project(t, files)
	choices := reading(HubRule, LongRule)
	choices.Thresholds = map[string]float64{hubFanOutLimit: 2, longFunctionLimit: 5}
	facts := scanWith(t, host, folder, choices)
	if len(facts.Functions) != 1 || facts.Functions[0].Name != "long" {
		t.Fatalf("the scan kept %v", facts.Functions)
	}
	problems := facts.problems(choices)
	if len(problems) != 2 || problems[0].ID != "hub:hub" || problems[1].ID != "long:long/long.go:long" {
		t.Fatalf("problems:\n%s", said(problems))
	}
}

func TestAFolderThatReachesIntoTooManyIsAProblem(t *testing.T) {
	imports := strings.Builder{}
	imports.WriteString("package hub\n\nimport (\n")
	files := map[string]string{
		"go.mod":     "module example.test\n\ngo 1.27\n",
		"main.go":    "package main\n\nimport \"example.test/hub\"\n\nvar _ = hub.ID(0)\n",
		"hub/hub.go": "",
	}
	for index := range hubFanOut {
		name := string(rune('a' + index))
		files["part/"+name+"/part.go"] = "package part\n\ntype ID int\n"
		imports.WriteString("\t\"example.test/part/" + name + "\"\n")
	}
	files["hub/hub.go"] = imports.String() + ")\n\nvar _ = 0\n"
	host, folder := project(t, files)
	problems := scan(t, host, folder).problems(reading(HubRule))
	if len(problems) != 1 || !strings.Contains(problems[0].Said, "reaches into 8 folders") {
		t.Fatalf("problems:\n%s", said(problems))
	}
}

func TestAnImportOfADependencyIsLeftOut(t *testing.T) {
	host, folder := project(t, map[string]string{
		"go.mod":     "module example.test\n\ngo 1.27\n",
		"main.go":    "package main\n\nimport (\n\t\"fmt\"\n\t\"example.test/one\"\n)\n\nvar _ = fmt.Sprint\nvar _ = one.ID(0)\n",
		"one/one.go": "package one\n\ntype ID int\n",
		"page.ts":    "import { z } from 'zod';\nimport { one } from './one/one';\n\nexport const shown = z.string().parse(one);\n",
	})
	facts := scan(t, host, folder)
	if got := reaches(facts, ""); !slices.Equal(got, []string{"one"}) {
		t.Fatalf("the root reaches into %v", got)
	}
	if facts.Skipped != 0 {
		t.Fatalf("%d files skipped", facts.Skipped)
	}
}

func TestTheDecisionsThePersonMadeAreKept(t *testing.T) {
	host, folder := project(t, map[string]string{
		"go.mod": "module example.test\n\ngo 1.27\n",
		"a/a.go": "package a\n\nimport \"example.test/b\"\n\nvar _ = b.One\n",
		"b/b.go": "package b\n\nimport \"example.test/a\"\n\nvar _ = a.One\n",
	})
	store := Store{Host: host, Workspace: folder, Folder: t.TempDir()}
	facts := scan(t, host, folder)
	choices := reading(CircleRule)
	circle := facts.problems(choices)[0].ID
	before := Kept{Choices: choices, Decisions: map[string]Decision{circle: Accepted}, Reasons: map[string]string{circle: "not one of ours"}}
	if err := store.Save(context.Background(), Keep(facts, before, time.Now())); err != nil {
		t.Fatal(err)
	}
	kept, found := store.Load(context.Background())
	if !found || kept.Decisions[circle] != Accepted || kept.Reasons[circle] != "not one of ours" {
		t.Fatalf("the project keeps %v and %v", kept.Decisions, kept.Reasons)
	}
	if !kept.Choices.On(CircleRule) || kept.Choices.On(HubRule) {
		t.Fatalf("the project reads %v", kept.Choices.Read())
	}
	// A problem decided on is counted, not listed: the decision was made.
	if text := kept.Text(Scope{Root: folder}); !strings.Contains(text, "0 problems left, by the analyses the project reads; 1 accepted.") || strings.Contains(text, "ID: circle:") {
		t.Fatalf("the report says:\n%s", text)
	}

	// The circle is broken: the decision was of a problem that is no longer there, and is dropped.
	host, folder = project(t, map[string]string{
		"go.mod": "module example.test\n\ngo 1.27\n",
		"a/a.go": "package a\n\nvar _ = 0\n",
		"b/b.go": "package b\n\nvar _ = 0\n",
	})
	facts = scan(t, host, folder)
	if kept := Keep(facts, before, time.Now()); len(kept.Decisions) != 0 {
		t.Fatalf("the decision of a problem that is gone is kept: %v", kept.Decisions)
	}
}

func TestAnOlderDecisionIsReadAsAccepted(t *testing.T) {
	host, folder := project(t, map[string]string{})
	store := Store{Host: host, Workspace: folder, Folder: t.TempDir()}
	if err := store.Save(context.Background(), Kept{Decisions: map[string]Decision{"circle:a+b": "agreed"}}); err != nil {
		t.Fatal(err)
	}
	kept, found := store.Load(context.Background())
	if !found || kept.Decisions["circle:a+b"] != Accepted {
		t.Fatalf("the older decision reads as %v", kept.Decisions)
	}
}

func TestAProblemBeyondTheReportCapIsStillFoundAndKept(t *testing.T) {
	files := map[string]string{"go.mod": "module example.test\n\ngo 1.27\n", "main.go": "package main\n\nvar _ = 0\n"}
	for index := 0; index < listedProblems+5; index++ {
		files[fmt.Sprintf("part/%02d/a.go", index)] = "package part\n\nvar _ = 0\n"
	}
	host, folder := project(t, files)
	choices := reading(OrphanRule)
	facts := scan(t, host, folder)
	listed := map[string]bool{}
	for _, problem := range facts.problems(choices) {
		listed[problem.ID] = true
	}
	unlisted := ""
	for _, each := range facts.Folders {
		if each.Path != "" && !listed["orphan:"+each.Path] {
			unlisted = "orphan:" + each.Path
			break
		}
	}
	if unlisted == "" {
		t.Fatal("the report lists every orphan: the test cannot tell one beyond its cap")
	}
	before := Kept{Choices: choices, Decisions: map[string]Decision{unlisted: Accepted}, Reasons: map[string]string{unlisted: "kept"}}
	kept := Keep(facts, before, time.Now())
	if kept.Decisions[unlisted] != Accepted || kept.Reasons[unlisted] != "kept" {
		t.Fatalf("the decision beyond the cap is dropped: %v and %v", kept.Decisions, kept.Reasons)
	}
	if _, found := kept.FindProblem(unlisted); !found {
		t.Fatalf("the problem %s is not found", unlisted)
	}
}

// TestOnlyTheAnalysesTheProjectReadsAreReported checks the choices: a problem is found only by an analysis the project
// reads, and changing the choices reads the same facts again.
func TestOnlyTheAnalysesTheProjectReadsAreReported(t *testing.T) {
	host, folder := project(t, map[string]string{
		"go.mod":      "module example.test\n\ngo 1.27\n",
		"main.go":     "package main\n\nvar _ = 0\n",
		"lonely/a.go": "package lonely\n\nvar _ = 0\n",
	})
	facts := scan(t, host, folder)
	if problems := facts.problems(reading(CircleRule)); len(problems) != 0 {
		t.Fatalf("circles found %d problems:\n%s", len(problems), said(problems))
	}
	problems := facts.problems(reading(OrphanRule))
	if len(problems) != 1 || problems[0].ID != "orphan:lonely" {
		t.Fatalf("orphans found:\n%s", said(problems))
	}
	if problems := facts.problems(reading(OrphanRule, CircleRule)); len(problems) != 1 {
		t.Fatalf("two analyses found %d problems", len(problems))
	}
}

// TestEveryAnalysisNamedIsOneTheScanHas checks the catalogue and the analyses name the same analyses.
func TestEveryAnalysisNamedIsOneTheScanHas(t *testing.T) {
	named := map[string]bool{}
	for _, rule := range rules {
		if named[rule.ID] {
			t.Fatalf("%s is named twice", rule.ID)
		}
		named[rule.ID] = true
		if _, known := analyses[rule.ID]; !known {
			t.Fatalf("%s is named and has no analysis", rule.ID)
		}
	}
	for id := range analyses {
		if !named[id] {
			t.Fatalf("%s has an analysis and is not named", id)
		}
	}
	for _, id := range startsOn {
		if !named[id] {
			t.Fatalf("%s starts on and is not named", id)
		}
	}
}

func TestABigFolderIsAProblem(t *testing.T) {
	body := strings.Repeat("var _ = 0\n", bigFolderLines)
	host, folder := project(t, map[string]string{
		"go.mod":   "module example.test\n\ngo 1.27\n",
		"main.go":  "package main\n\nvar _ = 0\n",
		"big/a.go": "package big\n\n" + body,
	})
	problems := scan(t, host, folder).problems(reading(SizeRule))
	if len(problems) != 1 || !strings.Contains(problems[0].Said, "a part that is really several") {
		t.Fatalf("problems:\n%s", said(problems))
	}
}

func TestAFolderWithNoTestOfItsOwnIsAProblem(t *testing.T) {
	host, folder := project(t, map[string]string{
		"go.mod":        "module example.test\n\ngo 1.27\n",
		"main.go":       "package main\n\nvar _ = 0\n",
		"one/a.go":      "package one\n\nvar _ = 0\n",
		"one/b.go":      "package one\n\nvar _ = 0\n",
		"one/c.go":      "package one\n\nvar _ = 0\n",
		"two/a.go":      "package two\n\nvar _ = 0\n",
		"two/a_test.go": "package two\n\nvar _ = 0\n",
	})
	problems := scan(t, host, folder).problems(reading(UntestedRule))
	if len(problems) != 1 || problems[0].ID != "untested:one" {
		t.Fatalf("problems:\n%s", said(problems))
	}
}

func TestTwoFilesThatUseEachOtherAreAProblem(t *testing.T) {
	host, folder := project(t, map[string]string{
		"web/a.ts": "import { b } from './b';\n\nexport const a = b;\n",
		"web/b.ts": "import { a } from './a';\n\nexport const b = a;\n",
	})
	facts := scan(t, host, folder)
	if got := reaches(facts, "web"); len(got) != 0 {
		t.Fatalf("the folder reaches into %v: two files of one folder are no edge of the folders", got)
	}
	problems := facts.problems(reading(FileCircleRule))
	if len(problems) != 1 || !strings.Contains(problems[0].Said, "web/a.ts and web/b.ts") {
		t.Fatalf("problems:\n%s", said(problems))
	}
}

func TestAFunctionThatDecidesAlotIsAProblem(t *testing.T) {
	body := strings.Repeat("\tif n > 0 {\n\t\ttotal++\n\t}\n", complexPoints)
	host, folder := project(t, map[string]string{
		"go.mod":  "module example.test\n\ngo 1.27\n",
		"main.go": "package main\n\nfunc many(n int) int {\n\ttotal := 0\n" + body + "\treturn total\n}\n",
	})
	problems := scan(t, host, folder).problems(reading(ComplexityRule))
	if len(problems) != 1 || !strings.Contains(problems[0].Said, "`many` in main.go:3") {
		t.Fatalf("problems:\n%s", said(problems))
	}
}

func TestAnImportAgainstTheDeclaredLayersIsAProblem(t *testing.T) {
	host, folder := project(t, map[string]string{
		"go.mod":   "module example.test\n\ngo 1.27\n",
		"a/a.go":   "package a\n\nimport \"example.test/b\"\n\nvar _ = b.One\n",
		"b/b.go":   "package b\n\ntype ID int\n",
		"b/one.go": "package b\n\nvar One = 1\n",
	})
	facts := scan(t, host, folder)
	choices := reading(LayeringRule)
	choices.Layers = []string{"a", "b"}
	problems := facts.problems(choices)
	if len(problems) != 1 || problems[0].ID != "layering:a+b" {
		t.Fatalf("problems:\n%s", said(problems))
	}
	choices.Layers = []string{"b", "a"}
	if problems := facts.problems(choices); len(problems) != 0 {
		t.Fatalf("the order the code has found %d problems:\n%s", len(problems), said(problems))
	}
}

func TestFoldersThatChangeTogetherAreAProblem(t *testing.T) {
	host, folder := project(t, map[string]string{
		"go.mod":   "module example.test\n\ngo 1.27\n",
		"main.go":  "package main\n\nvar _ = 0\n",
		"one/a.go": "package one\n\nvar _ = 0\n",
		"two/a.go": "package two\n\nvar _ = 0\n",
	})
	git := func(args ...string) {
		t.Helper()
		command := exec.Command("git", append([]string{"-C", folder, "-c", "user.email=t@example.test", "-c", "user.name=T", "-c", "commit.gpgsign=false"}, args...)...)
		if output, err := command.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, output)
		}
	}
	git("init", "-q", "-b", "main")
	for commit := range togetherTimes {
		for _, name := range []string{"one/a.go", "two/a.go"} {
			path := filepath.Join(folder, filepath.FromSlash(name))
			if err := os.WriteFile(path, []byte("// "+string(rune('a'+commit))+"\n"+mustRead(t, path)), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		git("add", "-A")
		git("commit", "-q", "-m", "together")
	}
	problems := scan(t, host, folder).problems(reading(CouplingRule))
	if len(problems) != 1 || problems[0].ID != "coupling:one+two" {
		t.Fatalf("problems:\n%s", said(problems))
	}
}

// mustRead is a file's text, for a test that writes it back changed.
func mustRead(t *testing.T, path string) string {
	t.Helper()
	text, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(text)
}
