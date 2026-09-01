package cmdbuilder

import (
	"testing"

	"github.com/s04/openapi2cli/internal/parser"
)

func TestCommandName(t *testing.T) {
	tests := map[string]string{
		"two words":            "two-words",
		"Available Page Rules": "available-page-rules",
		"many / separators":    "many-separators",
		"snake_case":           "snake_case",
		"  padded  ":           "padded",
	}
	for input, want := range tests {
		if got := commandName(input); got != want {
			t.Errorf("commandName(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestFlagName(t *testing.T) {
	tests := map[string]string{
		"petId":        "pet-id",
		"api_key":      "api-key",
		"X-Request-ID": "x-request-id",
		"HTTPStatus":   "http-status",
		"status":       "status",
		".id":          "id",
		"ipv6Address":  "ipv6-address",
	}
	for input, want := range tests {
		if got := flagName(input); got != want {
			t.Errorf("flagName(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestUniqueFlagName(t *testing.T) {
	used := map[string]bool{}
	if got := uniqueFlagName("token", "query", used); got != "param-token" {
		t.Errorf("reserved name should be prefixed, got %q", got)
	}
	if got := uniqueFlagName("id", "path", used); got != "id" {
		t.Errorf("got %q", got)
	}
	if got := uniqueFlagName("id", "query", used); got != "id-query" {
		t.Errorf("duplicate should get location suffix, got %q", got)
	}
	if got := uniqueFlagName("id", "query", used); got != "id-2" {
		t.Errorf("third duplicate should get a counter, got %q", got)
	}
	if got := uniqueFlagName("", "", used); got != "param" {
		t.Errorf("empty name should become param, got %q", got)
	}
}

func TestBuildCommands_FlagsFromSpec(t *testing.T) {
	spec := &parser.APISpec{
		Resources: []parser.Resource{{
			Name: "Pet Store",
			Operations: []parser.Operation{{
				ID: "add-pet", Method: "POST", Path: "/pet",
				Parameters: []parser.Parameter{
					{Name: "petId", In: "path", Type: "integer", Required: true},
					{Name: "petId", In: "query", Type: "string"},
					{Name: "tags", In: "query", Type: "array"},
					{Name: "token", In: "header", Type: "string"},
				},
				RequestBody: &parser.RequestBody{Properties: []parser.Property{
					{Name: "photoUrls", Type: "array"},
					{Name: "category", Type: "object"},
					{Name: "name", Type: "string", Default: "x"},
				}},
			}},
		}},
	}
	cmds := BuildCommands(spec)
	if len(cmds) != 1 || cmds[0].Use != "pet-store" {
		t.Fatalf("resource command = %+v", cmds)
	}
	op := cmds[0].Commands()[0]
	if op.Use != "add-pet" {
		t.Fatalf("operation command = %q", op.Use)
	}
	want := map[string]string{
		"pet-id":          "int",
		"pet-id-query":    "string",
		"tags":            "stringArray",
		"param-token":     "string",
		"body-photo-urls": "stringArray",
		"body-category":   "string",
		"body-name":       "string",
		"data":            "string",
		"data-file":       "string",
	}
	for name, typ := range want {
		f := op.Flags().Lookup(name)
		if f == nil {
			t.Errorf("flag --%s missing", name)
			continue
		}
		if f.Value.Type() != typ {
			t.Errorf("flag --%s type = %s, want %s", name, f.Value.Type(), typ)
		}
	}
	if op.Flags().Lookup("token") != nil {
		t.Error("spec parameter must not shadow the global --token flag on the operation")
	}
	if got := op.Flags().Lookup("body-name").DefValue; got != "x" {
		t.Errorf("default not applied: %q", got)
	}
}

func TestSplitListValues(t *testing.T) {
	got := splitListValues([]string{"a,b", " c ", "", "d"})
	if len(got) != 4 || got[0] != "a" || got[2] != "c" || got[3] != "d" {
		t.Errorf("splitListValues = %q", got)
	}
}
