package projects

import (
	"fmt"
	"slices"

	"swcode/daemon/gitlogins"
	"swcode/daemon/protocol"
)

// Why a project's token is refused.
const (
	unknownToken  = "This project has no token named %s."
	takenToken    = "This project already has a token named %s."
	tooManyTokens = "A project names at most %d tokens."
	noOrigin      = "The address must start with http:// or https:// and name a host, as git keeps its login."
)

// SetToken adds a token to the project, or changes the one named replaces, its name included. Its address is kept as
// git keeps the login for it: `scheme://host[:port]`.
func (s *Service) SetToken(projectID, replaces string, token protocol.ProjectToken) string {
	token.Address = gitlogins.Origin(token.Address)
	if token.Address == "" {
		return noOrigin
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	index := slices.IndexFunc(s.projects, func(project protocol.Project) bool { return project.ID == projectID })
	if index < 0 {
		return unknownProject
	}
	tokens := slices.Clone(s.projects[index].Tokens)
	if taken := tokenAt(tokens, token.Name); taken >= 0 && token.Name != replaces {
		return fmt.Sprintf(takenToken, token.Name)
	}
	tokens, problem := withToken(tokens, replaces, token)
	if problem != "" {
		return problem
	}
	projects := append([]protocol.Project{}, s.projects...)
	projects[index].Tokens = tokens
	s.change(projects)
	return ""
}

// withToken is the tokens with one added, or put in the place of the one named replaces; or why it cannot be.
func withToken(tokens []protocol.ProjectToken, replaces string, token protocol.ProjectToken) ([]protocol.ProjectToken, string) {
	if replaces == "" && len(tokens) >= protocol.MaxProjectTokens {
		return nil, fmt.Sprintf(tooManyTokens, protocol.MaxProjectTokens)
	}
	if replaces == "" {
		return append(tokens, token), ""
	}
	at := tokenAt(tokens, replaces)
	if at < 0 {
		return nil, fmt.Sprintf(unknownToken, replaces)
	}
	tokens[at] = token
	return tokens, ""
}

func tokenAt(tokens []protocol.ProjectToken, name string) int {
	return slices.IndexFunc(tokens, func(each protocol.ProjectToken) bool { return each.Name == name })
}

// RemoveToken takes a token out of the project.
func (s *Service) RemoveToken(projectID, name string) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	index := slices.IndexFunc(s.projects, func(project protocol.Project) bool { return project.ID == projectID })
	if index < 0 {
		return unknownProject
	}
	tokens := slices.Clone(s.projects[index].Tokens)
	at := tokenAt(tokens, name)
	if at < 0 {
		return fmt.Sprintf(unknownToken, name)
	}
	projects := append([]protocol.Project{}, s.projects...)
	projects[index].Tokens = slices.Delete(tokens, at, at+1)
	s.change(projects)
	return ""
}

// Origins are the addresses of a project's tokens: those whose logins its sessions' sandboxed commands may use.
func Origins(project protocol.Project) []string {
	origins := make([]string, 0, len(project.Tokens))
	for _, token := range project.Tokens {
		origins = append(origins, token.Address)
	}
	return origins
}
