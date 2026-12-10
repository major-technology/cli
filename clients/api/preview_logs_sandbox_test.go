package api

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestPreviewLogsNameTheSandboxOnlyInsideOne(t *testing.T) {
	prevOverride := testTokenOverride
	testTokenOverride = "test-token"
	t.Cleanup(func() { testTokenOverride = prevOverride })

	var got []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = append(got, r.URL.Query().Get("sandboxSessionId"))
		_, _ = w.Write([]byte("{}"))
	}))
	t.Cleanup(srv.Close)

	client := NewClient(srv.URL)

	t.Setenv(sandboxSessionIDEnv, "")
	if _, err := client.GetPreviewLogs("app-1", GetApplicationLogsRequest{}); err != nil {
		t.Fatal(err)
	}

	t.Setenv(sandboxSessionIDEnv, "sandbox-1")
	if _, err := client.GetPreviewLogs("app-1", GetApplicationLogsRequest{}); err != nil {
		t.Fatal(err)
	}

	if len(got) != 2 || got[0] != "" || got[1] != "sandbox-1" {
		t.Fatalf("sandboxSessionId per request = %q, want [\"\" \"sandbox-1\"]", got)
	}
}
