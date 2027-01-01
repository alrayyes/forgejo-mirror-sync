package confirm

import (
	"context"
	"fmt"
	"io"
)

// Interruptible wraps r so that a blocked Read gives up once ctx is done. A
// terminal read can't be cancelled, and catching Ctrl-C means it no longer
// kills the process, so a prompt would otherwise sit there.
func Interruptible(ctx context.Context, r io.Reader) io.Reader {
	return interruptible{done: ctx.Done(), cause: ctx.Err, r: r}
}

type interruptible struct {
	done  <-chan struct{}
	cause func() error
	r     io.Reader
}

type read struct {
	n   int
	err error
}

func (i interruptible) Read(p []byte) (int, error) {
	buf := make([]byte, len(p))
	done := make(chan read, 1)

	// Left blocked on cancellation: the process is on its way out.
	go func() {
		n, err := i.r.Read(buf)
		done <- read{n, err}
	}()

	select {
	case <-i.done:
		return 0, fmt.Errorf("waiting for input: %w", i.cause())
	case res := <-done:
		copy(p, buf[:res.n])

		return res.n, res.err
	}
}
