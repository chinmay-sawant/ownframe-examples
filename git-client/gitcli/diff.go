package gitcli

import (
	"context"
	"strconv"
	"strings"
)

// Line is one line of a hunk. Kind is ' ' for context, '+' for added, '-' for
// removed and '\\' for "No newline at end of file". Old and New are 1-based
// line numbers, or 0 when the line does not exist on that side.
type Line struct {
	Kind byte
	Text string
	Old  int
	New  int
}

// Hunk is one @@ block.
type Hunk struct {
	Header   string
	OldStart int
	NewStart int
	Lines    []Line
}

// FileDiff is the change to one file.
type FileDiff struct {
	OldPath string
	NewPath string
	// Status is 'A' added, 'D' deleted, 'R' renamed or 'M' modified.
	Status  byte
	Binary  bool
	Added   int
	Removed int
	// Header is the text before the first hunk, kept so a single hunk can be
	// turned back into a patch.
	Header string
	Hunks  []Hunk
}

// Path is the name to show: the new path, or the old one for a deletion.
func (f FileDiff) Path() string {
	if f.Status == 'D' {
		return f.OldPath
	}

	return f.NewPath
}

// Patch rebuilds a patch for one hunk of this file, ready for `git apply`.
func (f FileDiff) Patch(h int) string {
	if h < 0 || h >= len(f.Hunks) {
		return ""
	}

	var b strings.Builder

	b.WriteString(f.Header)
	b.WriteString(f.Hunks[h].Header)
	b.WriteByte('\n')

	for _, l := range f.Hunks[h].Lines {
		b.WriteByte(l.Kind)
		b.WriteString(l.Text)
		b.WriteByte('\n')
	}

	return b.String()
}

// DiffOptions selects what Diff compares.
type DiffOptions struct {
	// Commit shows the change a commit made, against its first parent.
	Commit string
	// Staged compares the index with HEAD instead of the working tree with
	// the index.
	Staged bool
	// Path limits the diff to one path.
	Path string
}

// Diff reads a unified diff with renames detected.
func (r *Repo) Diff(ctx context.Context, o DiffOptions) ([]FileDiff, error) {
	var args []string

	switch {
	case o.Commit != "":
		args = []string{"show", "--format=", "--diff-merges=first-parent", "-p", "-M", "--no-color", o.Commit}
	case o.Staged:
		args = []string{"diff", "--cached", "-M", "--no-color"}
	default:
		args = []string{"diff", "-M", "--no-color"}
	}

	if o.Path != "" {
		args = append(args, "--", o.Path)
	}

	out, err := r.run(ctx, "", args...)
	if err != nil {
		return nil, err
	}

	return ParseDiff(out), nil
}

// DiffUntracked shows an untracked file as an all-added diff.
func (r *Repo) DiffUntracked(ctx context.Context, path string) ([]FileDiff, error) {
	out, err := r.runOK(ctx, "", []int{1}, "diff", "--no-index", "--no-color", "--", "/dev/null", path)
	if err != nil {
		return nil, err
	}

	return ParseDiff(out), nil
}

// ParseDiff parses unified diff text into files, hunks and lines.
func ParseDiff(out string) []FileDiff {
	var (
		files []FileDiff
		cur   *FileDiff
		hunk  *Hunk
		oldN  int
		newN  int
		head  strings.Builder
	)

	flush := func() {
		if hunk != nil && cur != nil {
			cur.Hunks = append(cur.Hunks, *hunk)
		}

		hunk = nil

		if cur != nil {
			cur.Header = head.String()
			files = append(files, *cur)
		}

		cur = nil
	}

	for _, line := range strings.Split(strings.TrimSuffix(out, "\n"), "\n") {
		switch {
		case strings.HasPrefix(line, "diff --git "):
			flush()
			head.Reset()
			head.WriteString(line + "\n")

			cur = &FileDiff{Status: 'M'}
			cur.OldPath, cur.NewPath = splitGitPaths(strings.TrimPrefix(line, "diff --git "))
		case cur == nil:
			continue
		case hunk == nil && strings.HasPrefix(line, "@@"):
			hunk, oldN, newN = newHunk(line)
		case hunk == nil:
			cur.applyHeader(line)
			head.WriteString(line + "\n")
		case strings.HasPrefix(line, "@@"):
			cur.Hunks = append(cur.Hunks, *hunk)
			hunk, oldN, newN = newHunk(line)
		default:
			oldN, newN = hunk.add(cur, line, oldN, newN)
		}
	}

	flush()

	return files
}

func newHunk(header string) (*Hunk, int, int) {
	h := &Hunk{Header: header}
	h.OldStart, h.NewStart = hunkStarts(header)

	return h, h.OldStart, h.NewStart
}

// add appends one body line and returns the next old and new line numbers.
func (h *Hunk) add(f *FileDiff, line string, oldN, newN int) (int, int) {
	if line == "" {
		line = " "
	}

	text := line[1:]

	switch line[0] {
	case '+':
		h.Lines = append(h.Lines, Line{Kind: '+', Text: text, New: newN})
		f.Added++

		return oldN, newN + 1
	case '-':
		h.Lines = append(h.Lines, Line{Kind: '-', Text: text, Old: oldN})
		f.Removed++

		return oldN + 1, newN
	case '\\':
		h.Lines = append(h.Lines, Line{Kind: '\\', Text: text})

		return oldN, newN
	default:
		h.Lines = append(h.Lines, Line{Kind: ' ', Text: text, Old: oldN, New: newN})

		return oldN + 1, newN + 1
	}
}

// applyHeader reads the extended header lines between "diff --git" and the
// first hunk.
func (f *FileDiff) applyHeader(line string) {
	switch {
	case strings.HasPrefix(line, "new file mode"):
		f.Status = 'A'
	case strings.HasPrefix(line, "deleted file mode"):
		f.Status = 'D'
	case strings.HasPrefix(line, "rename from "):
		f.Status, f.OldPath = 'R', strings.TrimPrefix(line, "rename from ")
	case strings.HasPrefix(line, "rename to "):
		f.Status, f.NewPath = 'R', strings.TrimPrefix(line, "rename to ")
	case strings.HasPrefix(line, "Binary files"), strings.HasPrefix(line, "GIT binary patch"):
		f.Binary = true
	}
}

// splitGitPaths splits "a/x b/x". It assumes the two sides have the same
// length, which holds unless the file was renamed; the rename lines fix that.
func splitGitPaths(s string) (string, string) {
	mid := len(s) / statusCodeWidth
	if len(s)%statusCodeWidth == 1 && s[mid] == ' ' {
		return strings.TrimPrefix(s[:mid], "a/"), strings.TrimPrefix(s[mid+1:], "b/")
	}

	if i := strings.Index(s, " b/"); i >= 0 {
		return strings.TrimPrefix(s[:i], "a/"), s[i+3:]
	}

	return s, s
}

// hunkStarts reads the two start lines of "@@ -8,7 +8,7 @@".
func hunkStarts(header string) (int, int) {
	fields := strings.Fields(header)
	if len(fields) < hunkHeaderWords {
		return 0, 0
	}

	return rangeStart(fields[1]), rangeStart(fields[2])
}

func rangeStart(s string) int {
	s = strings.TrimLeft(s, "+-")
	s, _, _ = strings.Cut(s, ",")
	n, _ := strconv.Atoi(s)

	return n
}
