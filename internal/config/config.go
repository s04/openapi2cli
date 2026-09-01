package config

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// Config represents the application configuration file.
type Config struct {
	DefaultSpec   string              `yaml:"default_spec,omitempty"`
	DefaultFormat string              `yaml:"default_format,omitempty"`
	Profiles      map[string]*Profile `yaml:"profiles,omitempty"`
}

// Profile represents a saved server configuration.
type Profile struct {
	Spec     string       `yaml:"spec,omitempty"`
	Server   string       `yaml:"server,omitempty"`
	Auth     *AuthProfile `yaml:"auth,omitempty"`
	Insecure bool         `yaml:"insecure,omitempty"`
}

// AuthProfile holds authentication settings for a profile.
type AuthProfile struct {
	Type     string `yaml:"type,omitempty"` // basic, bearer, apikey
	Username string `yaml:"username,omitempty"`
	Password string `yaml:"password,omitempty"`
	Token    string `yaml:"token,omitempty"`
	Header   string `yaml:"header,omitempty"`
	Value    string `yaml:"value,omitempty"`
}

// ConfigPath returns the path to the config file.
func ConfigPath() string {
	if xdg := os.Getenv("XDG_CONFIG_HOME"); xdg != "" {
		return filepath.Join(xdg, "openapi2cli", "config.yaml")
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".config", "openapi2cli", "config.yaml")
}

// Load reads the config file. Returns empty config if file doesn't exist.
func Load() (*Config, error) {
	cfg := &Config{
		Profiles: make(map[string]*Profile),
	}

	data, err := os.ReadFile(ConfigPath())
	if err != nil {
		if os.IsNotExist(err) {
			return cfg, nil
		}
		return nil, fmt.Errorf("reading config: %w", err)
	}

	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("parsing config: %w", err)
	}

	if cfg.Profiles == nil {
		cfg.Profiles = make(map[string]*Profile)
	}

	return cfg, nil
}

// Save writes the config to disk.
func Save(cfg *Config) error {
	path := ConfigPath()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return fmt.Errorf("creating config dir: %w", err)
	}

	data, err := yaml.Marshal(cfg)
	if err != nil {
		return fmt.Errorf("marshaling config: %w", err)
	}

	// Profiles may hold credentials; keep the file private to the user.
	return os.WriteFile(path, data, 0o600)
}

// GetProfile returns a profile by name.
func (c *Config) GetProfile(name string) (*Profile, error) {
	p, ok := c.Profiles[name]
	if !ok {
		return nil, fmt.Errorf("profile %q not found", name)
	}
	return p, nil
}

// SetProfile saves a profile.
func (c *Config) SetProfile(name string, p *Profile) {
	c.Profiles[name] = p
}

// DeleteProfile removes a profile.
func (c *Config) DeleteProfile(name string) {
	delete(c.Profiles, name)
}
