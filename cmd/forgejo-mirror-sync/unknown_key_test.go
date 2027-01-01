package main_test

import (
	"strings"
	"testing"

	main "github.com/alrayyes/forgejo-mirror-sync/cmd/forgejo-mirror-sync"
	"github.com/spf13/viper"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoadOptions_RejectsAnUnknownKey(t *testing.T) {
	t.Parallel()

	for name, tc := range map[string]struct{ file, key string }{
		"the flag's spelling": {"dry-run: true\n", "dry-run"},
		"a typo":              {"github_ower: someone\n", "github_ower"},
		"no value":            {"dry-run:\n", "dry-run"},
		"a nested one":        {"github:\n  owner: someone\n", "github.owner"},
		"the first by name":   {"zzz: 1\naaa: 1\n", "aaa"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			v := viper.New()
			v.SetConfigType("yaml")
			require.NoError(t, v.ReadConfig(strings.NewReader(tc.file)))

			_, err := main.LoadOptions(v)
			require.ErrorIs(t, err, main.ErrUnknownKey)
			assert.Contains(t, err.Error(), `"`+tc.key+`"`)
		})
	}
}

func TestLoadOptions_AcceptsEveryKnownKey(t *testing.T) {
	t.Parallel()

	v := viper.New()
	v.SetConfigType("yaml")
	require.NoError(t, v.ReadConfig(strings.NewReader(
		"GitHub_Owner: a\nforgejo_owner: b\ndry_run: true\nyes: true\nverbose: true\n")))

	_, err := main.LoadOptions(v)
	require.NoError(t, err)
}
