package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/adrg/xdg"
	"github.com/spf13/viper"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// A symlink to itself can't be reached by anyone, root included, which a
// directory with no permissions can't promise.
//
// Not t.Parallel(): XDG_CONFIG_HOME and xdg's own state are process-wide.
func TestReadConfigFile_StopsOnAnUnreachableFile(t *testing.T) {
	home := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", home)
	t.Setenv("XDG_CONFIG_DIRS", t.TempDir())
	xdg.Reload()
	t.Cleanup(xdg.Reload)

	dir := filepath.Dir(filepath.Join(home, configRelPath))
	require.NoError(t, os.Symlink(dir, dir))

	_, _, err := readConfigFile(viper.New())

	require.Error(t, err)
	assert.Contains(t, err.Error(), filepath.Join(home, configRelPath))
}

// A link that points nowhere is a config file someone meant to be read.
//
// Not t.Parallel(), as above.
func TestReadConfigFile_StopsOnADanglingLink(t *testing.T) {
	for name, link := range map[string]func(path string) string{
		"the file":             func(path string) string { return path },
		"its directory":        filepath.Dir,
		"the config directory": func(path string) string { return filepath.Dir(filepath.Dir(path)) },
	} {
		t.Run(name, func(t *testing.T) {
			home := filepath.Join(t.TempDir(), "config")
			t.Setenv("XDG_CONFIG_HOME", home)
			t.Setenv("XDG_CONFIG_DIRS", t.TempDir())
			xdg.Reload()
			t.Cleanup(xdg.Reload)

			at := link(filepath.Join(home, configRelPath))
			require.NoError(t, os.MkdirAll(filepath.Dir(at), 0o750))
			require.NoError(t, os.Symlink(filepath.Join(t.TempDir(), "gone"), at))

			_, _, err := readConfigFile(viper.New())

			require.Error(t, err)
			assert.Contains(t, err.Error(), filepath.Join(home, configRelPath))
		})
	}
}

// Not t.Parallel(), as above.
func TestReadConfigFile_WithoutOne(t *testing.T) {
	for name, setUp := range map[string]func(t *testing.T, home string){
		"nothing there": func(*testing.T, string) {},
		"a working link to an empty directory": func(t *testing.T, home string) {
			t.Helper()
			require.NoError(t, os.Symlink(t.TempDir(), filepath.Dir(filepath.Join(home, configRelPath))))
		},
		"a file where the directory would be": func(t *testing.T, home string) {
			t.Helper()
			require.NoError(t, os.WriteFile(filepath.Dir(filepath.Join(home, configRelPath)), nil, 0o600))
		},
	} {
		t.Run(name, func(t *testing.T) {
			home := t.TempDir()
			t.Setenv("XDG_CONFIG_HOME", home)
			t.Setenv("XDG_CONFIG_DIRS", t.TempDir())
			xdg.Reload()
			t.Cleanup(xdg.Reload)
			setUp(t, home)

			_, found, err := readConfigFile(viper.New())

			require.NoError(t, err)
			assert.False(t, found)
		})
	}
}

// Not t.Parallel(), as above.
func TestReadConfigFile_FindsTheSystemWideFile(t *testing.T) {
	system := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_DIRS", system)
	xdg.Reload()
	t.Cleanup(xdg.Reload)

	path := filepath.Join(system, configRelPath)
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o750))
	require.NoError(t, os.WriteFile(path, []byte("dry_run: true\n"), 0o600))

	found, ok, err := readConfigFile(viper.New())

	require.NoError(t, err)
	assert.True(t, ok)
	assert.Equal(t, path, found)
}
