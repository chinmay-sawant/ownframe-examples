package ui

import (
	"fmt"
	"strconv"
	"strings"
	"unicode"

	"github.com/chinmay-sawant/ownframe-examples/git-client/gitcli"
)

const (
	statBarW     = 44
	diffCharW    = 7
	minStatTotal = 1
	wordDiffLims = 40000
)

// detailLines builds the full detail pane rows for the open working file,
// selected commit, or open commit file diff.
func (a *App) detailLines() []DetailLine {
	if a.wtPath != "" {
		return a.workingTreeLines()
	}

	if len(a.commits) == 0 {
		return []DetailLine{{Text: "No commits yet", Class: "muted"}}
	}

	idx := a.selIdx
	if idx < 0 || idx >= len(a.commits) {
		idx = 0
	}

	c := a.commits[idx]
	if a.detail == nil || a.detailHash != c.Hash {
		return summaryDetail(c)
	}

	if a.detailFile >= 0 && a.detailFile < len(a.detailDiffs) {
		return a.diffLines(a.detailDiffs[a.detailFile])
	}

	return commitDetailLines(a.detail, a.detailDiffs)
}

// summaryDetail is the compact preview shown before a commit is opened.
func summaryDetail(c gitcli.Commit) []DetailLine {
	return []DetailLine{
		{Text: c.Subject, Class: "title"},
		{Text: "author: " + c.Author, Class: "muted"},
		{Text: "date: " + formatDate(c.When), Class: "muted"},
		{Text: "hash: " + c.Hash, Class: "mono"},
		{Text: " ", Class: ""},
		{Text: "Press Enter to open commit", Class: "muted"},
	}
}

// commitDetailLines renders metadata, message, stats, and changed files.
func commitDetailLines(d *gitcli.Detail, diffs []gitcli.FileDiff) []DetailLine {
	rows := []DetailLine{
		{Text: d.Subject, Class: "title"},
		{Text: "author: " + d.Author + " <" + d.Email + ">", Class: "muted"},
		{Text: "committer: " + d.Committer, Class: "muted"},
		{Text: "date: " + formatDate(d.Committed), Class: "muted"},
		{Text: "hash: " + d.Hash, Class: "mono"},
		{Text: statsText(diffs), Class: "muted"},
		{Text: " ", Class: ""},
	}

	lines := strings.Split(d.Message, "\n")
	if len(lines) > 0 && lines[0] == d.Subject {
		lines = lines[1:]
	}

	for _, line := range lines {
		if line == "" {
			line = " "
		}

		rows = append(rows, DetailLine{Text: line})
	}

	rows = append(rows,
		DetailLine{Text: " ", Class: ""},
		DetailLine{Text: fmt.Sprintf("Changed files (%d)", len(diffs)), Class: "section"},
	)

	if len(diffs) == 0 {
		rows = append(rows, DetailLine{Text: "No changed files", Class: "muted"})

		return rows
	}

	maxTotal := 0
	for _, f := range diffs {
		maxTotal = max(maxTotal, f.Added+f.Removed)
	}

	if maxTotal < minStatTotal {
		maxTotal = minStatTotal
	}

	for i, f := range diffs {
		addW, delW := statWidths(f.Added, f.Removed, maxTotal)
		st := string(f.Status)
		name := f.Path()
		if f.Status == 'R' && f.OldPath != "" && f.OldPath != name {
			name = f.OldPath + " -> " + name
		}

		rows = append(rows, DetailLine{
			ID:      "file-" + strconv.Itoa(i),
			Action:  act("file:" + strconv.Itoa(i)),
			Label:   fmt.Sprintf("%s %s, +%d -%d", st, name, f.Added, f.Removed),
			Class:   "file-row",
			Text:    name,
			File:    true,
			Status:  st,
			StClass: strings.ToLower(st),
			Added:   f.Added,
			Removed: f.Removed,
			AddW:    addW,
			DelW:    delW,
		})
	}

	return rows
}

// statWidths splits the stat bar between added and removed lines.
func statWidths(added, removed, maxTotal int) (int, int) {
	addW := added * statBarW / maxTotal
	delW := removed * statBarW / maxTotal

	if added > 0 && addW == 0 {
		addW = 1
	}

	if removed > 0 && delW == 0 {
		delW = 1
	}

	if addW+delW > statBarW {
		if addW > statBarW {
			addW = statBarW
		}

		delW = statBarW - addW
	}

	return addW, delW
}

// statsText prints the summary line above the changed files.
func statsText(diffs []gitcli.FileDiff) string {
	files, added, removed := len(diffs), 0, 0
	for _, f := range diffs {
		added += f.Added
		removed += f.Removed
	}

	word := "files"
	if files == 1 {
		word = "file"
	}

	return fmt.Sprintf("%d %s changed, +%d -%d", files, word, added, removed)
}

// diffLines renders one file's unified diff with hunk headers and line
// numbers.
func (a *App) diffLines(f gitcli.FileDiff) []DetailLine {
	rows := []DetailLine{
		{ID: "detail-back", Action: act("detail-back"), Label: "Back to changed files", Class: "link", Text: "<- Changed files"},
		{Text: f.Path(), Class: "title"},
		{Text: fileSummary(f), Class: "muted"},
		{Text: " ", Class: ""},
	}

	if f.Binary {
		rows = append(rows, DetailLine{Text: "Binary file changed (size differs)", Class: "muted"})

		return rows
	}

	if len(f.Hunks) == 0 {
		text := "No text changes"
		if f.Status == 'R' {
			text = "Renamed with no content changes"
		}

		return append(rows, DetailLine{Text: text, Class: "muted"})
	}

	for _, h := range f.Hunks {
		rows = append(rows, DetailLine{Text: h.Header, Class: "diff-hunk", Label: "Hunk " + h.Header})
		rows = append(rows, hunkLineRows(h)...)
	}

	return rows
}

// hunkLineRows renders the lines of one hunk with word-level highlights.
func hunkLineRows(h gitcli.Hunk) []DetailLine {
	rows := make([]DetailLine, 0, len(h.Lines))
	parts := hunkParts(h)

	for i, line := range h.Lines {
		if line.Kind == '\\' {
			rows = append(rows, DetailLine{
				Label: "No newline at end of file",
				Text:  "\\ " + line.Text,
				Class: "diff-meta",
			})

			continue
		}

		class, sign := diffLineStyle(line.Kind)
		p := parts[i]
		if len(p) == 0 {
			p = []DiffPart{{Text: line.Text}}
		}

		rows = append(rows, DetailLine{
			Label: diffLineLabel(line),
			Class: class,
			Diff:  true,
			OldNo: lineNumber(line.Old),
			NewNo: lineNumber(line.New),
			Sign:  sign,
			Parts: p,
		})
	}

	return rows
}

// diffLineLabel is the accessible name of one diff line.
func diffLineLabel(line gitcli.Line) string {
	text := line.Text
	if text == "" {
		text = "empty"
	}

	switch line.Kind {
	case '+':
		return fmt.Sprintf("Added line %s: %s", lineNumber(line.New), text)
	case '-':
		return fmt.Sprintf("Removed line %s: %s", lineNumber(line.Old), text)
	default:
		num := lineNumber(line.New)
		if num == "" {
			num = lineNumber(line.Old)
		}

		return fmt.Sprintf("Line %s: %s", num, text)
	}
}

// fileSummary describes one file's status and stats in the diff header.
func fileSummary(f gitcli.FileDiff) string {
	if f.Binary {
		return fmt.Sprintf("%c  binary", f.Status)
	}

	return fmt.Sprintf("%c  +%d -%d", f.Status, f.Added, f.Removed)
}

func diffLineStyle(kind byte) (string, string) {
	switch kind {
	case '+':
		return "diff-line add", "+"
	case '-':
		return "diff-line del", "-"
	default:
		return "diff-line ctx", " "
	}
}

func lineNumber(n int) string {
	if n <= 0 {
		return ""
	}

	return strconv.Itoa(n)
}

// hunkParts computes word-level highlights for paired removed and added lines.
func hunkParts(h gitcli.Hunk) [][]DiffPart {
	parts := make([][]DiffPart, len(h.Lines))

	for i := 0; i < len(h.Lines); {
		if h.Lines[i].Kind != '-' {
			i++

			continue
		}

		delStart := i
		for i < len(h.Lines) && h.Lines[i].Kind == '-' {
			i++
		}

		addStart := i
		for i < len(h.Lines) && h.Lines[i].Kind == '+' {
			i++
		}

		pairs := min(addStart-delStart, i-addStart)
		for k := 0; k < pairs; k++ {
			oldParts, newParts := wordDiff(h.Lines[delStart+k].Text, h.Lines[addStart+k].Text)
			parts[delStart+k] = oldParts
			parts[addStart+k] = newParts
		}
	}

	return parts
}

// wordDiff marks the tokens that differ between an old and a new line.
func wordDiff(oldLine, newLine string) ([]DiffPart, []DiffPart) {
	oldToks := tokenize(oldLine)
	newToks := tokenize(newLine)
	if len(oldToks) == 0 || len(newToks) == 0 || len(oldToks)*len(newToks) > wordDiffLims {
		return []DiffPart{{Text: oldLine, Highlight: oldLine != newLine}},
			[]DiffPart{{Text: newLine, Highlight: oldLine != newLine}}
	}

	table := make([][]int, len(oldToks)+1)
	for i := range table {
		table[i] = make([]int, len(newToks)+1)
	}

	for i := len(oldToks) - 1; i >= 0; i-- {
		for j := len(newToks) - 1; j >= 0; j-- {
			if oldToks[i] == newToks[j] {
				table[i][j] = table[i+1][j+1] + 1
			} else {
				table[i][j] = max(table[i+1][j], table[i][j+1])
			}
		}
	}

	var oldParts, newParts []DiffPart

	i, j := 0, 0
	for i < len(oldToks) && j < len(newToks) {
		switch {
		case oldToks[i] == newToks[j]:
			oldParts = appendPart(oldParts, oldToks[i], false)
			newParts = appendPart(newParts, newToks[j], false)
			i++
			j++
		case table[i+1][j] >= table[i][j+1]:
			oldParts = appendPart(oldParts, oldToks[i], true)
			i++
		default:
			newParts = appendPart(newParts, newToks[j], true)
			j++
		}
	}

	for ; i < len(oldToks); i++ {
		oldParts = appendPart(oldParts, oldToks[i], true)
	}

	for ; j < len(newToks); j++ {
		newParts = appendPart(newParts, newToks[j], true)
	}

	return oldParts, newParts
}

func appendPart(parts []DiffPart, text string, highlight bool) []DiffPart {
	if n := len(parts); n > 0 && parts[n-1].Highlight == highlight {
		parts[n-1].Text += text

		return parts
	}

	return append(parts, DiffPart{Text: text, Highlight: highlight})
}

// tokenize splits a line into word, space, and punctuation runs.
func tokenize(s string) []string {
	runes := []rune(s)
	out := make([]string, 0, len(runes))

	for i := 0; i < len(runes); {
		j := i + 1
		switch {
		case isWordRune(runes[i]):
			for j < len(runes) && isWordRune(runes[j]) {
				j++
			}
		case unicode.IsSpace(runes[i]):
			for j < len(runes) && unicode.IsSpace(runes[j]) {
				j++
			}
		default:
			for j < len(runes) && !isWordRune(runes[j]) && !unicode.IsSpace(runes[j]) {
				j++
			}
		}

		out = append(out, string(runes[i:j]))
		i = j
	}

	return out
}

func isWordRune(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_'
}

// buildDetailLines windows detail rows and shifts diff code sideways.
func buildDetailLines(entries []DetailLine, lay paneLayout, offset, scrollX int) []DetailLine {
	start, end := rowWindow(offset, lay.Detail.H, DetailRowH, len(entries), RowOverscan)
	out := make([]DetailLine, 0, end-start)

	for i := start; i < end; i++ {
		row := entries[i]
		row.Top = i*DetailRowH - offset
		row.H = DetailRowH
		if row.Diff {
			row.CodeX = DiffCodeLeft - scrollX
		}

		out = append(out, row)
	}

	return out
}

// activeDiff returns the diff shown in the detail pane, if any.
func (a *App) activeDiff() *gitcli.FileDiff {
	if a.wtPath != "" {
		return a.wtDiff
	}

	if a.detailFile >= 0 && a.detailFile < len(a.detailDiffs) {
		return &a.detailDiffs[a.detailFile]
	}

	return nil
}

// diffMaxX is the furthest the diff code can scroll sideways.
func (a *App) diffMaxX(viewW int) int {
	f := a.activeDiff()
	if f == nil {
		return 0
	}

	maxChars := 0
	for _, h := range f.Hunks {
		for _, l := range h.Lines {
			maxChars = max(maxChars, len([]rune(l.Text)))
		}
	}

	contentW := maxChars*diffCharW + DiffCodeLeft + DiffRightPad

	return max(0, contentW-viewW)
}
