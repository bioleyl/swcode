// Package mcp is swcode's client of the Model Context Protocol: it starts the servers a project lists (a program
// started on the project's host and talked to over its standard streams, or an address talked to over HTTP), asks
// each for its tools, and calls them for the agent. Tools only: no resources, no prompts, no sampling.
package mcp

import (
	"swcode/daemon/hosts"
	"swcode/daemon/protocol"
)

// ServerConfig is one server of a project: a program and its arguments, or an address.
type ServerConfig = protocol.McpServerConfig

// Programs starts a server's program on a host: this computer, a WSL distribution, a machine over SSH.
type Programs interface {
	Program(cwd, command string, args []string, env map[string]string) *hosts.Program
}

// Place is where a server's program runs: a host, and the project's folder there.
type Place struct {
	Programs Programs
	Folder   string
}
