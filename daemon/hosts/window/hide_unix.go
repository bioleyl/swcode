//go:build !windows

package window

import "os/exec"

// Hide does nothing off Windows: only Windows opens a console for a program.
func Hide(*exec.Cmd) {}
