package app_test

import (
	"encoding/json"
	"fmt"
	"maps"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"swcode/daemon/fakellama"
	"swcode/daemon/protocol"
	"swcode/daemon/sessions"
	. "swcode/daemon/testapp"
)

// fakeServer is an MCP server at an address, of the kind that shakes hands first: its one tool, greet, says hello to
// the name it is given.
func fakeServer(t *testing.T) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		var asked struct {
			ID     *json.RawMessage `json:"id"`
			Method string           `json:"method"`
			Params struct {
				Arguments map[string]any `json:"arguments"`
			} `json:"params"`
		}
		_ = json.NewDecoder(request.Body).Decode(&asked)
		if asked.ID == nil {
			response.WriteHeader(http.StatusAccepted)
			return
		}
		result := map[string]any{}
		switch asked.Method {
		case "initialize":
			result = map[string]any{"capabilities": map[string]any{}, "protocolVersion": "2025-06-18"}
		case "tools/list":
			result = map[string]any{"tools": []any{map[string]any{
				"description": "Says hello to someone.",
				"inputSchema": map[string]any{"properties": map[string]any{"name": map[string]any{"type": "string"}}, "type": "object"},
				"name":        "greet",
			}}}
		case "tools/call":
			result = map[string]any{"content": []any{map[string]any{"text": fmt.Sprint("Hello, ", asked.Params.Arguments["name"], "."), "type": "text"}}}
		}
		response.Header().Set("content-type", "application/json")
		_ = json.NewEncoder(response).Encode(map[string]any{"id": asked.ID, "jsonrpc": "2.0", "result": result})
	}))
	t.Cleanup(server.Close)
	return server
}

// withServers is the test's project with these servers at an address, by name.
func withServers(t *testing.T, test *App, addresses map[string]string) protocol.Project {
	t.Helper()
	project := test.App.Projects.Ensure(test.Workspace, protocol.HostRef{Value: protocol.HostRefLocal{}})
	for _, name := range slices.Sorted(maps.Keys(addresses)) {
		if problem := test.App.Projects.SetMcpServer(project.ID, "", protocol.McpServerConfig{Name: name, URL: addresses[name]}); problem != "" {
			t.Fatal(problem)
		}
	}
	return project
}

func serversOf(t *testing.T, test *App, method string, projectID string) protocol.McpStatus {
	t.Helper()
	_, body := test.Call(method, protocol.EndpointMcp+"?"+protocol.ProjectParam+"="+projectID, nil)
	data, _ := json.Marshal(body)
	var status protocol.McpStatus
	if err := json.Unmarshal(data, &status); err != nil {
		t.Fatal(err)
	}
	return status
}

// untilReady waits for every server of the project to be reached.
func untilReady(t *testing.T, test *App, projectID string) {
	t.Helper()
	test.Until("the MCP servers to be ready", func() bool {
		status := serversOf(t, test, "GET", projectID)
		for _, server := range status.Servers {
			if server.State != protocol.McpServerStateReady {
				return false
			}
		}
		return len(status.Servers) > 0
	})
}

func toolNamesOf(request map[string]any) []string {
	names := []string{}
	listed, _ := request["tools"].([]any)
	for _, each := range listed {
		function, _ := each.(map[string]any)["function"].(map[string]any)
		name, _ := function["name"].(string)
		names = append(names, name)
	}
	return names
}

func TestTheAgentHasTheToolsOfItsProjectsServersAndAsksBeforeItCallsOne(t *testing.T) {
	server := fakeServer(t)
	test := Start(t, Options{Replies: []fakellama.Reply{
		call("mcp_greeter_greet", map[string]any{"name": "Ada"}), call("mcp_greeter_greet", map[string]any{"name": "Grace"}), text("Greeted."),
	}})
	// Nothing reached the server yet: the turn starts it and waits for it.
	withServers(t, test, map[string]string{"greeter": server.URL})

	sessionID := prompt(t, test, "Greet Ada and Grace")
	Expect(t, test.WaitForEvent("permissionRequested", 1), `{"detail":{"kind":"text"}}`)
	answerNext(t, test, sessionID, protocol.PermissionDecisionAllowSession, 1)
	test.UntilIdle(sessionID)

	events := test.Events(sessionID)
	if asked := len(OfKind(events, "permissionRequested")); asked != 1 {
		t.Fatalf("asked %d times: allowing a server for the session covers its next calls", asked)
	}
	Expect(t, OfKind(events, "toolCall")[0], `{"tool":"mcp","summary":"greeter · greet {\"name\":\"Ada\"}"}`)
	finished := Finished(events)
	if len(finished) != 2 || finished[0].Output != "Hello, Ada." || finished[1].Output != "Hello, Grace." || !finished[1].OK {
		t.Fatalf("the calls gave %+v", finished)
	}
	names := toolNamesOf(test.Requests()[0])
	if len(names) == 0 || names[len(names)-1] != "mcp_greeter_greet" {
		t.Fatalf("the model was offered %v", names)
	}
	// The model reads its own call back under the name it called.
	if later := RequestText(map[string]any{"messages": test.Requests()[1]["messages"]}); !strings.Contains(later, `"name":"mcp_greeter_greet"`) || !strings.Contains(later, "Hello, Ada.") {
		t.Fatalf("the conversation sent back: %s", later)
	}
}

func TestAProjectsServersAreListedChangedAndReachedAgain(t *testing.T) {
	server := fakeServer(t)
	test := Start(t, Options{Replies: []fakellama.Reply{}})
	project := withServers(t, test, map[string]string{})
	if status := serversOf(t, test, "GET", project.ID); len(status.Servers) != 0 {
		t.Fatalf("before the project lists a server: %+v", status)
	}
	if status, _ := test.Call("GET", protocol.EndpointMcp+"?"+protocol.ProjectParam+"=nope", nil); status != http.StatusNotFound {
		t.Fatalf("another project's servers: %d", status)
	}

	// A server added while the page shows them is reached at once.
	if problem := test.App.Projects.SetMcpServer(project.ID, "", protocol.McpServerConfig{Name: "greeter", URL: server.URL}); problem != "" {
		t.Fatal(problem)
	}
	untilReady(t, test, project.ID)
	if status := serversOf(t, test, "GET", project.ID); status.Servers[0].Tools != 1 || status.Servers[0].Target != server.URL {
		t.Fatalf("once reached: %+v", status)
	}
	// Renamed, it keeps what the project allowed it; removed, that goes with it.
	test.App.Projects.Allow(project.Path, project.Host, protocol.ProjectAllowed{Servers: []string{"greeter"}})
	if problem := test.App.Projects.SetMcpServer(project.ID, "greeter", protocol.McpServerConfig{Name: "hello", URL: server.URL}); problem != "" {
		t.Fatal(problem)
	}
	untilReady(t, test, project.ID)
	if status := serversOf(t, test, "POST", project.ID); len(status.Servers) != 1 || status.Servers[0].Name != "hello" {
		t.Fatalf("renamed and reached again: %+v", status)
	}
	if renamed, _ := test.App.Projects.ByID(project.ID); !slices.Equal(renamed.Allowed.Servers, []string{"hello"}) {
		t.Fatalf("allowed after the rename: %+v", renamed.Allowed)
	}
	if problem := test.App.Projects.RemoveMcpServer(project.ID, "hello"); problem != "" {
		t.Fatal(problem)
	}
	removed, _ := test.App.Projects.ByID(project.ID)
	if len(removed.McpServers) != 0 || len(removed.Allowed.Servers) != 0 || len(serversOf(t, test, "GET", project.ID).Servers) != 0 {
		t.Fatalf("once removed: %+v", removed)
	}
}

func TestAServerIsRefusedWhenItIsNotOneTheProjectCanKeep(t *testing.T) {
	test := Start(t, Options{Replies: []fakellama.Reply{}})
	project := withServers(t, test, map[string]string{"docs": "https://example.com/mcp"})
	for _, refused := range []struct {
		server   protocol.McpServerConfig
		replaces string
		says     string
	}{
		{server: protocol.McpServerConfig{Name: "docs", URL: "https://example.com/other"}, says: "already has"},
		{server: protocol.McpServerConfig{Name: "both", Command: "npx", URL: "https://example.com"}, says: "not both"},
		{server: protocol.McpServerConfig{Name: "none"}, says: "needs a command or an address"},
		{server: protocol.McpServerConfig{Name: "ftp", URL: "ftp://example.com"}, says: "http"},
		{server: protocol.McpServerConfig{Name: "env", Command: "npx", Env: map[string]string{"1BAD": "x"}}, says: "1BAD"},
		{server: protocol.McpServerConfig{Name: "gone", URL: "https://example.com"}, replaces: "nope", says: "no MCP server named nope"},
	} {
		if problem := test.App.Projects.SetMcpServer(project.ID, refused.replaces, refused.server); !strings.Contains(problem, refused.says) {
			t.Fatalf("%+v: %q", refused.server, problem)
		}
	}
	// What is kept is only the kind it is: a program's headers, an address's arguments, are dropped.
	if problem := test.App.Projects.SetMcpServer(project.ID, "", protocol.McpServerConfig{
		Args: []string{"-y", "server"}, Command: " npx ", Env: map[string]string{" TOKEN ": "x"}, Headers: map[string]string{"a": "b"}, Name: "files",
	}); problem != "" {
		t.Fatal(problem)
	}
	kept, _ := test.App.Projects.ByID(project.ID)
	Expect(t, kept.McpServers[1], `{"name":"files","command":"npx","args":["-y","server"],"env":{"TOKEN":"x"}}`)
	if kept.McpServers[1].Headers != nil {
		t.Fatalf("a program kept headers: %+v", kept.McpServers[1])
	}
}

func TestAChatHasNoServerTools(t *testing.T) {
	server := fakeServer(t)
	test := Start(t, Options{Replies: []fakellama.Reply{text("Hello.")}})
	project := withServers(t, test, map[string]string{"greeter": server.URL})
	untilReady(t, test, project.ID)
	session := test.NewSession(sessions.Request{Kind: protocol.SessionKindChat})
	if problem := test.App.Sessions.SendPrompt(session.ID, "Hi", nil); problem != "" {
		t.Fatal(problem)
	}
	test.UntilIdle(session.ID)
	for _, name := range toolNamesOf(test.Requests()[0]) {
		if strings.HasPrefix(name, "mcp_") {
			t.Fatalf("a chat was offered %s", name)
		}
	}
}
