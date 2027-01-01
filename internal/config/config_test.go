package config_test

import (
	"testing"

	"github.com/alrayyes/forgejo-mirror-sync/internal/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestConfig_ValidateAcceptsBothOwnersSet(t *testing.T) {
	t.Parallel()

	err := config.Config{GitHubOwner: "alrayyes", ForgejoOwner: "alrayyes"}.Validate()

	require.NoError(t, err)
}

func TestConfig_ValidateRejectsEmptyGitHubOwner(t *testing.T) {
	t.Parallel()

	err := config.Config{GitHubOwner: "", ForgejoOwner: "alrayyes"}.Validate()

	require.Error(t, err)
	require.ErrorIs(t, err, config.ErrMissingOwner)
	assert.Contains(t, err.Error(), "github_owner")
}

func TestConfig_ValidateRejectsEmptyForgejoOwner(t *testing.T) {
	t.Parallel()

	err := config.Config{GitHubOwner: "alrayyes", ForgejoOwner: ""}.Validate()

	require.Error(t, err)
	require.ErrorIs(t, err, config.ErrMissingOwner)
	assert.Contains(t, err.Error(), "forgejo_owner")
}

func TestConfig_ValidateRejectsAnOwnerThatWouldChangeTheAPIPath(t *testing.T) {
	t.Parallel()

	for _, owner := range []string{"a/b", "a b", " alrayyes", "a?limit=1", "..", "a\n"} {
		github := config.Config{GitHubOwner: owner, ForgejoOwner: "alrayyes"}.Validate()
		forge := config.Config{GitHubOwner: "alrayyes", ForgejoOwner: owner}.Validate()

		require.ErrorIs(t, github, config.ErrInvalidOwner, owner)
		require.ErrorIs(t, forge, config.ErrInvalidOwner, owner)
		assert.Contains(t, forge.Error(), "forgejo_owner")
	}
}

func TestConfig_ValidateAcceptsUsernamePunctuation(t *testing.T) {
	t.Parallel()

	require.NoError(t, config.Config{GitHubOwner: "some-one", ForgejoOwner: "some_one.2"}.Validate())
}
