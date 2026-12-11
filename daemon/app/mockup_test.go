package app_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"swcode/daemon/protocol"
	"swcode/daemon/sessions"
	. "swcode/daemon/testapp"
)

func TestThePreviewListsAndServesASessionsProposalsAndNothingElse(t *testing.T) {
	test := Start(t, Options{})
	session := test.NewSession(sessions.Request{})
	page := "<!doctype html><h1>The dashboard</h1>"
	_ = os.MkdirAll(filepath.Join(test.Workspace, "mockups"), 0o755)
	_ = os.WriteFile(filepath.Join(test.Workspace, "mockups", "dashboard.html"), []byte(page), 0o644)
	_ = os.WriteFile(filepath.Join(test.Workspace, "mockups", "notes.txt"), []byte("not a proposal"), 0o644)

	status, data, _ := raw(t, test, "GET", protocol.EndpointMockups+"/"+session.ID+"?token="+Token, "", nil)
	var listed protocol.MockupList
	_ = json.Unmarshal(data, &listed)
	if status != 200 || len(listed.Names) != 1 || listed.Names[0] != "dashboard" {
		t.Fatalf("status %d, listed %v", status, listed.Names)
	}

	status, body, header := raw(t, test, "GET", protocol.EndpointMockups+"/"+session.ID+"/dashboard?token="+Token, "", nil)
	if status != 200 || string(body) != page {
		t.Fatalf("status %d, body %q", status, body)
	}
	if header.Get("content-type") != "text/html; charset=utf-8" || !strings.Contains(header.Get("content-security-policy"), "default-src 'none'") {
		t.Fatalf("content-type %q, policy %q", header.Get("content-type"), header.Get("content-security-policy"))
	}

	for _, path := range []string{
		protocol.EndpointMockups + "/" + session.ID + "/dashboard.html?token=" + Token,
		protocol.EndpointMockups + "/" + session.ID + "/..%2Fsettings.env?token=" + Token,
		protocol.EndpointMockups + "/nope/dashboard?token=" + Token,
	} {
		if status, _, _ := raw(t, test, "GET", path, "", nil); status != 404 {
			t.Fatalf("status %d for %s", status, path)
		}
	}
	if status, _, _ := raw(t, test, "GET", protocol.EndpointMockups+"/"+session.ID, "", nil); status != 401 {
		t.Fatalf("status %d without a token", status)
	}

	if status, _, _ := raw(t, test, "DELETE", protocol.EndpointMockups+"/"+session.ID+"/dashboard?token="+Token, "", nil); status != 200 {
		t.Fatalf("status %d removing", status)
	}
	if _, err := os.Stat(filepath.Join(test.Workspace, "mockups", "dashboard.html")); !os.IsNotExist(err) {
		t.Fatalf("the page is still there: %v", err)
	}
	_, data, _ = raw(t, test, "GET", protocol.EndpointMockups+"/"+session.ID+"?token="+Token, "", nil)
	_ = json.Unmarshal(data, &listed)
	if len(listed.Names) != 0 {
		t.Fatalf("listed %v after removing", listed.Names)
	}
	if status, _, _ := raw(t, test, "DELETE", protocol.EndpointMockups+"/"+session.ID+"/..%2Fsettings.env?token="+Token, "", nil); status != 404 {
		t.Fatalf("status %d removing outside the folder", status)
	}
}

func TestAChatPreviewsNothing(t *testing.T) {
	test := Start(t, Options{})
	session := test.NewSession(sessions.Request{Kind: protocol.SessionKindChat})
	status, data, _ := raw(t, test, "GET", protocol.EndpointMockups+"/"+session.ID+"?token="+Token, "", nil)
	var listed protocol.MockupList
	_ = json.Unmarshal(data, &listed)
	if status != 200 || len(listed.Names) != 0 {
		t.Fatalf("status %d, listed %v", status, listed.Names)
	}
	if status, _, _ := raw(t, test, "GET", protocol.EndpointMockups+"/"+session.ID+"/dashboard?token="+Token, "", nil); status != 404 {
		t.Fatalf("status %d for a chat's proposal", status)
	}
}
