package setuplinks

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const testCode = "0123456789abcdefghij"

func TestALinkIsAnAddressWithItsCode(t *testing.T) {
	link, err := Parse("  HTTP://LocalHost:5173/api/connect/" + testCode + "\n")
	if err != nil || link.Server() != "http://localhost:5173" {
		t.Fatalf("%v %v", link, err)
	}
	for _, wrong := range []string{
		"", "hello", "/api/connect/" + testCode, "ftp://localhost/api/connect/" + testCode,
		"http://localhost:5173/api/connect/", "http://localhost:5173/api/connect/short",
		"http://localhost:5173/api/connect/" + testCode + "/token", "http://localhost:5173/admin/" + testCode,
		"http://localhost:5173/api/connect/" + testCode + "?to=x", "http://ada:pw@localhost:5173/api/connect/" + testCode,
		"file:///api/connect/" + testCode,
	} {
		if _, err := Parse(wrong); err == nil {
			t.Errorf("%q was read as a link", wrong)
		}
	}
}

// What a server says leads nowhere but to itself.
func TestALinksPathsStayOnItsServer(t *testing.T) {
	link, err := Parse("https://lab.example/api/connect/" + testCode)
	if err != nil {
		t.Fatal(err)
	}
	if on, ok := link.On("/git/SHOP.git"); !ok || on != "https://lab.example/git/SHOP.git" {
		t.Fatalf("%q %v", on, ok)
	}
	for _, wrong := range []string{"", "git/SHOP.git", "//evil.example/x", "https://evil.example/x", "/\\evil.example", "ext::sh -c x", "-u"} {
		if on, ok := link.On(wrong); ok && !strings.HasPrefix(on, "https://lab.example/") {
			t.Errorf("%q leads to %q", wrong, on)
		}
	}
}

func TestASetupIsRefusedWholeWhenAPartOfItIsWrong(t *testing.T) {
	good := `{"version":1,"service":"Sevens","project":"Shop","folder":"SHOP","person":"Ada","login":"ada","git":"/git/SHOP.git","tokenName":"AILAB_TOKEN","mcp":{"name":"sevens-shop","path":"/mcp/SHOP"},"prompt":"Go\u0007 on","connected":""}`
	body := good
	server := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		_, _ = response.Write([]byte(body))
	}))
	defer server.Close()
	link, err := Parse(server.URL + "/api/connect/" + testCode)
	if err != nil {
		t.Fatal(err)
	}
	client := NewClient(http.DefaultClient)
	read, err := client.Read(context.Background(), link)
	if err != nil || read.Repository != server.URL+"/git/SHOP.git" || read.MCPAddress != server.URL+"/mcp/SHOP" || read.Prompt != "Go on" || read.View.Server != server.URL {
		t.Fatalf("%+v %v", read, err)
	}
	for part, wrong := range map[string]string{
		`"version":1`:             `"version":2`,
		`"login":"ada"`:           `"login":"ada\npassword=x"`,
		`"folder":"SHOP"`:         `"folder":"../SHOP"`,
		`"path":"/mcp/SHOP"`:      `"path":"https://evil.example/mcp"`,
		`"git":"/git/SHOP.git"`:   `"git":"//evil.example/SHOP.git"`,
		`"tokenName":"AILAB_TOK`:  `"tokenName":"AILAB} TOK`,
		`"name":"sevens-shop"`:    `"name":"sevens shop"`,
		`"connected":""`:          `"connected":"PC"`,
		`"project":"Shop","fold`:  `"project":"","fold`,
		`{"version":1,"service":`: `<html>`,
	} {
		body = strings.Replace(good, part, wrong, 1)
		if body == good {
			t.Fatalf("nothing changed for %q", part)
		}
		if read, err := client.Read(context.Background(), link); err == nil {
			t.Errorf("%s was read: %+v", wrong, read)
		}
	}
}

// A server that sends elsewhere is not followed, and one that refuses is heard.
func TestALinksServerAnswersItself(t *testing.T) {
	elsewhere := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { t.Error("followed a redirection") }))
	defer elsewhere.Close()
	server := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		if request.Method == http.MethodGet {
			http.Redirect(response, request, elsewhere.URL, http.StatusFound)
			return
		}
		response.WriteHeader(http.StatusConflict)
		_, _ = response.Write([]byte(`{"message":"Ce lien a déjà donné son jeton."}`))
	}))
	defer server.Close()
	link, _ := Parse(server.URL + "/api/connect/" + testCode)
	client := NewClient(http.DefaultClient)
	if _, err := client.Read(context.Background(), link); err == nil {
		t.Error("a redirection was an answer")
	}
	if _, err := client.Token(context.Background(), link, "PC"); err == nil || err.Error() != "Ce lien a déjà donné son jeton." {
		t.Errorf("the refusal reads %v", err)
	}
}

func TestOneRepositoryHasSeveralAddresses(t *testing.T) {
	for _, same := range []string{"http://localhost:5173/git/CB.git", "http://ada@localhost:5173/git/CB.git", "http://ada:pw@LOCALHOST:5173/git/CB/"} {
		if !sameRepository(same, "http://localhost:5173/git/CB.git") {
			t.Errorf("%s is another", same)
		}
	}
	for _, other := range []string{"http://localhost:5173/git/ENGI.git", "http://localhost:8080/git/CB.git", "git@localhost:git/CB.git", ""} {
		if sameRepository(other, "http://localhost:5173/git/CB.git") {
			t.Errorf("%s is the same", other)
		}
	}
}
