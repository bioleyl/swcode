package hosts

import (
	"fmt"
	"maps"
	"os"
	"os/exec"
	"slices"
	"strings"
)

// Program is a program started on a host and talked to over its standard streams for as long as it runs: an MCP
// server. Its environment is the host's own with the program's on top, and it runs in a folder there.
type Program struct {
	Cmd *exec.Cmd
	// group is the program and what it starts, on this computer: stopping it ends them all. Nil on another host,
	// where the process here is ssh or wsl.exe and the program ends with its input.
	group *commandGroup
}

// Start starts the program.
func (p *Program) Start() error {
	if err := p.Cmd.Start(); err != nil {
		p.release()
		return err
	}
	if p.group != nil {
		p.group.started(p.Cmd.Process)
	}
	return nil
}

// Stop ends the program and what it started, when closing its input was not enough.
func (p *Program) Stop() {
	if p.Cmd.Process == nil {
		return
	}
	if p.group != nil {
		p.group.stop(p.Cmd.Process)
		return
	}
	_ = p.Cmd.Process.Kill()
}

// Ended lets go of what the program held once it ended by itself.
func (p *Program) Ended() { p.release() }

func (p *Program) release() {
	if p.group != nil {
		p.group.close()
	}
}

// environmentWith is an environment with these variables on top, in the order of their names.
func environmentWith(environment []string, env map[string]string) []string {
	for _, name := range slices.Sorted(maps.Keys(env)) {
		environment = append(environment, name+"="+env[name])
	}
	return environment
}

// Program is a program on this computer, run as it is (no shell between), in its own process group.
func (h *LocalHost) Program(cwd, command string, args []string, env map[string]string) *Program {
	cmd := exec.Command(command, args...)
	cmd.Dir = cwd
	cmd.Env = environmentWith(os.Environ(), env)
	attr, group := ownGroup()
	cmd.SysProcAttr = attr
	return &Program{Cmd: cmd, group: group}
}

// Program is a program on the host, started by its bash in the folder, which then becomes the program: closing its
// input over ssh or wsl.exe is what tells it to end. Every word is quoted, the environment's values too.
func (h *ShellHost) Program(cwd, command string, args []string, env map[string]string) *Program {
	lines := []string{fmt.Sprintf("cd -- %s || exit 1", ShellWord(cwd))}
	for _, name := range slices.Sorted(maps.Keys(env)) {
		lines = append(lines, "export "+ShellWord(name+"="+env[name])+" || exit 1")
	}
	words := []string{ShellWord(command)}
	for _, arg := range args {
		words = append(words, ShellWord(arg))
	}
	lines = append(lines, "exec "+strings.Join(words, " "))
	return &Program{Cmd: h.transport.Command(strings.Join(lines, line))}
}
