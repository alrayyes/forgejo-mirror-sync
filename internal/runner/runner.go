// Package runner is the one place this tool shells out to another command.
// gh and tea already hold whatever credential they need — nothing here ever
// sees, stores, or logs a token.
package runner

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

// Runner runs a command and returns its standard output. Real code uses
// Exec; tests use a fake that returns canned output for a matched command,
// so neither internal/ghsource nor internal/forgejo ever needs a live
// network call to be tested.
type Runner interface {
	Run(ctx context.Context, name string, args ...string) ([]byte, error)
}

// waitDelay bounds the wait for a killed command's output pipes, which a
// grandchild can hold open.
const waitDelay = 2 * time.Second

// Exec runs a real command on the host.
type Exec struct{}

// Run runs name with args and returns its stdout. On failure the error
// includes stderr, trimmed to one line — enough to say what went wrong
// without echoing a full API response body back to the terminal.
func (e Exec) Run(ctx context.Context, name string, args ...string) ([]byte, error) {
	stdout, _, err := e.Capture(ctx, name, args...)

	return stdout, err
}

// Capture is Run for a command that reports on stderr even when it succeeds.
func (Exec) Capture(ctx context.Context, name string, args ...string) ([]byte, []byte, error) {
	//nolint:gosec // name/args always come from a call site inside this
	// repo (always "gh" or "tea" with fixed subcommands), never from
	// external input.
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.WaitDelay = waitDelay
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	// ErrWaitDelay means the command succeeded and only its pipes lingered.
	if err := cmd.Run(); err != nil && !errors.Is(err, exec.ErrWaitDelay) {
		message := strings.TrimSpace(stderr.String())
		line, _, _ := strings.Cut(message, "\n")
		// `tea api -i` prints the response headers first, so its error is last.
		if strings.HasPrefix(line, "HTTP/") {
			line = message[strings.LastIndex(message, "\n")+1:]
		}

		return nil, nil, fmt.Errorf("%s: %w: %s", name, err, line)
	}

	return stdout.Bytes(), stderr.Bytes(), nil
}
