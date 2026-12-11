package commands

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// A failed deployment can't be rolled back (the API only rolls back to an
// earlier completed deployment), so the hint printed after a failure must offer
// retry, never rollback.
func TestFollowDeploymentPlain_FailedSuggestsRetryNotRollback(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"identifier":"dep-1","status":"failed","steps":[]}`)) //nolint:errcheck
	}))
	defer srv.Close()

	env, stdout, stderr := testLaunchEnvelope()
	dep, err := followDeploymentPlain(t.Context(), newTestClient(t, srv), env, "my-app", "dep-1")
	require.NoError(t, err)
	require.NotNil(t, dep)
	assert.Equal(t, "failed", dep.Status)

	out := stdout.String() + stderr.String()
	assert.Contains(t, out, "dhq retry dep-1 -p my-app")
	assert.NotContains(t, out, "dhq rollback")
}
