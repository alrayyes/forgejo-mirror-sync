package cli

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"syscall"

	"github.com/adrg/xdg"
	"github.com/alrayyes/forgejo-mirror-sync/internal/config"
	"github.com/spf13/viper"
)

// readConfigFile locates forgejo-mirror-sync's config file under the XDG
// config search path and, if one exists, reads it into v. It always
// returns the path a config file would live at in the primary XDG config
// directory — for display, and for maybeOfferInit to write to — regardless
// of whether one was found.
func readConfigFile(v *viper.Viper) (path string, exists bool, err error) {
	found, exists, err := findConfigFile()
	if err != nil || !exists {
		return found, false, err
	}

	v.SetConfigFile(found)
	if err := v.ReadInConfig(); err != nil {
		return found, true, fmt.Errorf("reading config file %s: %w", found, err)
	}

	data, err := os.ReadFile(filepath.Clean(found))
	if err != nil {
		return found, true, fmt.Errorf("reading config file %s: %w", found, err)
	}

	if err := config.CheckFile(data); err != nil {
		return found, true, fmt.Errorf("invalid configuration: %s: %w", found, err)
	}

	return found, true, nil
}

// findConfigFile returns the first config file on xdg's search path, or where
// one would go. It stats the candidates itself because xdg.SearchConfigFile
// reports one it can't reach as absent, which drops a `dry_run: true`.
func findConfigFile() (path string, exists bool, err error) {
	dirs := searchDirs()
	for _, dir := range dirs {
		candidate := filepath.Join(dir, configRelPath)

		switch _, err := os.Stat(candidate); {
		case err == nil:
			return candidate, true, nil
		case (errors.Is(err, fs.ErrNotExist) || errors.Is(err, syscall.ENOTDIR)) && !dangling(candidate):
		default:
			return candidate, false, fmt.Errorf("reading config file %s: %w", candidate, err)
		}
	}

	return filepath.Join(dirs[0], configRelPath), false, nil
}

// searchDirs is configDirs for the machine this is running on.
func searchDirs() []string {
	return configDirs(runtime.GOOS, xdg.Home, xdg.ConfigHome, xdg.ConfigDirs)
}

// configDirs lists the directories searched for a config file, first match
// wins. The first is also where a new one is written. On macOS xdg's default
// is ~/Library/Application Support, so ~/.config goes ahead of it; the old
// place stays searched so a config already there isn't silently dropped.
func configDirs(goos, home, xdgHome string, system []string) []string {
	dirs := []string{xdgHome}
	if goos == "darwin" && xdgHome == filepath.Join(home, "Library", "Application Support") {
		dirs = []string{filepath.Join(home, ".config"), xdgHome}
	}

	return append(dirs, system...)
}

// shadowsUserConfig reports whether writing path would hide found, the user's
// own config under xdg's directory.
func shadowsUserConfig(path, found, xdgHome string) bool {
	return found != path && found == filepath.Join(xdgHome, configRelPath)
}

// dangling reports whether path is missing because a symlink on the way to it
// points nowhere.
func dangling(path string) bool {
	for ; path != filepath.Dir(path); path = filepath.Dir(path) {
		if _, err := os.Lstat(path); err == nil {
			_, err = os.Stat(path)

			return err != nil
		}
	}

	return false
}
