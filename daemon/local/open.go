package local

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"swcode/daemon/access"
	"swcode/daemon/config"
	"swcode/daemon/protocol"
)

const (
	failed  = 1
	logName = "swcode.log"
	// startLimit: the program starts in a second or two, a slow disk gets more.
	startLimit = 30 * time.Second
	// stopLimit: stopping waits for the sessions to close, up to the shutdown deadline.
	stopLimit = 15 * time.Second
)

// LogFileOf is where the daemon in the background or as a service writes its log.
func LogFileOf(settings config.Config) string {
	return filepath.Join(settings.DataDir, logName)
}

// linkOf is the link that opens the app: it carries the access token, which the app then keeps.
func linkOf(settings config.Config) (string, error) {
	token, err := access.AccessToken(settings.DataDir, settings.Token)
	if err != nil {
		return "", err
	}
	address := settings.PublicURL
	if address == "" {
		address = access.LocalURL(settings.Host, settings.Port)
	}
	return address + "/?" + protocol.TokenParam + "=" + token, nil
}

// openApp opens the app: on Windows, in a window of its own (Edge in app mode); elsewhere, or without Edge, in the
// browser.
func openApp(link string, place Place) Result {
	edge := ""
	if place.Platform == "windows" && place.WSLDistro == "" {
		edge = EdgeOf(place.Environment)
	}
	if edge == "" {
		return Run(BrowserCall(link, place))
	}
	if err := StartDetached(AppWindowCall(link, edge, place.Environment, installedAppID(link, place))); err != nil {
		return Result{Output: err.Error()}
	}
	return Result{OK: true}
}

// startDaemon starts the daemon: a service starts it when one is installed, else it runs in the background.
func startDaemon(place Place) bool {
	if ServiceInstalled(place) {
		return StartService(place)
	}
	return StartInBackground(place)
}

// Open opens the app in the browser. The daemon starts in the background first when it does not answer, so opening
// it again only opens the browser, and it keeps running with no browser open.
func Open(settings config.Config, place Place) int {
	control := access.ControlURL(settings.Host, settings.Port)
	running := IsUp(control)
	if !running && !(startDaemon(place) && WaitFor(func() bool { return IsUp(control) }, startLimit)) {
		fmt.Fprintf(os.Stderr, "swcode did not start: its log is %s.\n", LogFileOf(settings))
		return failed
	}
	link, err := linkOf(settings)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return failed
	}
	if running {
		fmt.Println("swcode runs at " + link)
	} else {
		fmt.Println("swcode started at " + link)
	}
	if opened := openApp(link, place); !opened.OK {
		fmt.Fprintf(os.Stderr, "No browser opened (%s): open the link above.\n", opened.Output)
	}
	return 0
}

// Start runs the daemon without a service: swcode start. When swcode is installed as a service, it starts that
// instead, so that one daemon only ever listens.
func Start(settings config.Config, place Place) int {
	control := access.ControlURL(settings.Host, settings.Port)
	if IsUp(control) {
		fmt.Println("swcode is already running.")
		return 0
	}
	if !startDaemon(place) || !WaitFor(func() bool { return IsUp(control) }, startLimit) {
		fmt.Fprintf(os.Stderr, "swcode did not start: its log is %s.\n", LogFileOf(settings))
		return failed
	}
	fmt.Println("swcode started.")
	return 0
}

// RestartAfterUpdate starts the daemon that ran on the version just put in place: the one running is stopped, then
// started again. Nothing runs when none did.
func RestartAfterUpdate(settings config.Config, place Place) int {
	control := access.ControlURL(settings.Host, settings.Port)
	if !IsUp(control) {
		fmt.Println("swcode was not running: start it with swcode start.")
		return 0
	}
	if stopped := Stop(settings, place); stopped != 0 {
		return stopped
	}
	return Start(settings, place)
}

var stopMessages = map[StopAnswer]string{
	StopAsked:      "swcode stopped.",
	StopNotRunning: "swcode is not running.",
	StopOlder:      "This daemon is an older build, which cannot be stopped this way: stop it where it runs.",
	StopRefused:    "The daemon refused: it runs with another access token (SWCODE_TOKEN or another data folder).",
}

// Stop stops the daemon, once its sessions are closed: a service's, else the one in the background.
func Stop(settings config.Config, place Place) int {
	if ServiceInstalled(place) && StopService(place) {
		fmt.Println("swcode stopped.")
		return 0
	}
	token, err := access.AccessToken(settings.DataDir, settings.Token)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return failed
	}
	control := access.ControlURL(settings.Host, settings.Port)
	answer := AskToStop(control, token)
	fmt.Println(stopMessages[answer])
	switch answer {
	case StopNotRunning:
		return 0
	case StopAsked:
		if WaitFor(func() bool { return !IsUp(control) }, stopLimit) {
			return 0
		}
	}
	return failed
}
