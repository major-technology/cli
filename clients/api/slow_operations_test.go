package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func init() {
	testTokenOverride = "test-token"
}

// newTestServer spins an httptest server and points a Client at it. Requests
// authenticate with the keyring token; tests bypass auth via testTokenOverride
// so doRequest's auth path still runs, but against the stub token.
func newTestServer(t *testing.T, wantMethod, wantPath string, status int, respBody any) (*httptest.Server, *Client) {
	t.Helper()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != wantMethod {
			t.Errorf("method = %s, want %s", r.Method, wantMethod)
		}
		if r.URL.RequestURI() != wantPath {
			t.Errorf("path = %s, want %s", r.URL.RequestURI(), wantPath)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer test-token" {
			t.Errorf("Authorization header = %q, want %q", got, "Bearer test-token")
		}
		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(respBody)
	}))
	t.Cleanup(srv.Close)

	return srv, NewClient(srv.URL)
}

func TestListSlowOperationsUsesInvocationAggregatesRoute(t *testing.T) {
	for _, tc := range []struct {
		name       string
		includeAll bool
		path       string
	}{
		{"slow", false, "/applications/app-1/resource-invocation-aggregates?executionEnvironment=coding-session&windowDays=30"},
		{"all", true, "/applications/app-1/resource-invocation-aggregates?executionEnvironment=coding-session&minP95Ms=0&windowDays=30"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, client := newTestServer(t, "GET", tc.path, 200, ListSlowOperationsResponse{Operations: []SlowOperation{}})
			_, err := client.ListSlowOperations("app-1", ListSlowOperationsRequest{
				ExecutionEnvironment: "coding-session",
				WindowDays:           30,
				IncludeAll:           tc.includeAll,
			})
			if err != nil {
				t.Fatal(err)
			}
		})
	}
}
