package confirm_test

import (
	"context"
	"io"
	"strings"
	"testing"

	"github.com/alrayyes/forgejo-mirror-sync/internal/confirm"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// A prompt waiting on a terminal has to give up when the run is cancelled.
func TestInterruptible_StopsWaitingWhenCancelled(t *testing.T) {
	t.Parallel()

	never, writer := io.Pipe()
	t.Cleanup(func() { _ = writer.Close() })
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := confirm.Ask(io.Discard, confirm.Interruptible(ctx, never), "Go?")

	require.ErrorIs(t, err, context.Canceled)
}

func TestInterruptible_ReadsTheAnswer(t *testing.T) {
	t.Parallel()

	ok, err := confirm.Ask(io.Discard, confirm.Interruptible(context.Background(), strings.NewReader("y\n")), "Go?")

	require.NoError(t, err)
	assert.True(t, ok)
}
