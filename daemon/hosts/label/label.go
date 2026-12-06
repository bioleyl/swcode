// Package label names a host as people read it.
package label

import "swcode/daemon/protocol"

type labelOf struct{}

func (labelOf) Local(protocol.HostRefLocal) string { return "This computer" }
func (labelOf) SSH(ref protocol.HostRefSSH) string { return ref.Endpoint }
func (labelOf) WSL(ref protocol.HostRefWSL) string { return "WSL · " + ref.Distro }

// Of is how a host reads for people.
func Of(ref protocol.HostRef) string {
	return protocol.MapHostRef[string](ref, labelOf{})
}
