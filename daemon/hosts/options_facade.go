package hosts

import (
	"swcode/daemon/hosts/options"
	"swcode/daemon/protocol"
)

// PlatformWindows is how a host on Windows names its system.
const PlatformWindows = options.PlatformWindows

// Named splits a host's name and endpoint, as the settings write one.
func Named(entry string) (name, endpoint string) { return options.Named(entry) }

// SSHConfigHosts is the machines ~/.ssh/config names.
func SSHConfigHosts(home string) []string { return options.SSHConfigHosts(home) }

// Options are the hosts the settings offer.
func Options(platform, home string, endpoints []string) []protocol.HostOption {
	return options.Options(platform, home, endpoints)
}
