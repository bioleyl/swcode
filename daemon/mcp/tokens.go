package mcp

import (
	"context"
	"fmt"
	"maps"
	"regexp"
	"slices"

	"swcode/daemon/gitlogins"
	"swcode/daemon/protocol"
)

// Why a server that names a token is not reached.
const (
	notAToken    = "%s names ${%s}, which is no token of this project: add it to the project's tokens"
	unreadLogins = "the token %s is read from ~/.git-credentials, which could not be read: %v"
	noLogin      = "the token %s is git's login for %s, and ~/.git-credentials keeps none for it"
)

// tokenName is how a server's header or variable names a token of its project: ${NAME}.
var tokenName = regexp.MustCompile(`\$\{([A-Za-z_][A-Za-z0-9_]*)\}`)

// Logins reads the logins file of a project's host: its ~/.git-credentials.
type Logins func(ctx context.Context, host protocol.HostRef) ([]byte, error)

// namesTokens tells whether a server's headers or environment name a token: it is reached again when the project's
// tokens change.
func namesTokens(config ServerConfig) bool {
	return len(namedTokens(config)) > 0
}

// namedTokens are the tokens a server's headers and environment name, each with the header or variable that names
// it first.
func namedTokens(config ServerConfig) map[string]string {
	named := map[string]string{}
	for _, entries := range []map[string]string{config.Headers, config.Env} {
		for _, key := range slices.Sorted(maps.Keys(entries)) {
			for _, found := range tokenName.FindAllStringSubmatch(entries[key], -1) {
				if _, seen := named[found[1]]; !seen {
					named[found[1]] = key
				}
			}
		}
	}
	return named
}

// filled is a server's config with the tokens its headers and its environment name put in, their passwords read from
// the project's host now, so a password changed in git is the one sent. A server that names none is as it was, and
// nothing is read.
func filled(ctx context.Context, config ServerConfig, project Project, logins Logins) (ServerConfig, error) {
	named := namedTokens(config)
	if len(named) == 0 {
		return config, nil
	}
	passwords, err := tokenPasswords(ctx, named, project, logins)
	if err != nil {
		return ServerConfig{}, err
	}
	put := func(text string) string {
		return tokenName.ReplaceAllStringFunc(text, func(ref string) string {
			return passwords[tokenName.FindStringSubmatch(ref)[1]]
		})
	}
	with := config
	with.Headers = withTokens(config.Headers, put)
	with.Env = withTokens(config.Env, put)
	return with, nil
}

// tokenPasswords are the passwords of the tokens a server names, from the logins file of its project's host, read
// once.
func tokenPasswords(ctx context.Context, named map[string]string, project Project, logins Logins) (map[string]string, error) {
	for _, name := range slices.Sorted(maps.Keys(named)) {
		if !slices.ContainsFunc(project.Tokens, func(token protocol.ProjectToken) bool { return token.Name == name }) {
			return nil, fmt.Errorf(notAToken, named[name], name)
		}
	}
	file, err := logins(ctx, project.Host)
	if err != nil {
		return nil, fmt.Errorf(unreadLogins, slices.Sorted(maps.Keys(named))[0], err)
	}
	passwords := map[string]string{}
	for _, token := range project.Tokens {
		if _, wanted := named[token.Name]; !wanted {
			continue
		}
		password, found := gitlogins.Password(file, token.Address)
		if !found {
			return nil, fmt.Errorf(noLogin, token.Name, token.Address)
		}
		passwords[token.Name] = password
	}
	return passwords, nil
}

func withTokens(entries map[string]string, put func(string) string) map[string]string {
	if entries == nil {
		return nil
	}
	with := make(map[string]string, len(entries))
	for key, value := range entries {
		with[key] = put(value)
	}
	return with
}
