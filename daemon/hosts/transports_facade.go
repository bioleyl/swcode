package hosts

import (
	"swcode/daemon/hosts/transports"
	"swcode/daemon/protocol"
)

// ShellTransport is how a host's bash is reached: a script run there, by a program here.
type ShellTransport = transports.ShellTransport

// ShellWord quotes a word for the shell.
func ShellWord(text string) string { return transports.ShellWord(text) }

// TransportOf is how a host's bash is reached.
func TransportOf(ref protocol.HostRef) ShellTransport { return transports.TransportOf(ref) }

// LocalTransport is this computer's bash.
func LocalTransport(name, home string) ShellTransport { return transports.LocalTransport(name, home) }
