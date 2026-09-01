package loader

import (
	"crypto/tls"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

// Load reads an OpenAPI/Swagger spec from a file path, URL, or stdin.
func Load(source string, insecure bool) ([]byte, error) {
	if source == "" {
		return nil, fmt.Errorf("no spec source provided; use --spec to specify a file or URL")
	}

	// stdin
	if source == "-" {
		return io.ReadAll(os.Stdin)
	}

	// URL
	if strings.HasPrefix(source, "http://") || strings.HasPrefix(source, "https://") {
		return loadURL(source, insecure)
	}

	// File
	data, err := os.ReadFile(source)
	if err != nil {
		return nil, fmt.Errorf("reading spec file %s: %w", source, err)
	}

	return data, nil
}

func loadURL(url string, insecure bool) ([]byte, error) {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	if insecure {
		transport.TLSClientConfig = &tls.Config{InsecureSkipVerify: true} //nolint:gosec -- explicitly requested by the CLI flag
	}
	client := &http.Client{Timeout: 30 * time.Second, Transport: transport}
	resp, err := client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("fetching spec from %s: %w", url, err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("fetching spec from %s: HTTP %d", url, resp.StatusCode)
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading spec from %s: %w", url, err)
	}

	return data, nil
}
