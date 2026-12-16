//go:build windows

// swcode's desktop app for Windows, one program: a window of its own, Edge's WebView2, on swcode's server, which
// runs inside it, and an icon in the notification area. Closing the window leaves the app there, the server working
// and telling what needs its person in Windows' notifications; Quit, in the icon's menu, stops it, asking first
// while a session works. With --daemon it is the server alone, which the app shows when it starts after it; the
// window also shows other computers' swcode, paired with it. It runs once: opened again, its window comes forward.
// Opened from anywhere but the programs folder (a download), it installs itself there first; --here runs a copy
// where it is, to try a build. Windows opens it with a swcode:// link too, whose page its window then shows. A newer version installed from the app's Updates takes its place and starts again.
package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"unsafe"

	"github.com/wailsapp/wails/webview2/webviewloader"
	"golang.org/x/sys/windows"

	"swcode/desktop/links"
)

const (
	appName = "swcode"
	// The app's own folders: the window's place and the desktop shortcut's mark where Electron kept them (roaming),
	// WebView2's profile on this computer only.
	dataFolderName    = "swcode"
	webviewFolderName = `swcode\webview`
	instanceMutex     = `Local\swcode-desktop`
	daemonMutex       = `Local\swcode-daemon`
	webviewDownload   = "https://go.microsoft.com/fwlink/p/?LinkId=2124703"
	dataFolderMode    = 0o755
	dataFileMode      = 0o644
	opaque            = 255

	flagMinimized = "--minimized"
	flagDaemon    = "--daemon"
	flagHere      = "--here"
	failedStart   = "swcode did not start.\n\n%s"
)

type appFolders struct {
	data    string
	webview string
}

// launch is how the program was started: the app (installed first when it is not), the app in the notification area
// only (at logon), the daemon alone, or the app where it is, not installed.
type launch int

const (
	launchApp launch = iota
	launchTray
	launchDaemon
	launchHere
)

var launchFlags = map[string]launch{
	flagMinimized: launchTray, flagDaemon: launchDaemon, flagHere: launchHere,
}

// launches is what each launch runs, given the link the program was opened with (none when empty), and how its
// failure is told.
var launches = map[launch]struct {
	run     func(link string) error
	failure string
}{
	launchApp:    {run: runOrInstall, failure: failedStart},
	launchHere:   {run: func(link string) error { return runApp(true, link) }, failure: failedStart},
	launchTray:   {run: func(string) error { return runApp(false, "") }, failure: failedStart},
	launchDaemon: {run: func(string) error { return runDaemon() }, failure: failedStart},
}

// launchOf is how the arguments start the program, and the swcode:// link after the flag, if there is one.
func launchOf(arguments []string) (launch, string) {
	started := launchApp
	if len(arguments) > 0 {
		if found, known := launchFlags[arguments[0]]; known {
			started, arguments = found, arguments[1:]
		}
	}
	if len(arguments) > 0 && links.IsLink(arguments[0]) {
		return started, arguments[0]
	}
	return started, ""
}

func init() {
	// Windows belong to the thread that made them, and so does COM's apartment: the main goroutine keeps its thread.
	runtime.LockOSThread()
}

func main() {
	how, link := launchOf(afterReplaced(os.Args[1:]))
	started := launches[how]
	if err := started.run(link); err != nil {
		showError(fmt.Sprintf(started.failure, err))
		os.Exit(1)
	}
}

// runApp runs the app: its window opened, on the page of a link when there is one, or only its icon, as at logon.
func runApp(opened bool, link string) error {
	if !firstInstance() {
		if opened {
			bringForward(link)
		}
		return nil
	}
	if version, err := webviewloader.GetAvailableCoreWebView2BrowserVersionString(""); err != nil || version == "" {
		return fmt.Errorf("it needs Microsoft Edge WebView2, which Windows 11 has: %s", webviewDownload)
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	folders := appFolders{
		data:    filepath.Join(os.Getenv("APPDATA"), dataFolderName),
		webview: filepath.Join(os.Getenv("LOCALAPPDATA"), webviewFolderName),
	}
	server, err := newDaemon(exe)
	if err != nil {
		return err
	}
	first, err := server.local()
	if err != nil {
		return err
	}
	keepShortcuts(exe, folders)
	keepScheme(exe)
	if err := openWindow(server, first, folders, opened, link); err != nil {
		server.stop(first)
		return err
	}
	messageLoop()
	return nil
}

// instance is held as long as the app runs: a second one finds it taken.
var instance windows.Handle

func firstInstance() bool {
	handle, err := windows.CreateMutex(nil, false, utf16(instanceMutex))
	instance = handle
	return !errors.Is(err, windows.ERROR_ALREADY_EXISTS)
}

// bringForward has the app already running open its window, on the page of a link when there is one, rather than a
// second app: it may bring it to the front, which Windows allows the program the person just started.
func bringForward(link string) {
	hwnd, _, _ := procFindWindowW.Call(uintptr(unsafe.Pointer(utf16(windowClass))), 0)
	if hwnd == 0 {
		return
	}
	process := uint32(0)
	_, _, _ = procGetWindowThreadProcessID.Call(hwnd, uintptr(unsafe.Pointer(&process)))
	_, _, _ = procAllowSetForegroundWindow.Call(uintptr(process))
	if !handOver(hwnd, link) {
		postMessage(hwnd, wmOpen, 0)
	}
}
