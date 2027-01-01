package runner_test

import (
	"context"
	"testing"
	"time"

	"github.com/alrayyes/forgejo-mirror-sync/internal/runner"
	"github.com/stretchr/testify/require"
)

// A wrapper script's child keeps stdout open after the script is killed.
func TestExec_CancelDoesNotWaitForAGrandchild(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	start := time.Now()

	_, err := runner.Exec{}.Run(ctx, "sh", "-c", "sleep 20 & wait")

	require.Error(t, err)
	require.Less(t, time.Since(start), 10*time.Second)
}
