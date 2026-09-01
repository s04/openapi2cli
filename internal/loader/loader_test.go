package loader

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestLoadHTTPSInsecure(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("spec"))
	}))
	defer server.Close()

	if _, err := Load(server.URL, false); err == nil {
		t.Fatal("Load succeeded without trusting the test certificate")
	}
	got, err := Load(server.URL, true)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "spec" {
		t.Fatalf("Load returned %q, want %q", got, "spec")
	}
}
