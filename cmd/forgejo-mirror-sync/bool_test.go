package main_test

import (
	"testing"

	main "github.com/alrayyes/forgejo-mirror-sync/cmd/forgejo-mirror-sync"
	"github.com/spf13/viper"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func validViper() *viper.Viper {
	v := viper.New()
	v.Set("github_owner", "alrayyes")
	v.Set("forgejo_owner", "alrayyes")

	return v
}

func TestLoadOptions_RejectsAMistypedBoolean(t *testing.T) {
	t.Parallel()

	for _, key := range []string{"dry_run", "yes", "verbose"} {
		v := validViper()
		v.Set(key, "ture")

		_, err := main.LoadOptions(v)

		require.Error(t, err, key)
		assert.Contains(t, err.Error(), key)
		assert.Contains(t, err.Error(), "ture")
	}
}

//nolint:paralleltest // t.Setenv forbids it.
func TestLoadOptions_NamesTheEnvironmentVariable(t *testing.T) {
	t.Setenv("FORGEJO_MIRROR_SYNC_DRY_RUN", "ture")
	v := validViper()
	v.SetEnvPrefix("FORGEJO_MIRROR_SYNC")
	v.AutomaticEnv()

	_, err := main.LoadOptions(v)

	require.ErrorContains(t, err, "FORGEJO_MIRROR_SYNC_DRY_RUN")
}

func TestLoadOptions_AcceptsEveryBooleanSpelling(t *testing.T) {
	t.Parallel()

	for _, value := range []any{true, "true", "TRUE", "1", 1} {
		v := validViper()
		v.Set("dry_run", value)

		opts, err := main.LoadOptions(v)

		require.NoError(t, err, value)
		assert.True(t, opts.DryRun, value)
	}
}

func TestLoadOptions_KeepsAFalseBooleanFalse(t *testing.T) {
	t.Parallel()

	for _, value := range []any{false, "false", "f", "0", 0} {
		v := validViper()
		v.Set("yes", value)

		opts, err := main.LoadOptions(v)

		require.NoError(t, err, value)
		assert.False(t, opts.Yes, value)
	}
}
