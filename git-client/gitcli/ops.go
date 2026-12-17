package gitcli

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"time"
)

// ErrEmptyMessage is returned by Commit when the message has no text.
var ErrEmptyMessage = errors.New("gitcli: empty commit message")

// Fetch downloads new commits and tags and prunes deleted remote-tracking
// refs.
func (r *Repo) Fetch(ctx context.Context) error {
	_, err := r.run(ctx, "", "fetch", "--prune")

	return err
}

// Stage adds paths to the index. Deleted paths are staged as deletions.
func (r *Repo) Stage(ctx context.Context, paths ...string) error {
	_, err := r.run(ctx, "", append([]string{"add", "-A", "--"}, paths...)...)

	return err
}

// Unstage removes paths from the index and keeps the working tree. `reset`
// also works before the first commit, where `restore --staged` does not.
func (r *Repo) Unstage(ctx context.Context, paths ...string) error {
	_, err := r.run(ctx, "", append([]string{"reset", "-q", "--"}, paths...)...)

	return err
}

// Discard throws away working tree changes to a tracked path, or deletes an
// untracked one. The caller asks the user first.
func (r *Repo) Discard(ctx context.Context, path string, untracked bool) error {
	if untracked {
		_, err := r.run(ctx, "", "clean", "-f", "--", path)

		return err
	}

	_, err := r.run(ctx, "", "restore", "--", path)

	return err
}

// Commit records the index. amend replaces the last commit.
func (r *Repo) Commit(ctx context.Context, message string, amend bool) error {
	if strings.TrimSpace(message) == "" {
		return ErrEmptyMessage
	}

	args := []string{"commit", "-q", "-F", "-"}
	if amend {
		args = append(args, "--amend")
	}

	_, err := r.run(ctx, message, args...)

	return err
}

// Checkout switches to a branch. A dirty tree that conflicts makes git
// refuse; the error carries git's explanation.
func (r *Repo) Checkout(ctx context.Context, branch string) error {
	_, err := r.run(ctx, "", "switch", branch)

	return err
}

// CreateBranch makes a branch at a commit and switches to it.
func (r *Repo) CreateBranch(ctx context.Context, name, at string) error {
	args := []string{"switch", "-c", name}
	if at != "" {
		args = append(args, at)
	}

	_, err := r.run(ctx, "", args...)

	return err
}

// ApplyPatch applies a patch text to the index. reverse undoes it, which is
// how a staged hunk is unstaged.
func (r *Repo) ApplyPatch(ctx context.Context, patch string, reverse bool) error {
	args := []string{"apply", "--cached", "--recount"}
	if reverse {
		args = append(args, "--reverse")
	}

	_, err := r.run(ctx, patch, append(args, "-")...)

	return err
}

// DiscardHunk applies a reverse patch to the working tree.
func (r *Repo) DiscardHunk(ctx context.Context, patch string) error {
	_, err := r.run(ctx, patch, "apply", "--reverse", "--recount", "-")

	return err
}

// Detail is the full record of one commit.
type Detail struct {
	Commit
	Committer string
	Committed time.Time
	Message   string
}

// Show reads one commit's full message.
func (r *Repo) Show(ctx context.Context, rev string) (Detail, error) {
	out, err := r.run(ctx, "", "show", "-s", "--decorate=full",
		"--format=%H%x1f%P%x1f%an%x1f%ae%x1f%at%x1f%D%x1f%s%x1f%cn%x1f%ct%x1f%B", rev)
	if err != nil {
		return Detail{}, err
	}

	f := strings.SplitN(strings.TrimRight(out, "\n"), "\x1f", showFields)
	if len(f) != showFields {
		return Detail{}, errors.New("gitcli: unexpected show output")
	}

	c := ParseLog(strings.Join(f[:7], "\x1f") + "\x1e")
	if len(c) != 1 {
		return Detail{}, errors.New("gitcli: unexpected show output")
	}

	d := Detail{Commit: c[0], Committer: f[7], Message: strings.TrimRight(f[9], "\n")}
	d.Committed = parseUnix(f[8])

	return d, nil
}

func parseUnix(s string) time.Time {
	n, _ := strconv.ParseInt(s, decimal, 64)

	return time.Unix(n, 0).UTC()
}
