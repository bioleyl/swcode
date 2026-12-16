package app

import (
	"context"
	"net/http"
	"time"

	"swcode/daemon/gitlogins"
	"swcode/daemon/mcp"
	"swcode/daemon/protocol"
	"swcode/daemon/tools"
)

// serversWait is how long a turn waits for its project's MCP servers still starting: those that come up later are
// the next turn's.
const serversWait = 20 * time.Second

// programsOf is how a project's MCP servers start their programs: on its host.
func (a *App) programsOf(ref protocol.HostRef) mcp.Programs {
	programs, _ := a.hosts.HostOf(ref).(mcp.Programs)
	return programs
}

// loginsOf reads the logins file of a project's host, where its MCP servers' tokens are.
func (a *App) loginsOf(ctx context.Context, ref protocol.HostRef) ([]byte, error) {
	return gitlogins.Read(ctx, a.hosts.HostOf(ref))
}

// serversOf is a project as its MCP servers need it.
func serversOf(project protocol.Project) mcp.Project {
	return mcp.Project{Folder: project.Path, Host: project.Host, ID: project.ID, Servers: project.McpServers, Tokens: project.Tokens}
}

// followServers keeps the MCP servers held as the projects list them: a server added, changed or removed in the app
// is reached or let go at once.
func (a *App) followServers() {
	follow := func(listed []protocol.Project) {
		projects := make([]mcp.Project, 0, len(listed))
		for _, project := range listed {
			projects = append(projects, serversOf(project))
		}
		a.servers.Follow(projects)
	}
	a.Projects.Subscribe(func(message protocol.ServerMessage) {
		if changed, isProjects := message.Value.(protocol.ServerMessageProjects); isProjects {
			follow(changed.Projects)
		}
	})
}

// serverTools is the tools of the MCP servers of a folder's project ready now, as the main agent of a coding session
// has them: the project's servers are reached first when they were not, and waited for a while when they start.
func (a *App) serverTools(ctx context.Context, folder string, host protocol.HostRef) []tools.Tool {
	project, found := a.Projects.Find(folder, host)
	if !found || len(project.McpServers) == 0 {
		return nil
	}
	a.servers.Reach(serversOf(project))
	a.servers.Wait(ctx, project.ID, serversWait)
	offered := []tools.Tool{}
	call := func(ctx context.Context, server, tool string, arguments map[string]any) (string, bool, error) {
		result, err := a.servers.Call(ctx, project.ID, server, tool, arguments)
		return result.Text, result.IsError, err
	}
	for _, each := range a.servers.Tools(project.ID) {
		offered = append(offered, tools.ServerTool(each.Server, tools.ServerToolSpec{
			Name: each.Tool.Name, Description: each.Tool.Description, Schema: each.Tool.InputSchema, Call: call,
		}))
	}
	return offered
}

// warmServers starts the MCP servers of a session's project while its page is shown, so its next turn finds them
// ready.
func (a *App) warmServers(sessionID string) {
	for _, session := range a.Sessions.List() {
		if session.ID != sessionID || session.Kind == protocol.SessionKindChat {
			continue
		}
		if project, found := a.Projects.Find(projectFolderOf(session), session.Host); found && len(project.McpServers) > 0 {
			a.servers.Reach(serversOf(project))
		}
		return
	}
}

// mcpRoutes list a project's MCP servers with where each stands, starting them when they were not, and reach them
// all again.
func (a *App) mcpRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET "+protocol.EndpointMcp, func(response http.ResponseWriter, request *http.Request) {
		project, found := a.Projects.ByID(request.URL.Query().Get(protocol.ProjectParam))
		if !found {
			fail(response, http.StatusNotFound, noProject)
			return
		}
		a.servers.Reach(serversOf(project))
		answer(response, a.servers.Status(project.ID))
	})
	mux.HandleFunc("POST "+protocol.EndpointMcp, func(response http.ResponseWriter, request *http.Request) {
		project, found := a.Projects.ByID(request.URL.Query().Get(protocol.ProjectParam))
		if !found {
			fail(response, http.StatusNotFound, noProject)
			return
		}
		a.servers.Restart(serversOf(project))
		answer(response, a.servers.Status(project.ID))
	})
}
