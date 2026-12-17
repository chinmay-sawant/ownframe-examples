package gitcli

import "context"

// DiscardAll resets the worktree to the index, then deletes untracked files.
// Ignored files and staged changes stay. Clean does not run if restore fails.
func (r *Repo) DiscardAll(ctx context.Context) error {
	if _, err := r.run(ctx, "", "restore", "."); err != nil {
		return err
	}

	_, err := r.run(ctx, "", "clean", "-fd")

	return err
}
