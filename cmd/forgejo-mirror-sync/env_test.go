package main_test

import (
	"os"
	"strings"
	"testing"
)

// TestMain drops the tool's own variables, so a developer's settings can't
// change what a test sees.
func TestMain(m *testing.M) {
	for _, entry := range os.Environ() {
		if name, _, _ := strings.Cut(entry, "="); strings.HasPrefix(name, "FORGEJO_MIRROR_SYNC_") {
			_ = os.Unsetenv(name)
		}
	}

	os.Exit(m.Run())
}
