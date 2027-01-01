package config

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"
)

var (
	// ErrUnknownKey is returned, wrapped with the key, for a config file key
	// that isn't a setting.
	ErrUnknownKey = errors.New("unknown config key")
	// ErrNotAValue is returned, wrapped with the key, for a setting holding a
	// list or a nested block.
	ErrNotAValue = errors.New("config key doesn't hold a single value")
)

// CheckFile rejects a config file with anything nothing reads, since an
// ignored `dry-run: true` would write. It reads the file itself: viper's key
// list leaves out empty and nested blocks.
func CheckFile(data []byte) error {
	var settings map[string]any
	if err := yaml.Unmarshal(data, &settings); err != nil {
		return fmt.Errorf("parsing config file: %w", err)
	}

	for _, key := range slices.Sorted(maps.Keys(settings)) {
		switch strings.ToLower(key) {
		case "github_owner", "forgejo_owner", "dry_run", "yes", "verbose":
		default:
			return fmt.Errorf("%w %q", ErrUnknownKey, key)
		}

		switch settings[key].(type) {
		case map[string]any, map[any]any, []any:
			return fmt.Errorf("%w: %q", ErrNotAValue, key)
		}
	}

	return nil
}
