// Package setuplinks reads the links that set a project up, as Sevens makes them, and has git do its part: keeping the
// login, cloning the repository. A link is an address with a code in it. Its server says where the project's
// repository and MCP server are, as paths on that same server, and gives a token once. Nothing a link says is run, and
// it leads to no other server: whoever made it can only offer what its address, which the person saw, has.
package setuplinks

import (
	"errors"
	"net/url"
	"regexp"
	"strings"

	"swcode/daemon/gitlogins"
	"swcode/daemon/protocol"
)

var (
	errNoLink = errors.New("This is not a setup link: copy the whole link, which starts with http:// or https://.")

	// code is what a link ends with. A link from a page goes to no other kind of address, whatever it answers.
	code = regexp.MustCompile(`^[A-Za-z0-9_-]{20,200}$`)
)

// Link is a setup link: an address on a server, its code last.
type Link struct{ address *url.URL }

// Parse reads a setup link as a person pastes it.
func Parse(text string) (Link, error) {
	address, err := url.Parse(strings.TrimSpace(text))
	if err != nil || gitlogins.Origin(text) == "" || address.User != nil {
		return Link{}, errNoLink
	}
	secret, isLink := strings.CutPrefix(address.Path, protocol.SetupLinkPath)
	if !isLink || !code.MatchString(secret) || address.RawQuery != "" || address.Fragment != "" {
		return Link{}, errNoLink
	}
	return Link{address: address}, nil
}

// Server is the address of the link's server, as git keeps a login for it.
func (l Link) Server() string { return gitlogins.Origin(l.address.String()) }

// On is the address of a path on the link's server; false when it is no path there.
func (l Link) On(path string) (string, bool) {
	relative, err := url.Parse(path)
	if err != nil || !strings.HasPrefix(path, "/") || relative.Host != "" || relative.Scheme != "" {
		return "", false
	}
	resolved := l.address.ResolveReference(relative).String()
	return resolved, gitlogins.Origin(resolved) == l.Server()
}
