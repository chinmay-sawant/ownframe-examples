package gitcli

import (
	"context"
	"strconv"
	"strings"
	"time"
)

// RefKind says what a ref name points to.
type RefKind int

// The ref kinds.
const (
	RefLocal RefKind = iota
	RefRemote
	RefTag
)

// Ref is a branch or tag that points at a commit.
type Ref struct {
	// Name is the short name: master, origin/master, v1.0.
	Name string
	Kind RefKind
	// Head marks the branch that is checked out.
	Head bool
}

// CommitFile is one path in a commit's numstat. Binary files are omitted
// because git prints "-" instead of a line count.
type CommitFile struct {
	Path    string
	Added   int
	Removed int
}

// Commit is one history entry. Added and Removed are the line counts of the
// change against the first parent. For a merge commit they are the lines the
// merge brought in from its other parents, not the whole branch history.
// Files is that same numstat, one row per path, so a scope read can rank
// files without a second git log.
type Commit struct {
	Hash    string
	Parents []string
	Author  string
	Email   string
	When    time.Time
	Subject string
	Refs    []Ref
	Added   int
	Removed int
	Files   []CommitFile
}

// Short is the first seven characters of the hash.
func (c Commit) Short() string {
	if len(c.Hash) < shortHash {
		return c.Hash
	}

	return c.Hash[:shortHash]
}

const shortHash = 7

// LogOptions selects which commits Log reads.
type LogOptions struct {
	// Max is the page size. Zero means 200.
	Max int
	// Skip drops the newest commits, for the next page.
	Skip int
	// Rev limits history to one revision. Empty means all refs.
	Rev string
	// Author keeps commits whose author matches this pattern.
	Author string
	// Grep keeps commits whose message matches this pattern.
	Grep string
	// Path keeps commits that touch this path.
	Path string
	// Pickaxe keeps commits that add or remove this string (`git log -S`).
	// It is not a message search; Grep is the message filter.
	Pickaxe string
}

const (
	defaultPage = 200
	logFormat   = "%H%x1f%P%x1f%an%x1f%ae%x1f%at%x1f%D%x1f%s%x1e"
)

// Log reads one page of history in topological order, newest first.
func (r *Repo) Log(ctx context.Context, o LogOptions) ([]Commit, error) {
	if o.Max <= 0 {
		o.Max = defaultPage
	}

	args := []string{"log", "--topo-order", "--decorate=full", "--format=" + logFormat, "--numstat", "--diff-merges=first-parent", "-n", strconv.Itoa(o.Max)}
	if o.Skip > 0 {
		args = append(args, "--skip", strconv.Itoa(o.Skip))
	}

	if o.Author != "" {
		args = append(args, "--author="+o.Author)
	}

	if o.Grep != "" {
		args = append(args, "--grep="+o.Grep, "-i")
	}

	if o.Pickaxe != "" {
		args = append(args, "-S"+o.Pickaxe)
	}

	if o.Rev == "" {
		args = append(args, "--all")
	} else {
		args = append(args, o.Rev)
	}

	if o.Path != "" {
		args = append(args, "--", o.Path)
	}

	out, err := r.run(ctx, "", args...)
	if err != nil {
		if isEmptyRepo(err) {
			return nil, nil
		}

		return nil, err
	}

	return ParseLog(out), nil
}

// isEmptyRepo recognises the failure of `git log` before the first commit.
func isEmptyRepo(err error) bool {
	e, ok := err.(*Error) //nolint:errorlint // *Error is returned unwrapped by run
	if !ok {
		return false
	}

	return strings.Contains(e.Stderr, "does not have any commits yet") ||
		strings.Contains(e.Stderr, "bad default revision")
}

// ParseLog parses the output of Log's format. Git writes each formatted
// header, its \x1e separator, then that commit's --numstat lines before the
// next header, so the parser carries the current commit across separators.
// Binary files report "-" counts and add no lines.
func ParseLog(out string) []Commit {
	recs := strings.Split(out, "\x1e")
	commits := make([]Commit, 0, len(recs))
	current := -1

	for _, rec := range recs {
		for _, line := range strings.Split(rec, "\n") {
			if line == "" {
				continue
			}

			if f := strings.SplitN(line, "\x1f", logFields); len(f) == logFields {
				secs, _ := strconv.ParseInt(f[4], 10, 64)
				c := Commit{
					Hash:    f[0],
					Author:  f[2],
					Email:   f[3],
					When:    time.Unix(secs, 0).UTC(),
					Refs:    parseRefs(f[5]),
					Subject: f[6],
				}

				if f[1] != "" {
					c.Parents = strings.Fields(f[1])
				}

				commits = append(commits, c)
				current = len(commits) - 1

				continue
			}

			if current < 0 {
				continue
			}

			parts := strings.SplitN(line, "\t", numstatFields)
			if len(parts) != numstatFields {
				continue
			}

			added, addedErr := strconv.Atoi(parts[0])
			removed, removedErr := strconv.Atoi(parts[1])
			if addedErr != nil || removedErr != nil {
				continue
			}

			commits[current].Added += added
			commits[current].Removed += removed
			commits[current].Files = append(commits[current].Files, CommitFile{
				Path:    parts[2],
				Added:   added,
				Removed: removed,
			})
		}
	}

	return commits
}

// parseRefs parses `%D` output made with --decorate=full:
// "HEAD -> refs/heads/master, refs/remotes/origin/master, tag: refs/tags/v1".
func parseRefs(s string) []Ref {
	if s == "" {
		return nil
	}

	var refs []Ref

	for _, part := range strings.Split(s, ", ") {
		head := false

		if rest, ok := strings.CutPrefix(part, "HEAD -> "); ok {
			head, part = true, rest
		}

		switch {
		case part == "HEAD":
			refs = append(refs, Ref{Name: "HEAD", Kind: RefLocal, Head: true})
		case strings.HasPrefix(part, "tag: refs/tags/"):
			refs = append(refs, Ref{Name: strings.TrimPrefix(part, "tag: refs/tags/"), Kind: RefTag})
		case strings.HasPrefix(part, "refs/heads/"):
			refs = append(refs, Ref{Name: strings.TrimPrefix(part, "refs/heads/"), Kind: RefLocal, Head: head})
		case strings.HasPrefix(part, "refs/remotes/"):
			name := strings.TrimPrefix(part, "refs/remotes/")
			if !strings.HasSuffix(name, "/HEAD") {
				refs = append(refs, Ref{Name: name, Kind: RefRemote})
			}
		}
	}

	return refs
}
