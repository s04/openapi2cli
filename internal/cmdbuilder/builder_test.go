package cmdbuilder

import "testing"

func TestCommandName(t *testing.T) {
	tests := map[string]string{
		"two words":         "two-words",
		"many / separators": "many-separators",
		"snake_case":        "snake_case",
		"  padded  ":        "padded",
	}
	for input, want := range tests {
		if got := commandName(input); got != want {
			t.Errorf("commandName(%q) = %q, want %q", input, got, want)
		}
	}
}
