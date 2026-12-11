package app

import (
	"cmp"
	"context"
	"errors"
	"net/http"
	"regexp"
	"slices"
	"strings"

	"swcode/daemon/hosts"
	"swcode/daemon/protocol"
	"swcode/daemon/tools"
)

const (
	// maxMockups is how many proposals a session's folder lists, and maxProposalBytes the most one page may hold.
	maxMockups       = 200
	maxProposalBytes = 4 << 20
	noSession        = "There is no such session."
	noProposal       = "There is no such proposal."
	// proposalPolicy lets a proposal draw itself, with the styles it carries and the pictures it holds, and nothing
	// else: no script runs in it, and it reaches no other file or address, the token in its own address included.
	proposalPolicy = "default-src 'none'; style-src 'unsafe-inline'; img-src data:; font-src data:; base-uri 'none'"
)

// proposalName is a proposal's name, as the mockup tool makes it: the page it serves stays in its folder.
var proposalName = regexp.MustCompile(`^[\w-]+$`)

// mockupRoutes are a session's UI proposals: the pages the agent drew, newest first, one of them shown to the side
// panel, and one the person takes away.
func (a *App) mockupRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET "+protocol.EndpointMockups+"/{session}", a.listMockups)
	mux.HandleFunc("GET "+protocol.EndpointMockups+"/{session}/{name}", a.serveMockup)
	mux.HandleFunc("DELETE "+protocol.EndpointMockups+"/{session}/{name}", a.removeMockup)
}

// listMockups answers the proposals of a session's workspace, newest first.
func (a *App) listMockups(response http.ResponseWriter, request *http.Request) {
	session, found := a.sessionByID(request.PathValue("session"))
	if !found {
		fail(response, http.StatusNotFound, noSession)
		return
	}
	names, err := a.mockupNames(request.Context(), session)
	if err != nil {
		fail(response, http.StatusInternalServerError, err.Error())
		return
	}
	answer(response, protocol.MockupList{Names: names})
}

// serveMockup answers one proposal's page, held back from whatever it would run or reach.
func (a *App) serveMockup(response http.ResponseWriter, request *http.Request) {
	name := request.PathValue("name")
	session, found := a.sessionByID(request.PathValue("session"))
	if !found {
		fail(response, http.StatusNotFound, noSession)
		return
	}
	if !proposalName.MatchString(name) || session.Workspace == "" {
		fail(response, http.StatusNotFound, noProposal)
		return
	}
	page, err := a.mockupPage(request.Context(), session, name)
	if err != nil {
		fail(response, http.StatusNotFound, noProposal)
		return
	}
	response.Header().Set("content-type", "text/html; charset=utf-8")
	response.Header().Set("content-security-policy", proposalPolicy)
	response.Header().Set("x-content-type-options", "nosniff")
	response.Header().Set("referrer-policy", "no-referrer")
	// The agent may write the same proposal again: the page must not be shown from the browser's cache.
	response.Header().Set("cache-control", "no-store")
	_, _ = response.Write(page)
}

// removeMockup deletes one proposal's page from the session's workspace.
func (a *App) removeMockup(response http.ResponseWriter, request *http.Request) {
	name := request.PathValue("name")
	session, found := a.sessionByID(request.PathValue("session"))
	if !found {
		fail(response, http.StatusNotFound, noSession)
		return
	}
	if !proposalName.MatchString(name) || session.Workspace == "" {
		fail(response, http.StatusNotFound, noProposal)
		return
	}
	host, file, err := a.mockupHostFile(request.Context(), session, name)
	if err != nil {
		fail(response, http.StatusNotFound, noProposal)
		return
	}
	if err := host.RemoveFile(request.Context(), file); err != nil {
		fail(response, http.StatusInternalServerError, err.Error())
		return
	}
	answer(response, map[string]bool{"ok": true})
}

// sessionByID is the session the daemon holds by that id, when it holds one.
func (a *App) sessionByID(id string) (protocol.SessionSummary, bool) {
	for _, session := range a.Sessions.List() {
		if session.ID == id {
			return session, true
		}
	}
	return protocol.SessionSummary{}, false
}

// mockupNames are the proposals of a session's workspace, newest first: a chat, or a session whose folder has none,
// lists none.
func (a *App) mockupNames(ctx context.Context, session protocol.SessionSummary) ([]string, error) {
	if session.Workspace == "" {
		return []string{}, nil
	}
	host := a.hosts.HostOf(session.Host)
	paths := host.Paths()
	files, err := host.ListFiles(ctx, paths.Join(session.Workspace, tools.MockupsFolder), "*"+tools.MockupExtension, maxMockups)
	if err != nil {
		return nil, err
	}
	written := make([]mockupFile, 0, len(files))
	for _, file := range files {
		name := strings.TrimSuffix(paths.Base(file), tools.MockupExtension)
		info, err := host.FileInfo(ctx, file)
		if !proposalName.MatchString(name) || err != nil || info.Kind != hosts.KindFile {
			continue
		}
		written = append(written, mockupFile{Name: name, ModTimeMs: info.ModTimeMs})
	}
	slices.SortFunc(written, func(one, other mockupFile) int { return cmp.Compare(other.ModTimeMs, one.ModTimeMs) })
	names := make([]string, len(written))
	for index, file := range written {
		names[index] = file.Name
	}
	return names, nil
}

// mockupFile is one proposal as its folder lists it: its name, and when it was written.
type mockupFile struct {
	Name      string
	ModTimeMs int64
}

// mockupPage is one proposal's page, read on the session's host: never a file outside the session's mockups folder,
// through a link neither.
func (a *App) mockupPage(ctx context.Context, session protocol.SessionSummary, name string) ([]byte, error) {
	host, file, err := a.mockupHostFile(ctx, session, name)
	if err != nil {
		return nil, err
	}
	info, err := host.FileInfo(ctx, file)
	if err != nil {
		return nil, err
	}
	if info.Kind != hosts.KindFile || info.Size > maxProposalBytes {
		return nil, errors.New(noProposal)
	}
	return host.ReadFile(ctx, file)
}

// mockupHostFile is where one proposal's page is on the session's host, checked to be inside the session's mockups
// folder, through a link neither.
func (a *App) mockupHostFile(ctx context.Context, session protocol.SessionSummary, name string) (hosts.Host, string, error) {
	host := a.hosts.HostOf(session.Host)
	paths := host.Paths()
	folder := paths.Join(session.Workspace, tools.MockupsFolder)
	file := paths.Join(folder, name+tools.MockupExtension)
	workspace, err := host.RealPath(ctx, session.Workspace)
	if err != nil {
		return nil, "", err
	}
	mockups, err := host.RealPath(ctx, folder)
	if err != nil {
		return nil, "", err
	}
	if !tools.IsInside(paths, workspace, mockups) {
		return nil, "", errors.New(noProposal)
	}
	page, err := host.RealPath(ctx, file)
	if err != nil {
		return nil, "", err
	}
	if !tools.IsInside(paths, mockups, page) {
		return nil, "", errors.New(noProposal)
	}
	return host, file, nil
}
