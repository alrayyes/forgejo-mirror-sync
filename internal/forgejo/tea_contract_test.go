package forgejo_test

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/alrayyes/forgejo-mirror-sync/internal/forgejo"
	"github.com/alrayyes/forgejo-mirror-sync/internal/runner"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// These drive the real tea binary against a fake Forgejo, because what tea
// does with an error response is the thing a fake runner can only guess at.
// CI installs the version the Dockerfile pins.
func realTea(t *testing.T, status int, body string) forgejo.Client {
	t.Helper()

	if _, err := exec.LookPath("tea"); err != nil {
		if os.Getenv("CI") != "" {
			t.Fatal("tea isn't on PATH, and CI must run this")
		}
		t.Skip("tea isn't on PATH")
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = io.WriteString(w, body) // a failed write shows up as a failed test
	}))
	t.Cleanup(server.Close)

	dir := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "tea"), 0o700))
	config := "logins:\n- name: fake\n  url: " + server.URL + "\n  token: x\n  default: true\n  user: u\n"
	require.NoError(t, os.WriteFile(filepath.Join(dir, "tea", "config.yml"), []byte(config), 0o600))

	t.Setenv("HOME", dir)
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Chdir(dir) // outside any git checkout tea would read a login from

	return forgejo.Client{Runner: runner.Exec{}}
}

//nolint:paralleltest // t.Setenv and t.Chdir forbid it.
func TestTea_RejectedRequestsAreErrors(t *testing.T) {
	calls := map[string]func(forgejo.Client) error{
		"create": func(c forgejo.Client) error {
			return c.CreateMirror(context.Background(), "u", "widget", "https://example.com/widget.git")
		},
		"archive": func(c forgejo.Client) error {
			return c.SetArchived(context.Background(), "u", "widget", true)
		},
		"list": func(c forgejo.Client) error {
			_, err := c.Repos(context.Background(), "u")

			return fmt.Errorf("listing: %w", err)
		},
	}

	for name, call := range calls {
		t.Run(name, func(t *testing.T) {
			err := call(realTea(t, http.StatusUnprocessableEntity, `{"message":"nope"}`))

			require.Error(t, err)
			assert.Contains(t, err.Error(), "422")
			assert.Contains(t, err.Error(), "nope")
		})
	}
}

//nolint:paralleltest // t.Setenv and t.Chdir forbid it.
func TestTea_AcceptedRequestSucceeds(t *testing.T) {
	client := realTea(t, http.StatusOK, `[]`)

	repos, err := client.Repos(context.Background(), "u")

	require.NoError(t, err)
	assert.Empty(t, repos)
}
