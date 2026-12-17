// Package gitcli runs the git binary and parses its machine-readable output.
// It has no UI imports, so the parsers are tested on fixtures and on real
// repositories created in a temporary directory.
package gitcli

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"
)

// DefaultTimeout bounds one git call.
const DefaultTimeout = 30 * time.Second

// Repo is one working tree. Its methods start the git binary in Dir.
type Repo struct {
	// Dir is the top level of the working tree.
	Dir string
	// Timeout bounds one call. Zero means DefaultTimeout.
	Timeout time.Duration
}

// Error is a failed git call. Stderr is what git printed.
type Error struct {
	Args   []string
	Stderr string
	Err    error
}

// Error reports the command and git's own message.
func (e *Error) Error() string {
	msg := strings.TrimSpace(e.Stderr)
	if msg == "" {
		msg = e.Err.Error()
	}

	return fmt.Sprintf("git %s: %s", strings.Join(e.Args, " "), msg)
}

// Unwrap returns the underlying exec error.
func (e *Error) Unwrap() error { return e.Err }

// Open finds the top level of the working tree that holds dir.
func Open(ctx context.Context, dir string) (*Repo, error) {
	probe := &Repo{Dir: dir}

	out, err := probe.run(ctx, "", "rev-parse", "--show-toplevel")
	if err != nil {
		return nil, err
	}

	return &Repo{Dir: strings.TrimSpace(out)}, nil
}

// run starts git with args and returns standard output. A non-zero exit is an
// *Error. stdin is sent when it is not empty.
func (r *Repo) run(ctx context.Context, stdin string, args ...string) (string, error) {
	return r.runOK(ctx, stdin, nil, args...)
}

// runOK is run, but the exit codes in ok count as success. `git diff
// --no-index` exits 1 when the files differ.
func (r *Repo) runOK(ctx context.Context, stdin string, ok []int, args ...string) (string, error) {
	timeout := r.Timeout
	if timeout <= 0 {
		timeout = DefaultTimeout
	}

	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, "git", args...) //nolint:gosec // git is fixed; args come from this package, never a shell
	configureCommand(cmd)
	cmd.Dir = r.Dir
	cmd.Env = append(os.Environ(), "LC_ALL=C", "GIT_PAGER=cat", "GIT_TERMINAL_PROMPT=0", "GIT_OPTIONAL_LOCKS=0")

	if stdin != "" {
		cmd.Stdin = strings.NewReader(stdin)
	}

	var stdout, stderr bytes.Buffer

	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	if err == nil {
		return stdout.String(), nil
	}

	var exit *exec.ExitError
	if errors.As(err, &exit) {
		for _, code := range ok {
			if exit.ExitCode() == code {
				return stdout.String(), nil
			}
		}
	}

	return "", &Error{Args: args, Stderr: stderr.String(), Err: err}
}
