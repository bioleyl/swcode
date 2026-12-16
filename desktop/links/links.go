// Package links reads the swcode:// links Windows opens the desktop app with, as a web page's button writes them.
// Any page can write one: a link only leads to a page of the app, where the person decides.
package links

import (
	"net/url"
	"strings"

	"swcode/daemon/setuplinks"
)

const (
	// Scheme is what Windows knows the app's links by.
	Scheme = "swcode"
	// connect is the link that sets a project up: swcode://connect?link=<the setup link>.
	connect      = "connect"
	linkParam    = "link"
	connectRoute = "/connect/"
)

// RouteOf is the page of the app a link leads to; false when it is no link the app knows.
func RouteOf(argument string) (string, bool) {
	parsed, err := url.Parse(argument)
	if err != nil || parsed.Scheme != Scheme || !strings.EqualFold(parsed.Host, connect) {
		return "", false
	}
	setup := parsed.Query().Get(linkParam)
	if _, err := setuplinks.Parse(setup); err != nil {
		return "", false
	}
	return connectRoute + url.PathEscape(setup), true
}

// IsLink tells an argument that is a link, whether the app knows it or not.
func IsLink(argument string) bool {
	return strings.HasPrefix(strings.ToLower(argument), Scheme+":")
}

// Command is the line Windows opens a link with, %1 standing for it: the program, with these flags before it.
func Command(exe string, flags ...string) string {
	return strings.Join(append(append([]string{`"` + exe + `"`}, flags...), `"%1"`), " ")
}
