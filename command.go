package console

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"sync/atomic"

	"github.com/opencharly/plugin-console/params"
	"github.com/opencharly/sdk"
	"github.com/opencharly/spec/spec"
)

// leave is the key that leaves the console, Ctrl-] (D-VENUE-6): the command names it when it begins.
const leave = 0x1d

// runConsole holds the terminal of the call on the console of the deployment until the console ends or the key
// `leave` is typed (D-VENUE-5, D-ROLE-7): the driver of the node serves the console, and core carries it.
func runConsole(ctx context.Context, c sdk.Command, a params.ConsoleArg) error {
	exec, err := sdk.ExecutorForInvoke(ctx, Module)
	if err != nil {
		return fmt.Errorf("reach the host service: %w", err)
	}
	resolved, err := exec.Project(ctx, string(a.Deployment))
	if err != nil {
		return err
	}
	if _, err := fmt.Fprintf(c.Stderr, "Ctrl-] leaves the console of %s\r\n", a.Deployment); err != nil {
		return err
	}
	// Leaving ends the call, never the deployment (D-VENUE-6): a console that runs on after its input, as one with a
	// terminal does, ends only with the call.
	call, leaveCall := context.WithCancel(ctx)
	defer leaveCall()
	input := &leavingReader{from: c.Stdin, left: leaveCall}
	err = exec.Console(call, "kind:"+string(resolved.Kind), spec.NodeRequest{Identity: a.Deployment},
		sdk.Terminal{Input: input, Output: c.Stdout, Resize: c.Resize})
	return ended(ctx, input, err)
}

// ended is what the command answers once the console call `err` is over. A caller that left ends the call itself,
// which is no failure of the console; a call core cancelled, with or without the key, stays cancelled (D-PROTO-8).
func ended(ctx context.Context, input *leavingReader, err error) error {
	if input.done.Load() && ctx.Err() == nil {
		return nil
	}
	return err
}

// leavingReader passes the input on until the key `leave`; then it ends the call with `left`, and what comes after
// the key is not the console's.
type leavingReader struct {
	from io.Reader
	left context.CancelFunc
	done atomic.Bool
}

func (r *leavingReader) Read(p []byte) (int, error) {
	if r.done.Load() {
		r.left() // the bytes before the key have been handed on: now the call ends
		return 0, io.EOF
	}
	n, err := r.from.Read(p)
	if i := bytes.IndexByte(p[:n], leave); i >= 0 {
		r.done.Store(true)
		return i, nil // the bytes before the key; the next read ends it
	}
	return n, err
}
