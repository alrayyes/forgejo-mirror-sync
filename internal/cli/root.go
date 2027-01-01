// Package cli is the forgejo-mirror-sync command: its flags, its config file
// and the run that compares both forges and acts on the difference.
package cli

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/alrayyes/forgejo-mirror-sync/internal/confirm"
	"github.com/alrayyes/forgejo-mirror-sync/internal/runner"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"golang.org/x/term"
)

// SignalContext is cancelled by Ctrl-C or SIGTERM, which stops any gh or tea
// still running.
func SignalContext() (context.Context, context.CancelFunc) {
	return signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
}

// Execute runs cmd, ending any read of stdin once ctx is cancelled.
func Execute(ctx context.Context, cmd *cobra.Command) error {
	cmd.SetIn(confirm.Interruptible(ctx, cmd.InOrStdin()))

	if err := cmd.ExecuteContext(ctx); err != nil {
		return fmt.Errorf("running %s: %w", cmd.Name(), err)
	}

	return nil
}

// NewRootCmd is the forgejo-mirror-sync command, reporting version.
func NewRootCmd(version string) *cobra.Command {
	v := viper.New()

	cmd := &cobra.Command{
		Use:           "forgejo-mirror-sync",
		Short:         "Mirror public GitHub repos to Forgejo and keep archived state in sync",
		Version:       version,
		SilenceUsage:  true,
		SilenceErrors: false,
		RunE: func(cmd *cobra.Command, _ []string) error {
			err := runRoot(cmd, v)

			switch cause := context.Cause(cmd.Context()); {
			case cause == nil:
				return err
			case err == nil:
				return fmt.Errorf("interrupted: %w", cause)
			default:
				return fmt.Errorf("interrupted: %w: %w", cause, err)
			}
		},
	}

	bindFlags(v, cmd.Flags())
	cmd.AddCommand(newInitCmd())

	return cmd
}

func runRoot(cmd *cobra.Command, v *viper.Viper) error {
	configPath, configExists, err := readConfigFile(v)
	if err != nil {
		return err
	}

	opts, err := LoadOptions(v)
	if err != nil {
		return err
	}
	opts.Interactive = term.IsTerminal(int(os.Stdin.Fd()))

	out := cmd.OutOrStdout()
	if err := MaybeOfferInit(cmd.ErrOrStderr(), cmd.InOrStdin(), configPath, configExists, relevantEnvSet(), opts.Interactive, opts.Yes); err != nil {
		return err
	}

	return Run(cmd.Context(), out, cmd.ErrOrStderr(), cmd.InOrStdin(), runner.Exec{}, opts)
}
