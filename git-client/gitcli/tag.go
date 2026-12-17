package gitcli

import (
	"context"
	"errors"
	"strings"
)

// ErrEmptyTag is returned when a tag name has no text.
var ErrEmptyTag = errors.New("gitcli: empty tag name")

// CreateTag creates a lightweight tag at at. An empty at tags HEAD.
func (r *Repo) CreateTag(ctx context.Context, name, at string) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return ErrEmptyTag
	}

	args := []string{"tag", name}
	if at != "" {
		args = append(args, at)
	}

	_, err := r.run(ctx, "", args...)

	return err
}

// DeleteTag deletes a tag by name.
func (r *Repo) DeleteTag(ctx context.Context, name string) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return ErrEmptyTag
	}

	_, err := r.run(ctx, "", "tag", "-d", name)

	return err
}
