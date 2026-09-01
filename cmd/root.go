package cmd

import (
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/s04/openapi2cli/internal/cmdbuilder"
	"github.com/s04/openapi2cli/internal/config"
	"github.com/s04/openapi2cli/internal/loader"
	"github.com/s04/openapi2cli/internal/parser"
	"github.com/spf13/cobra"
)

func NewRootCmd() *cobra.Command {
	rootCmd := &cobra.Command{
		Use:     "openapi2cli",
		Short:   "Turn any OpenAPI/Swagger spec into a CLI",
		Long:    "openapi2cli dynamically generates CLI commands from an OpenAPI 3.x or Swagger 2.0 specification.",
		Version: buildVersion(),
		RunE: func(cmd *cobra.Command, args []string) error {
			return cmd.Help()
		},
		// Errors are printed once by Execute; cobra would otherwise print them too.
		SilenceErrors: true,
	}

	// Persistent flags available to all commands
	rootCmd.PersistentFlags().String("spec", "", "path or URL to OpenAPI/Swagger spec file")
	rootCmd.PersistentFlags().String("server", "", "API server base URL (overrides spec)")
	rootCmd.PersistentFlags().StringP("output", "o", "json", "output format: json, yaml, table, raw")
	rootCmd.PersistentFlags().String("profile", "", "use a saved configuration profile")

	// Auth flags
	rootCmd.PersistentFlags().String("username", "", "username for basic auth")
	rootCmd.PersistentFlags().String("password", "", "password for basic auth")
	rootCmd.PersistentFlags().String("token", "", "bearer token for auth")
	rootCmd.PersistentFlags().String("api-key", "", "API key for auth")

	// Connection flags
	rootCmd.PersistentFlags().BoolP("insecure", "k", false, "skip TLS certificate verification")
	rootCmd.PersistentFlags().BoolP("verbose", "v", false, "print request/response details to stderr")
	rootCmd.PersistentFlags().Bool("dry-run", false, "print the HTTP request without executing it")
	rootCmd.PersistentFlags().Duration("timeout", 30*time.Second, "HTTP request timeout")

	// Add config subcommands
	rootCmd.AddCommand(newConfigCmd())

	return rootCmd
}

func Execute() {
	rootCmd := NewRootCmd()

	// Load config
	cfg, _ := config.Load()

	// Extract flags from args before cobra parses them
	profileName := extractFlag(os.Args[1:], "profile")
	specSource := extractFlag(os.Args[1:], "spec")
	serverOverride := extractFlag(os.Args[1:], "server")

	// Apply profile settings
	if profileName != "" && cfg != nil {
		profile, err := cfg.GetProfile(profileName)
		if err != nil {
			fail(err)
		}
		if specSource == "" && profile.Spec != "" {
			specSource = profile.Spec
		}
		if serverOverride == "" && profile.Server != "" {
			// Set the server via the flag default so cobra picks it up
			_ = rootCmd.PersistentFlags().Set("server", profile.Server)
		}
		if profile.Insecure {
			_ = rootCmd.PersistentFlags().Set("insecure", "true")
		}
		if profile.Auth != nil {
			switch profile.Auth.Type {
			case "basic":
				if extractFlag(os.Args[1:], "username") == "" && profile.Auth.Username != "" {
					_ = rootCmd.PersistentFlags().Set("username", profile.Auth.Username)
				}
				if extractFlag(os.Args[1:], "password") == "" && profile.Auth.Password != "" {
					_ = rootCmd.PersistentFlags().Set("password", profile.Auth.Password)
				}
			case "bearer":
				if extractFlag(os.Args[1:], "token") == "" && profile.Auth.Token != "" {
					_ = rootCmd.PersistentFlags().Set("token", profile.Auth.Token)
				}
			case "apikey":
				if extractFlag(os.Args[1:], "api-key") == "" && profile.Auth.Value != "" {
					_ = rootCmd.PersistentFlags().Set("api-key", profile.Auth.Value)
				}
			}
		}
	} else if specSource == "" && cfg != nil && cfg.DefaultSpec != "" {
		specSource = cfg.DefaultSpec
	}

	insecure := boolFlagPresent(os.Args[1:], "insecure", "k")
	if profileInsecure, _ := rootCmd.PersistentFlags().GetBool("insecure"); profileInsecure {
		insecure = true
	}

	// Load and parse spec, build dynamic commands
	if specSource != "" {
		data, err := loader.Load(specSource, insecure)
		if err != nil {
			fail(err)
		}

		apiSpec, err := parser.Parse(data)
		if err != nil {
			fail(err)
		}

		// Use server from spec if not overridden
		if serverOverride == "" {
			serverVal, _ := rootCmd.PersistentFlags().GetString("server")
			if serverVal == "" && len(apiSpec.Servers) > 0 {
				_ = rootCmd.PersistentFlags().Set("server", resolveServerURL(apiSpec.Servers[0].URL, specSource))
			}
		}

		for _, c := range cmdbuilder.BuildCommands(apiSpec) {
			rootCmd.AddCommand(c)
		}
	}

	if err := rootCmd.Execute(); err != nil {
		fail(err)
	}
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "Error:", err)
	os.Exit(1)
}

// resolveServerURL turns a relative server URL from the spec (e.g. "/api/v3")
// into an absolute one, using the spec's own URL as the base when the spec was
// loaded over HTTP. Absolute server URLs are returned unchanged.
func resolveServerURL(serverURL, specSource string) string {
	if serverURL == "" {
		return ""
	}
	server, err := url.Parse(serverURL)
	if err != nil || server.IsAbs() {
		return serverURL
	}
	if !strings.HasPrefix(specSource, "http://") && !strings.HasPrefix(specSource, "https://") {
		return serverURL
	}
	base, err := url.Parse(specSource)
	if err != nil {
		return serverURL
	}
	return base.ResolveReference(server).String()
}

func boolFlagPresent(args []string, longName, shortName string) bool {
	longFlag := "--" + longName
	shortFlag := "-" + shortName
	for _, arg := range args {
		if arg == longFlag || arg == shortFlag {
			return true
		}
		for _, flag := range []string{longFlag, shortFlag} {
			if value, found := strings.CutPrefix(arg, flag+"="); found {
				enabled, err := strconv.ParseBool(value)
				return err == nil && enabled
			}
		}
	}
	return false
}

// extractFlag finds --name value or --name=value in args.
func extractFlag(args []string, name string) string {
	flag := "--" + name
	for i, arg := range args {
		if arg == flag && i+1 < len(args) {
			return args[i+1]
		}
		if len(arg) > len(flag)+1 && arg[:len(flag)+1] == flag+"=" {
			return arg[len(flag)+1:]
		}
	}
	return ""
}
