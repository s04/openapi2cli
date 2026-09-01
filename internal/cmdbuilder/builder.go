package cmdbuilder

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"unicode"

	"github.com/s04/openapi2cli/internal/executor"
	"github.com/s04/openapi2cli/internal/formatter"
	"github.com/s04/openapi2cli/internal/parser"
	"github.com/spf13/cobra"
)

func commandName(name string) string {
	var result strings.Builder
	separator := false
	for _, r := range name {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_' {
			result.WriteRune(r)
			separator = false
		} else if result.Len() > 0 && !separator {
			result.WriteByte('-')
			separator = true
		}
	}
	return strings.ToLower(strings.TrimSuffix(result.String(), "-"))
}

// BuildCommands creates cobra subcommands from a parsed APISpec.
func BuildCommands(spec *parser.APISpec) []*cobra.Command {
	var commands []*cobra.Command

	for _, res := range spec.Resources {
		resourceCmd := &cobra.Command{
			Use:   commandName(res.Name),
			Short: fmt.Sprintf("Operations for %s", res.Name),
		}
		if res.Description != "" {
			resourceCmd.Long = res.Description
		}

		for _, op := range res.Operations {
			opCmd := buildOperationCmd(op, spec)
			resourceCmd.AddCommand(opCmd)
		}

		commands = append(commands, resourceCmd)
	}

	return commands
}

func buildOperationCmd(op parser.Operation, spec *parser.APISpec) *cobra.Command {
	cmd := &cobra.Command{
		Use:   op.ID,
		Short: op.Summary,
		Long:  op.Description,
	}

	flags := addFlags(cmd, op)

	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		// Flags parsed fine; anything that fails from here on is a runtime
		// error, so don't drown it in usage text.
		cmd.SilenceUsage = true

		serverURL, _ := cmd.Flags().GetString("server")
		outputFmt, _ := cmd.Flags().GetString("output")
		username, _ := cmd.Flags().GetString("username")
		password, _ := cmd.Flags().GetString("password")
		token, _ := cmd.Flags().GetString("token")
		apiKey, _ := cmd.Flags().GetString("api-key")
		insecure, _ := cmd.Flags().GetBool("insecure")
		verbose, _ := cmd.Flags().GetBool("verbose")
		dryRun, _ := cmd.Flags().GetBool("dry-run")
		timeout, _ := cmd.Flags().GetDuration("timeout")

		opts := executor.Options{
			ServerURL: serverURL,
			Auth: executor.AuthConfig{
				Username: username,
				Password: password,
				Token:    token,
				APIKey:   apiKey,
			},
			Insecure:     insecure,
			Verbose:      verbose,
			DryRun:       dryRun,
			Timeout:      timeout,
			SecurityDefs: securityDefsFor(op, spec),
		}

		params := collectParams(cmd, op, flags.params)

		body, err := collectBody(cmd, op, flags.body)
		if err != nil {
			return err
		}

		ctx := executor.ContextWithStderr(cmd.Context(), cmd.ErrOrStderr())

		respBody, err := executor.Execute(ctx, op, params, body, opts)
		if err != nil {
			return err
		}

		return formatter.Format(respBody, outputFmt, cmd.OutOrStdout())
	}

	return cmd
}

// securityDefsFor returns the security definitions that apply to op: the ones
// its own security requirements reference, or all spec-level ones otherwise.
func securityDefsFor(op parser.Operation, spec *parser.APISpec) []parser.SecurityDef {
	if len(op.Security) == 0 {
		return spec.SecurityDefs
	}
	var defs []parser.SecurityDef
	for _, req := range op.Security {
		for _, sd := range spec.SecurityDefs {
			if sd.Name == req.SchemeName {
				defs = append(defs, sd)
			}
		}
	}
	if len(defs) == 0 {
		return spec.SecurityDefs
	}
	return defs
}

// collectParams reads the parameter flags that were explicitly set, keyed by
// the spec parameter name.
func collectParams(cmd *cobra.Command, op parser.Operation, names []string) map[string]any {
	params := make(map[string]any)
	for i, p := range op.Parameters {
		name := names[i]
		if !cmd.Flags().Changed(name) {
			continue
		}
		switch p.Type {
		case "integer":
			v, _ := cmd.Flags().GetInt(name)
			params[p.Name] = v
		case "boolean":
			v, _ := cmd.Flags().GetBool(name)
			params[p.Name] = v
		case "number":
			v, _ := cmd.Flags().GetFloat64(name)
			params[p.Name] = v
		case "array":
			v, _ := cmd.Flags().GetStringArray(name)
			params[p.Name] = splitListValues(v)
		default:
			v, _ := cmd.Flags().GetString(name)
			params[p.Name] = v
		}
	}
	return params
}

// collectBody builds the request body from --data, --data-file, or the
// individual --body-* flags, in that order of precedence.
func collectBody(cmd *cobra.Command, op parser.Operation, names []string) (any, error) {
	if op.RequestBody == nil {
		return nil, nil
	}

	if data, _ := cmd.Flags().GetString("data"); data != "" {
		return []byte(data), nil
	}
	if dataFile, _ := cmd.Flags().GetString("data-file"); dataFile != "" {
		fileData, err := os.ReadFile(dataFile)
		if err != nil {
			return nil, fmt.Errorf("reading data file: %w", err)
		}
		return fileData, nil
	}

	bodyMap := make(map[string]any)
	for i, prop := range op.RequestBody.Properties {
		name := names[i]
		if !cmd.Flags().Changed(name) {
			continue
		}
		switch prop.Type {
		case "integer":
			v, _ := cmd.Flags().GetInt(name)
			bodyMap[prop.Name] = v
		case "boolean":
			v, _ := cmd.Flags().GetBool(name)
			bodyMap[prop.Name] = v
		case "number":
			v, _ := cmd.Flags().GetFloat64(name)
			bodyMap[prop.Name] = v
		case "array":
			v, _ := cmd.Flags().GetStringArray(name)
			// A single JSON array literal is passed through for non-string
			// element types; otherwise values are split on commas.
			if len(v) == 1 && strings.HasPrefix(strings.TrimSpace(v[0]), "[") {
				var parsed []any
				if err := json.Unmarshal([]byte(v[0]), &parsed); err != nil {
					return nil, fmt.Errorf("--%s: expected a JSON array: %w", name, err)
				}
				bodyMap[prop.Name] = parsed
				continue
			}
			bodyMap[prop.Name] = splitListValues(v)
		case "object":
			v, _ := cmd.Flags().GetString(name)
			var parsed any
			if err := json.Unmarshal([]byte(v), &parsed); err != nil {
				return nil, fmt.Errorf("--%s: expected a JSON object: %w", name, err)
			}
			bodyMap[prop.Name] = parsed
		default:
			v, _ := cmd.Flags().GetString(name)
			bodyMap[prop.Name] = v
		}
	}
	if len(bodyMap) == 0 {
		return nil, nil
	}
	return bodyMap, nil
}
