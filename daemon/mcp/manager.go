package mcp

import (
	"context"
	"fmt"
	"maps"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"

	"swcode/daemon/protocol"
)

const (
	// connectLimit is how long a server has to start and list its tools: npx may fetch its package first.
	connectLimit = 90 * time.Second
	// retryAfter is how long a server that failed is left alone before what needs it tries it again.
	retryAfter = 30 * time.Second
	unknown    = "There is no MCP server named %s in this project."
	notReady   = "The MCP server %s is not ready: %s"
	starting   = "it is still starting"
)

// server is one server of a project as the manager holds it: reached or not, with its tools or why it has none.
type server struct {
	config   ServerConfig
	client   *Client
	tools    []Tool
	problem  string
	failedAt time.Time
	ready    bool
	// reached is closed once the server is ready or failed.
	reached chan struct{}
}

// ServerTool is a tool of a server, with the name the person gave that server.
type ServerTool struct {
	Server string
	Tool   Tool
}

// Project is a project as its servers need it: where their programs run, the servers it lists, and the tokens their
// headers and environment may name.
type Project struct {
	ID      string
	Host    protocol.HostRef
	Folder  string
	Servers []ServerConfig
	Tokens  []protocol.ProjectToken
}

// held is a project whose servers are reached, and the tokens they were reached with.
type held struct {
	servers map[string]*server
	tokens  []protocol.ProjectToken
}

// Manager keeps the servers of the projects that needed them reached: a project's servers start the first time
// something needs them (a turn, a page that shows one of its sessions or its servers), each by itself, so one that
// is slow or broken holds nothing back, and they follow the project's list from then on. A turn takes the tools of
// those ready then.
type Manager struct {
	http       *http.Client
	version    string
	programsOf func(protocol.HostRef) Programs
	logins     Logins
	mu         sync.Mutex
	projects   map[string]*held
}

// NewManager is a manager whose servers' programs start on the hosts programsOf gives, and whose servers' tokens are
// read with logins.
func NewManager(httpClient *http.Client, version string, programsOf func(protocol.HostRef) Programs, logins Logins) *Manager {
	return &Manager{http: httpClient, logins: logins, programsOf: programsOf, projects: map[string]*held{}, version: version}
}

// Reach holds a project's servers as it lists them now: those new or changed are reached, those it no longer lists
// are let go, and one that failed a while ago is tried again.
func (m *Manager) Reach(project Project) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.hold(project, true)
}

// Restart lets every server of the project go and reaches them all again.
func (m *Manager) Restart(project Project) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if known, found := m.projects[project.ID]; found {
		release(known)
		delete(m.projects, project.ID)
	}
	m.hold(project, true)
}

// Follow keeps the servers held as the projects list them now, so a change made in the app reaches them at once: a
// project none of whose servers were needed yet is left alone, and one no longer there lets its servers go.
func (m *Manager) Follow(projects []Project) {
	m.mu.Lock()
	defer m.mu.Unlock()
	listed := map[string]bool{}
	for _, project := range projects {
		listed[project.ID] = true
		if _, found := m.projects[project.ID]; found {
			m.hold(project, false)
		}
	}
	for id, known := range m.projects {
		if !listed[id] {
			release(known)
			delete(m.projects, id)
		}
	}
}

// hold, under the lock, makes the servers held for a project the ones it lists; retry tries again those that
// failed long enough ago.
func (m *Manager) hold(project Project, retry bool) {
	known := m.projects[project.ID]
	if known == nil {
		known = &held{servers: map[string]*server{}}
		m.projects[project.ID] = known
	}
	configs := map[string]ServerConfig{}
	for _, config := range project.Servers {
		configs[config.Name] = config
	}
	// A token changed is another password, or none, for the servers that name one.
	tokensChanged := !slices.Equal(known.tokens, project.Tokens)
	known.tokens = project.Tokens
	now := time.Now()
	for name, each := range known.servers {
		config, kept := configs[name]
		again := retry && each.problem != "" && now.Sub(each.failedAt) >= retryAfter
		if kept && sameConfig(config, each.config) && !again && !(tokensChanged && namesTokens(config)) {
			delete(configs, name)
			continue
		}
		if each.client != nil {
			go each.client.Close()
		}
		delete(known.servers, name)
	}
	for name, config := range configs {
		started := &server{config: config, reached: make(chan struct{})}
		known.servers[name] = started
		go m.reach(project, known, name, started)
	}
}

// release lets every server of a project go.
func release(known *held) {
	for _, each := range known.servers {
		if each.client != nil {
			go each.client.Close()
		}
	}
	known.servers = map[string]*server{}
}

func sameConfig(a, b ServerConfig) bool {
	return a.Command == b.Command && a.URL == b.URL && slices.Equal(a.Args, b.Args) && maps.Equal(a.Env, b.Env) &&
		maps.Equal(a.Headers, b.Headers)
}

// reach connects one server and lists its tools; what it found, or why not, is kept for the turns and the page.
func (m *Manager) reach(project Project, known *held, name string, started *server) {
	defer close(started.reached)
	ctx, cancel := context.WithTimeout(context.Background(), connectLimit)
	defer cancel()
	where := Place{Folder: project.Folder}
	if started.config.URL == "" && m.programsOf != nil {
		where.Programs = m.programsOf(project.Host)
	}
	client, tools, err := m.connectedWithTokens(ctx, project, started.config, where)
	m.mu.Lock()
	defer m.mu.Unlock()
	// The project's list changed meanwhile, or the project is gone: this server is no longer the one held.
	if m.projects[project.ID] != known || known.servers[name] != started {
		if client != nil {
			go client.Close()
		}
		return
	}
	if err != nil {
		started.problem, started.failedAt = err.Error(), time.Now()
		return
	}
	started.client, started.tools, started.ready = client, tools, true
}

// connectedWithTokens connects a server once the tokens it names are put in.
func (m *Manager) connectedWithTokens(ctx context.Context, project Project, config ServerConfig, where Place) (*Client, []Tool, error) {
	config, err := filled(ctx, config, project, m.logins)
	if err != nil {
		return nil, nil, err
	}
	return connected(ctx, config, where, m.http, m.version)
}

func connected(ctx context.Context, config ServerConfig, where Place, httpClient *http.Client, version string) (*Client, []Tool, error) {
	client, err := Connect(ctx, config, where, httpClient, version)
	if err != nil {
		return nil, nil, err
	}
	tools, err := client.ListTools(ctx)
	if err != nil {
		client.Close()
		return nil, nil, err
	}
	return client, tools, nil
}

// Wait waits, up to a limit, for the project's servers still being reached: a turn then has the tools of the ones
// that came up in time.
func (m *Manager) Wait(ctx context.Context, projectID string, limit time.Duration) {
	m.mu.Lock()
	pending := []chan struct{}{}
	if known, found := m.projects[projectID]; found {
		for _, each := range known.servers {
			if !each.ready && each.problem == "" {
				pending = append(pending, each.reached)
			}
		}
	}
	m.mu.Unlock()
	timer := time.NewTimer(limit)
	defer timer.Stop()
	for _, reached := range pending {
		select {
		case <-reached:
		case <-timer.C:
			return
		case <-ctx.Done():
			return
		}
	}
}

// sortedServers is a project's servers by name: the same order from one turn to the next, so the prompt
// llm-server cached stays the same.
func (m *Manager) sortedServers(projectID string) ([]string, map[string]*server) {
	known, found := m.projects[projectID]
	if !found {
		return nil, nil
	}
	return slices.Sorted(maps.Keys(known.servers)), known.servers
}

// Tools is the tools of the project's servers ready now, by server then by tool.
func (m *Manager) Tools(projectID string) []ServerTool {
	m.mu.Lock()
	defer m.mu.Unlock()
	found := []ServerTool{}
	names, servers := m.sortedServers(projectID)
	for _, name := range names {
		tools := slices.Clone(servers[name].tools)
		slices.SortFunc(tools, func(a, b Tool) int { return strings.Compare(a.Name, b.Name) })
		for _, tool := range tools {
			found = append(found, ServerTool{Server: name, Tool: tool})
		}
	}
	return found
}

// Call calls a tool of one of the project's servers; an error when the server is not there, not ready, or refused
// the call.
func (m *Manager) Call(ctx context.Context, projectID, name, tool string, arguments map[string]any) (Result, error) {
	m.mu.Lock()
	var wanted *server
	if known, found := m.projects[projectID]; found {
		wanted = known.servers[name]
	}
	var client *Client
	why := starting
	if wanted != nil {
		client = wanted.client
		if wanted.problem != "" {
			why = wanted.problem
		}
	}
	m.mu.Unlock()
	if wanted == nil {
		return Result{}, fmt.Errorf(unknown, name)
	}
	if client == nil {
		return Result{}, fmt.Errorf(notReady, name, why)
	}
	return client.CallTool(ctx, tool, arguments)
}

// Status is the project's servers as its page lists them: each one's kind, where it stands and how many tools it
// has.
func (m *Manager) Status(projectID string) protocol.McpStatus {
	m.mu.Lock()
	defer m.mu.Unlock()
	status := protocol.McpStatus{Servers: []protocol.McpServer{}}
	names, servers := m.sortedServers(projectID)
	for _, name := range names {
		each := servers[name]
		status.Servers = append(status.Servers, protocol.McpServer{
			Name: name, Problem: each.problem, State: stateOf(each), Target: targetOf(each.config), Tools: len(each.tools),
		})
	}
	return status
}

func stateOf(each *server) protocol.McpServerState {
	switch {
	case each.ready:
		return protocol.McpServerStateReady
	case each.problem != "":
		return protocol.McpServerStateFailed
	}
	return protocol.McpServerStateStarting
}

// targetOf is what a server is, in a line: its address, or its command.
func targetOf(config ServerConfig) string {
	if config.URL != "" {
		return config.URL
	}
	return strings.Join(append([]string{config.Command}, config.Args...), " ")
}

// Close lets every server go: the daemon stops.
func (m *Manager) Close() {
	m.mu.Lock()
	clients := []*Client{}
	for _, known := range m.projects {
		for _, each := range known.servers {
			if each.client != nil {
				clients = append(clients, each.client)
			}
		}
	}
	m.projects = map[string]*held{}
	m.mu.Unlock()
	for _, client := range clients {
		client.Close()
	}
}
