package gitcli

import (
	"context"
	"errors"
	"strconv"
	"strings"
)

// minBlameFields is the field count a blame header needs before its third
// field (the final line number) can be read.
const minBlameFields = 3

// BlameLine is one line of `git blame` for a file at a revision.
type BlameLine struct {
	Hash   string
	Author string
	Text   string
	// Line is the 1-based line number in the blamed file.
	Line int
}

// Blame reads porcelain blame for path at rev. An empty rev blames the
// working tree.
func (r *Repo) Blame(ctx context.Context, rev, path string) ([]BlameLine, error) {
	if path == "" {
		return nil, errors.New("gitcli: empty blame path")
	}

	args := []string{"blame", "--line-porcelain"}
	if rev != "" {
		args = append(args, rev)
	}

	args = append(args, "--", path)

	out, err := r.run(ctx, "", args...)
	if err != nil {
		return nil, err
	}

	return ParseBlame(out), nil
}

// ParseBlame parses `git blame --line-porcelain` output.
func ParseBlame(out string) []BlameLine {
	lines := []BlameLine{}
	var cur BlameLine

	for _, line := range strings.Split(out, "\n") {
		switch {
		case line == "":
			continue
		case strings.HasPrefix(line, "\t"):
			cur.Text = strings.TrimPrefix(line, "\t")
			lines = append(lines, cur)
			cur = BlameLine{}
		case strings.HasPrefix(line, "author "):
			cur.Author = strings.TrimPrefix(line, "author ")
		case isBlameHeader(line):
			fields := strings.Fields(line)
			cur.Hash = fields[0]
			if len(fields) >= minBlameFields {
				cur.Line, _ = strconv.Atoi(fields[2])
			}
		}
	}

	return lines
}

func isBlameHeader(line string) bool {
	fields := strings.Fields(line)
	if len(fields) < 3 || len(fields[0]) != 40 {
		return false
	}

	for _, c := range fields[0] {
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			return false
		}
	}

	return true
}
