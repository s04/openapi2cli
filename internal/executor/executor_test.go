package executor

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/s04/openapi2cli/internal/parser"
)

type captured struct {
	method, path, query, auth, contentType, header string
	body                                           []byte
}

func newServer(t *testing.T, status int, respBody string) (*httptest.Server, *captured) {
	t.Helper()
	c := &captured{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c.method, c.path, c.query = r.Method, r.URL.Path, r.URL.RawQuery
		c.auth, c.contentType, c.header = r.Header.Get("Authorization"), r.Header.Get("Content-Type"), r.Header.Get("X-Trace")
		c.body, _ = io.ReadAll(r.Body)
		w.WriteHeader(status)
		_, _ = w.Write([]byte(respBody))
	}))
	t.Cleanup(srv.Close)
	return srv, c
}

var op = parser.Operation{
	Method: "POST", Path: "/pets/{id}/tags",
	Parameters: []parser.Parameter{
		{Name: "id", In: "path", Type: "integer"},
		{Name: "tag", In: "query", Type: "array"},
		{Name: "limit", In: "query", Type: "integer"},
		{Name: "X-Trace", In: "header", Type: "string"},
	},
	RequestBody: &parser.RequestBody{ContentType: "application/json"},
}

func TestExecute_BuildsRequest(t *testing.T) {
	srv, c := newServer(t, 200, `{"ok":true}`)
	params := map[string]any{"id": 42, "tag": []string{"a", "b"}, "limit": 5, "X-Trace": "abc"}
	body := map[string]any{"name": "fido"}
	opts := Options{ServerURL: srv.URL + "/", Auth: AuthConfig{Username: "u", Password: "p"}}

	resp, err := Execute(context.Background(), op, params, body, opts)
	if err != nil {
		t.Fatal(err)
	}
	if string(resp) != `{"ok":true}` {
		t.Errorf("response = %s", resp)
	}
	if c.method != "POST" || c.path != "/pets/42/tags" {
		t.Errorf("request line = %s %s", c.method, c.path)
	}
	if c.query != "limit=5&tag=a&tag=b" {
		t.Errorf("query = %q", c.query)
	}
	if c.header != "abc" || c.contentType != "application/json" {
		t.Errorf("headers: trace=%q content-type=%q", c.header, c.contentType)
	}
	if !strings.HasPrefix(c.auth, "Basic ") {
		t.Errorf("auth = %q", c.auth)
	}
	var sent map[string]any
	if err := json.Unmarshal(c.body, &sent); err != nil || sent["name"] != "fido" {
		t.Errorf("body = %s (%v)", c.body, err)
	}
}

func TestExecute_ErrorStatusIncludesBody(t *testing.T) {
	srv, _ := newServer(t, 404, `{"message":"Pet not found"}`)
	_, err := Execute(context.Background(), op, map[string]any{"id": 1}, nil, Options{ServerURL: srv.URL})
	if err == nil || !strings.Contains(err.Error(), "HTTP 404") || !strings.Contains(err.Error(), "Pet not found") {
		t.Errorf("err = %v", err)
	}
}

func TestExecute_DryRunDoesNotSend(t *testing.T) {
	srv, c := newServer(t, 200, "")
	out, err := Execute(context.Background(), op, map[string]any{"id": 7}, []byte(`{"a":1}`), Options{ServerURL: srv.URL, DryRun: true, Auth: AuthConfig{Token: "tok"}})
	if err != nil {
		t.Fatal(err)
	}
	if c.method != "" {
		t.Error("dry run must not send the request")
	}
	s := string(out)
	if !strings.Contains(s, "POST "+srv.URL+"/pets/7/tags") || !strings.Contains(s, "Bearer tok") || !strings.Contains(s, `{"a":1}`) {
		t.Errorf("dry run output:\n%s", s)
	}
}

func TestExecute_VerboseWritesToStderr(t *testing.T) {
	srv, _ := newServer(t, 200, "{}")
	var stderr bytes.Buffer
	ctx := ContextWithStderr(context.Background(), &stderr)
	if _, err := Execute(ctx, op, map[string]any{"id": 1}, nil, Options{ServerURL: srv.URL, Verbose: true}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(stderr.String(), "> POST ") || !strings.Contains(stderr.String(), "< HTTP/1.1 200") {
		t.Errorf("verbose output:\n%s", stderr.String())
	}
}

func TestExecute_RequiresServer(t *testing.T) {
	if _, err := Execute(context.Background(), op, nil, nil, Options{}); err == nil {
		t.Error("expected error without server URL")
	}
}

func TestApplyAuth(t *testing.T) {
	newReq := func() *http.Request {
		r, _ := http.NewRequest("GET", "https://example.com/x?y=1", nil)
		return r
	}
	basic := []parser.SecurityDef{{Name: "b", Type: "http", Scheme: "basic"}}
	bearer := []parser.SecurityDef{{Name: "t", Type: "http", Scheme: "bearer"}}
	keyHeader := []parser.SecurityDef{{Name: "k", Type: "apiKey", In: "header", ParamName: "X-API-Key"}}
	keyQuery := []parser.SecurityDef{{Name: "k", Type: "apiKey", In: "query", ParamName: "key"}}

	r := newReq()
	ApplyAuth(r, basic, AuthConfig{Username: "u", Password: "p"})
	if r.Header.Get("Authorization") != "Basic dTpw" {
		t.Errorf("basic: %q", r.Header.Get("Authorization"))
	}
	r = newReq()
	ApplyAuth(r, bearer, AuthConfig{Token: "tok"})
	if r.Header.Get("Authorization") != "Bearer tok" {
		t.Errorf("bearer: %q", r.Header.Get("Authorization"))
	}
	r = newReq()
	ApplyAuth(r, keyHeader, AuthConfig{APIKey: "secret"})
	if r.Header.Get("X-API-Key") != "secret" {
		t.Errorf("apiKey header: %v", r.Header)
	}
	r = newReq()
	ApplyAuth(r, keyQuery, AuthConfig{APIKey: "secret"})
	if r.URL.Query().Get("key") != "secret" || r.URL.Query().Get("y") != "1" {
		t.Errorf("apiKey query: %s", r.URL.RawQuery)
	}
	// No matching definition: fall back to a sensible header.
	r = newReq()
	ApplyAuth(r, nil, AuthConfig{Token: "tok"})
	if r.Header.Get("Authorization") != "Bearer tok" {
		t.Errorf("fallback bearer: %q", r.Header.Get("Authorization"))
	}
}
