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
		files, moved, code string
	}{
		"docs only":      {files: "README.md docs/guide.md openspec/changes/x/.openspec.yaml LICENSE", code: "false"},
		"Go":             {files: "internal/plan/plan.go", code: "true"},
		"Go under docs":  {files: "docs/example.go", code: "true"},
		"Go among docs":  {files: "README.md cmd/x/main.go", code: "true"},
		"a workflow":     {files: ".github/workflows/ci.yml", code: "true"},
		"a script":       {files: "scripts/bump-go.sh", code: "true"},
		"an unknown one": {files: "something.new", code: "true"},
		// Detected as a rename, only the new path would be listed.
		"code moved into docs": {moved: "scripts/build.sh docs/build.sh", code: "true"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			cmd := exec.CommandContext(t.Context(), "sh", "-ec", pullRequestOf)
			cmd.Dir = t.TempDir()
			cmd.Env = append(withoutGitEnv(), "FILES="+tc.files, "MOVED="+tc.moved, "SCRIPT="+script)
			out, err := cmd.CombinedOutput()
			require.NoError(t, err, string(out))
			assert.Contains(t, string(out), "code="+tc.code+"\n")
		})
	}
}

// Adds $FILES, or moves $MOVED ("from to"), on a base commit in an empty directory, then runs
// $SCRIPT as a pull request would.
const pullRequestOf = `
git init -q
git config user.name t
git config user.email t@example.invalid
git config commit.gpgsign false
git config core.hooksPath /dev/null
if [ -n "$MOVED" ]; then
  mkdir -p "$(dirname "${MOVED% *}")"
  echo x > "${MOVED% *}"
  git add -A
fi
git commit -q --allow-empty -m base
base=$(git rev-parse HEAD)
for f in $FILES; do
  mkdir -p "$(dirname "$f")"
  echo x > "$f"
done
if [ -n "$MOVED" ]; then
  mkdir -p "$(dirname "${MOVED#* }")"
  git mv "${MOVED% *}" "${MOVED#* }"
fi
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
