package console

import (
	"bytes"
	"context"
	"fmt"
	"io"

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
	return exec.Console(ctx, "kind:"+string(resolved.Kind), spec.NodeRequest{Identity: a.Deployment},
		sdk.Terminal{Input: &leavingReader{from: c.Stdin}, Output: c.Stdout, Resize: c.Resize})
}

// leavingReader passes the input on until the key `leave`, and ends it there with io.EOF: what comes after the
// key is not the console's.
type leavingReader struct {
	from io.Reader
	done bool
}

func (r *leavingReader) Read(p []byte) (int, error) {
	if r.done || r.from == nil {
		return 0, io.EOF
	}
	n, err := r.from.Read(p)
	if i := bytes.IndexByte(p[:n], leave); i >= 0 {
		r.done = true
		return i, nil // the bytes before the key; the next read ends it
	}
	return n, err
}
