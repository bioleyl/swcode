package hosts

import "swcode/daemon/hosts/shells"

// Shell is the program a command line runs with, and how the system prompt names it.
type Shell = shells.Shell

// Bash is the shell commands run with here, unless the host says otherwise.
var Bash = shells.Bash

// WindowsShell is the shell this computer's Windows commands run with.
func WindowsShell(environment map[string]string) Shell { return shells.WindowsShell(environment) }

// CommandEnd is where and how a command a terminal ran ended: an operating system command escape, kept to itself.
func CommandEnd(output []byte, mark string) (int, int, bool) { return shells.CommandEnd(output, mark) }

// AfterEcho is what came after the shell echoed a typed command.
func AfterEcho(output []byte, mark string) []byte { return shells.AfterEcho(output, mark) }

// typedEnd is what a terminal's shell prints after a command typed there ended.
func typedEnd(mark string) string { return shells.TypedEnd(mark) }
