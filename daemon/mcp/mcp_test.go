package mcp

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"swcode/daemon/hosts"
	"swcode/daemon/protocol"
)

// fakeKind is the variable that makes this test program a server instead: of the kind that shakes hands, or of
// the newer one.
const (
	fakeKind   = "SWCODE_FAKE_MCP"
	handshakes = "handshake"
	newer      = "newer"
)

// TestMain runs the tests, or plays an MCP server over its standard streams when asked to.
func TestMain(m *testing.M) {
	if kind := os.Getenv(fakeKind); kind != "" {
		serveStreams(kind)
		return
	}
	os.Exit(m.Run())
}

// asked is a request as a fake server reads it.
type asked struct {
	ID     *json.RawMessage `json:"id"`
	Method string           `json:"method"`
	Params struct {
		Name      string                     `json:"name"`
		Cursor    string                     `json:"cursor"`
		Arguments map[string]any             `json:"arguments"`
		Meta      map[string]json.RawMessage `json:"_meta"`
	} `json:"params"`
}

func rpcFailure(code int, text string) map[string]any {
	return map[string]any{"error": map[string]any{"code": code, "message": text}}
}

// answerTo is what a fake server answers a request: nil for a notification. It has two tools, listed a page each:
// echo, which says back what it is given, and fail, which says it failed.
func answerTo(request asked, kind string) map[string]any {
	said := func(result map[string]any) map[string]any { return map[string]any{"result": result} }
	if kind == newer && request.Method != methodInitialize && request.Params.Meta[versionMeta] == nil {
		return rpcFailure(-32602, "the request says no revision")
	}
	switch request.Method {
	case methodInitialize:
		if kind == newer {
			return rpcFailure(codeMethodNotFound, "Method not found")
		}
		return said(map[string]any{"capabilities": map[string]any{}, "protocolVersion": "2025-06-18"})
	case methodListTools:
		if request.Params.Cursor == "" {
			return said(map[string]any{"nextCursor": "page-2", "tools": []any{map[string]any{
				"description": "Says back what it is given.", "inputSchema": map[string]any{"type": "object"}, "name": "echo",
			}}})
		}
		return said(map[string]any{"tools": []any{map[string]any{"description": "Fails.", "inputSchema": map[string]any{"type": "object"}, "name": "fail"}}})
	case methodCallTool:
		if request.Params.Name == "fail" {
			return said(map[string]any{"content": []any{map[string]any{"text": "It broke.", "type": "text"}}, "isError": true})
		}
		return said(map[string]any{"content": []any{
			map[string]any{"text": fmt.Sprint("echo: ", request.Params.Arguments["text"]), "type": "text"},
			map[string]any{"data": "AAAA", "mimeType": "image/png", "type": "image"},
		}})
	}
	return nil
}

// serveStreams plays a server over this program's standard streams, a message a line, until its input closes.
func serveStreams(kind string) {
	lines := bufio.NewScanner(os.Stdin)
	for lines.Scan() {
		var request asked
		if json.Unmarshal(lines.Bytes(), &request) != nil || request.ID == nil {
			continue
		}
		answer := answerTo(request, kind)
		answer["id"], answer["jsonrpc"] = request.ID, rpcVersion
		data, _ := json.Marshal(answer)
		fmt.Println(string(data))
	}
}

// program is this test program as a server of that kind.
func program(kind string) ServerConfig {
	return ServerConfig{Command: os.Args[0], Env: map[string]string{fakeKind: kind}}
}

// thisComputer is where a test's programs start: this computer, in a folder of the test's own.
func thisComputer(t *testing.T) Place {
	return Place{Folder: t.TempDir(), Programs: hosts.NewLocalHost(hosts.LocalOptions{})}
}

// useTools lists a server's tools and calls each, as a turn does.
func useTools(t *testing.T, config ServerConfig, where Place) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	client, err := Connect(ctx, config, where, http.DefaultClient, "test")
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	tools, err := client.ListTools(ctx)
	if err != nil || len(tools) != 2 || tools[0].Name != "echo" || tools[1].Name != "fail" || tools[0].InputSchema["type"] != "object" {
		t.Fatalf("tools %+v, error %v", tools, err)
	}
	said, err := client.CallTool(ctx, "echo", map[string]any{"text": "hello"})
	if err != nil || said.IsError || said.Text != "echo: hello\n[image content, which swcode does not pass on]" {
		t.Fatalf("echo: %+v, error %v", said, err)
	}
	if failed, err := client.CallTool(ctx, "fail", nil); err != nil || !failed.IsError || failed.Text != "It broke." {
		t.Fatalf("fail: %+v, error %v", failed, err)
	}
}

func TestAProgramIsReachedOverItsStreamsWhetherItShakesHandsOrNot(t *testing.T) {
	useTools(t, program(handshakes), thisComputer(t))
	useTools(t, program(newer), thisComputer(t))
	if _, err := Connect(context.Background(), ServerConfig{Command: filepath.Join(t.TempDir(), "no-such-program")}, thisComputer(t), http.DefaultClient, "test"); err == nil {
		t.Fatal("a program that is not there was reached")
	}
	if _, err := Connect(context.Background(), ServerConfig{}, thisComputer(t), http.DefaultClient, "test"); err == nil {
		t.Fatal("a server with neither a command nor a url was reached")
	}
}

// A program runs in the project's folder with the server's environment, on this computer as on a WSL distribution
// or an SSH endpoint, which start it through their bash: this computer's bash plays that host.
func TestAProgramRunsInTheProjectsFolderOnItsHost(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the program that says where it runs is a bash script")
	}
	for name, programs := range map[string]Programs{
		"this computer": hosts.NewLocalHost(hosts.LocalOptions{}),
		"another host":  hosts.NewShellHost(hosts.LocalTransport("another host", "")),
	} {
		folder := t.TempDir()
		where := Place{Folder: folder, Programs: programs}
		useTools(t, program(handshakes), where)

		// The program says where it runs and what it was given, then ends: why it ended is the problem.
		said := ServerConfig{Command: "bash", Args: []string{"-c", `echo "in $(pwd) with $GREETING" >&2; exit 3`}, Env: map[string]string{"GREETING": "it's me"}}
		_, err := Connect(context.Background(), said, where, http.DefaultClient, "test")
		if err == nil || !strings.Contains(err.Error(), "in "+folder+" with it's me") {
			t.Fatalf("%s: a program that ended at once: %v", name, err)
		}
	}
}

// address is a server at an address, of that kind: it answers at once, or as a stream of events for a tool's call,
// and one that shakes hands gives a session, which it wants back.
func address(t *testing.T, kind string) *httptest.Server {
	t.Helper()
	const session = "session-1"
	served := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, post *http.Request) {
		var request asked
		if json.NewDecoder(post.Body).Decode(&request) != nil || !strings.Contains(post.Header.Get("accept"), eventStream) {
			http.Error(response, "not a request", http.StatusBadRequest)
			return
		}
		if request.ID == nil {
			response.WriteHeader(http.StatusAccepted)
			return
		}
		if kind == handshakes && request.Method != methodInitialize && post.Header.Get(headerSession) != session {
			http.Error(response, "no session", http.StatusBadRequest)
			return
		}
		if kind == newer && request.Method == methodCallTool && post.Header.Get(headerName) != request.Params.Name {
			http.Error(response, "the call does not name its tool", http.StatusBadRequest)
			return
		}
		answer := answerTo(request, kind)
		answer["id"], answer["jsonrpc"] = request.ID, rpcVersion
		data, _ := json.Marshal(answer)
		if request.Method == methodInitialize && kind == handshakes {
			response.Header().Set(headerSession, session)
		}
		if request.Method != methodCallTool {
			response.Header().Set("content-type", "application/json")
			_, _ = response.Write(data)
			return
		}
		// A call is answered as a stream: a notification of the server's own first, then the answer.
		response.Header().Set("content-type", eventStream)
		fmt.Fprintf(response, "event: message\ndata: {\"jsonrpc\":\"2.0\",\"method\":\"notifications/progress\"}\n\nevent: message\ndata: %s\n\n", data)
	}))
	t.Cleanup(served.Close)
	return served
}

func TestAnAddressIsReachedOverHTTPWhetherItShakesHandsOrNot(t *testing.T) {
	useTools(t, ServerConfig{URL: address(t, handshakes).URL}, Place{})
	useTools(t, ServerConfig{URL: address(t, newer).URL}, Place{})
}

// managed is a manager whose programs start on this computer.
func managed(t *testing.T) *Manager {
	t.Helper()
	local := hosts.NewLocalHost(hosts.LocalOptions{})
	manager := NewManager(http.DefaultClient, "test", func(protocol.HostRef) Programs { return local }, noLogins)
	t.Cleanup(manager.Close)
	return manager
}

// noLogins is a host without ~/.git-credentials.
func noLogins(context.Context, protocol.HostRef) ([]byte, error) {
	return nil, errors.New("no such file")
}

// settled waits until no server of the project is still being reached, and is where they stand.
func settled(t *testing.T, manager *Manager, projectID string) protocol.McpStatus {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	manager.Wait(ctx, projectID, 10*time.Second)
	status := manager.Status(projectID)
	for _, each := range status.Servers {
		if each.State == protocol.McpServerStateStarting {
			t.Fatalf("still starting: %+v", status)
		}
	}
	return status
}

func named(name string, config ServerConfig) ServerConfig {
	config.Name = name
	return config
}

func TestTheManagerReachesAProjectsServersAndSaysWhereEachStands(t *testing.T) {
	manager := managed(t)
	project := Project{ID: "p1", Folder: t.TempDir(), Servers: []ServerConfig{
		named("tools", program(handshakes)), named("broken", ServerConfig{Command: filepath.Join(t.TempDir(), "no-such-program")}),
	}}
	if status := manager.Status(project.ID); len(status.Servers) != 0 || len(manager.Tools(project.ID)) != 0 {
		t.Fatalf("before anything needed them: %+v", status)
	}
	manager.Reach(project)
	status := settled(t, manager, project.ID)
	if len(status.Servers) != 2 || status.Servers[0].Name != "broken" || status.Servers[0].State != protocol.McpServerStateFailed || status.Servers[0].Problem == "" {
		t.Fatalf("the broken one: %+v", status.Servers)
	}
	if ready := status.Servers[1]; ready.Name != "tools" || ready.State != protocol.McpServerStateReady || ready.Tools != 2 {
		t.Fatalf("the ready one: %+v", ready)
	}

	// A turn takes the tools of the servers that are ready, in the same order each time.
	tools := manager.Tools(project.ID)
	if len(tools) != 2 || tools[0].Server != "tools" || tools[0].Tool.Name != "echo" || tools[1].Tool.Name != "fail" {
		t.Fatalf("tools %+v", tools)
	}
	if said, err := manager.Call(context.Background(), project.ID, "tools", "echo", map[string]any{"text": "hi"}); err != nil || !strings.HasPrefix(said.Text, "echo: hi") {
		t.Fatalf("called: %+v, error %v", said, err)
	}
	if _, err := manager.Call(context.Background(), project.ID, "broken", "echo", nil); err == nil || !strings.Contains(err.Error(), "is not ready") {
		t.Fatalf("a call to the broken one: %v", err)
	}
	if _, err := manager.Call(context.Background(), project.ID, "nope", "echo", nil); err == nil {
		t.Fatal("a call to a server that is not there went through")
	}
	// Another project has servers of its own: none of these.
	if _, err := manager.Call(context.Background(), "p2", "tools", "echo", nil); err == nil || len(manager.Tools("p2")) != 0 {
		t.Fatal("another project reached this one's server")
	}

	// The project's list changed in the app: the server it no longer lists is let go, a new one reached.
	manager.Follow([]Project{{ID: project.ID, Folder: project.Folder, Servers: []ServerConfig{named("newer", program(newer))}}})
	if status := settled(t, manager, project.ID); len(status.Servers) != 1 || status.Servers[0].Name != "newer" || status.Servers[0].State != protocol.McpServerStateReady {
		t.Fatalf("after the list changed: %+v", status)
	}
	// A project not needed yet is not started by a change; one that is gone lets its servers go.
	manager.Follow([]Project{{ID: "p2", Servers: []ServerConfig{named("tools", program(handshakes))}}})
	if len(manager.Status(project.ID).Servers) != 0 || len(manager.Status("p2").Servers) != 0 {
		t.Fatalf("after the project went: %+v, %+v", manager.Status(project.ID), manager.Status("p2"))
	}
}

func TestAServerIsReachedAgainWhenAsked(t *testing.T) {
	manager := managed(t)
	flag := filepath.Join(t.TempDir(), "up")
	// The server fails until the flag is there.
	flaky := ServerConfig{Name: "flaky", Command: "bash", Args: []string{"-c", "test -e " + flag + " || { echo not yet >&2; exit 1; }; exec " + os.Args[0]}, Env: map[string]string{fakeKind: handshakes}}
	project := Project{ID: "p1", Folder: t.TempDir(), Servers: []ServerConfig{flaky}}
	manager.Reach(project)
	if status := settled(t, manager, project.ID); status.Servers[0].State != protocol.McpServerStateFailed || !strings.Contains(status.Servers[0].Problem, "not yet") {
		t.Fatalf("before it can start: %+v", status)
	}
	// Reached again at once, a server that failed is not tried before a while.
	if err := os.WriteFile(flag, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	manager.Reach(project)
	if status := settled(t, manager, project.ID); status.Servers[0].State != protocol.McpServerStateFailed {
		t.Fatalf("tried again at once: %+v", status)
	}
	manager.Restart(project)
	if status := settled(t, manager, project.ID); status.Servers[0].State != protocol.McpServerStateReady {
		t.Fatalf("once restarted: %+v", status)
	}
}

// guarded is an address that answers only a request carrying a header.
func guarded(t *testing.T, header, want string) *httptest.Server {
	t.Helper()
	inner, err := url.Parse(address(t, newer).URL)
	if err != nil {
		t.Fatal(err)
	}
	proxy := httputil.NewSingleHostReverseProxy(inner)
	served := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		if request.Header.Get(header) != want {
			response.WriteHeader(http.StatusUnauthorized)
			return
		}
		proxy.ServeHTTP(response, request)
	}))
	t.Cleanup(served.Close)
	return served
}

func TestAServersHeaderNamesATokenWhosePasswordGitKeeps(t *testing.T) {
	logins := func(context.Context, protocol.HostRef) ([]byte, error) {
		return []byte("http://me:other@example.com\nhttp://bioleyl:s3cr%2Ft@localhost:5173\n"), nil
	}
	manager := NewManager(http.DefaultClient, "test", nil, logins)
	t.Cleanup(manager.Close)
	server := ServerConfig{Headers: map[string]string{"Authorization": "Bearer ${AILAB_TOKEN}"}, Name: "ailab", URL: guarded(t, "Authorization", "Bearer s3cr/t").URL}
	other := ServerConfig{Headers: map[string]string{"X-Key": "${OTHER}"}, Name: "other", URL: server.URL}
	project := Project{ID: "p1", Servers: []ServerConfig{server, other}, Tokens: []protocol.ProjectToken{{Address: "http://localhost:4000", Name: "AILAB_TOKEN"}}}

	manager.Reach(project)
	status := settled(t, manager, project.ID)
	if ailab := status.Servers[0]; ailab.State != protocol.McpServerStateFailed || !strings.Contains(ailab.Problem, "keeps none") {
		t.Fatalf("a token git keeps no login for: %+v", ailab)
	}
	if unnamed := status.Servers[1]; unnamed.State != protocol.McpServerStateFailed || !strings.Contains(unnamed.Problem, "X-Key names ${OTHER}") {
		t.Fatalf("a header naming no token of the project: %+v", unnamed)
	}

	// The token's address put right: the server that names it is reached again at once, with its password.
	project.Tokens = []protocol.ProjectToken{{Address: "http://localhost:5173", Name: "AILAB_TOKEN"}}
	manager.Follow([]Project{project})
	status = settled(t, manager, project.ID)
	if ailab := status.Servers[0]; ailab.State != protocol.McpServerStateReady {
		t.Fatalf("the token's password was not sent: %+v", ailab)
	}
	if server.Headers["Authorization"] != "Bearer ${AILAB_TOKEN}" {
		t.Fatal("the project's own config was written over")
	}
}
