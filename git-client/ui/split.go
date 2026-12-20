package ui

import (
	"html/template"
	"strings"

	"github.com/chinmay-sawant/ownframe-examples/git-client/gitcli"
)

type templateURL = template.URL

const blameShortHash = 7

const blameAuthorCols = 14

// sideBySideRows lays one hunk out as paired rows: removed lines on the
// left, added lines on the right, context on both sides.
func sideBySideRows(h gitcli.Hunk) []DetailLine {
	var rows []DetailLine

	split := func(l, r *gitcli.Line) {
		row := DetailLine{Split: true, Class: "sbs", LeftKind: "ctx", RightKind: "ctx"}
		if l != nil {
			row.LeftNo, row.LeftText = lineNumber(l.Old), l.Text
			row.LeftKind = kindClass(l.Kind)
		}

		if r != nil {
			row.RightNo, row.RightText = lineNumber(r.New), r.Text
			row.RightKind = kindClass(r.Kind)
		}

		if l == nil {
			row.LeftKind = "empty"
		}

		if r == nil {
			row.RightKind = "empty"
		}

		row.Label = strings.TrimSpace(row.LeftText + " | " + row.RightText)
		rows = append(rows, row)
	}

	for i := 0; i < len(h.Lines); {
		line := h.Lines[i]

		switch line.Kind {
		case '\\':
			i++
		case '-':
			var dels, adds []gitcli.Line

			for i < len(h.Lines) && h.Lines[i].Kind == '-' {
				dels = append(dels, h.Lines[i])
				i++
			}

			for i < len(h.Lines) && h.Lines[i].Kind == '+' {
				adds = append(adds, h.Lines[i])
				i++
			}

			for k := 0; k < max(len(dels), len(adds)); k++ {
				var l, r *gitcli.Line
				if k < len(dels) {
					l = &dels[k]
				}

				if k < len(adds) {
					r = &adds[k]
				}

				split(l, r)
			}
		case '+':
			split(nil, &h.Lines[i])
			i++
		default:
			split(&h.Lines[i], &h.Lines[i])
			i++
		}
	}

	return rows
}

func kindClass(kind byte) string {
	switch kind {
	case '+':
		return "add"
	case '-':
		return "del"
	default:
		return "ctx"
	}
}

// applyBlame tags unified diff rows with the author and commit of the new
// line. Rows without a new line number are left alone.
func applyBlame(rows []DetailLine, lines []gitcli.BlameLine) []DetailLine {
	byLine := make(map[string]gitcli.BlameLine, len(lines))
	for _, l := range lines {
		byLine[lineNumber(l.Line)] = l
	}

	for i := range rows {
		key := rows[i].NewNo
		if key == "" {
			key = rows[i].RightNo
		}

		b, ok := byLine[key]
		if !ok || key == "" {
			continue
		}

		hash := b.Hash
		if len(hash) > blameShortHash {
			hash = hash[:blameShortHash]
		}

		rows[i].Blame = clip(b.Author, blameAuthorCols) + " " + hash
	}

	return rows
}
