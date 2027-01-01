package main_test

import (
	"bytes"
	"path/filepath"
	"testing"

	"github.com/adrg/xdg"
	main "github.com/alrayyes/forgejo-mirror-sync/cmd/forgejo-mirror-sync"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Runs the real command, so that each line is checked on the stream a shell
// would see it on.
//
// Not t.Parallel(): it changes PATH and reloads the XDG directories.
func TestRootCommand_SplitsResultsFromDiagnostics(t *testing.T) {
	bin, err := filepath.Abs("testdata/bin")
	require.NoError(t, err)
	t.Setenv("PATH", bin)
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_DIRS", t.TempDir())
	xdg.Reload()
	t.Cleanup(xdg.Reload)

	var out, errOut bytes.Buffer
	cmd := main.NewRootCmd()
	cmd.SetArgs([]string{"--yes", "--verbose"})
	cmd.SetOut(&out)
	cmd.SetErr(&errOut)

	require.Error(t, cmd.Execute())

	results := []string{"create: new-ok", "created mirror: new-ok", "archived=true: old-ok"}
	diagnostics := []string{
		"wrote defaults to",
		"running: tea api -X POST",
		"running: tea api -X PATCH",
		"failed to create mirror for new-bad",
		"failed to set archived=true for old-bad",
	}
	for _, line := range results {
		assert.Contains(t, out.String(), line)
		assert.NotContains(t, errOut.String(), "  "+line+"\n")
	}
	for _, line := range diagnostics {
		assert.Contains(t, errOut.String(), line)
		assert.NotContains(t, out.String(), line)
	}
}
