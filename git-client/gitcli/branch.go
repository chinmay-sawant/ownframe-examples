package gitcli

import (
	"context"
	"strings"
)

// Branch is a local branch, a remote branch, or a tag with its target.
type Branch struct {
	Name     string
	Kind     RefKind
	OID      string
	Upstream string
	Current  bool
	// Track is git's own "ahead 2, behind 1" text for the upstream.
	Track string
}

const branchFormat = "%(refname)%1f%(objectname)%1f%(upstream:short)%1f%(HEAD)%1f%(upstream:track,nobracket)"

// Branches lists local branches, remote branches and tags.
func (r *Repo) Branches(ctx context.Context) ([]Branch, error) {
	out, err := r.run(ctx, "", "for-each-ref", "--format="+branchFormat, "--sort=-committerdate",
		"refs/heads", "refs/remotes", "refs/tags")
	if err != nil {
		return nil, err
	}

	return ParseBranches(out), nil
}

// ParseBranches parses `git for-each-ref` output made with branchFormat.
func ParseBranches(out string) []Branch {
	var branches []Branch

	for _, line := range strings.Split(out, "\n") {
		f := strings.Split(line, "\x1f")
		if len(f) != branchFields {
			continue
		}

		b := Branch{OID: f[1], Upstream: f[2], Current: f[3] == "*", Track: f[4]}

		switch {
		case strings.HasPrefix(f[0], "refs/heads/"):
			b.Name, b.Kind = strings.TrimPrefix(f[0], "refs/heads/"), RefLocal
		case strings.HasPrefix(f[0], "refs/remotes/"):
			b.Name, b.Kind = strings.TrimPrefix(f[0], "refs/remotes/"), RefRemote
			if strings.HasSuffix(b.Name, "/HEAD") {
				continue
			}
		case strings.HasPrefix(f[0], "refs/tags/"):
			b.Name, b.Kind = strings.TrimPrefix(f[0], "refs/tags/"), RefTag
		default:
			continue
		}

		branches = append(branches, b)
	}

	return branches
}
