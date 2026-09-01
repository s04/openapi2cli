package cmdbuilder

import (
	"fmt"
	"strings"
	"unicode"

	"github.com/s04/openapi2cli/internal/parser"
	"github.com/spf13/cobra"
)

// reservedFlags are names owned by the CLI itself (global flags, body flags,
// cobra built-ins). Spec parameters that would collide get a "param-" prefix
// so they never shadow, for example, the global --token flag.
var reservedFlags = map[string]bool{
	"spec": true, "server": true, "output": true, "profile": true,
	"username": true, "password": true, "token": true, "api-key": true,
	"insecure": true, "verbose": true, "dry-run": true, "timeout": true,
	"help": true, "version": true, "data": true, "data-file": true,
}

// flagName converts a spec parameter or property name into a kebab-case flag
// name: "petId" -> "pet-id", "api_key" -> "api-key", "X-Request-ID" -> "x-request-id".
func flagName(name string) string {
	var b strings.Builder
	prevLower := false
	prevSep := true // suppress a leading separator
	runes := []rune(name)
	for i, r := range runes {
		switch {
		case unicode.IsUpper(r):
			nextLower := i+1 < len(runes) && unicode.IsLower(runes[i+1])
			if !prevSep && (prevLower || nextLower) {
				b.WriteByte('-')
			}
			b.WriteRune(unicode.ToLower(r))
			prevLower, prevSep = false, false
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			b.WriteRune(unicode.ToLower(r))
			prevLower, prevSep = unicode.IsLower(r), false
		default:
			if !prevSep {
				b.WriteByte('-')
			}
			prevLower, prevSep = false, true
		}
	}
	return strings.Trim(b.String(), "-")
}

// uniqueFlagName returns name, made unique against used by appending suffix
// (typically the parameter location) and then a counter.
func uniqueFlagName(name, suffix string, used map[string]bool) string {
	if name == "" {
		name = "param"
	}
	if reservedFlags[name] {
		name = "param-" + name
	}
	candidate := name
	if used[candidate] && suffix != "" {
		candidate = name + "-" + suffix
	}
	for i := 2; used[candidate]; i++ {
		candidate = fmt.Sprintf("%s-%d", name, i)
	}
	used[candidate] = true
	return candidate
}

// operationFlags holds the resolved flag names for an operation, aligned by
// index with op.Parameters and op.RequestBody.Properties.
type operationFlags struct {
	params []string
	body   []string
}

// addFlags registers cobra flags for an operation's parameters and request body
// and returns the flag names it chose.
func addFlags(cmd *cobra.Command, op parser.Operation) operationFlags {
	used := make(map[string]bool)
	names := operationFlags{params: make([]string, len(op.Parameters))}

	for i, p := range op.Parameters {
		name := uniqueFlagName(flagName(p.Name), p.In, used)
		names.params[i] = name

		desc := p.Description
		if p.Required {
			desc += " (required)"
		}
		if len(p.Enum) > 0 {
			desc += " [" + strings.Join(p.Enum, ", ") + "]"
		}

		switch p.Type {
		case "integer":
			cmd.Flags().Int(name, intDefault(p.Default), desc)
		case "boolean":
			cmd.Flags().Bool(name, boolDefault(p.Default), desc)
		case "number":
			cmd.Flags().Float64(name, float64Default(p.Default), desc)
		case "array":
			cmd.Flags().StringArray(name, nil, describe(desc, "(repeatable or comma-separated)"))
		default:
			cmd.Flags().String(name, stringDefault(p.Default), desc)
		}

		if p.Required {
			_ = cmd.MarkFlagRequired(name)
		}
	}

	if op.RequestBody == nil {
		return names
	}

	cmd.Flags().String("data", "", "raw JSON request body")
	cmd.Flags().String("data-file", "", "path to file containing request body")
	used["data"], used["data-file"] = true, true

	names.body = make([]string, len(op.RequestBody.Properties))
	for i, prop := range op.RequestBody.Properties {
		name := uniqueFlagName("body-"+flagName(prop.Name), "", used)
		names.body[i] = name

		desc := prop.Description
		if prop.Required {
			desc += " (required)"
		}
		if len(prop.Enum) > 0 {
			desc += " [" + strings.Join(prop.Enum, ", ") + "]"
		}

		switch prop.Type {
		case "integer":
			cmd.Flags().Int(name, intDefault(prop.Default), desc)
		case "boolean":
			cmd.Flags().Bool(name, boolDefault(prop.Default), desc)
		case "number":
			cmd.Flags().Float64(name, float64Default(prop.Default), desc)
		case "array":
			cmd.Flags().StringArray(name, nil, describe(desc, "(repeatable, comma-separated, or a JSON array)"))
		case "object":
			cmd.Flags().String(name, "", describe(desc, "(JSON object)"))
		default:
			cmd.Flags().String(name, stringDefault(prop.Default), desc)
		}
	}

	return names
}

// describe joins a description with a trailing hint, avoiding a leading space
// when the spec gave no description.
func describe(desc, hint string) string {
	if desc == "" {
		return hint
	}
	return desc + " " + hint
}

// splitListValues expands repeated flag values that may themselves be
// comma-separated ("a,b" or --x a --x b) into one flat list.
func splitListValues(values []string) []string {
	var out []string
	for _, v := range values {
		for _, part := range strings.Split(v, ",") {
			if part = strings.TrimSpace(part); part != "" {
				out = append(out, part)
			}
		}
	}
	return out
}

func stringDefault(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}

func intDefault(v any) int {
	switch n := v.(type) {
	case int:
		return n
	case int64:
		return int(n)
	case float64:
		return int(n)
	}
	return 0
}

func boolDefault(v any) bool {
	if b, ok := v.(bool); ok {
		return b
	}
	return false
}

func float64Default(v any) float64 {
	switch f := v.(type) {
	case float64:
		return f
	case int:
		return float64(f)
	}
	return 0
}
