package cigates_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.yaml.in/yaml/v3"
)

// Dependabot reads only the directories it's told about, so a Dockerfile in one
// it isn't keeps its pin forever, and nothing goes red.
func TestDependabotWatchesEveryDockerfile(t *testing.T) {
	t.Parallel()

	raw, err := os.ReadFile("../../.github/dependabot.yml")
	require.NoError(t, err)

	var config struct {
		Updates []struct {
			Ecosystem   string   `yaml:"package-ecosystem"`
			Directory   string   `yaml:"directory"`
			Directories []string `yaml:"directories"`
		} `yaml:"updates"`
	}
	require.NoError(t, yaml.Unmarshal(raw, &config))

	var watched []string

	for _, update := range config.Updates {
		if update.Ecosystem == "docker" {
			for _, directory := range append(update.Directories, update.Directory) {
				if directory != "" {
					watched = append(watched, filepath.Join("../..", directory))
				}
			}
		}
	}

	tracked, err := exec.CommandContext(t.Context(), "git", "-C", "../..", "ls-files", "*Dockerfile*").Output()
	require.NoError(t, err)
	require.NotEmpty(t, tracked)

	for dockerfile := range strings.FieldsSeq(string(tracked)) {
		assert.Contains(t, watched, filepath.Join("../..", filepath.Dir(dockerfile)),
			"%s has no docker entry", dockerfile)
	}
}
