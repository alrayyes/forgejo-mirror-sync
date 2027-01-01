// Package config holds forgejo-mirror-sync's settings and the defaults
// they fall back to. Loading (flags/env/file precedence) lives in
// cmd/forgejo-mirror-sync, wired through viper — this package only knows
// the shape of a valid config, not where its values came from.
package config

import (
	"errors"
	"fmt"
	"regexp"
)

// Default values, used both as viper's own defaults and as what `init`
// writes into a fresh config file.
const (
	DefaultGitHubOwner  = "alrayyes"
	DefaultForgejoOwner = "alrayyes"
)

// Config is forgejo-mirror-sync's full set of settings.
type Config struct {
	GitHubOwner  string
	ForgejoOwner string
}

// ErrMissingOwner is returned, wrapped with which field, when a required
// owner is empty. Config from a file or the environment can lie, so this
// is checked once at startup rather than trusted as far as the first place
// the value's read.
var ErrMissingOwner = errors.New("owner must not be empty")

// ErrInvalidOwner is returned, wrapped with which field and value, when an
// owner holds something no GitHub or Forgejo username can.
var ErrInvalidOwner = errors.New("owner is not a username")

// Owners go into API paths, so a slash or a query string would change which
// endpoint gets called.
var ownerPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.-]*$`)

// Validate reports whether c is usable.
func (c Config) Validate() error {
	if err := validateOwner("github_owner", c.GitHubOwner); err != nil {
		return err
	}

	return validateOwner("forgejo_owner", c.ForgejoOwner)
}

func validateOwner(field, owner string) error {
	if owner == "" {
		return fmt.Errorf("%w: %s", ErrMissingOwner, field)
	}

	if !ownerPattern.MatchString(owner) {
		return fmt.Errorf("%w: %s %q", ErrInvalidOwner, field, owner)
	}

	return nil
}
