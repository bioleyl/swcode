package projects

import (
	"fmt"
	"maps"
	"net/url"
	"regexp"
	"slices"
	"strings"

	"swcode/daemon/protocol"
)

// Why a project's MCP server is refused.
const (
	unknownServer   = "This project has no MCP server named %s."
	takenServer     = "This project already has an MCP server named %s."
	tooManyServers  = "A project lists at most %d MCP servers."
	commandOrURL    = "An MCP server is a command or an address, not both."
	neitherOne      = "An MCP server needs a command or an address."
	notAnAddress    = "The address must start with http:// or https://."
	badVariableName = "%s is no name for an environment variable: letters, digits and _, not starting with a digit."
	badHeaderName   = "%s is no name for a header."
)

var (
	variableName = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)
	headerName   = regexp.MustCompile("^[!#$%&'*+.^_`|~0-9A-Za-z-]+$")
)

// cleanServer is a server as it is kept: its words trimmed, and the arguments, variables and headers of the kind
// it is not dropped.
func cleanServer(server protocol.McpServerConfig) protocol.McpServerConfig {
	clean := protocol.McpServerConfig{
		Command: strings.TrimSpace(server.Command), Name: strings.TrimSpace(server.Name), URL: strings.TrimSpace(server.URL),
	}
	if clean.Command != "" {
		clean.Args = slices.Clone(server.Args)
		clean.Env = trimmedKeys(server.Env)
		return clean
	}
	clean.Headers = trimmedKeys(server.Headers)
	return clean
}

// trimmedKeys is the entries with their names trimmed, the empty names left out; none when nothing is left.
func trimmedKeys(entries map[string]string) map[string]string {
	kept := map[string]string{}
	for name, value := range entries {
		if trimmed := strings.TrimSpace(name); trimmed != "" {
			kept[trimmed] = value
		}
	}
	if len(kept) == 0 {
		return nil
	}
	return kept
}

// serverProblem is why a server cannot be kept as it is; nothing when it can.
func serverProblem(server protocol.McpServerConfig) string {
	switch {
	case server.Command != "" && server.URL != "":
		return commandOrURL
	case server.Command == "" && server.URL == "":
		return neitherOne
	}
	if server.URL != "" {
		address, err := url.Parse(server.URL)
		if err != nil || (address.Scheme != "http" && address.Scheme != "https") || address.Host == "" {
			return notAnAddress
		}
	}
	for _, name := range slices.Sorted(maps.Keys(server.Env)) {
		if !variableName.MatchString(name) {
			return fmt.Sprintf(badVariableName, name)
		}
	}
	for _, name := range slices.Sorted(maps.Keys(server.Headers)) {
		if !headerName.MatchString(name) {
			return fmt.Sprintf(badHeaderName, name)
		}
	}
	return ""
}

// SetMcpServer adds an MCP server to the project, or changes the one named replaces, its name included. A server
// renamed keeps what the project allowed it.
func (s *Service) SetMcpServer(projectID, replaces string, server protocol.McpServerConfig) string {
	server = cleanServer(server)
	if problem := serverProblem(server); problem != "" {
		return problem
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	index := slices.IndexFunc(s.projects, func(project protocol.Project) bool { return project.ID == projectID })
	if index < 0 {
		return unknownProject
	}
	servers := slices.Clone(s.projects[index].McpServers)
	named := func(name string) int {
		return slices.IndexFunc(servers, func(each protocol.McpServerConfig) bool { return each.Name == name })
	}
	if taken := named(server.Name); taken >= 0 && server.Name != replaces {
		return fmt.Sprintf(takenServer, server.Name)
	}
	projects := append([]protocol.Project{}, s.projects...)
	if replaces == "" {
		if len(servers) >= protocol.MaxMcpServers {
			return fmt.Sprintf(tooManyServers, protocol.MaxMcpServers)
		}
		servers = append(servers, server)
	} else {
		at := named(replaces)
		if at < 0 {
			return fmt.Sprintf(unknownServer, replaces)
		}
		servers[at] = server
		projects[index].Allowed = renamedServer(projects[index].Allowed, replaces, server.Name)
	}
	projects[index].McpServers = servers
	s.change(projects)
	return ""
}

// RemoveMcpServer takes an MCP server out of the project, and what the project allowed it with it.
func (s *Service) RemoveMcpServer(projectID, name string) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	index := slices.IndexFunc(s.projects, func(project protocol.Project) bool { return project.ID == projectID })
	if index < 0 {
		return unknownProject
	}
	servers := slices.Clone(s.projects[index].McpServers)
	at := slices.IndexFunc(servers, func(each protocol.McpServerConfig) bool { return each.Name == name })
	if at < 0 {
		return fmt.Sprintf(unknownServer, name)
	}
	projects := append([]protocol.Project{}, s.projects...)
	projects[index].McpServers = slices.Delete(servers, at, at+1)
	projects[index].Allowed = renamedServer(projects[index].Allowed, name, "")
	s.change(projects)
	return ""
}

// renamedServer is what a project allowed, with a server's rule following its new name, or gone with it when the
// name is empty.
func renamedServer(allowed *protocol.ProjectAllowed, from, to string) *protocol.ProjectAllowed {
	if allowed == nil || from == to || !slices.Contains(allowed.Servers, from) {
		return allowed
	}
	changed := *allowed
	changed.Servers = without(changed.Servers, from)
	if to != "" {
		changed.Servers = merged(changed.Servers, []string{to})
	}
	return &changed
}
