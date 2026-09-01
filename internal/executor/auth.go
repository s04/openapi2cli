package executor

import (
	"encoding/base64"
	"net/http"

	"github.com/s04/openapi2cli/internal/parser"
)

// AuthConfig holds authentication credentials.
type AuthConfig struct {
	Username string
	Password string
	Token    string
	APIKey   string
}

// ApplyAuth sets authentication headers on the request based on the spec's security definitions.
func ApplyAuth(req *http.Request, secDefs []parser.SecurityDef, auth AuthConfig) {
	// If explicit credentials are provided, try to match them to security defs
	for _, sd := range secDefs {
		switch {
		case sd.Type == "http" && sd.Scheme == "basic" && auth.Username != "":
			creds := base64.StdEncoding.EncodeToString([]byte(auth.Username + ":" + auth.Password))
			req.Header.Set("Authorization", "Basic "+creds)
			return

		case sd.Type == "http" && sd.Scheme == "bearer" && auth.Token != "":
			req.Header.Set("Authorization", "Bearer "+auth.Token)
			return

		case sd.Type == "apiKey" && auth.APIKey != "":
			switch sd.In {
			case "header":
				req.Header.Set(sd.ParamName, auth.APIKey)
			case "query":
				q := req.URL.Query()
				q.Set(sd.ParamName, auth.APIKey)
				req.URL.RawQuery = q.Encode()
			default:
				continue
			}
			return
		}
	}

	// Fallback: if no security defs matched but credentials were provided, apply sensibly
	if auth.Username != "" {
		creds := base64.StdEncoding.EncodeToString([]byte(auth.Username + ":" + auth.Password))
		req.Header.Set("Authorization", "Basic "+creds)
	} else if auth.Token != "" {
		req.Header.Set("Authorization", "Bearer "+auth.Token)
	} else if auth.APIKey != "" {
		req.Header.Set("Authorization", auth.APIKey)
	}
}
