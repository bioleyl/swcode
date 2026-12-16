//go:build windows

package main

import (
	"net/url"
	"runtime"
	"testing"
	"unsafe"
)

// A link goes from one start of the app to the window of the other, whole, and what is no link the app knows is left.
func TestALinkIsHandedOverToTheWindow(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	app = &window{}
	defer func() { app = nil }()
	hwnd, err := createWindow(themes[false])
	if err != nil {
		t.Fatal(err)
	}
	app.hwnd = hwnd
	defer func() { _, _, _ = procDestroyWindow.Call(hwnd) }()

	link := "swcode://connect?link=" + url.QueryEscape("http://localhost:5173/api/connect/0123456789abcdefghij")
	refused, taken := make(chan bool, 1), make(chan bool, 1)
	go func() {
		refused <- handOver(hwnd, "swcode://connect?link=nothing") || handOver(hwnd, "")
		taken <- handOver(hwnd, link)
	}()
	// The messages sent are answered while the window waits for one posted: the link's page to show.
	message := msg{}
	_, _, _ = procGetMessageW.Call(uintptr(unsafe.Pointer(&message)), hwnd, wmOpenLink, wmOpenLink)
	if <-refused || !<-taken {
		t.Fatal("taken the wrong way round")
	}
	if app.asked != "/connect/http:%2F%2Flocalhost:5173%2Fapi%2Fconnect%2F0123456789abcdefghij" {
		t.Fatalf("the window shows %q", app.asked)
	}
}

func TestTheArgumentsSayHowToStartAndOnWhichLink(t *testing.T) {
	for _, each := range []struct {
		arguments []string
		how       launch
		link      string
	}{
		{arguments: nil, how: launchApp},
		{arguments: []string{"swcode://connect?link=x"}, how: launchApp, link: "swcode://connect?link=x"},
		{arguments: []string{flagHere, "swcode://connect?link=x"}, how: launchHere, link: "swcode://connect?link=x"},
		{arguments: []string{flagMinimized}, how: launchTray},
		// What a link holds is never a flag of the program.
		{arguments: []string{"swcode://x", flagDaemon}, how: launchApp, link: "swcode://x"},
	} {
		if how, link := launchOf(each.arguments); how != each.how || link != each.link {
			t.Errorf("%v: %v %q", each.arguments, how, link)
		}
	}
}
