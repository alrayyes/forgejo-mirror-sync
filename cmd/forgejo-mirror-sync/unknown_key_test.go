package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/adrg/xdg"
	"github.com/alrayyes/forgejo-mirror-sync/internal/config"
	"github.com/spf13/viper"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Not t.Parallel(): XDG_CONFIG_HOME and xdg's own state are process-wide.
func TestReadConfigFile_StopsOnAnUnknownKey(t *testing.T) {
	home := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", home)
	xdg.Reload()
	t.Cleanup(xdg.Reload)

	path := filepath.Join(home, configRelPath)
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o750))
	require.NoError(t, os.WriteFile(path, []byte("dry-run: true\n"), 0o600))

	_, _, err := readConfigFile(viper.New())

	require.ErrorIs(t, err, config.ErrUnknownKey)
	assert.Contains(t, err.Error(), path)
}
