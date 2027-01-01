package main_test

import (
	"testing"

	main "github.com/alrayyes/forgejo-mirror-sync/cmd/forgejo-mirror-sync"
	"github.com/stretchr/testify/assert"
)

// xdg puts macOS config under ~/Library/Application Support, which isn't what
// the README says.
func TestConfigDirs(t *testing.T) {
	t.Parallel()

	const library = "/Users/me/Library/Application Support"

	for name, tc := range map[string]struct {
		goos, env, xdgHome string
		want               []string
	}{
		"macOS uses ~/.config, and still reads the old place": {
			goos: "darwin", xdgHome: library,
			want: []string{"/Users/me/.config", library, "/etc/xdg"},
		},
		"XDG_CONFIG_HOME wins on macOS": {
			goos: "darwin", env: "/elsewhere", xdgHome: "/elsewhere",
			want: []string{"/elsewhere", "/etc/xdg"},
		},
		"a relative XDG_CONFIG_HOME is ignored": {
			goos: "darwin", env: "elsewhere", xdgHome: library,
			want: []string{"/Users/me/.config", library, "/etc/xdg"},
		},
		"Linux is unchanged": {
			goos: "linux", xdgHome: "/Users/me/.config",
			want: []string{"/Users/me/.config", "/etc/xdg"},
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got := main.ConfigDirs(tc.goos, tc.env, "/Users/me", tc.xdgHome, []string{"/etc/xdg"})

			assert.Equal(t, tc.want, got)
		})
	}
}
