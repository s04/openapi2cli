package cmdbuilder

import (
	"github.com/s04/openapi2cli/internal/parser"
	"github.com/spf13/cobra"
)

// addFlags registers cobra flags for an operation's parameters and request body.
func addFlags(cmd *cobra.Command, op parser.Operation) {
	for _, p := range op.Parameters {
		name := p.Name
		desc := p.Description
		if p.Required {
			desc += " (required)"
		}
		if len(p.Enum) > 0 {
			desc += " [" + joinEnum(p.Enum) + "]"
		}

		switch p.Type {
		case "integer":
			cmd.Flags().Int(name, intDefault(p.Default), desc)
		case "boolean":
			cmd.Flags().Bool(name, boolDefault(p.Default), desc)
		case "number":
			cmd.Flags().Float64(name, float64Default(p.Default), desc)
		case "array":
			cmd.Flags().StringSlice(name, nil, desc)
		default:
			cmd.Flags().String(name, stringDefault(p.Default), desc)
		}

		if p.Required {
			cmd.MarkFlagRequired(name)
		}
	}

	// Request body flags
	if op.RequestBody != nil {
		cmd.Flags().String("data", "", "raw JSON request body")
		cmd.Flags().String("data-file", "", "path to file containing request body")

		// Per-property flags
		for _, prop := range op.RequestBody.Properties {
			flagName := "body-" + prop.Name
			desc := prop.Description
			if prop.Required {
				desc += " (required)"
			}
			if len(prop.Enum) > 0 {
				desc += " [" + joinEnum(prop.Enum) + "]"
			}

			switch prop.Type {
			case "integer":
				cmd.Flags().Int(flagName, intDefault(prop.Default), desc)
			case "boolean":
				cmd.Flags().Bool(flagName, boolDefault(prop.Default), desc)
			case "number":
				cmd.Flags().Float64(flagName, float64Default(prop.Default), desc)
			default:
				cmd.Flags().String(flagName, stringDefault(prop.Default), desc)
			}
		}
	}
}

func joinEnum(values []string) string {
	result := ""
	for i, v := range values {
		if i > 0 {
			result += ", "
		}
		result += v
	}
	return result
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
	if f, ok := v.(float64); ok {
		return f
	}
	return 0
}
