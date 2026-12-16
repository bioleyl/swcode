package gitlogins

import (
	"context"
	"errors"
	"testing"
)

func TestAnAddressIsKeptAsItsOriginAndOnlyAWebAddressHasOne(t *testing.T) {
	cases := map[string]string{
		"http://localhost:5173/mcp/CB":   "http://localhost:5173",
		" HTTPS://Git.Example.com/x.git": "https://git.example.com",
		"https://example.com":            "https://example.com",
		"ssh://git@example.com/x.git":    "",
		"localhost:5173":                 "",
		"http://":                        "",
		"":                               "",
	}
	for address, want := range cases {
		if got := Origin(address); got != want {
			t.Errorf("Origin(%q) = %q, want %q", address, got, want)
		}
	}
}

func TestThePasswordIsThatOfTheFirstLoginForItsOriginDecoded(t *testing.T) {
	file := []byte("https://me:other@example.com\n" +
		"http://x:y@example.com/@localhost:5173\n" +
		"http://bioleyl:first%2fsecret%40%3a@localhost%3a5173\r\n" +
		"http://bioleyl:second@localhost:5173\n" +
		"http://nopassword@localhost:4000\n" +
		"not a login\n")
	if got, found := Password(file, "http://localhost:5173"); !found || got != "first/secret@:" {
		t.Fatalf("Password = %q, %v", got, found)
	}
	if got, found := Password(file, "https://localhost:5173"); found {
		t.Fatalf("another scheme is another login: %q", got)
	}
	if _, found := Password(file, "http://localhost:4000"); found {
		t.Fatal("a login without a password gives none")
	}
	if _, found := Password(nil, "http://localhost:5173"); found {
		t.Fatal("an empty file keeps no login")
	}
}

type home struct {
	files map[string]string
}

func (h home) Home(context.Context) (string, error) { return "/home/me", nil }

func (h home) ReadFile(_ context.Context, path string) ([]byte, error) {
	data, found := h.files[path]
	if !found {
		return nil, errors.New("no such file")
	}
	return []byte(data), nil
}

func TestTheFileIsReadInTheHostsHomeFolder(t *testing.T) {
	data, err := Read(context.Background(), home{files: map[string]string{"/home/me/.git-credentials": "a line\n"}})
	if err != nil || string(data) != "a line\n" {
		t.Fatalf("Read = %q, %v", data, err)
	}
	if _, err := Read(context.Background(), home{}); err == nil {
		t.Fatal("a missing file is a failure the caller words")
	}
}
