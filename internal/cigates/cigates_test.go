// Package cigates_test checks the workflows' gating, which no workflow run
// exercises until the changes job actually fails.
package cigates_test

import (
	"os"
	"os/exec"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.yaml.in/yaml/v3"
)

type step struct {
	ID  string `yaml:"id"`
	If  string `yaml:"if"`
	Run string `yaml:"run"`
}

type job struct {
	Needs any    `yaml:"needs"`
	If    string `yaml:"if"`
	Steps []step `yaml:"steps"`
}

func waitsForChanges(needs any) bool {
	if list, ok := needs.([]any); ok {
		return slices.Contains(list, any("changes"))
	}

	return needs == "changes"
}

// GitHub counts a skipped required check as a success, so a job that waits for
// changes has to run, and fail, when changes didn't succeed.
func TestFailedChangesJobFailsItsDependants(t *testing.T) {
	t.Parallel()

	raw, err := os.ReadFile("../../.github/workflows/ci.yml")
	require.NoError(t, err)

	var workflow struct {
		Jobs map[string]job `yaml:"jobs"`
	}
	require.NoError(t, yaml.Unmarshal(raw, &workflow))

	for _, required := range []string{"govulncheck", "bun-audit"} {
		require.True(t, waitsForChanges(workflow.Jobs[required].Needs), "%s should wait for changes", required)
	}

	for name, j := range workflow.Jobs {
		if !waitsForChanges(j.Needs) {
			continue
		}

		t.Run(name, func(t *testing.T) {
			t.Parallel()

			assert.True(t, strings.HasPrefix(j.If, "always() && (needs.changes.result != 'success' || "), "if: %s", j.If)
			require.NotEmpty(t, j.Steps)
			assert.Equal(t, "needs.changes.result != 'success'", j.Steps[0].If)
			guard := exec.CommandContext(t.Context(), "sh", "-ec", j.Steps[0].Run) //nolint:gosec // this repository's own workflow
			require.Error(t, guard.Run())
		})
	}
}

// A job deploy doesn't need can fail while the reports still publish. commits
// runs on pull requests only, and needing a skipped job would skip the deploy.
// changes is waited for through the jobs that need it.
func TestDeployWaitsForEveryJob(t *testing.T) {
	t.Parallel()

	raw, err := os.ReadFile("../../.github/workflows/ci.yml")
	require.NoError(t, err)

	var workflow struct {
		Jobs map[string]job `yaml:"jobs"`
	}
	require.NoError(t, yaml.Unmarshal(raw, &workflow))

	needs, ok := workflow.Jobs["deploy"].Needs.([]any)
	require.True(t, ok)

	for name := range workflow.Jobs {
		if name == "deploy" || name == "commits" || name == "changes" {
			continue
		}
		assert.Contains(t, needs, name)
	}
}
