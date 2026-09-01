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
