package gitcli

import (
	"context"
	"errors"
)

// Compare is the symmetric commit range left...right and the combined diff
// of that range.
type Compare struct {
	Left    string
	Right   string
	Commits []Commit
	Diffs   []FileDiff
}

// Compare reads commits and file diffs for the symmetric range left...right.
func (r *Repo) Compare(ctx context.Context, left, right string) (Compare, error) {
	if left == "" || right == "" {
		return Compare{}, errors.New("gitcli: compare needs two refs")
	}

	spec := left + "..." + right
	commits, err := r.Log(ctx, LogOptions{Rev: spec})
	if err != nil {
		return Compare{}, err
	}

	if commits == nil {
		commits = []Commit{}
	}

	out, err := r.run(ctx, "", "diff", "--no-color", "-M", spec)
	if err != nil {
		return Compare{}, err
	}

	diffs := ParseDiff(out)
	if diffs == nil {
		diffs = []FileDiff{}
	}

	return Compare{
		Left:    left,
		Right:   right,
		Commits: commits,
		Diffs:   diffs,
	}, nil
}
