package main_test

import (
	"bytes"
	"context"
	"io"
	"os"
	"strings"
	"syscall"
	"testing"
	"time"

	main "github.com/alrayyes/forgejo-mirror-sync/cmd/forgejo-mirror-sync"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// cancellingRunner cancels the run as its first write lands, as a Ctrl-C
// would.
type cancellingRunner struct {
	*scriptedRunner

	cancel context.CancelFunc
}

func (c cancellingRunner) Capture(ctx context.Context, name string, args ...string) ([]byte, []byte, error) {
	stdout, stderr, err := c.scriptedRunner.Capture(ctx, name, args...)
	if len(c.creates) > 0 {
		c.cancel()
	}

	return stdout, stderr, err
}

func TestRun_StartsNoWriteOnceCancelled(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	r := &scriptedRunner{
		ghOutput:     []byte(`[{"name":"one"},{"name":"two"}]`),
		forgejoPages: [][]byte{[]byte(`[]`)},
	}

	err := main.Run(ctx, io.Discard, io.Discard, strings.NewReader(""), cancellingRunner{r, cancel}, main.Options{
		GitHubOwner: "me", ForgejoOwner: "me", Yes: true,
	})

	require.ErrorIs(t, err, context.Canceled)
	assert.Len(t, r.creates, 1)
}

// Not t.Parallel(): it signals the test process.
func TestSignalContext_IsCancelledBySignals(t *testing.T) {
	for _, sig := range []syscall.Signal{syscall.SIGINT, syscall.SIGTERM} {
		t.Run(sig.String(), func(t *testing.T) {
			ctx, stop := main.SignalContext()
			defer stop()

			require.NoError(t, syscall.Kill(os.Getpid(), sig))

			select {
			case <-ctx.Done():
			case <-time.After(5 * time.Second):
				t.Fatal("the context was not cancelled")
			}
		})
	}
}

func TestExecute_SaysThatItWasInterrupted(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	cmd := main.NewRootCmd()
	cmd.SetArgs([]string{"--dry-run"})
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&out)

	err := main.Execute(ctx, cmd)

	require.ErrorIs(t, err, context.Canceled)
	assert.Contains(t, out.String(), "interrupted")
}
