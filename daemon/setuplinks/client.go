package setuplinks

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"time"
)

const (
	// answerWait is how long a link's server has to answer, maxAnswer the most it may say.
	answerWait = 20 * time.Second
	maxAnswer  = 64 << 10
)

// secretText is a token git can keep: one word, since git reads a login line by line.
var secretText = regexp.MustCompile(`^[^\s\x00-\x1f\x7f]{8,1000}$`)

// Client asks the links' servers.
type Client struct{ http *http.Client }

// NewClient asks with an HTTP client's own ways out, but follows no redirection: a link's server answers itself.
func NewClient(base *http.Client) Client {
	return Client{http: &http.Client{
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		Timeout:       answerWait,
		Transport:     base.Transport,
	}}
}

// Read is what a link sets up. The link stays good.
func (c Client) Read(ctx context.Context, link Link) (Setup, error) {
	read := document{}
	if err := c.ask(ctx, http.MethodGet, link, "", nil, &read); err != nil {
		return Setup{}, err
	}
	return setupOf(link, read)
}

// Token has the link's server make the token it gives once, named after the machine it is for.
func (c Client) Token(ctx context.Context, link Link, machine string) (string, error) {
	given := struct {
		Secret string `json:"secret"`
	}{}
	if err := c.ask(ctx, http.MethodPost, link, "/token", machineOf(machine), &given); err != nil {
		return "", err
	}
	if !secretText.MatchString(given.Secret) {
		return "", errUnreadable
	}
	return given.Secret, nil
}

// Done tells the link's server that the project is set up, which ends the link.
func (c Client) Done(ctx context.Context, link Link, machine string) error {
	return c.ask(ctx, http.MethodPost, link, "/done", machineOf(machine), nil)
}

func machineOf(machine string) map[string]string { return map[string]string{"machine": machine} }

// ask sends a request under the link's address and reads its JSON into answer. A refusal's own words are the error.
func (c Client) ask(ctx context.Context, method string, link Link, under string, body, answer any) error {
	sent, err := json.Marshal(body)
	if err != nil {
		return err
	}
	request, err := http.NewRequestWithContext(ctx, method, link.address.String()+under, bytes.NewReader(sent))
	if err != nil {
		return err
	}
	request.Header.Set("accept", "application/json")
	request.Header.Set("content-type", "application/json")
	response, err := c.http.Do(request)
	if err != nil {
		return fmt.Errorf("%s does not answer from here.", link.Server())
	}
	defer response.Body.Close()
	data, err := io.ReadAll(io.LimitReader(response.Body, maxAnswer))
	if err != nil {
		return fmt.Errorf("%s stopped answering.", link.Server())
	}
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return refusalOf(response.StatusCode, data, link)
	}
	if answer != nil && json.Unmarshal(data, answer) != nil {
		return errUnreadable
	}
	return nil
}

func refusalOf(status int, data []byte, link Link) error {
	said := struct {
		Message string `json:"message"`
	}{}
	if json.Unmarshal(data, &said) == nil && oneLine(said.Message, maxName) != "" {
		return fmt.Errorf("%s", oneLine(said.Message, maxName))
	}
	return fmt.Errorf("%s answered %d.", link.Server(), status)
}
