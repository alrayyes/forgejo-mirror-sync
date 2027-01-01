package cigates_test

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.yaml.in/yaml/v3"
)

type hookJob struct {
	Name string `yaml:"name"`
	Glob any    `yaml:"glob"`
	Run  string `yaml:"run"`
}

type hooks struct {
	Output    []string `yaml:"output"`
	PreCommit struct {
		Jobs []hookJob `yaml:"jobs"`
	} `yaml:"pre-commit"`
	PrePush struct {
		Jobs []hookJob `yaml:"jobs"`
	} `yaml:"pre-push"`
}

func readHooks(t *testing.T) hooks {
	t.Helper()

	raw, err := os.ReadFile("../../lefthook.yml")
	require.NoError(t, err)

	var parsed hooks

	require.NoError(t, yaml.Unmarshal(raw, &parsed))

	return parsed
}

func findJob(t *testing.T, jobs []hookJob, name string) hookJob {
	t.Helper()

	for _, candidate := range jobs {
		if candidate.Name == name {
			return candidate
		}
	}

	require.Failf(t, "missing hook job", "no job named %s", name)

	return hookJob{}
}

func TestHooksPrintOnlyFailures(t *testing.T) {
	t.Parallel()

	assert.Equal(t, []string{"failure"}, readHooks(t).Output)
}

func TestPreCommitJudgesOnlyStagedFiles(t *testing.T) {
	t.Parallel()

	jobs := readHooks(t).PreCommit.Jobs

	// Without --no-globs the config's own globs add the whole tree.
	assert.Contains(t, findJob(t, jobs, "markdownlint").Run, "--no-globs {staged_files}")
	assert.Contains(t, findJob(t, jobs, "sort-package-json").Run, "sort-package-json {staged_files}")
	assert.Contains(t, findJob(t, jobs, "biome").Glob, "json")
}

// lefthook drops deleted files before it matches a glob, so a push that removes
// Go code would skip these. hook-images-test reads the whole tree.
var ungated = []string{"gitleaks", "test", "golangci-lint", "gomod-tidy", "docker-build", "hook-images-test"}

// A job with no glob runs for a push that holds nothing it can judge.
func TestPrePushJobsHaveGlobs(t *testing.T) {
	t.Parallel()

	for _, candidate := range readHooks(t).PrePush.Jobs {
		if slices.Contains(ungated, candidate.Name) {
			assert.Empty(t, candidate.Glob, candidate.Name)

			continue
		}

		assert.NotEmpty(t, candidate.Glob, candidate.Name)
	}
}

// Installing packages runs `prepare`, which installs the hooks on a runner too.
// LEFTHOOK=0 keeps them from running.
func TestWorkflowsInstallWithoutHooks(t *testing.T) {
	t.Parallel()

	paths, err := filepath.Glob("../../.github/workflows/*.yml")
	require.NoError(t, err)
	require.NotEmpty(t, paths)

	for _, path := range paths {
		raw, err := os.ReadFile(filepath.Clean(path))
		require.NoError(t, err)

		var workflow struct {
			Env  map[string]string `yaml:"env"`
			Jobs map[string]struct {
				Env   map[string]string `yaml:"env"`
				Steps []struct {
					Run string            `yaml:"run"`
					Env map[string]string `yaml:"env"`
				} `yaml:"steps"`
			} `yaml:"jobs"`
		}

		require.NoError(t, yaml.Unmarshal(raw, &workflow))

		for name, definition := range workflow.Jobs {
			for _, step := range definition.Steps {
				if !strings.Contains(step.Run, "bun install") {
					continue
				}

				off := workflow.Env["LEFTHOOK"] + definition.Env["LEFTHOOK"] + step.Env["LEFTHOOK"]
				assert.Equal(t, "0", off, "%s: job %s", path, name)
			}
		}
	}
}
