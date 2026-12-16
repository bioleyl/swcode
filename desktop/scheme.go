//go:build windows

package main

import (
	"os"
	"unsafe"

	"golang.org/x/sys/windows/registry"

	"swcode/daemon/protocol"
	"swcode/desktop/links"
	"swcode/desktop/selfinstall"
)

const (
	classesKey  = `Software\Classes\` + links.Scheme
	commandKey  = classesKey + `\shell\open\command`
	iconKey     = classesKey + `\DefaultIcon`
	schemeTitle = "URL:" + appName
	// schemeMark is the value that makes a class of Windows' registry a link's scheme.
	schemeMark = "URL Protocol"

	wmCopyData = 0x004A
	// wmOpenLink shows the page of a link another start of the app was opened with.
	wmOpenLink = wmApp + 8
	// linkData marks what another start of the app hands over as a link.
	linkData = 0x73776c6b
	maxLink  = 4096
	// linkTaken answers the start that handed the link over: the window shows its page.
	linkTaken = 1
	// A window that hangs is not waited for.
	smtoAbortIfHung = 0x0002
	handOverMs      = 5000
)

// copyData is Windows' COPYDATASTRUCT: bytes one program's window hands another's.
type copyData struct {
	kind  uintptr
	bytes uint32
	data  *byte
}

// keepScheme has Windows open swcode:// links with this program, for this person, at each start: a test copy runs
// where it is.
func keepScheme(exe string) {
	flags := []string{}
	if !selfinstall.Installed(exe, selfinstall.Target(os.Getenv("LOCALAPPDATA"))) {
		flags = append(flags, flagHere)
	}
	values := []struct{ key, name, value string }{
		{classesKey, "", schemeTitle}, {classesKey, schemeMark, ""}, {iconKey, "", exe + ",0"},
		{commandKey, "", links.Command(exe, flags...)},
	}
	for _, each := range values {
		setClassValue(each.key, each.name, each.value)
	}
}

func setClassValue(path, name, value string) {
	key, _, err := registry.CreateKey(registry.CURRENT_USER, path, registry.SET_VALUE)
	if err != nil {
		return
	}
	defer key.Close()
	_ = key.SetStringValue(name, value)
}

// handOver gives the app already running the link this program was opened with: false when there is none, or the app
// does not take it.
func handOver(hwnd uintptr, link string) bool {
	if link == "" || len(link) > maxLink {
		return false
	}
	data := []byte(link)
	sent := copyData{bytes: uint32(len(data)), data: &data[0], kind: linkData}
	taken := uintptr(0)
	answered, _, _ := procSendMessageTimeoutW.Call(
		hwnd, wmCopyData, 0, uintptr(unsafe.Pointer(&sent)), smtoAbortIfHung, handOverMs, uintptr(unsafe.Pointer(&taken)),
	)
	return answered != 0 && taken == linkTaken
}

// linkHandedOver takes a link another start of the app was opened with. Windows waits for the answer, and lets no page
// be shown meanwhile: the window's own message does it next. Any program can send one, so it is read like any link.
func (w *window) linkHandedOver(_, _, lParam uintptr) uintptr {
	sent := (*copyData)(unsafe.Pointer(lParam))
	if sent == nil || sent.kind != linkData || sent.data == nil || sent.bytes == 0 || sent.bytes > maxLink {
		return 0
	}
	route, known := links.RouteOf(string(unsafe.Slice(sent.data, sent.bytes)))
	if !known {
		return 0
	}
	w.asked = route
	postMessage(w.hwnd, wmOpenLink, 0)
	return linkTaken
}

// linkAsked shows the page of the link handed over, on this computer's swcode: the link was opened here.
func (w *window) linkAsked(_, _, _ uintptr) uintptr {
	route := w.asked
	w.asked = ""
	if route != "" {
		w.showComputer(protocol.ThisComputer, route)
	}
	return 0
}
