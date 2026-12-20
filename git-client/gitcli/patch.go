package gitcli

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
)

// CherryPick applies one commit onto the current branch.
func (r *Repo) CherryPick(ctx context.Context, hash string) error {
	if hash == "" {
		return errors.New("gitcli: empty revision")
	}

	_, err := r.run(ctx, "", "cherry-pick", hash)

	return err
}

// Revert records a commit that undoes hash. The message is not edited.
func (r *Repo) Revert(ctx context.Context, hash string) error {
	if hash == "" {
		return errors.New("gitcli: empty revision")
	}

	_, err := r.run(ctx, "", "revert", "--no-edit", hash)

	return err
}

// FormatPatch returns one commit as a mailbox patch. format-patch is tried
// first; a failure falls back to `git show --format= --patch`.
func (r *Repo) FormatPatch(ctx context.Context, hash string) (string, error) {
	if hash == "" {
		return "", errors.New("gitcli: empty revision")
	}

	out, err := r.run(ctx, "", "format-patch", "-1", "--stdout", hash)
	if err == nil && strings.TrimSpace(out) != "" {
		return out, nil
	}

	shown, showErr := r.run(ctx, "", "show", "--format=", "--patch", hash)
	if showErr != nil {
		if err != nil {
			return "", err
		}

		return "", showErr
	}

	return shown, nil
}

// SavePatch writes FormatPatch to `<hash>.patch` under the repo's git
// directory and returns that path.
func (r *Repo) SavePatch(ctx context.Context, hash string) (string, error) {
	name, err := patchFileName(hash)
	if err != nil {
		return "", err
	}

	patch, err := r.FormatPatch(ctx, hash)
	if err != nil {
		return "", err
	}

	dir, err := r.gitDir(ctx)
	if err != nil {
		return "", err
	}

	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(patch), reportPerm); err != nil {
		return "", err
	}

	return path, nil
}

func (r *Repo) gitDir(ctx context.Context) (string, error) {
	out, err := r.run(ctx, "", "rev-parse", "--absolute-git-dir")
	if err != nil {
		return "", err
	}

	return strings.TrimSpace(out), nil
}

func patchFileName(hash string) (string, error) {
	if hash == "" {
		return "", errors.New("gitcli: empty revision")
	}

	for _, c := range hash {
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') && (c < 'A' || c > 'F') {
			return "", errors.New("gitcli: bad revision")
		}
	}

	return hash + ".patch", nil
}
