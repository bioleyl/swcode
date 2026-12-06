// Command swcode opens the app, runs the daemon, stops it, installs the program, runs it as a service, or updates it.
package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"swcode/daemon/app"
	"swcode/daemon/cli"
	"swcode/daemon/config"
	"swcode/daemon/local"
	"swcode/daemon/serve"
	"swcode/daemon/update"
	"swcode/daemon/version"
)

const (
	failed       = 1
	wslDistroEnv = "WSL_DISTRO_NAME"
	// updateLimit is far more than a download takes, even over a slow line.
	updateLimit = 10 * time.Minute
)

func place(environment map[string]string) local.Place {
	home, _ := os.UserHomeDir()
	return local.Place{Environment: environment, Home: home, Platform: runtime.GOOS, WSLDistro: environment[wslDistroEnv]}
}

// settings is the settings file's, the environment's on top.
func settings(environment map[string]string) config.Config {
	home, _ := os.UserHomeDir()
	cwd, _ := os.Getwd()
	if err := config.ListenAsBefore(environment, home); err != nil {
		fmt.Fprintln(os.Stderr, err)
	}
	loaded, err := config.Load(config.Environment(environment, home), config.Defaults{Cwd: cwd, Home: home})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(failed)
	}
	return loaded
}

// commandLine is the program that runs, as an update replaces it: nothing is replaced when it cannot say where it
// is, or may not write there.
func commandLine() update.Program {
	path, err := os.Executable()
	if err != nil || !writable(filepath.Dir(path)) {
		return update.Program{}
	}
	return update.CommandLine(path)
}

// writable tells whether this process may put a file in a folder: the new program is written beside the old one.
// Not so for a program a package installed (/usr/bin), which the package's own tool updates.
func writable(folder string) bool {
	probe, err := os.CreateTemp(folder, ".swcode-update-*")
	if err != nil {
		return false
	}
	_ = probe.Close()
	return os.Remove(probe.Name()) == nil
}

func runServe(command cli.Command, environment map[string]string) int {
	loaded := settings(environment)
	where := place(environment)
	cwd, _ := os.Getwd()
	options := serve.Options{Cwd: cwd, Environment: environment, Home: where.Home, Mode: command.Mode}
	if command.Mode != cli.ModeTerminal {
		options.LogFile = local.LogFileOf(loaded)
	}
	outcome, err := serve.Run(loaded, options, app.Start(commandLine(), nil))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return failed
	}
	if outcome == serve.Stopped {
		return 0
	}
	// A service manager starts the daemon again on the version or the settings just put in place; without one, a
	// daemon in the background starts the next one.
	if command.Mode == cli.ModeService {
		return failed
	}
	if !local.StartInBackground(where) {
		return failed
	}
	return 0
}

// runUpdate installs the latest release in place of this program, then starts the daemon that runs on it.
func runUpdate(environment map[string]string) int {
	loaded := settings(environment)
	ctx, cancel := context.WithTimeout(context.Background(), updateLimit)
	defer cancel()
	installed, err := update.Apply(ctx, http.DefaultClient, loaded.ReleasesURL, version.Build, commandLine())
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return failed
	}
	if installed == "" {
		fmt.Printf("swcode %s is the latest version.\n", version.Build)
		return 0
	}
	fmt.Printf("Updated swcode to %s.\n", installed)
	return local.RestartAfterUpdate(loaded, place(environment))
}

// commandRun is what a command does, given what the command line parsed and the daemon's environment.
type commandRun func(command cli.Command, environment map[string]string) int

// commands are what each kind of command does.
var commands = map[cli.Kind]commandRun{
	cli.KindHelp:             helpCommand,
	cli.KindVersion:          versionCommand,
	cli.KindInstall:          installCommand,
	cli.KindOpen:             openCommand,
	cli.KindStart:            startCommand,
	cli.KindStop:             stopCommand,
	cli.KindServiceInstall:   serviceInstallCommand,
	cli.KindServiceUninstall: serviceUninstallCommand,
	cli.KindPair:             pairCommand,
	cli.KindRun:              sessionCommand,
	cli.KindUpdate:           updateCommand,
	cli.KindServe:            runServe,
}

func run(command cli.Command) int {
	handler, known := commands[command.Kind]
	if !known {
		return failed
	}
	return handler(command, config.ProcessEnvironment())
}

func helpCommand(command cli.Command, _ map[string]string) int {
	if command.Problem != "" {
		fmt.Fprintln(os.Stderr, command.Problem+"\n")
	}
	fmt.Println(cli.Usage(version.Build))
	if command.Exit != 0 {
		return command.Exit
	}
	if command.Problem != "" {
		return failed
	}
	return 0
}

func versionCommand(_ cli.Command, _ map[string]string) int {
	fmt.Println(version.Build)
	return 0
}

func installCommand(_ cli.Command, environment map[string]string) int {
	return local.Install(environment, place(environment))
}

func openCommand(_ cli.Command, environment map[string]string) int {
	return local.Open(settings(environment), place(environment))
}

func startCommand(_ cli.Command, environment map[string]string) int {
	return local.Start(settings(environment), place(environment))
}

func stopCommand(_ cli.Command, environment map[string]string) int {
	return local.Stop(settings(environment), place(environment))
}

func serviceInstallCommand(_ cli.Command, environment map[string]string) int {
	return local.ServiceInstall(settings(environment), place(environment))
}

func serviceUninstallCommand(_ cli.Command, environment map[string]string) int {
	return local.ServiceUninstall(settings(environment), place(environment))
}

func pairCommand(command cli.Command, environment map[string]string) int {
	return local.Pair(settings(environment), place(environment), command.PairNumber)
}

func sessionCommand(command cli.Command, environment map[string]string) int {
	return local.RunSession(settings(environment), place(environment), command.Run)
}

func updateCommand(_ cli.Command, environment map[string]string) int {
	return runUpdate(environment)
}

func main() {
	os.Exit(run(cli.Parse(os.Args[1:])))
}
