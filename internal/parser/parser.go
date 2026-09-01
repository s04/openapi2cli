package parser

import (
	"bytes"
	"fmt"
	"log/slog"
	"os"
	"strings"

	"github.com/pb33f/libopenapi"
)

// Parse reads raw spec bytes and returns a unified APISpec.
func Parse(specBytes []byte) (*APISpec, error) {
	// Fix common spec issues: malformed $ref values missing leading /
	specBytes = fixMalformedRefs(specBytes)

	// Suppress libopenapi's internal error logging
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelError + 1})))

	doc, err := libopenapi.NewDocument(specBytes)
	if err != nil {
		return nil, fmt.Errorf("parsing spec: %w", err)
	}

	version := doc.GetVersion()

	switch {
	case strings.HasPrefix(version, "3."):
		model, errs := doc.BuildV3Model()
		if model == nil && len(errs) > 0 {
			return nil, fmt.Errorf("building OpenAPI 3.x model: %v", errs[0])
		}
		if len(errs) > 0 {
			fmt.Fprintf(os.Stderr, "Warning: %d issue(s) parsing spec (continuing anyway)\n", len(errs))
		}
		return normalizeV3(model), nil

	case strings.HasPrefix(version, "2.") || version == "2.0":
		model, errs := doc.BuildV2Model()
		if model == nil && len(errs) > 0 {
			return nil, fmt.Errorf("building Swagger 2.0 model: %v", errs[0])
		}
		if len(errs) > 0 {
			fmt.Fprintf(os.Stderr, "Warning: %d issue(s) parsing spec (continuing anyway)\n", len(errs))
		}
		return normalizeV2(model), nil

	default:
		return nil, fmt.Errorf("unsupported spec version: %s", version)
	}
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
