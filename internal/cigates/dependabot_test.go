package cigates_test

import (
	"os"
	"path/filepath"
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
			Ecosystem string `yaml:"package-ecosystem"`
			Directory string `yaml:"directory"`
		} `yaml:"updates"`
	}
	require.NoError(t, yaml.Unmarshal(raw, &config))

	var watched []string

	for _, update := range config.Updates {
		if update.Ecosystem == "docker" {
			watched = append(watched, filepath.Join("../..", update.Directory))
		}
	}

	for _, pattern := range []string{"../../Dockerfile", "../../.github/*/Dockerfile"} {
		found, err := filepath.Glob(pattern)
		require.NoError(t, err)
		require.NotEmpty(t, found, pattern)

		for _, dockerfile := range found {
			assert.Contains(t, watched, filepath.Dir(dockerfile), "%s has no docker entry", dockerfile)
		}
	}
}
