package formatter

import (
	"bytes"
	"strings"
	"testing"
)

func format(t *testing.T, body, kind string) string {
	t.Helper()
	var buf bytes.Buffer
	if err := Format([]byte(body), kind, &buf); err != nil {
		t.Fatalf("Format(%s): %v", kind, err)
	}
	return buf.String()
}

func TestFormat(t *testing.T) {
	list := `[{"name":"a","size":1},{"name":"b","size":22}]`

	if got := format(t, `{"b":1,"a":"x"}`, "json"); got != "{\n  \"a\": \"x\",\n  \"b\": 1\n}\n" {
		t.Errorf("json:\n%s", got)
	}
	if got := format(t, `{"a":"x"}`, ""); !strings.Contains(got, `"a": "x"`) {
		t.Errorf("empty format should default to json:\n%s", got)
	}
	if got := format(t, `{"a":"x","list":[1,2]}`, "yaml"); got != "a: x\nlist:\n    - 1\n    - 2\n" {
		t.Errorf("yaml:\n%q", got)
	}
	if got := format(t, list, "table"); !strings.HasPrefix(got, "name  size\n----  ----\na     1\nb     22\n") {
		t.Errorf("table:\n%s", got)
	}
	if got := format(t, `{"key":"v","longer":2}`, "table"); got != "key     v\nlonger  2\n" {
		t.Errorf("object table:\n%q", got)
	}
	if got := format(t, `[]`, "table"); got != "(empty)\n" {
		t.Errorf("empty table: %q", got)
	}
	if got := format(t, "not json", "raw"); got != "not json\n" {
		t.Errorf("raw: %q", got)
	}
	if got := format(t, "not json", "json"); got != "not json" {
		t.Errorf("non-JSON body should pass through: %q", got)
	}
	var buf bytes.Buffer
	if err := Format([]byte("{}"), "xml", &buf); err == nil {
		t.Error("expected error for unsupported format")
	}
}
