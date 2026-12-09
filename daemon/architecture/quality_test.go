package architecture

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"swcode/daemon/hosts"
)

// git runs a git command in a test project, with an author of its own and no signature.
func git(t *testing.T, folder string, args ...string) {
	t.Helper()
	gitAs(t, folder, "T", args...)
}

// gitAs runs a git command in a test project as one author.
func gitAs(t *testing.T, folder, author string, args ...string) {
	t.Helper()
	command := exec.Command("git", append([]string{"-C", folder, "-c", "user.email=" + author + "@example.test", "-c", "user.name=" + author, "-c", "commit.gpgsign=false"}, args...)...)
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, output)
	}
}

// commit writes a file and commits it, so the history sees one change.
func commit(t *testing.T, folder, name, text string) {
	t.Helper()
	commitAs(t, folder, "T", name, text)
}

// commitAs writes a file and commits it as one author.
func commitAs(t *testing.T, folder, author, name, text string) {
	t.Helper()
	path := filepath.Join(folder, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	gitAs(t, folder, author, "add", "-A")
	gitAs(t, folder, author, "commit", "-q", "-m", "change")
}

// committedProject is a project in a git repository, its first commit made.
func committedProject(t *testing.T, files map[string]string) (*hosts.LocalHost, string) {
	t.Helper()
	host, folder := project(t, files)
	git(t, folder, "init", "-q", "-b", "main")
	git(t, folder, "add", "-A")
	git(t, folder, "commit", "-q", "-m", "first")
	return host, folder
}

func TestHotspotsAreFilesThatChangeAndDecide(t *testing.T) {
	body := "package work\n\nfunc busy(n int) int {\n"
	for index := 0; index < hotspotPoints+1; index++ {
		body += fmt.Sprintf("\tif n > %d { n++ }\n", index)
	}
	body += "\treturn n\n}\n"
	host, folder := committedProject(t, map[string]string{
		"go.mod":    "module example.test\n\ngo 1.27\n",
		"work/a.go": body,
	})
	for index := 0; index < hotspotChanges-1; index++ {
		commit(t, folder, "work/a.go", fmt.Sprintf("%s\n// change %d\n", body, index))
	}
	facts := scan(t, host, folder)
	problems := facts.problems(reading(HotspotRule))
	if len(problems) != 1 || problems[0].ID != "hotspot:work/a.go" {
		t.Fatalf("problems:\n%s", said(problems))
	}
	if !strings.Contains(problems[0].Said, "changed in 8 commits") {
		t.Fatalf("said %q", problems[0].Said)
	}
}

func TestAFileMovedKeepsTheChangesItHadBefore(t *testing.T) {
	body := "package work\n\nfunc busy(n int) int {\n"
	for index := 0; index < hotspotPoints+1; index++ {
		body += fmt.Sprintf("\tif n > %d { n++ }\n", index)
	}
	body += "\treturn n\n}\n"
	host, folder := committedProject(t, map[string]string{
		"go.mod":    "module example.test\n\ngo 1.27\n",
		"work/a.go": body,
	})
	for index := 0; index < hotspotChanges-2; index++ {
		commit(t, folder, "work/a.go", fmt.Sprintf("%s\n// change %d\n", body, index))
	}
	if err := os.MkdirAll(filepath.Join(folder, "work", "busy"), 0o755); err != nil {
		t.Fatal(err)
	}
	git(t, folder, "mv", "work/a.go", "work/busy/a.go")
	git(t, folder, "commit", "-q", "-m", "move")
	commit(t, folder, "work/busy/a.go", body+"\n// after the move\n")
	problems := scan(t, host, folder).problems(reading(HotspotRule))
	if len(problems) != 1 || problems[0].ID != "hotspot:work/busy/a.go" || !strings.Contains(problems[0].Said, "changed in 9 commits") {
		t.Fatalf("problems:\n%s", said(problems))
	}
}

func TestOneAuthorsChangesConcentrateKnowledge(t *testing.T) {
	host, folder := committedProject(t, map[string]string{
		"go.mod":    "module example.test\n\ngo 1.27\n",
		"work/a.go": "package work\n\nvar _ = 0\n",
	})
	for index := 1; index < knowledgeChanges; index++ {
		commit(t, folder, "work/a.go", fmt.Sprintf("package work\n\nvar _ = %d\n", index))
	}
	if problems := scan(t, host, folder).problems(reading(KnowledgeRule)); len(problems) != 0 {
		t.Fatalf("a file of one author found problems:\n%s", said(problems))
	}
	commitAs(t, folder, "U", "work/a.go", "package work\n\nvar _ = 99\n")
	facts := scan(t, host, folder)
	problems := facts.problems(reading(KnowledgeRule))
	if len(problems) != 1 || problems[0].ID != "knowledge:work/a.go" {
		t.Fatalf("problems:\n%s", said(problems))
	}
	if !strings.Contains(problems[0].Said, "11 commits, 10 of them by one author") {
		t.Fatalf("said %q", problems[0].Said)
	}
}

func TestFunctionsThatHoldTheSameCodeAreClones(t *testing.T) {
	copied := func(name string) string {
		body := "package " + name + "\n\nfunc " + name + "(n int) int {\n\ttotal := n\n"
		for index := 0; index < cloneLines; index++ {
			body += fmt.Sprintf("\tif n > %d { total += n }\n", index)
		}
		return body + "\treturn total\n}\n"
	}
	host, folder := project(t, map[string]string{
		"a/a.go": copied("a"),
		"b/b.go": copied("b"),
	})
	problems := scan(t, host, folder).problems(reading(CloneRule))
	if len(problems) != 1 || problems[0].ID != "clone:a/a.go:a" {
		t.Fatalf("problems:\n%s", said(problems))
	}
	if !strings.Contains(problems[0].Said, "the same") {
		t.Fatalf("said %q", problems[0].Said)
	}
}

func TestAForbiddenDependencyIsAProblem(t *testing.T) {
	host, folder := project(t, map[string]string{
		"go.mod":         "module example.test\n\ngo 1.27\n",
		"domain/main.go": "package domain\n\nimport \"example.test/infra\"\n\nvar _ = infra.One\n",
		"infra/main.go":  "package infra\n\nvar One = 1\n",
	})
	choices := reading(ForbiddenRule)
	choices.Forbidden = []string{"domain -> infra"}
	problems := scan(t, host, folder).problems(choices)
	if len(problems) != 1 || problems[0].ID != "forbidden:domain->infra" {
		t.Fatalf("problems:\n%s", said(problems))
	}
	choices.Forbidden = []string{"dom -> infra"}
	if problems := scan(t, host, folder).problems(choices); len(problems) != 0 {
		t.Fatalf("a prefix that names no folder found problems:\n%s", said(problems))
	}
}

// pathBase is the last part of a folder path, which a Go import names.
func pathBase(folder string) string {
	parts := strings.Split(folder, "/")
	return parts[len(parts)-1]
}

func TestAnAnalysisCountsWhatItFindsWhetherTheProjectReadsItOrNotLeavingOutWhatWasAccepted(t *testing.T) {
	body := "package work\n\nfunc busy(n int) int {\n"
	for index := 0; index < hotspotPoints+1; index++ {
		body += fmt.Sprintf("\tif n > %d { n++ }\n", index)
	}
	body += "\treturn n\n}\n"
	host, folder := committedProject(t, map[string]string{
		"go.mod":    "module example.test\n\ngo 1.27\n",
		"work/a.go": body,
	})
	for index := 0; index < hotspotChanges-1; index++ {
		commit(t, folder, "work/a.go", fmt.Sprintf("%s\n// change %d\n", body, index))
	}
	kept := Kept{Facts: scan(t, host, folder), Decisions: map[string]Decision{}, Choices: reading()}
	if kept.Choices.On(HotspotRule) || kept.Found(HotspotRule) != 1 {
		t.Fatalf("hotspots off found %d", kept.Found(HotspotRule))
	}
	kept.Accept("hotspot:work/a.go", "It is the parser.", ByPerson)
	if found := kept.Found(HotspotRule); found != 0 {
		t.Fatalf("an accepted hotspot still counts: %d", found)
	}
	if found := kept.Found("nothing"); found != 0 {
		t.Fatalf("an unknown analysis found %d", found)
	}
}

func TestEveryThresholdBelongsToAnAnalysis(t *testing.T) {
	for _, limit := range limits {
		if _, known := analyses[limit.Rule]; !known {
			t.Fatalf("%s belongs to %q, which is no analysis", limit.ID, limit.Rule)
		}
	}
}
