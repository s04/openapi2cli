package cmd

import (
	"fmt"

	"github.com/s04/openapi2cli/internal/config"
	"github.com/spf13/cobra"
	"gopkg.in/yaml.v3"
)

func newConfigCmd() *cobra.Command {
	configCmd := &cobra.Command{
		Use:   "config",
		Short: "Manage configuration and profiles",
	}

	configCmd.AddCommand(newConfigShowCmd())
	configCmd.AddCommand(newConfigListCmd())
	configCmd.AddCommand(newConfigSetProfileCmd())
	configCmd.AddCommand(newConfigDeleteProfileCmd())
	configCmd.AddCommand(newConfigPathCmd())

	return configCmd
}

func newConfigShowCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "show [profile]",
		Short: "Show configuration or a specific profile",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load()
			if err != nil {
				return err
			}

			if len(args) > 0 {
				p, err := cfg.GetProfile(args[0])
				if err != nil {
					return err
				}
				data, _ := yaml.Marshal(p)
				fmt.Fprint(cmd.OutOrStdout(), string(data))
				return nil
			}

			data, _ := yaml.Marshal(cfg)
			fmt.Fprint(cmd.OutOrStdout(), string(data))
			return nil
		},
	}
}

func newConfigListCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List all saved profiles",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load()
			if err != nil {
				return err
			}

			if len(cfg.Profiles) == 0 {
				fmt.Fprintln(cmd.OutOrStdout(), "No profiles configured.")
				fmt.Fprintf(cmd.OutOrStdout(), "Config file: %s\n", config.ConfigPath())
				return nil
			}

			for name, p := range cfg.Profiles {
				server := p.Server
				if server == "" {
					server = "(from spec)"
				}
				authType := "none"
				if p.Auth != nil {
					authType = p.Auth.Type
				}
				fmt.Fprintf(cmd.OutOrStdout(), "%-15s  server=%s  auth=%s\n", name, server, authType)
			}
			return nil
		},
	}
}

func newConfigSetProfileCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "set-profile <name>",
		Short: "Create or update a profile",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load()
			if err != nil {
				return err
			}

			name := args[0]
			p, _ := cfg.GetProfile(name)
			if p == nil {
				p = &config.Profile{}
			}

			if v, _ := cmd.Flags().GetString("spec"); v != "" {
				p.Spec = v
			}
			if v, _ := cmd.Flags().GetString("server"); v != "" {
				p.Server = v
			}
			if v, _ := cmd.Flags().GetBool("insecure"); cmd.Flags().Changed("insecure") {
				p.Insecure = v
			}

			authType, _ := cmd.Flags().GetString("auth-type")
			if authType != "" {
				if p.Auth == nil {
					p.Auth = &config.AuthProfile{}
				}
				p.Auth.Type = authType
			}
			if v, _ := cmd.Flags().GetString("auth-username"); v != "" {
				if p.Auth == nil {
					p.Auth = &config.AuthProfile{Type: "basic"}
				}
				p.Auth.Username = v
			}
			if v, _ := cmd.Flags().GetString("auth-password"); v != "" {
				if p.Auth == nil {
					p.Auth = &config.AuthProfile{Type: "basic"}
				}
				p.Auth.Password = v
			}
			if v, _ := cmd.Flags().GetString("auth-token"); v != "" {
				if p.Auth == nil {
					p.Auth = &config.AuthProfile{Type: "bearer"}
				}
				p.Auth.Token = v
			}
			if v, _ := cmd.Flags().GetString("auth-value"); v != "" {
				if p.Auth == nil {
					p.Auth = &config.AuthProfile{Type: "apikey"}
				}
				p.Auth.Value = v
			}
			if v, _ := cmd.Flags().GetString("auth-header"); v != "" {
				if p.Auth == nil {
					p.Auth = &config.AuthProfile{Type: "apikey"}
				}
				p.Auth.Header = v
			}

			cfg.SetProfile(name, p)
			if err := config.Save(cfg); err != nil {
				return err
			}

			fmt.Fprintf(cmd.OutOrStdout(), "Profile %q saved.\n", name)
			return nil
		},
	}

	cmd.Flags().String("spec", "", "path or URL to spec file")
	cmd.Flags().String("server", "", "server base URL")
	cmd.Flags().Bool("insecure", false, "skip TLS verification")
	cmd.Flags().String("auth-type", "", "auth type: basic, bearer, apikey")
	cmd.Flags().String("auth-username", "", "username for basic auth")
	cmd.Flags().String("auth-password", "", "password for basic auth")
	cmd.Flags().String("auth-token", "", "bearer token")
	cmd.Flags().String("auth-value", "", "API key value")
	cmd.Flags().String("auth-header", "", "API key header name")

	return cmd
}

func newConfigDeleteProfileCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "delete-profile <name>",
		Short: "Delete a profile",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load()
			if err != nil {
				return err
			}

			name := args[0]
			if _, err := cfg.GetProfile(name); err != nil {
				return err
			}

			cfg.DeleteProfile(name)
			if err := config.Save(cfg); err != nil {
				return err
			}

			fmt.Fprintf(cmd.OutOrStdout(), "Profile %q deleted.\n", name)
			return nil
		},
	}
}

func newConfigPathCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "path",
		Short: "Print the config file path",
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Fprintln(cmd.OutOrStdout(), config.ConfigPath())
		},
	}
}
