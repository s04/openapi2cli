package cmd

import (
	"testing"
	"time"
)

func TestNewRootCmdTimeoutDefault(t *testing.T) {
	got, err := NewRootCmd().PersistentFlags().GetDuration("timeout")
	if err != nil {
		t.Fatal(err)
	}
	if got != 30*time.Second {
		t.Fatalf("timeout = %s, want 30s", got)
	}
}

func TestBoolFlagPresent(t *testing.T) {
	for _, args := range [][]string{{"-k"}, {"--insecure"}, {"--insecure=true"}, {"-k=true"}} {
		if !boolFlagPresent(args, "insecure", "k") {
			t.Fatalf("flag not found in %v", args)
		}
	}
	if boolFlagPresent([]string{"--spec", "sample.yaml"}, "insecure", "k") {
		t.Fatal("reported an absent flag")
	}
	if boolFlagPresent([]string{"--insecure=false"}, "insecure", "k") {
		t.Fatal("reported an explicitly disabled flag")
	}
}

func TestResolveServerURL(t *testing.T) {
	cases := []struct{ server, spec, want string }{
		{"https://api.example.com/v1", "https://x.example.com/openapi.json", "https://api.example.com/v1"},
		{"/api/v3", "https://petstore.example.com/api/v3/openapi.json", "https://petstore.example.com/api/v3"},
		{"v2", "https://h.example.com/docs/openapi.json", "https://h.example.com/docs/v2"},
		{"/api/v3", "./local.json", "/api/v3"},
		{"", "https://h.example.com/openapi.json", ""},
	}
	for _, c := range cases {
		if got := resolveServerURL(c.server, c.spec); got != c.want {
			t.Errorf("resolveServerURL(%q, %q) = %q, want %q", c.server, c.spec, got, c.want)
		}
	}
}

func TestExtractFlag(t *testing.T) {
	args := []string{"--spec=a.json", "--profile", "home", "pet", "list"}
	if got := extractFlag(args, "spec"); got != "a.json" {
		t.Errorf("spec = %q", got)
	}
	if got := extractFlag(args, "profile"); got != "home" {
		t.Errorf("profile = %q", got)
	}
	if got := extractFlag(args, "server"); got != "" {
		t.Errorf("server = %q", got)
	}
}
