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
	return strings.TrimSuffix(result.String(), "-")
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
		RunE: func(cmd *cobra.Command, args []string) error {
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
				Insecure: insecure,
				Verbose:  verbose,
				DryRun:   dryRun,
				Timeout:  timeout,
			}

			// Also apply security defs from spec level
			secDefs := spec.SecurityDefs

			// Collect parameter values from flags
			params := make(map[string]any)
			for _, p := range op.Parameters {
				if !cmd.Flags().Changed(p.Name) {
					continue
				}
				switch p.Type {
				case "integer":
					v, _ := cmd.Flags().GetInt(p.Name)
					params[p.Name] = v
				case "boolean":
					v, _ := cmd.Flags().GetBool(p.Name)
					params[p.Name] = v
				case "number":
					v, _ := cmd.Flags().GetFloat64(p.Name)
					params[p.Name] = v
				case "array":
					v, _ := cmd.Flags().GetStringSlice(p.Name)
					params[p.Name] = v
				default:
					v, _ := cmd.Flags().GetString(p.Name)
					params[p.Name] = v
				}
			}

			// Build request body
			var body any
			if op.RequestBody != nil {
				// Check for --data flag first
				if data, _ := cmd.Flags().GetString("data"); data != "" {
					body = []byte(data)
				} else if dataFile, _ := cmd.Flags().GetString("data-file"); dataFile != "" {
					fileData, err := os.ReadFile(dataFile)
					if err != nil {
						return fmt.Errorf("reading data file: %w", err)
					}
					body = fileData
				} else {
					// Build body from individual property flags
					bodyMap := make(map[string]any)
					for _, prop := range op.RequestBody.Properties {
						flagName := "body-" + prop.Name
						if !cmd.Flags().Changed(flagName) {
							continue
						}
						switch prop.Type {
						case "integer":
							v, _ := cmd.Flags().GetInt(flagName)
							bodyMap[prop.Name] = v
						case "boolean":
							v, _ := cmd.Flags().GetBool(flagName)
							bodyMap[prop.Name] = v
						case "number":
							v, _ := cmd.Flags().GetFloat64(flagName)
							bodyMap[prop.Name] = v
						default:
							v, _ := cmd.Flags().GetString(flagName)
							// Try to parse as JSON for complex types
							if prop.Type == "object" || prop.Type == "array" {
								var parsed any
								if json.Unmarshal([]byte(v), &parsed) == nil {
									bodyMap[prop.Name] = parsed
									continue
								}
							}
							bodyMap[prop.Name] = v
						}
					}
					if len(bodyMap) > 0 {
						body = bodyMap
					}
				}
			}

			// Use spec-level security defs if operation doesn't define its own
			if len(op.Security) > 0 {
				// Map operation security requirements to security defs
				var opDefs []parser.SecurityDef
				for _, req := range op.Security {
					for _, sd := range secDefs {
						if sd.Name == req.SchemeName {
							opDefs = append(opDefs, sd)
						}
					}
				}
				if len(opDefs) > 0 {
					secDefs = opDefs
				}
			}
			// Set security defs for the executor
			opts.SecurityDefs = secDefs

			ctx := executor.ContextWithStderr(cmd.Context(), cmd.ErrOrStderr())

			respBody, err := executor.Execute(ctx, op, params, body, opts)
			if err != nil {
				return err
			}

			return formatter.Format(respBody, outputFmt, cmd.OutOrStdout())
		},
	}

	addFlags(cmd, op)

	return cmd
}
