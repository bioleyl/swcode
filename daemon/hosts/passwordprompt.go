package hosts

import "swcode/daemon/hosts/passwords"

// The daemon's password prompt, as the tests read it and the terminals ask it.
const (
	promptNote      = passwords.PromptNote
	noPasswordGiven = passwords.NoPasswordGiven
	maxAsks         = passwords.MaxAsks
	windowsOS       = passwords.WindowsOS
)

// WriteAskpass writes the daemon's password prompt into a folder and is its path.
func WriteAskpass(folder string) string { return passwords.WriteAskpass(folder) }

// PromptOf is the words a command asked a password with, when what it printed ends on them.
func PromptOf(output string) string { return passwords.PromptOf(output) }

// PromptAtEnd is what a command asked a password with when it printed this and stopped.
func PromptAtEnd(output []byte) string { return passwords.PromptAtEnd(output) }

// WithoutNotes is the output with the daemon's own prompt notes left out.
func WithoutNotes(output string) string { return passwords.WithoutNotes(output) }

// withoutNotes is the output with the daemon's own prompt notes left out, as the tools read it.
func withoutNotes(output string) string { return passwords.WithoutNotes(output) }
