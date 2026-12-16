// Package gitlogins reads the logins git's store helper keeps in the person's ~/.git-credentials, a line each
// (`https://user:password@host`, the user, the password and the host percent-encoded). A project's tokens are the
// passwords of some of them: swcode reads them there each time it needs them, from the file git keeps, so the person's
// own git works without swcode.
package gitlogins

import (
	"context"
	"net/url"
	"slices"
	"strings"
)

// File is where git's store helper keeps the logins, in the home folder.
const File = ".git-credentials"

// webSchemes are the addresses git keeps a login for that a project's token may name.
var webSchemes = []string{"http", "https"}

// Files is how the logins file of a project's host is read.
type Files interface {
	Home(ctx context.Context) (string, error)
	ReadFile(ctx context.Context, path string) ([]byte, error)
}

// Read reads a host's ~/.git-credentials.
func Read(ctx context.Context, files Files) ([]byte, error) {
	home, err := files.Home(ctx)
	if err != nil {
		return nil, err
	}
	return files.ReadFile(ctx, strings.TrimSuffix(home, "/")+"/"+File)
}

// Origin is an address as a login is kept for it: `scheme://host[:port]`, lowercased, its path dropped; empty when it
// is no http(s) address.
func Origin(address string) string {
	parsed, err := url.Parse(strings.TrimSpace(address))
	if err != nil {
		return ""
	}
	return originOf(parsed)
}

func originOf(parsed *url.URL) string {
	scheme := strings.ToLower(parsed.Scheme)
	if !slices.Contains(webSchemes, scheme) || parsed.Host == "" {
		return ""
	}
	return scheme + "://" + strings.ToLower(parsed.Host)
}

// Password is the password of the file's first login for an origin, the one git's store helper gives; false when the
// file keeps none for it.
func Password(file []byte, origin string) (string, bool) {
	first, found := firstFor(file, origin)
	return first.password, found
}

// User is who that login is for.
func User(file []byte, origin string) (string, bool) {
	first, found := firstFor(file, origin)
	return first.user, found
}

func firstFor(file []byte, origin string) (login, bool) {
	for line := range strings.Lines(string(file)) {
		if each, read := loginOf(line); read && each.origin == origin {
			return each, true
		}
	}
	return login{}, false
}

// login is a line of the file, decoded: whose address it is for, its user and its password.
type login struct {
	origin   string
	user     string
	password string
}

// loginOf reads a line as git's store helper writes it: `scheme://user:password@host[/path]`, the user, the password
// and the host percent-encoded (the port's colon too: `localhost%3a5173`), so the first @ ends the user and the
// password. A line that is not one, or has no password, is no login.
func loginOf(line string) (login, bool) {
	scheme, rest, found := strings.Cut(strings.TrimSpace(line), "://")
	who, where, signed := strings.Cut(rest, "@")
	user, encoded, hasPassword := strings.Cut(who, ":")
	if !found || !signed || !hasPassword || strings.Contains(who, "/") {
		return login{}, false
	}
	host, _, _ := strings.Cut(where, "/")
	host, hostErr := url.PathUnescape(host)
	user, userErr := url.PathUnescape(user)
	password, passwordErr := url.PathUnescape(encoded)
	origin := Origin(scheme + "://" + host)
	if hostErr != nil || userErr != nil || passwordErr != nil || origin == "" {
		return login{}, false
	}
	return login{origin: origin, password: password, user: user}, true
}
