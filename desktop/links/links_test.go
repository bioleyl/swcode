package links

import (
	"net/url"
	"testing"
)

const setup = "http://localhost:5173/api/connect/0123456789abcdefghij"

func TestALinkLeadsToThePageThatAsksThePerson(t *testing.T) {
	route, known := RouteOf("swcode://connect?link=" + url.QueryEscape(setup))
	if !known || route != "/connect/http:%2F%2Flocalhost:5173%2Fapi%2Fconnect%2F0123456789abcdefghij" {
		t.Fatalf("%q %v", route, known)
	}
	// As a browser hands it over: a slash after the host, the host in any case.
	if _, known := RouteOf("swcode://CONNECT/?link=" + url.QueryEscape(setup)); !known {
		t.Error("a browser's own writing of it is not known")
	}
	for _, wrong := range []string{
		"", "--daemon", "swcode:", "swcode://connect", "swcode://connect?link=", "swcode://settings?link=" + url.QueryEscape(setup),
		"swcode://connect?link=" + url.QueryEscape("http://localhost:5173/admin"), "http://connect?link=" + url.QueryEscape(setup),
		"swcode://connect?link=" + url.QueryEscape("javascript:alert(1)"), setup,
	} {
		if route, known := RouteOf(wrong); known {
			t.Errorf("%q leads to %q", wrong, route)
		}
	}
}

func TestTheCommandHoldsTheLinkInOneWord(t *testing.T) {
	if line := Command(`C:\Some Where\swcode-desktop.exe`); line != `"C:\Some Where\swcode-desktop.exe" "%1"` {
		t.Error(line)
	}
	if line := Command(`C:\try.exe`, "--here"); line != `"C:\try.exe" --here "%1"` {
		t.Error(line)
	}
	if !IsLink("SWCODE://anything") || IsLink("--here") {
		t.Error("a link is not told from a flag")
	}
}
