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
		goos, xdgHome string
		want          []string
	}{
		"macOS uses ~/.config, and still reads the old place": {
			goos: "darwin", xdgHome: library,
			want: []string{"/Users/me/.config", library, "/etc/xdg"},
		},
		"XDG_CONFIG_HOME wins on macOS": {
			goos: "darwin", xdgHome: "/elsewhere",
			want: []string{"/elsewhere", "/etc/xdg"},
		},
		// xdg expands ~ and $HOME before this sees the value.
		"XDG_CONFIG_HOME written as ~/cfg wins too": {
			goos: "darwin", xdgHome: "/Users/me/cfg",
			want: []string{"/Users/me/cfg", "/etc/xdg"},
		},
		"Linux is unchanged": {
			goos: "linux", xdgHome: "/Users/me/.config",
			want: []string{"/Users/me/.config", "/etc/xdg"},
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got := main.ConfigDirs(tc.goos, "/Users/me", tc.xdgHome, []string{"/etc/xdg"})

			assert.Equal(t, tc.want, got)
		})
	}
}

// init refuses only where a new file would hide the user's own old one. A
// system-wide config is there to be overridden.
func TestShadowsUserConfig(t *testing.T) {
	t.Parallel()

	const (
		target  = "/Users/me/.config/forgejo-mirror-sync/config.yaml"
		library = "/Users/me/Library/Application Support"
	)

	assert.True(t, main.ShadowsUserConfig(target, library+"/forgejo-mirror-sync/config.yaml", library))
	assert.False(t, main.ShadowsUserConfig(target, "/etc/xdg/forgejo-mirror-sync/config.yaml", library))
	assert.False(t, main.ShadowsUserConfig(target, target, "/Users/me/.config"))
}
