package executor

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/s04/openapi2cli/internal/parser"
)

// Options holds execution configuration.
type Options struct {
	ServerURL    string
	Auth         AuthConfig
	SecurityDefs []parser.SecurityDef
	Insecure     bool
	Verbose      bool
	DryRun       bool
	Timeout      time.Duration
}

// Execute builds and sends an HTTP request for the given operation.
func Execute(ctx context.Context, op parser.Operation, params map[string]any, body any, opts Options) ([]byte, error) {
	if opts.ServerURL == "" {
		return nil, fmt.Errorf("no server URL specified; use --server flag")
	}

	// Build the path by substituting path parameters
	path := op.Path
	queryParams := url.Values{}

	for _, p := range op.Parameters {
		val, ok := params[p.Name]
		if !ok {
			continue
		}

		switch p.In {
		case "path":
			path = strings.ReplaceAll(path, "{"+p.Name+"}", fmt.Sprintf("%v", val))
		case "query":
			switch v := val.(type) {
			case []string:
				for _, s := range v {
					queryParams.Add(p.Name, s)
				}
			default:
				queryParams.Set(p.Name, fmt.Sprintf("%v", v))
			}
		}
	}

	// Build full URL
	fullURL := strings.TrimRight(opts.ServerURL, "/") + path
	if len(queryParams) > 0 {
		fullURL += "?" + queryParams.Encode()
	}

	// Build request body
	var bodyReader io.Reader
	if body != nil {
		switch v := body.(type) {
		case []byte:
			bodyReader = bytes.NewReader(v)
		case string:
			bodyReader = strings.NewReader(v)
		default:
			jsonBody, err := json.Marshal(v)
			if err != nil {
				return nil, fmt.Errorf("marshaling request body: %w", err)
			}
			bodyReader = bytes.NewReader(jsonBody)
		}
	}

	req, err := http.NewRequestWithContext(ctx, op.Method, fullURL, bodyReader)
	if err != nil {
		return nil, fmt.Errorf("building request: %w", err)
	}

	// Set content type for request body
	if body != nil {
		contentType := "application/json"
		if op.RequestBody != nil && op.RequestBody.ContentType != "" {
			contentType = op.RequestBody.ContentType
		}
		req.Header.Set("Content-Type", contentType)
	}

	// Set header parameters
	for _, p := range op.Parameters {
		if p.In == "header" {
			if val, ok := params[p.Name]; ok {
				req.Header.Set(p.Name, fmt.Sprintf("%v", val))
			}
		}
	}

	// Apply authentication
	ApplyAuth(req, opts.SecurityDefs, opts.Auth)

	// Dry run: print the request and return
	if opts.DryRun {
		return formatDryRun(req, body), nil
	}

	// Verbose: print request details
	if opts.Verbose {
		fmt.Fprintf(ctx.Value(stderrKey{}).(io.Writer), "> %s %s\n", req.Method, req.URL)
		for k, v := range req.Header {
			fmt.Fprintf(ctx.Value(stderrKey{}).(io.Writer), "> %s: %s\n", k, strings.Join(v, ", "))
		}
		fmt.Fprintln(ctx.Value(stderrKey{}).(io.Writer))
	}

	// Build HTTP client
	transport := &http.Transport{}
	if opts.Insecure {
		transport.TLSClientConfig = &tls.Config{InsecureSkipVerify: true}
	}
	timeout := opts.Timeout
	if timeout <= 0 {
		timeout = 30 * time.Second
	}
	client := &http.Client{
		Timeout:   timeout,
		Transport: transport,
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("executing request: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	// Verbose: print response headers
	if opts.Verbose {
		fmt.Fprintf(ctx.Value(stderrKey{}).(io.Writer), "< HTTP/%d.%d %s\n", resp.ProtoMajor, resp.ProtoMinor, resp.Status)
		for k, v := range resp.Header {
			fmt.Fprintf(ctx.Value(stderrKey{}).(io.Writer), "< %s: %s\n", k, strings.Join(v, ", "))
		}
		fmt.Fprintln(ctx.Value(stderrKey{}).(io.Writer))
	}

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading response: %w", err)
	}

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(respBody))
	}

	return respBody, nil
}

type stderrKey struct{}

// ContextWithStderr adds a stderr writer to the context for verbose output.
func ContextWithStderr(ctx context.Context, w io.Writer) context.Context {
	return context.WithValue(ctx, stderrKey{}, w)
}

func formatDryRun(req *http.Request, body any) []byte {
	var buf bytes.Buffer
	fmt.Fprintf(&buf, "%s %s\n", req.Method, req.URL)
	for k, v := range req.Header {
		fmt.Fprintf(&buf, "%s: %s\n", k, strings.Join(v, ", "))
	}
	if body != nil {
		fmt.Fprintln(&buf)
		switch v := body.(type) {
		case []byte:
			buf.Write(v)
		case string:
			buf.WriteString(v)
		default:
			jsonBody, _ := json.MarshalIndent(v, "", "  ")
			buf.Write(jsonBody)
		}
		fmt.Fprintln(&buf)
	}
	return buf.Bytes()
}
