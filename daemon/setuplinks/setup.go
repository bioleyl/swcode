package setuplinks

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"unicode"

	"swcode/daemon/protocol"
)

const (
	// formatVersion is the setups read here: a server's newer one needs a newer swcode.
	formatVersion = 1
	maxName       = 200
	maxText       = 4000
)

var (
	errUnreadable = errors.New("The link's server answered something swcode does not understand.")

	folderName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,99}$`)
	tokenName  = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)
	serverName = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)
	// loginName is who git signs in as: one word, since git reads a login line by line.
	loginName = regexp.MustCompile(`^[^\s\x00-\x1f\x7f]{1,100}$`)
)

// document is a setup as the server writes it.
type document struct {
	Version     int    `json:"version"`
	Service     string `json:"service"`
	Project     string `json:"project"`
	Description string `json:"description"`
	Folder      string `json:"folder"`
	Person      string `json:"person"`
	Login       string `json:"login"`
	Git         string `json:"git"`
	TokenName   string `json:"tokenName"`
	MCP         struct {
		Name string `json:"name"`
		Path string `json:"path"`
	} `json:"mcp"`
	Prompt    string `json:"prompt"`
	Connected string `json:"connected"`
}

// Setup is what a link sets up, checked: its addresses are the link's server's.
type Setup struct {
	View protocol.SetupView
	// Login is who git signs in as, Repository what it clones.
	Login      string
	Repository string
	// TokenName is what the project calls the login's password, MCPName and MCPAddress its MCP server.
	TokenName  string
	MCPName    string
	MCPAddress string
	// Prompt is the first message the server proposes.
	Prompt string
}

// setupOf checks a server's document: a wrong one is refused whole.
func setupOf(link Link, read document) (Setup, error) {
	if read.Version > formatVersion {
		return Setup{}, errors.New("This link needs a newer swcode: update it first.")
	}
	if read.Connected != "" {
		return Setup{}, fmt.Errorf("This link was used already, on %s: make another one.", oneLine(read.Connected, maxName))
	}
	repository, hasRepository := link.On(read.Git)
	address, hasAddress := link.On(read.MCP.Path)
	named := folderName.MatchString(read.Folder) && loginName.MatchString(read.Login) &&
		tokenName.MatchString(read.TokenName) && len(read.TokenName) <= protocol.MaxTokenName &&
		serverName.MatchString(read.MCP.Name) && len(read.MCP.Name) <= protocol.MaxMcpServerName
	if read.Version != formatVersion || !hasRepository || !hasAddress || !named || oneLine(read.Project, maxName) == "" {
		return Setup{}, errUnreadable
	}
	return Setup{
		Login: read.Login, MCPAddress: address, MCPName: read.MCP.Name, Prompt: text(read.Prompt, maxText),
		Repository: repository, TokenName: read.TokenName,
		View: protocol.SetupView{
			Description: oneLine(read.Description, maxText), Folder: read.Folder, Person: oneLine(read.Person, maxName),
			Project: oneLine(read.Project, maxName), Server: link.Server(), Service: oneLine(read.Service, maxName),
		},
	}, nil
}

// text is what a server wrote without its control characters, its lines kept, cut where it gets too long.
func text(written string, most int) string {
	kept := []rune(strings.TrimSpace(strings.Map(func(r rune) rune {
		if unicode.IsControl(r) && r != '\n' && r != '\t' {
			return -1
		}
		return r
	}, written)))
	return string(kept[:min(len(kept), most)])
}

// oneLine is a text on one line.
func oneLine(written string, most int) string {
	return text(strings.Join(strings.Fields(written), " "), most)
}
