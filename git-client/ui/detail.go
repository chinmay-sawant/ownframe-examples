package ui

import (
	"fmt"
	"strconv"
	"strings"
	"unicode"

	"github.com/chinmay-sawant/ownframe-examples/git-client/gitcli"
)

const (
	statBarW       = 44
	diffCharW      = 7
	minStatTotal   = 1
	wordDiffLims   = 40000
	detailTopInset = 8
)

// detailLines returns the cached detail pane rows for the open working file,
// selected commit, or open commit file diff. Scrolling and unrelated redraws
// reuse the cache instead of rebuilding diff rows and word highlights.
func (a *App) detailLines() []DetailLine {
	if a.detailCacheOK {
		return a.detailCache
	}

	a.detailCache = a.computeDetailLines()
	a.detailCacheOK = true

	return a.detailCache
}

// invalidateDetailLines drops the cached detail rows after state that changes
// their content.
func (a *App) invalidateDetailLines() {
	a.detailCache = nil
	a.detailCacheOK = false
}

func (a *App) computeDetailLines() []DetailLine {
	// Discard all starts from the sidebar, so the prompt shows even when
	// no working-tree file is open.
	if a.confirm != nil && a.confirm.all && a.wtPath == "" {
		return confirmRows(a.confirm)
	}

	if a.wtPath != "" {
		return a.workingTreeLines()
	}

	if len(a.commits) == 0 {
		if a.loading && !a.loaded {
			return []DetailLine{
				{Text: "Loading repository...", Class: "muted"},
				{Text: "Reading commits, branches, and changes", Class: "muted"},
			}
		}

		return []DetailLine{{Text: "No commits yet", Class: "muted"}}
	}

	idx := a.selIdx
	if idx < 0 || idx >= len(a.commits) {
		idx = 0
	}

	c := a.commits[idx]
	if a.detail == nil || a.detailHash != c.Hash {
		loading := a.detailLoading && a.detailPending == c.Hash
		return summaryDetail(c, loading)
	}

	if a.detailFile >= 0 && a.detailFile < len(a.detailDiffs) {
		return a.diffLines(a.detailDiffs[a.detailFile])
	}

	return commitDetailLines(a.detail, a.detailDiffs)
}

// summaryDetail is the compact preview shown before a commit is opened.
func summaryDetail(c gitcli.Commit, loading bool) []DetailLine {
	hint := "Press Enter to open commit"
	if loading {
		hint = "Loading commit..."
	}

	return []DetailLine{
		{Text: c.Subject, Class: "title"},
		{Text: "author: " + c.Author, Class: "muted"},
		{Text: "date: " + formatDate(c.When), Class: "muted"},
		{Text: "hash: " + c.Hash, Class: "mono"},
		{Text: fmt.Sprintf("+%d added, -%d removed", c.Added, c.Removed), Class: "muted"},
		{Text: " ", Class: ""},
		{Text: hint, Class: "muted"},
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
	}
	if len(d.Parents) > 1 {
		rows = append(rows, DetailLine{
			Text:  fmt.Sprintf("merge commit (%d parents) · changes vs first parent", len(d.Parents)),
			Class: "muted",
		})
	}

	rows = append(rows,
		DetailLine{Text: statsText(diffs), Class: "muted"},
		DetailLine{Text: " ", Class: ""},
	)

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
			Label:   fmt.Sprintf("%s %s, +%d added, -%d removed", st, name, f.Added, f.Removed),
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

	return fmt.Sprintf("%d %s changed, +%d added, -%d removed", files, word, added, removed)
}

// diffLines renders one file's unified diff with hunk headers and line
// numbers.
func (a *App) diffLines(f gitcli.FileDiff) []DetailLine {
	rows := []DetailLine{
		{Text: " ", Class: ""},
		{
			ID:     "detail-back",
			Action: act("detail-back"),
			Label:  "Back to changed files",
			Class:  "link",
			Text:   "<- Changed files",
		},
		{Text: " ", Class: ""},
		{Text: f.Path(), Class: "title"},
		{Text: " ", Class: ""},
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

// hunkLineRows renders the lines of one hunk. Word-level highlights are
// paired here but computed later in buildDetailLines only for visible rows,
// so opening a huge diff does not diff every paired line up front.
func hunkLineRows(h gitcli.Hunk) []DetailLine {
	rows := make([]DetailLine, 0, len(h.Lines))
	pairs := make([]int, len(h.Lines))
	for i := range pairs {
		pairs[i] = -1
	}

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

		matched := min(addStart-delStart, i-addStart)
		for k := 0; k < matched; k++ {
			pairs[delStart+k] = addStart + k
			pairs[addStart+k] = delStart + k
		}
	}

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
		row := DetailLine{
			Label: diffLineLabel(line),
			Class: class,
			Diff:  true,
			OldNo: lineNumber(line.Old),
			NewNo: lineNumber(line.New),
			Sign:  sign,
			Parts: []DiffPart{{Text: line.Text}},
		}
		if pair := pairs[i]; pair >= 0 {
			row.paired = true
			row.pairText = h.Lines[pair].Text
		}

		rows = append(rows, row)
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

	return fmt.Sprintf("%c  +%d added, -%d removed", f.Status, f.Added, f.Removed)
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

// detailUsableH is the detail pane height below the top inset.
func detailUsableH(paneH int) int {
	h := paneH - detailTopInset
	if h < 0 {
		return 0
	}

	return h
}

// diffWrapCols is how many monospace columns fit in the diff code area.
func diffWrapCols(paneW int) int {
	cols := (paneW - DiffCodeLeft - DiffRightPad) / diffCharW
	if cols < 8 {
		cols = 8
	}

	return cols
}

// finishDiffLines resolves word highlights, then wraps long diff lines onto
// extra fixed-height rows so they stay inside the pane.
func finishDiffLines(entries []DetailLine, paneW int) []DetailLine {
	cols := diffWrapCols(paneW)
	out := make([]DetailLine, 0, len(entries))
	for _, row := range entries {
		if !row.Diff {
			out = append(out, row)

			continue
		}

		if row.paired {
			text := joinParts(row.Parts)
			switch row.Sign {
			case "-":
				row.Parts, _ = wordDiff(text, row.pairText)
			case "+":
				_, row.Parts = wordDiff(row.pairText, text)
			}

			row.paired = false
			row.pairText = ""
		}

		out = append(out, wrapDiffRow(row, cols)...)
	}

	return out
}

func joinParts(parts []DiffPart) string {
	var b strings.Builder
	for _, part := range parts {
		b.WriteString(part.Text)
	}

	return b.String()
}

func wrapDiffRow(row DetailLine, cols int) []DetailLine {
	if cols <= 0 || runeCount(row.Parts) <= cols {
		return []DetailLine{row}
	}

	chunks := splitParts(row.Parts, cols)
	rows := make([]DetailLine, 0, len(chunks))
	for i, parts := range chunks {
		next := row
		next.Parts = parts
		if i == 0 {
			rows = append(rows, next)

			continue
		}

		next.OldNo = ""
		next.NewNo = ""
		next.Sign = ""
		next.Label = "Continued line"
		next.paired = false
		next.pairText = ""
		rows = append(rows, next)
	}

	return rows
}

func runeCount(parts []DiffPart) int {
	n := 0
	for _, part := range parts {
		n += len([]rune(part.Text))
	}

	return n
}

// splitParts breaks highlighted runs onto rows of at most cols runes.
func splitParts(parts []DiffPart, cols int) [][]DiffPart {
	rows := make([][]DiffPart, 0, 2)
	var cur []DiffPart

	used := 0
	for _, part := range parts {
		runes := []rune(part.Text)
		off := 0
		for off < len(runes) {
			room := cols - used
			if room == 0 {
				rows = append(rows, cur)
				cur = nil
				used = 0
				room = cols
			}

			n := len(runes) - off
			if n > room {
				n = room
			}

			cur = appendPart(cur, string(runes[off:off+n]), part.Highlight)
			used += n
			off += n
		}
	}

	if len(cur) > 0 {
		rows = append(rows, cur)
	}

	if len(rows) == 0 {
		return [][]DiffPart{{}}
	}

	return rows
}

// buildDetailLines windows detail rows. Diff code stays at the gutter; long
// lines are already wrapped by finishDiffLines.
func buildDetailLines(entries []DetailLine, lay paneLayout, offset int) []DetailLine {
	start, end := rowWindow(offset, lay.Detail.H, DetailRowH, len(entries), RowOverscan)
	out := make([]DetailLine, 0, end-start)

	for i := start; i < end; i++ {
		top := i*DetailRowH - offset + detailTopInset
		// Render only rows fully inside the pane. Partial rows let inner
		// bars such as the file stat bar paint above the pane, over the
		// toolbar. The top inset is clipped like a negative top; the
		// usable viewport is the pane height minus that inset.
		usable := detailUsableH(lay.Detail.H)
		if top < detailTopInset || top-detailTopInset+DetailRowH > usable {
			continue
		}

		row := entries[i]
		row.Top = top
		row.H = DetailRowH
		if row.Diff {
			row.CodeX = DiffCodeLeft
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
