package config_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/alrayyes/forgejo-mirror-sync/internal/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCheckFile_Rejects(t *testing.T) {
	t.Parallel()

	for name, tc := range map[string]struct {
		file, key string
		want      error
	}{
		"the flag's spelling":     {"dry-run: true\n", "dry-run", config.ErrUnknownKey},
		"a typo":                  {"github_ower: someone\n", "github_ower", config.ErrUnknownKey},
		"no value":                {"dry-run:\n", "dry-run", config.ErrUnknownKey},
		"an empty map":            {"dry-run: {}\n", "dry-run", config.ErrUnknownKey},
		"the first by name":       {"zzz: 1\naaa: 1\n", "aaa", config.ErrUnknownKey},
		"a setting indented away": {"yes:\n  dry_run: true\n", "yes", config.ErrNotAValue},
		"a key indented away":     {"github_owner:\n  dry-run: true\n", "github_owner", config.ErrNotAValue},
		"a list":                  {"dry_run: [true]\n", "dry_run", config.ErrNotAValue},
		"two keys by case":        {"dry_run: true\nDry_Run: false\n", "dry_run", config.ErrRepeatedKey},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			err := config.CheckFile([]byte(tc.file))

			require.ErrorIs(t, err, tc.want)
			assert.Contains(t, err.Error(), `"`+tc.key+`"`)
		})
	}
}

func TestCheckFile_RejectsASecondDocument(t *testing.T) {
	t.Parallel()

	for name, file := range map[string]string{
		"an unknown key":    "{}\n---\ndry-run: true\n",
		"a setting":         "{}\n---\ndry_run: true\n",
		"after a setting":   "yes: true\n---\ndry_run: true\n",
		"after a blank one": "{}\n---\n---\ndry_run: true\n",
	} {
		require.ErrorIs(t, config.CheckFile([]byte(file)), config.ErrSecondDocument, name)
	}
}

func TestCheckFile_Accepts(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "config.yaml")
	require.NoError(t, config.WriteDefaultFile(path))
	written, err := os.ReadFile(filepath.Clean(path))
	require.NoError(t, err)

	for name, file := range map[string]string{
		"what init writes": string(written),
		"every setting":    "GitHub_Owner: a\nforgejo_owner: b\ndry_run: true\nyes: true\nverbose: true\n",
		"an empty file":    "",
		"only a comment":   "# nothing\n",
		"a key left blank": "dry_run:\n",
		"document markers": "---\ndry_run: true\n---\n",
	} {
		assert.NoError(t, config.CheckFile([]byte(file)), name)
	}
}
