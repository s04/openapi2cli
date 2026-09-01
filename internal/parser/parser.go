package parser

import (
	"bytes"
	"fmt"
	"io"
	"log/slog"
	"os"
	"strings"

	"github.com/pb33f/libopenapi"
)

// Parse reads raw spec bytes and returns a unified APISpec.
func Parse(specBytes []byte) (*APISpec, error) {
	// Fix common spec issues: malformed $ref values missing leading /
	specBytes = fixMalformedRefs(specBytes)

	// Suppress libopenapi's internal logging; model build errors are surfaced below.
	slog.SetDefault(slog.New(slog.NewTextHandler(io.Discard, nil)))

	doc, err := libopenapi.NewDocument(specBytes)
	if err != nil {
		return nil, fmt.Errorf("parsing spec: %w", err)
	}

	version := doc.GetVersion()

	switch {
	case strings.HasPrefix(version, "3."):
		model, err := doc.BuildV3Model()
		if model == nil {
			return nil, fmt.Errorf("building OpenAPI 3.x model: %w", err)
		}
		warnBuildIssues(err)
		return normalizeV3(model), nil

	case strings.HasPrefix(version, "2."):
		model, err := doc.BuildV2Model()
		if model == nil {
			return nil, fmt.Errorf("building Swagger 2.0 model: %w", err)
		}
		warnBuildIssues(err)
		return normalizeV2(model), nil

	default:
		return nil, fmt.Errorf("unsupported spec version: %q (expected OpenAPI 3.x or Swagger 2.0)", version)
	}
}

// warnBuildIssues reports non-fatal model build problems (e.g. unresolved $refs)
// without aborting, since most of the spec is still usable.
func warnBuildIssues(err error) {
	if err == nil {
		return
	}
	n := strings.Count(err.Error(), "\n") + 1
	fmt.Fprintf(os.Stderr, "Warning: %d issue(s) parsing spec (continuing anyway)\n", n)
}

// fixMalformedRefs fixes common $ref issues in specs.
// Some specs (e.g., TrueNAS) use "#components/schemas/..." instead of "#/components/schemas/..."
func fixMalformedRefs(data []byte) []byte {
	// Fix JSON: "$ref": "#components/ -> "$ref": "#/components/
	data = bytes.ReplaceAll(data, []byte(`"#components/`), []byte(`"#/components/`))
	// Fix YAML: $ref: '#components/ -> $ref: '#/components/
	data = bytes.ReplaceAll(data, []byte(`'#components/`), []byte(`'#/components/`))
	return data
}
