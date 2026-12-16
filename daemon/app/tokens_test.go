package app_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"swcode/daemon/fakellama"
	"swcode/daemon/projects"
	"swcode/daemon/protocol"
	. "swcode/daemon/testapp"
)

func TestAProjectsTokensAreKeptByTheAddressGitKeepsTheirLoginFor(t *testing.T) {
	test := Start(t, Options{Replies: []fakellama.Reply{}})
	project := withServers(t, test, map[string]string{})

	if problem := test.App.Projects.SetToken(project.ID, "", protocol.ProjectToken{Address: " HTTP://LocalHost:5173/mcp/CB ", Name: "AILAB_TOKEN"}); problem != "" {
		t.Fatal(problem)
	}
	kept, _ := test.App.Projects.ByID(project.ID)
	if !slices.Equal(kept.Tokens, []protocol.ProjectToken{{Address: "http://localhost:5173", Name: "AILAB_TOKEN"}}) {
		t.Fatalf("kept: %+v", kept.Tokens)
	}
	if origins := projects.Origins(kept); !slices.Equal(origins, []string{"http://localhost:5173"}) {
		t.Fatalf("the logins its commands may use: %v", origins)
	}

	// Renamed, it stays in its place; removed, it is gone.
	if problem := test.App.Projects.SetToken(project.ID, "AILAB_TOKEN", protocol.ProjectToken{Address: "https://git.example.com", Name: "GIT"}); problem != "" {
		t.Fatal(problem)
	}
	renamed, _ := test.App.Projects.ByID(project.ID)
	if !slices.Equal(renamed.Tokens, []protocol.ProjectToken{{Address: "https://git.example.com", Name: "GIT"}}) {
		t.Fatalf("renamed: %+v", renamed.Tokens)
	}
	if problem := test.App.Projects.RemoveToken(project.ID, "GIT"); problem != "" {
		t.Fatal(problem)
	}
	if removed, _ := test.App.Projects.ByID(project.ID); len(removed.Tokens) != 0 {
		t.Fatalf("once removed: %+v", removed.Tokens)
	}
}

func TestATokenIsRefusedWhenItIsNotOneTheProjectCanKeep(t *testing.T) {
	test := Start(t, Options{Replies: []fakellama.Reply{}})
	project := withServers(t, test, map[string]string{})
	if problem := test.App.Projects.SetToken(project.ID, "", protocol.ProjectToken{Address: "http://localhost:5173", Name: "AILAB_TOKEN"}); problem != "" {
		t.Fatal(problem)
	}
	for _, refused := range []struct {
		token    protocol.ProjectToken
		replaces string
		says     string
	}{
		{token: protocol.ProjectToken{Address: "https://example.com", Name: "AILAB_TOKEN"}, says: "already has"},
		{token: protocol.ProjectToken{Address: "ssh://git@example.com", Name: "SSH"}, says: "http"},
		{token: protocol.ProjectToken{Address: "localhost:5173", Name: "BARE"}, says: "http"},
		{token: protocol.ProjectToken{Address: "https://example.com", Name: "GONE"}, replaces: "NOPE", says: "no token named NOPE"},
	} {
		if problem := test.App.Projects.SetToken(project.ID, refused.replaces, refused.token); !strings.Contains(problem, refused.says) {
			t.Fatalf("%+v: %q", refused.token, problem)
		}
	}
	if problem := test.App.Projects.RemoveToken(project.ID, "NOPE"); !strings.Contains(problem, "no token named NOPE") {
		t.Fatalf("removing one it has not: %q", problem)
	}
	for count := 1; count < protocol.MaxProjectTokens; count++ {
		if problem := test.App.Projects.SetToken(project.ID, "", protocol.ProjectToken{Address: "https://example.com", Name: fmt.Sprintf("T%d", count)}); problem != "" {
			t.Fatal(problem)
		}
	}
	if problem := test.App.Projects.SetToken(project.ID, "", protocol.ProjectToken{Address: "https://example.com", Name: "ONE_TOO_MANY"}); !strings.Contains(problem, "at most") {
		t.Fatalf("past the most a project names: %q", problem)
	}
}
