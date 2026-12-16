package app

import (
	"context"
	"net/http"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"

	"swcode/daemon/gitlogins"
	"swcode/daemon/hosts"
	"swcode/daemon/protocol"
	"swcode/daemon/setuplinks"
)

const (
	badSetupLink = "Give the link, and the folder the project goes in."
	noSetupHost  = "A project cannot be set up on that computer."
	// setupLimit is how long setting a project up may take, its clone the most of it.
	setupLimit = 40 * time.Minute
	// A setup's MCP server takes the token in this header, where it is named: it is filled when the server is reached.
	authorization = "Authorization"
	bearerOpen    = "Bearer ${"
	bearerClose   = "}"
)

// setupRoutes read a setup link, and set the project it names up in a folder.
func (a *App) setupRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST "+protocol.EndpointSetupLink, func(response http.ResponseWriter, request *http.Request) {
		var asked protocol.SetupReadRequest
		if readBody(response, request, &asked) != nil {
			answer(response, protocol.SetupRead{Value: protocol.SetupReadFailed{Problem: badSetupLink}})
			return
		}
		setup, _, err := a.readSetup(request.Context(), asked.Link)
		if err != nil {
			answer(response, protocol.SetupRead{Value: protocol.SetupReadFailed{Problem: err.Error()}})
			return
		}
		answer(response, protocol.SetupRead{Value: protocol.SetupReadOk{Setup: setup.View}})
	})
	mux.HandleFunc("POST "+protocol.EndpointSetupLinkUse, func(response http.ResponseWriter, request *http.Request) {
		var asked protocol.SetupUseRequest
		if readBody(response, request, &asked) != nil {
			answer(response, protocol.SetupUsed{Value: protocol.SetupUsedFailed{Problem: badSetupLink}})
			return
		}
		// A page left meanwhile does not stop a clone halfway: the project comes to the list once it is there.
		working, done := context.WithTimeout(context.WithoutCancel(request.Context()), setupLimit)
		defer done()
		used, err := a.useSetup(working, asked)
		if err != nil {
			answer(response, protocol.SetupUsed{Value: protocol.SetupUsedFailed{Problem: err.Error()}})
			return
		}
		answer(response, protocol.SetupUsed{Value: used})
	})
}

func (a *App) readSetup(ctx context.Context, text string) (setuplinks.Setup, setuplinks.Link, error) {
	link, err := setuplinks.Parse(text)
	if err != nil {
		return setuplinks.Setup{}, link, err
	}
	setup, err := setuplinks.NewClient(a.http).Read(ctx, link)
	return setup, link, err
}

// useSetup sets a project up: what can go wrong without the token first, so a folder already taken or a server git
// cannot reach does not use the link up. Tried again after a clone that failed, the login is found where git kept it.
func (a *App) useSetup(ctx context.Context, asked protocol.SetupUseRequest) (protocol.SetupUsedOk, error) {
	none := protocol.SetupUsedOk{}
	setup, link, err := a.readSetup(ctx, asked.Link)
	if err != nil {
		return none, err
	}
	host, canRun := a.hosts.HostOf(asked.Host).(setuplinks.Host)
	if !canRun {
		return none, problemError(noSetupHost)
	}
	git := setuplinks.Git{Host: host, Name: hosts.Label(asked.Host)}
	place, err := git.PlaceFor(ctx, asked.Folder, asked.Name, setup.Repository)
	if err != nil {
		return none, err
	}
	client, machine := setuplinks.NewClient(a.http), machineName(asked.Host)
	if err := signIn(ctx, git, client, link, setup, place, machine); err != nil {
		return none, err
	}
	if !place.Cloned {
		if err := git.Clone(ctx, setup.Repository, place); err != nil {
			return none, err
		}
	}
	project, refused := a.Projects.Create(ctx, place.Path, &asked.Host, "")
	if refused != "" {
		return none, problemError(refused)
	}
	if refused := a.connectProject(project, setup); refused != "" {
		return none, problemError(refused)
	}
	if err := client.Done(ctx, link, machine); err != nil {
		a.logger.Warn("the setup link's server was not told the project is set up", "error", err)
	}
	project, _ = a.Projects.ByID(project.ID)
	return protocol.SetupUsedOk{Project: project, Prompt: setup.Prompt, Warning: a.serverWarning(ctx, project, setup)}, nil
}

// signIn has git sign in to the link's server: as it does already, or with the token the link gives once.
func signIn(ctx context.Context, git setuplinks.Git, client setuplinks.Client, link setuplinks.Link, setup setuplinks.Setup, place setuplinks.Place, machine string) error {
	signed, err := git.SignsIn(ctx, place.Parent, setup.Login, setup.Repository)
	if err != nil || signed {
		return err
	}
	token, err := client.Token(ctx, link, machine)
	if err != nil {
		return err
	}
	return git.Keep(ctx, link.Server(), setup.Login, token)
}

// connectProject gives a project the token's name and the MCP server of a setup. A project connected before keeps its
// own names for them.
func (a *App) connectProject(project protocol.Project, setup setuplinks.Setup) string {
	token, kept := tokenFor(project.Tokens, setup.TokenName, setup.View.Server)
	if !kept {
		if refused := a.Projects.SetToken(project.ID, "", protocol.ProjectToken{Address: setup.View.Server, Name: token}); refused != "" {
			return refused
		}
	}
	server := protocol.McpServerConfig{
		Headers: map[string]string{authorization: bearerOpen + token + bearerClose}, Name: setup.MCPName, URL: setup.MCPAddress,
	}
	replaces := ""
	for _, each := range project.McpServers {
		if each.URL == server.URL {
			server.Name, replaces = each.Name, each.Name
			break
		}
		if each.Name == server.Name {
			replaces = each.Name
		}
	}
	return a.Projects.SetMcpServer(project.ID, replaces, server)
}

// tokenFor is the name a project gives a server's token: the one it has for that address (true), else the one asked
// for, numbered when another address took it.
func tokenFor(tokens []protocol.ProjectToken, wanted, server string) (string, bool) {
	for _, each := range tokens {
		if each.Address == gitlogins.Origin(server) {
			return each.Name, true
		}
	}
	name := wanted
	for number := 2; slices.ContainsFunc(tokens, func(each protocol.ProjectToken) bool { return each.Name == name }); number++ {
		name = wanted + "_" + strconv.Itoa(number)
	}
	return name, false
}

// serverWarning reaches the project's MCP servers and says why the setup's does not answer, when it does not.
func (a *App) serverWarning(ctx context.Context, project protocol.Project, setup setuplinks.Setup) string {
	a.servers.Restart(serversOf(project))
	a.servers.Wait(ctx, project.ID, serversWait)
	for _, server := range a.servers.Status(project.ID).Servers {
		if server.Target == setup.MCPAddress && server.State != protocol.McpServerStateReady {
			return strings.TrimSpace("The project is set up, but its MCP server does not answer yet. " + server.Problem)
		}
	}
	return ""
}

// machineName is what a token is named after: this computer, and the host on it or beyond it that keeps the token.
func machineName(ref protocol.HostRef) string {
	computer, _ := os.Hostname()
	name := "swcode · " + computer
	if hosts.IsLocal(ref) {
		return name
	}
	return name + " · " + hosts.Label(ref)
}

// problemError is a refusal in a service's own words, as an error.
type problemError string

func (p problemError) Error() string { return string(p) }
