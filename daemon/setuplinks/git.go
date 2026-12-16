package setuplinks

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"sync"
	"time"

	"swcode/daemon/gitlogins"
	"swcode/daemon/hosts"
)

const (
	gitProgram = "git"
	// quickLimit is how long git has for a setting or a question to the server, cloneLimit for the repository.
	quickLimit = time.Minute
	cloneLimit = 30 * time.Minute
	// saidMost is the end of what git prints that is kept.
	saidMost = 8 << 10
	// storeHelper is git's helper that keeps logins in ~/.git-credentials.
	storeHelper = "store"
	fatalMark   = "fatal: "
	// What git says when the server was not reached at all, and when it was and refused.
	notReached = "unable to access"
	refusedBy  = "The requested URL returned error"
)

// quietly has git ask nobody for a password, and say what happens in words this package reads.
var quietly = map[string]string{"GCM_INTERACTIVE": "never", "GIT_ASKPASS": "", "GIT_TERMINAL_PROMPT": "0", "LC_ALL": "C"}

// Host is where the project goes: its files, and git there.
type Host interface {
	hosts.Host
	Program(cwd, command string, args []string, env map[string]string) *hosts.Program
}

// Git has a host's git do a setup's part.
type Git struct {
	Host Host
	// Name is the host as people read it.
	Name string
}

// Place is where a project goes: a folder to clone into, or a clone of it that is there already.
type Place struct {
	Parent string
	Path   string
	Cloned bool
}

// PlaceFor is where a repository goes in a folder: in a new folder of this name. A clone of it already there is taken
// as it is, the folder itself when it is one; any other folder of this name is left alone, and refused.
func (g Git) PlaceFor(ctx context.Context, folder, name, repository string) (Place, error) {
	parent, problem := hosts.ChooseFolder(ctx, g.Host, folder, "")
	if problem != "" {
		return Place{}, errors.New(problem)
	}
	if g.isCloneOf(ctx, parent, repository) {
		return Place{Cloned: true, Parent: parent, Path: parent}, nil
	}
	path := g.Host.Paths().Join(parent, name)
	info, err := g.Host.FileInfo(ctx, path)
	if err != nil {
		return Place{}, fmt.Errorf("%s did not answer: %w", g.Name, err)
	}
	if info.Kind == hosts.KindMissing {
		return Place{Parent: parent, Path: path}, nil
	}
	if !g.isCloneOf(ctx, path, repository) {
		return Place{}, fmt.Errorf("%s is there already, and is no clone of this project: choose another name.", path)
	}
	return Place{Cloned: true, Parent: parent, Path: path}, nil
}

// isCloneOf tells whether a folder is a clone with this repository among its remotes.
func (g Git) isCloneOf(ctx context.Context, folder, repository string) bool {
	if info, err := g.Host.FileInfo(ctx, g.Host.Paths().Join(folder, ".git")); err != nil || info.Kind == hosts.KindMissing {
		return false
	}
	remotes, err := g.run(ctx, quickLimit, folder, "", "config", "--local", "--get-regexp", `^remote\..*\.url$`)
	if err != nil {
		return false
	}
	for line := range strings.Lines(remotes) {
		if _, address, found := strings.Cut(strings.TrimSpace(line), " "); found && sameRepository(address, repository) {
			return true
		}
	}
	return false
}

// sameRepository tells whether two addresses are one repository, a login in either left out.
func sameRepository(one, other string) bool {
	return gitlogins.Origin(one) != "" && bare(one) == bare(other)
}

// bare is a repository's address without its login, its .git and its last slash.
func bare(address string) string {
	_, rest, _ := strings.Cut(address, "://")
	host, path, _ := strings.Cut(rest, "/")
	if _, after, signed := strings.Cut(host, "@"); signed {
		host = after
	}
	return strings.ToLower(host) + "/" + strings.TrimSuffix(strings.TrimSuffix(path, "/"), ".git")
}

// SignsIn tells whether git, on the host, reads the repository as this person already. An error says why the host
// cannot reach it at all: no login would help.
func (g Git) SignsIn(ctx context.Context, parent, login, repository string) (bool, error) {
	_, err := g.run(ctx, quickLimit, parent, "", "ls-remote", "--heads", "--", repository)
	if err != nil {
		if said := err.Error(); strings.Contains(said, notReached) && !strings.Contains(said, refusedBy) || errors.Is(err, errNoGit) {
			return false, fmt.Errorf("git on %s cannot reach the project: %w", g.Name, err)
		}
		return false, nil
	}
	kept, err := gitlogins.Read(ctx, g.Host)
	if err != nil {
		return false, nil
	}
	user, found := gitlogins.User(kept, gitlogins.Origin(repository))
	return found && user == login, nil
}

// Keep has git keep a login in the person's ~/.git-credentials, and look there for this server: their own git then
// signs in without swcode. The password goes to git's input, never on a command line.
func (g Git) Keep(ctx context.Context, server, login, password string) error {
	home, err := g.Host.Home(ctx)
	if err != nil {
		return fmt.Errorf("%s did not answer: %w", g.Name, err)
	}
	setting := "credential." + server + ".helper"
	helpers, _ := g.run(ctx, quickLimit, home, "", "config", "--global", "--get-all", setting)
	if !listed(helpers, storeHelper) {
		if _, err := g.run(ctx, quickLimit, home, "", "config", "--global", "--add", setting, storeHelper); err != nil {
			return fmt.Errorf("git could not be told where the login is: %w", err)
		}
	}
	scheme, host, _ := strings.Cut(server, "://")
	entry := fmt.Sprintf("protocol=%s\nhost=%s\nusername=%s\npassword=%s\n\n", scheme, host, login, password)
	file := strings.TrimSuffix(home, "/") + "/" + gitlogins.File
	if _, err := g.run(ctx, quickLimit, home, entry, "credential-store", "--file", file, "store"); err != nil {
		return fmt.Errorf("git could not keep the login: %w", err)
	}
	return nil
}

// listed tells whether one of the lines is this word.
func listed(lines, word string) bool {
	for line := range strings.Lines(lines) {
		if strings.TrimSpace(line) == word {
			return true
		}
	}
	return false
}

// Clone clones the repository into its place.
func (g Git) Clone(ctx context.Context, repository string, place Place) error {
	if _, err := g.run(ctx, cloneLimit, place.Parent, "", "clone", "--", repository, place.Path); err != nil {
		return fmt.Errorf("git could not clone the project: %w", err)
	}
	return nil
}

var errNoGit = errors.New("git did not start: is it installed there?")

// run runs git in a folder of the host and gives what it printed; its own words are the error when it fails.
func (g Git) run(ctx context.Context, limit time.Duration, folder, input string, args ...string) (string, error) {
	limited, cancel := context.WithTimeout(ctx, limit)
	defer cancel()
	program := g.Host.Program(folder, gitProgram, args, quietly)
	said := &ending{}
	printed := &ending{}
	program.Cmd.Stdin, program.Cmd.Stdout, program.Cmd.Stderr = strings.NewReader(input), printed, said
	program.Cmd.WaitDelay = time.Second
	if err := program.Start(); err != nil {
		return "", errNoGit
	}
	ended := make(chan error, 1)
	go func() { ended <- program.Cmd.Wait() }()
	select {
	case err := <-ended:
		program.Ended()
		if err != nil {
			return "", reasonOf(said.String(), err)
		}
		return printed.String(), nil
	case <-limited.Done():
		program.Stop()
		<-ended
		program.Ended()
		return "", errors.New("git took too long.")
	}
}

// reasonOf is why git failed: its fatal line, or the last one it said.
func reasonOf(said string, err error) error {
	last := ""
	for line := range strings.Lines(said) {
		if fatal, isFatal := strings.CutPrefix(strings.TrimSpace(line), fatalMark); isFatal {
			return errors.New(fatal)
		}
		if strings.TrimSpace(line) != "" {
			last = strings.TrimSpace(line)
		}
	}
	if strings.Contains(last, "not found") && strings.Contains(last, gitProgram) {
		return errNoGit
	}
	if last == "" {
		return err
	}
	return errors.New(last)
}

// ending keeps the end of what a program prints.
type ending struct {
	mu   sync.Mutex
	kept []byte
}

var _ io.Writer = (*ending)(nil)

func (e *ending) Write(data []byte) (int, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.kept = append(e.kept, data...)
	if over := len(e.kept) - saidMost; over > 0 {
		e.kept = append([]byte{}, e.kept[over:]...)
	}
	return len(data), nil
}

func (e *ending) String() string {
	e.mu.Lock()
	defer e.mu.Unlock()
	return string(e.kept)
}
