package config

import (
	"bytes"
	"errors"
	"fmt"
	"io"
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
	// ErrRepeatedKey is returned, wrapped with the key, for a setting written
	// twice in different cases.
	ErrRepeatedKey = errors.New("config key is set more than once")
	// ErrSecondDocument is returned for content after a document separator.
	ErrSecondDocument = errors.New("config file has a second YAML document")
)

// CheckFile rejects a config file with anything nothing reads, since an
// ignored `dry-run: true` would write. It reads the file itself: viper's key
// list leaves out empty and nested blocks, it stops at the first document and
// it merges keys that differ only in case.
func CheckFile(data []byte) error {
	settings, err := onlyDocument(data)
	if err != nil {
		return err
	}

	seen := map[string]bool{}

	for _, key := range slices.Sorted(maps.Keys(settings)) {
		name := strings.ToLower(key)

		switch name {
		case "github_owner", "forgejo_owner", "dry_run", "yes", "verbose":
		default:
			return fmt.Errorf("%w %q", ErrUnknownKey, key)
		}

		if seen[name] {
			return fmt.Errorf("%w: %q", ErrRepeatedKey, name)
		}

		seen[name] = true

		switch settings[key].(type) {
		case map[string]any, map[any]any, []any:
			return fmt.Errorf("%w: %q", ErrNotAValue, key)
		}
	}

	return nil
}

// onlyDocument parses the file's first YAML document and refuses content in any
// later one.
func onlyDocument(data []byte) (map[string]any, error) {
	decoder := yaml.NewDecoder(bytes.NewReader(data))

	var settings map[string]any
	if err := decoder.Decode(&settings); err != nil && !errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("parsing config file: %w", err)
	}

	for {
		var extra any

		switch err := decoder.Decode(&extra); {
		case errors.Is(err, io.EOF):
			return settings, nil
		case err != nil:
			return nil, fmt.Errorf("parsing config file: %w", err)
		case extra != nil:
			return nil, ErrSecondDocument
		}
	}
}
