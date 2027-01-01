package cli

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/alrayyes/forgejo-mirror-sync/internal/config"
	"github.com/spf13/pflag"
	"github.com/spf13/viper"
)

// envPrefix is the prefix every config setting's environment variable
// carries — FORGEJO_MIRROR_SYNC_GITHUB_OWNER, and so on.
const envPrefix = "FORGEJO_MIRROR_SYNC"

// configRelPath is this tool's config file, relative to an XDG config
// directory.
const configRelPath = "forgejo-mirror-sync/config.yaml"

var (
	errNoTerminal    = errors.New("no terminal to confirm on: pass --yes to proceed or --dry-run to only preview")
	errActionsFailed = errors.New("some actions failed")
)

// Options are the fully-resolved settings Run acts on — flags, env vars
// and the config file already layered into one value. Interactive says
// whether stdin is a real TTY — set by runRoot, never from a flag — and
// gates every prompt: a piped or scripted invocation with no --yes must
// fail closed rather than block forever on a read nothing will ever send.
type Options struct {
	GitHubOwner  string
	ForgejoOwner string
	DryRun       bool
	Yes          bool
	Verbose      bool
	Interactive  bool
}

// bindFlags defines the command's flags on flags and wires viper's three layers
// (flags, environment, defaults) together. The config file layer is read
// separately in runRoot, since it depends on whether one exists.
func bindFlags(v *viper.Viper, flags *pflag.FlagSet) {
	flags.String("github-owner", config.DefaultGitHubOwner, "GitHub account to read public repos from")
	flags.String("forgejo-owner", config.DefaultForgejoOwner, "Forgejo namespace mirrors live under")
	flags.Bool("dry-run", false, "Print the plan and exit; never prompts, never writes")
	flags.BoolP("yes", "y", false, "Skip confirmation prompts, and write a missing config non-interactively")
	flags.Bool("verbose", false, "Log why each repo was skipped and the exact API calls made")

	v.SetEnvPrefix(envPrefix)
	v.AutomaticEnv()

	for key, flag := range map[string]string{
		"github_owner":  "github-owner",
		"forgejo_owner": "forgejo-owner",
		"dry_run":       "dry-run",
		"yes":           "yes",
		"verbose":       "verbose",
	} {
		_ = v.BindPFlag(key, flags.Lookup(flag))
	}

	v.SetDefault("github_owner", config.DefaultGitHubOwner)
	v.SetDefault("forgejo_owner", config.DefaultForgejoOwner)
}

func relevantEnvSet() bool {
	for _, key := range []string{"GITHUB_OWNER", "FORGEJO_OWNER", "DRY_RUN", "YES", "VERBOSE"} {
		if _, ok := os.LookupEnv(envPrefix + "_" + key); ok {
			return true
		}
	}

	return false
}

// LoadOptions reads v's already-layered flag/env/default values into an
// Options and validates it. v is expected to already have the config file
// layer read in, if one was found.
func LoadOptions(v *viper.Viper) (Options, error) {
	opts := Options{
		GitHubOwner:  v.GetString("github_owner"),
		ForgejoOwner: v.GetString("forgejo_owner"),
	}

	// A slice, so two mistyped booleans report the same one every run.
	for _, setting := range []struct {
		key    string
		target *bool
	}{
		{"dry_run", &opts.DryRun},
		{"yes", &opts.Yes},
		{"verbose", &opts.Verbose},
	} {
		value, err := boolSetting(v, setting.key)
		if err != nil {
			return Options{}, err
		}
		*setting.target = value
	}

	cfg := config.Config{GitHubOwner: opts.GitHubOwner, ForgejoOwner: opts.ForgejoOwner}
	if err := cfg.Validate(); err != nil {
		return Options{}, fmt.Errorf("invalid configuration: %w", err)
	}

	return opts, nil
}

var errNotABoolean = errors.New("not a boolean, use true or false")

// boolSetting reads key strictly. viper's GetBool turns anything it can't
// parse into false, so a mistyped dry run would write.
func boolSetting(v *viper.Viper, key string) (bool, error) {
	raw := v.Get(key)
	if raw == nil {
		return false, nil
	}

	value, err := strconv.ParseBool(fmt.Sprint(raw))
	if err != nil {
		name := key
		if env := envPrefix + "_" + strings.ToUpper(key); os.Getenv(env) == fmt.Sprint(raw) {
			name = env
		}

		return false, fmt.Errorf("invalid configuration: %s=%q: %w", name, fmt.Sprint(raw), errNotABoolean)
	}

	return value, nil
}
