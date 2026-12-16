package app_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/cgi"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	"swcode/daemon/hosts"
	"swcode/daemon/protocol"
	. "swcode/daemon/testapp"
)

const (
	setupSecret = "lab_s3cr3t-token"
	setupCode   = "/api/connect/0123456789abcdefghij"
)

// lab is a server that gives setup links, with a real git repository and an MCP server behind its token.
type lab struct {
	*httptest.Server
	mu     sync.Mutex
	given  int
	done   []string
	silent bool
}

func runGit(t *testing.T, folder string, args ...string) string {
	t.Helper()
	command := exec.Command("git", args...)
	command.Dir = folder
	said, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v %s", args, err, said)
	}
	return string(said)
}

func startLab(t *testing.T) *lab {
	t.Helper()
	root := t.TempDir()
	work := filepath.Join(root, "work")
	runGit(t, root, "init", "-q", work)
	if err := os.WriteFile(filepath.Join(work, "README.md"), []byte("The shop.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runGit(t, work, "add", ".")
	runGit(t, work, "-c", "user.name=Ada", "-c", "user.email=ada@example.com", "commit", "-qm", "First")
	runGit(t, root, "clone", "-q", "--bare", work, "SHOP.git")
	execPath := strings.TrimSpace(runGit(t, root, "--exec-path"))

	made := &lab{}
	mux := http.NewServeMux()
	mux.HandleFunc("GET "+setupCode, func(response http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(response).Encode(map[string]any{
			"version": 1, "service": "Lab", "project": "The shop", "description": "Sells things.", "folder": "SHOP", "person": "Ada", "login": "ada",
			"git": "/git/SHOP.git", "tokenName": "LAB_TOKEN", "mcp": map[string]string{"name": "lab-shop", "path": "/mcp/SHOP"}, "prompt": "Take a ticket.",
		})
	})
	mux.HandleFunc("POST "+setupCode+"/token", func(response http.ResponseWriter, _ *http.Request) {
		made.mu.Lock()
		defer made.mu.Unlock()
		made.given++
		_ = json.NewEncoder(response).Encode(map[string]string{"secret": setupSecret})
	})
	mux.HandleFunc("POST "+setupCode+"/done", func(response http.ResponseWriter, request *http.Request) {
		said := map[string]string{}
		_ = json.NewDecoder(request.Body).Decode(&said)
		made.mu.Lock()
		defer made.mu.Unlock()
		made.done = append(made.done, said["machine"])
		response.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("/git/", func(response http.ResponseWriter, request *http.Request) {
		if user, password, _ := request.BasicAuth(); user != "ada" || password != setupSecret {
			response.Header().Set("WWW-Authenticate", `Basic realm="Lab"`)
			response.WriteHeader(http.StatusUnauthorized)
			return
		}
		(&cgi.Handler{Env: []string{"GIT_PROJECT_ROOT=" + root, "GIT_HTTP_EXPORT_ALL=1"}, Path: filepath.Join(execPath, "git-http-backend"), Root: "/git"}).ServeHTTP(response, request)
	})
	mux.HandleFunc("/mcp/SHOP", func(response http.ResponseWriter, request *http.Request) {
		if request.Header.Get("Authorization") != "Bearer "+setupSecret || made.silent {
			response.WriteHeader(http.StatusUnauthorized)
			return
		}
		asked := struct {
			ID     any    `json:"id"`
			Method string `json:"method"`
		}{}
		_ = json.NewDecoder(request.Body).Decode(&asked)
		results := map[string]string{
			"initialize": `{"capabilities":{},"protocolVersion":"2025-06-18"}`, "tools/list": `{"tools":[{"name":"next_ticket","inputSchema":{"type":"object"}}]}`,
		}
		if asked.ID == nil {
			response.WriteHeader(http.StatusAccepted)
			return
		}
		id, _ := json.Marshal(asked.ID)
		response.Header().Set("content-type", "application/json")
		_, _ = fmt.Fprintf(response, `{"jsonrpc":"2.0","id":%s,"result":%s}`, id, results[asked.Method])
	})
	made.Server = httptest.NewServer(mux)
	t.Cleanup(made.Close)
	return made
}

// ownGit gives the test a home of its own, for git too: nothing here touches the person's ~/.gitconfig.
func ownGit(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("GIT_CONFIG_GLOBAL", filepath.Join(home, ".gitconfig"))
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	return home
}

func useLink(t *testing.T, test *App, asked map[string]any) protocol.SetupUsedVariant {
	t.Helper()
	var used protocol.SetupUsed
	postJSON(t, test, protocol.EndpointSetupLinkUse, asked, &used)
	return used.Value
}

func postJSON(t *testing.T, test *App, path string, body, into any) {
	t.Helper()
	sent, _ := json.Marshal(body)
	request, _ := http.NewRequest(http.MethodPost, test.Server.URL+path, strings.NewReader(string(sent)))
	request.Header.Set("authorization", protocol.BearerPrefix+Token)
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	if err := json.NewDecoder(response.Body).Decode(into); err != nil {
		t.Fatalf("%s answered %d: %v", path, response.StatusCode, err)
	}
}

func TestASetupLinkClonesTheProjectAndConnectsIt(t *testing.T) {
	home, server := ownGit(t), startLab(t)
	test := Start(t, Options{Home: home})
	link := server.URL + setupCode

	var read protocol.SetupRead
	postJSON(t, test, protocol.EndpointSetupLink, map[string]string{"link": link}, &read)
	shown, ok := read.Value.(protocol.SetupReadOk)
	if !ok || shown.Setup.Project != "The shop" || shown.Setup.Server != server.URL || shown.Setup.Folder != "SHOP" || server.given != 0 {
		t.Fatalf("read: %+v", read.Value)
	}

	asked := map[string]any{"folder": test.Workspace, "host": protocol.LocalHost(), "link": link, "name": "shop"}
	used, ok := useLink(t, test, asked).(protocol.SetupUsedOk)
	if !ok || used.Warning != "" || used.Prompt != "Take a ticket." {
		t.Fatalf("used: %+v", used)
	}
	path := filepath.Join(test.Workspace, "shop")
	if text, err := os.ReadFile(filepath.Join(path, "README.md")); err != nil || string(text) != "The shop.\n" {
		t.Fatalf("not cloned: %q %v", text, err)
	}
	project := used.Project
	if project.Path != path || !project.Untrusted || !slices.Equal(project.Tokens, []protocol.ProjectToken{{Address: server.URL, Name: "LAB_TOKEN"}}) {
		t.Fatalf("project: %+v", project)
	}
	if len(project.McpServers) != 1 || project.McpServers[0].Name != "lab-shop" || project.McpServers[0].URL != server.URL+"/mcp/SHOP" ||
		project.McpServers[0].Headers["Authorization"] != "Bearer ${LAB_TOKEN}" {
		t.Fatalf("servers: %+v", project.McpServers)
	}
	// The token is git's alone: neither the clone nor swcode's own files have it.
	logins, err := os.ReadFile(filepath.Join(home, ".git-credentials"))
	if err != nil || !strings.Contains(string(logins), setupSecret) {
		t.Fatalf("git keeps no login: %q %v", logins, err)
	}
	if info, _ := os.Stat(filepath.Join(home, ".git-credentials")); info.Mode().Perm() != 0o600 {
		t.Fatalf("the logins are open to others: %v", info.Mode())
	}
	for _, file := range []string{filepath.Join(path, ".git", "config"), filepath.Join(test.DataDir, "projects.json")} {
		if text, err := os.ReadFile(file); err != nil || strings.Contains(string(text), setupSecret) {
			t.Fatalf("%s has the token, or is not there: %v", file, err)
		}
	}
	if server.given != 1 || len(server.done) != 1 || !strings.HasPrefix(server.done[0], "swcode · ") {
		t.Fatalf("the server gave %d tokens and heard %v", server.given, server.done)
	}

	// Again, from inside the clone: nothing is cloned, no token is asked for, nothing is there twice.
	asked["folder"] = path
	again, ok := useLink(t, test, asked).(protocol.SetupUsedOk)
	if !ok || again.Project.ID != project.ID || len(again.Project.McpServers) != 1 || len(again.Project.Tokens) != 1 || server.given != 1 {
		t.Fatalf("again: %+v, %d tokens given", again, server.given)
	}
	if helpers := runGit(t, home, "config", "--global", "--get-all", "credential."+server.URL+".helper"); helpers != "store\n" {
		t.Fatalf("git's helpers: %q", helpers)
	}
}

func TestASetupThatCannotGoOnKeepsTheLinksToken(t *testing.T) {
	home, server := ownGit(t), startLab(t)
	test := Start(t, Options{Files: map[string]string{"shop/index.ts": ""}, Home: home})
	asked := map[string]any{"folder": test.Workspace, "host": protocol.LocalHost(), "link": server.URL + setupCode, "name": "shop"}
	if failed, ok := useLink(t, test, asked).(protocol.SetupUsedFailed); !ok || !strings.Contains(failed.Problem, "is there already") {
		t.Fatalf("a folder taken: %+v", failed)
	}
	asked["folder"] = filepath.Join(test.Workspace, "nowhere")
	if failed, ok := useLink(t, test, asked).(protocol.SetupUsedFailed); !ok || !strings.Contains(failed.Problem, "is not a folder") {
		t.Fatalf("no folder: %+v", failed)
	}
	asked["link"] = "http://localhost:1/"
	if failed, ok := useLink(t, test, asked).(protocol.SetupUsedFailed); !ok || !strings.Contains(failed.Problem, "not a setup link") {
		t.Fatalf("no link: %+v", failed)
	}
	if server.given != 0 || len(test.App.Projects.List()) != 0 {
		t.Fatalf("%d tokens given, %d projects", server.given, len(test.App.Projects.List()))
	}
}

// A project whose MCP server is down is set up all the same, and says so.
func TestASetupSaysWhenItsServerDoesNotAnswer(t *testing.T) {
	home, server := ownGit(t), startLab(t)
	server.silent = true
	test := Start(t, Options{Home: home})
	asked := map[string]any{"folder": test.Workspace, "host": protocol.LocalHost(), "link": server.URL + setupCode, "name": "shop"}
	used, ok := useLink(t, test, asked).(protocol.SetupUsedOk)
	if !ok || !strings.Contains(used.Warning, "does not answer yet") {
		t.Fatalf("used: %+v", used)
	}
}

// On another host, git is that host's: the login and the clone are there. A name or a token taken by another server
// is kept for it.
func TestASetupLinkWorksOnAnotherHostBesideWhatTheProjectHas(t *testing.T) {
	home, server := ownGit(t), startLab(t)
	remote := hosts.NewShellHost(hosts.LocalTransport("build-box", home))
	test := Start(t, Options{ConnectHost: func(protocol.HostRef) hosts.Host { return remote }})
	host := protocol.HostRef{Value: protocol.HostRefSSH{Endpoint: "build-box"}}
	asked := map[string]any{"folder": "~", "host": host, "link": server.URL + setupCode, "name": "shop"}
	used, ok := useLink(t, test, asked).(protocol.SetupUsedOk)
	if !ok || used.Project.Path != filepath.Join(home, "shop") || !hosts.SameHost(used.Project.Host, host) || used.Warning != "" {
		t.Fatalf("used: %+v", used)
	}
	if !strings.HasSuffix(server.done[0], " · build-box") {
		t.Fatalf("the machine is %v", server.done)
	}

	// The server moved, the project's token and server still name the old address.
	id := used.Project.ID
	if problem := test.App.Projects.SetToken(id, "LAB_TOKEN", protocol.ProjectToken{Address: "https://old.example", Name: "LAB_TOKEN"}); problem != "" {
		t.Fatal(problem)
	}
	if problem := test.App.Projects.SetMcpServer(id, "lab-shop", protocol.McpServerConfig{Name: "mine", URL: server.URL + "/mcp/SHOP"}); problem != "" {
		t.Fatal(problem)
	}
	again, ok := useLink(t, test, asked).(protocol.SetupUsedOk)
	if !ok || len(again.Project.Tokens) != 2 || again.Project.Tokens[1].Name != "LAB_TOKEN_2" {
		t.Fatalf("again: %+v", again)
	}
	if len(again.Project.McpServers) != 1 || again.Project.McpServers[0].Name != "mine" || again.Project.McpServers[0].Headers["Authorization"] != "Bearer ${LAB_TOKEN_2}" {
		t.Fatalf("servers: %+v", again.Project.McpServers)
	}
}
