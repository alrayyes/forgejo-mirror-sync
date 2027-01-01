package cli

import (
	"errors"
	"fmt"
	"io"
	"path/filepath"

	"github.com/adrg/xdg"
	"github.com/alrayyes/forgejo-mirror-sync/internal/config"
	"github.com/alrayyes/forgejo-mirror-sync/internal/confirm"
	"github.com/spf13/cobra"
)

func newInitCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "init",
		Short: "Write a starter config file",
		RunE: func(cmd *cobra.Command, _ []string) error {
			// The user's config in the old macOS place would be shadowed by a fresh one.
			found, exists, err := findConfigFile()
			if err != nil {
				return err
			}

			path := filepath.Join(searchDirs()[0], configRelPath)
			if exists && shadowsUserConfig(path, found, xdg.ConfigHome) {
				return fmt.Errorf("writing config: %w: %s", config.ErrConfigExists, found)
			}

			if err := config.WriteDefaultFile(path); err != nil {
				return fmt.Errorf("writing config: %w", err)
			}

			_, _ = fmt.Fprintf(cmd.OutOrStdout(), "Wrote %s\n", path)

			return nil
		},
	}
}

// MaybeOfferInit is the first-run prompt: an unconfigured run (no file, no
// relevant env var) is exactly the moment someone needs pointing at
// `init`, not left to find it in --help — but only until a config file
// exists; after that this is a no-op every time.
func MaybeOfferInit(out io.Writer, in io.Reader, path string, configExists, envSet, interactive, yes bool) error {
	if configExists || envSet {
		return nil
	}

	if yes {
		if err := writeDefaultConfig(out, path, "No config file found — wrote defaults to %s.\n"); err != nil {
			return err
		}

		return nil
	}

	if !interactive {
		_, _ = fmt.Fprintf(out, "No config file found; run %q to create one. Continuing on built-in defaults.\n", "forgejo-mirror-sync init")

		return nil
	}

	ok, err := confirm.Ask(out, in, fmt.Sprintf("No config file found. Write one with today's defaults to %s?", path))
	if err != nil {
		return fmt.Errorf("reading confirmation: %w", err)
	}

	if !ok {
		return nil
	}

	return writeDefaultConfig(out, path, "Wrote %s.\n")
}

func writeDefaultConfig(out io.Writer, path, format string) error {
	if err := config.WriteDefaultFile(path); err != nil && !errors.Is(err, config.ErrConfigExists) {
		return fmt.Errorf("writing default config: %w", err)
	}

	_, _ = fmt.Fprintf(out, format, path)

	return nil
}
