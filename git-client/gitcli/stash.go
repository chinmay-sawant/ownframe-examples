package gitcli

import (
	"context"
	"errors"
	"strconv"
	"strings"
)

// Stash is one entry from `git stash list`.
type Stash struct {
	// Ref is the reflog name, such as stash@{0}.
	Ref     string
	Index   int
	Subject string
}

// Stashes lists saved stashes, newest first.
func (r *Repo) Stashes(ctx context.Context) ([]Stash, error) {
	out, err := r.run(ctx, "", "stash", "list", "--format=%gd%x1f%gs")
	if err != nil {
		return nil, err
	}

	return ParseStashes(out), nil
}

// StashApply restores a stash and keeps it in the list.
func (r *Repo) StashApply(ctx context.Context, ref string) error {
	if !validStashRef(ref) {
		return errors.New("gitcli: bad stash ref")
	}

	_, err := r.run(ctx, "", "stash", "apply", ref)

	return err
}

// StashPop restores a stash and removes it from the list.
func (r *Repo) StashPop(ctx context.Context, ref string) error {
	if !validStashRef(ref) {
		return errors.New("gitcli: bad stash ref")
	}

	_, err := r.run(ctx, "", "stash", "pop", ref)

	return err
}

// StashDrop deletes a stash without applying it.
func (r *Repo) StashDrop(ctx context.Context, ref string) error {
	if !validStashRef(ref) {
		return errors.New("gitcli: bad stash ref")
	}

	_, err := r.run(ctx, "", "stash", "drop", ref)

	return err
}

// ParseStashes parses `git stash list --format=%gd%x1f%gs`.
func ParseStashes(out string) []Stash {
	stashes := []Stash{}

	for _, line := range strings.Split(out, "\n") {
		if line == "" {
			continue
		}

		ref, msg, _ := strings.Cut(line, "\x1f")
		stashes = append(stashes, Stash{
			Ref:     ref,
			Index:   stashIndex(ref),
			Subject: msg,
		})
	}

	return stashes
}

func validStashRef(ref string) bool {
	rest, ok := strings.CutPrefix(ref, "stash@{")
	if !ok || !strings.HasSuffix(rest, "}") {
		return false
	}

	n := strings.TrimSuffix(rest, "}")
	if n == "" {
		return false
	}

	for _, c := range n {
		if c < '0' || c > '9' {
			return false
		}
	}

	return true
}

func stashIndex(ref string) int {
	rest, ok := strings.CutPrefix(ref, "stash@{")
	if !ok {
		return 0
	}

	n, _ := strconv.Atoi(strings.TrimSuffix(rest, "}"))

	return n
}
