package gitcli

import (
	"context"
	"strconv"
	"strings"
)

// FileChange is one path in `git status`. Index and Work are the two status
// letters of porcelain v2: '.' means unchanged, 'M' modified, 'A' added, 'D'
// deleted, 'R' renamed, 'C' copied, 'T' type changed, 'U' unmerged. An
// untracked file is Index '?' and Work '?'.
type FileChange struct {
	Path     string
	OrigPath string
	Index    byte
	Work     byte
}

// Untracked reports a file git does not know yet.
func (c FileChange) Untracked() bool { return c.Index == '?' }

// Staged reports a change that is in the index.
func (c FileChange) Staged() bool { return c.Index != '.' && c.Index != '?' }

// Unstaged reports a change in the working tree, including an untracked file.
func (c FileChange) Unstaged() bool { return c.Work != '.' }

// Conflicted reports an unmerged path.
func (c FileChange) Conflicted() bool { return c.Index == 'U' || c.Work == 'U' }

// Status is the branch line and the changed paths.
type Status struct {
	OID      string
	Branch   string
	Upstream string
	Ahead    int
	Behind   int
	Detached bool
	Files    []FileChange
}

// Staged returns the changes that are in the index.
func (s Status) Staged() []FileChange { return s.filter(FileChange.Staged) }

// Unstaged returns the working tree changes, untracked files included.
func (s Status) Unstaged() []FileChange { return s.filter(FileChange.Unstaged) }

func (s Status) filter(keep func(FileChange) bool) []FileChange {
	var out []FileChange

	for _, f := range s.Files {
		if keep(f) {
			out = append(out, f)
		}
	}

	return out
}

// Status reads the working tree state.
func (r *Repo) Status(ctx context.Context) (Status, error) {
	out, err := r.run(ctx, "", "status", "--porcelain=v2", "-z", "--branch", "--untracked-files=all")
	if err != nil {
		return Status{}, err
	}

	return ParseStatus(out), nil
}

// ParseStatus parses `git status --porcelain=v2 -z --branch` output.
func ParseStatus(out string) Status {
	var st Status

	recs := strings.Split(out, "\x00")
	for i := 0; i < len(recs); i++ {
		rec := recs[i]
		switch {
		case strings.HasPrefix(rec, "# "):
			st.parseHeader(rec[2:])
		case strings.HasPrefix(rec, "1 "):
			f := strings.SplitN(rec, " ", statusOrdinary)
			if len(f) == statusOrdinary {
				st.Files = append(st.Files, change(f[1], f[8], ""))
			}
		case strings.HasPrefix(rec, "2 "):
			f := strings.SplitN(rec, " ", statusRenamed)
			if len(f) == statusRenamed && i+1 < len(recs) {
				i++
				st.Files = append(st.Files, change(f[1], f[9], recs[i]))
			}
		case strings.HasPrefix(rec, "u "):
			f := strings.SplitN(rec, " ", statusUnmerged)
			if len(f) == statusUnmerged {
				st.Files = append(st.Files, FileChange{Path: f[10], Index: 'U', Work: 'U'})
			}
		case strings.HasPrefix(rec, "? "):
			st.Files = append(st.Files, FileChange{Path: rec[2:], Index: '?', Work: '?'})
		}
	}

	return st
}

func change(xy, path, orig string) FileChange {
	c := FileChange{Path: path, OrigPath: orig, Index: '.', Work: '.'}
	if len(xy) == statusCodeWidth {
		c.Index, c.Work = xy[0], xy[1]
	}

	return c
}

func (st *Status) parseHeader(line string) {
	key, val, _ := strings.Cut(line, " ")
	switch key {
	case "branch.oid":
		st.OID = val
	case "branch.head":
		st.Branch = val
		st.Detached = val == "(detached)"
	case "branch.upstream":
		st.Upstream = val
	case "branch.ab":
		a, b, _ := strings.Cut(val, " ")
		st.Ahead, _ = strconv.Atoi(strings.TrimPrefix(a, "+"))
		st.Behind, _ = strconv.Atoi(strings.TrimPrefix(b, "-"))
	}
}
