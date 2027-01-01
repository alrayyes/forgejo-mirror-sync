package cigates_test

import (
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.yaml.in/yaml/v3"
)

func ciJobs(t *testing.T) map[string]job {
	t.Helper()

	raw, err := os.ReadFile("../../.github/workflows/ci.yml")
	require.NoError(t, err)

	var workflow struct {
		Jobs map[string]job `yaml:"jobs"`
	}
	require.NoError(t, yaml.Unmarshal(raw, &workflow))

	return workflow.Jobs
}

func TestCodeJobsWaitForChanges(t *testing.T) {
	t.Parallel()

	jobs := ciJobs(t)
	for _, name := range []string{"lint", "test", "build", "dockerfile", "docker", "gomod", "goreleaser-check"} {
		assert.True(t, waitsForChanges(jobs[name].Needs), "%s should wait for changes", name)
		assert.Contains(t, jobs[name].If, "needs.changes.outputs.code == 'true'", name)
	}
}

// Runs the changes job's own shell against a throwaway repository.
func TestDocsOnlyChangesSkipTheCodeJobs(t *testing.T) {
	t.Parallel()

	var script string

	for _, s := range ciJobs(t)["changes"].Steps {
		if s.ID == "groups" {
			script = s.Run
		}
	}

	require.NotEmpty(t, script)

	for name, tc := range map[string]struct {
		files, code string
	}{
		"docs only":      {"README.md docs/guide.md openspec/changes/x/.openspec.yaml LICENSE", "false"},
		"Go":             {"internal/plan/plan.go", "true"},
		"Go among docs":  {"README.md cmd/x/main.go", "true"},
		"a workflow":     {".github/workflows/ci.yml", "true"},
		"a script":       {"scripts/bump-go.sh", "true"},
		"an unknown one": {"something.new", "true"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			cmd := exec.CommandContext(t.Context(), "sh", "-ec", pullRequestOf)
			cmd.Dir = t.TempDir()
			cmd.Env = append(withoutGitEnv(), "FILES="+tc.files, "SCRIPT="+script)
			out, err := cmd.CombinedOutput()
			require.NoError(t, err, string(out))
			assert.Contains(t, string(out), "code="+tc.code+"\n")
		})
	}
}

// Commits $FILES on a base commit in an empty directory, then runs $SCRIPT as a pull request would.
const pullRequestOf = `
git init -q
git config user.name t
git config user.email t@example.invalid
git config commit.gpgsign false
git config core.hooksPath /dev/null
git commit -q --allow-empty -m base
base=$(git rev-parse HEAD)
for f in $FILES; do
  mkdir -p "$(dirname "$f")"
  echo x > "$f"
done
git add -A
git commit -q -m change
EVENT=pull_request BASE=$base GITHUB_OUTPUT=/dev/stdout sh -ec "$SCRIPT"
`

// A hook in a linked worktree exports GIT_DIR, which would aim git at the real repository.
func withoutGitEnv() []string {
	var env []string

	for _, e := range os.Environ() {
		if !strings.HasPrefix(e, "GIT_") {
			env = append(env, e)
		}
	}

	return env
}
