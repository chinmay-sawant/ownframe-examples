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
	minDiffCols    = 8
	minStatTotal   = 1
	wordDiffLims   = 40000
	detailTopInset = 8

	// fileStatNumW matches .fnum. The other file-row widths match ui.html so
	// the path can be shortened from the left to the room it actually has.
	fileStatNumW   = 72
	fileRowPad     = 24
	fileRowGap     = 8
	fileRowGaps    = 3
	fileStatusW    = 18
	fileNameCharW  = 7
	fileNameChrome = fileRowPad + fileRowGaps*fileRowGap + fileStatusW + statBarW + fileStatNumW

	detailTextPad = 28
	titleCharW    = 8
	bodyCharW     = 7
	monoCharW     = 7
	hunkCharW     = 7

	sideRowPad     = 28
	sideFileGap    = 8
	sideStatusW    = 18
	sideNameCharW  = 7
	sideFileChrome = sideRowPad + sideFileGap + sideStatusW

	minShownCols = 4
	ellipsis     = "…"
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

	if a.confirm != nil && (a.confirm.stashRef != "" || a.confirm.tag != "") {
		return confirmRows(a.confirm)
	}

	if a.showStash {
		return a.stashLines()
	}

	if a.compareOn {
		return a.compareLines()
	}

	if a.wtPath != "" {
		return a.workingTreeLines()
	}

	return a.withFilters(a.commitPaneLines())
}

func (a *App) commitPaneLines() []DetailLine {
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

	return withCommitActions(commitDetailLines(a.detail, a.detailDiffs), a.detail)
}

// withCommitActions puts the commit actions above the changed-files list.
func withCommitActions(rows []DetailLine, d *gitcli.Detail) []DetailLine {
	for i, r := range rows {
		if r.Class == "section" && strings.HasPrefix(r.Text, "Changed files") {
			out := append([]DetailLine{}, rows[:i]...)
			out = append(out, commitActions(d)...)
			out = append(out, DetailLine{Text: " "})

			return append(out, rows[i:]...)
		}
	}

	return rows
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
	}
	rows = append(rows, a.diffToggles(f.Path())...)
	rows = append(rows, DetailLine{Text: " ", Class: ""})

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
		rows = append(rows, a.hunkRows(h, f.Path())...)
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
	if cols < minDiffCols {
		cols = minDiffCols
	}

	return cols
}

// finishDiffLines resolves word highlights. One source line stays one row so
// its gutter scrolls with it; long code is sliced later by detailScrollX.
func finishDiffLines(entries []DetailLine) []DetailLine {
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

		out = append(out, row)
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

func runeCount(parts []DiffPart) int {
	n := 0
	for _, part := range parts {
		n += len([]rune(part.Text))
	}

	return n
}

// sliceParts returns the rune window [offset, offset+cols) of highlighted
// runs. A cut through a highlighted word stays highlighted.
func sliceParts(parts []DiffPart, offset, cols int) []DiffPart {
	if cols <= 0 {
		return []DiffPart{}
	}

	if offset < 0 {
		offset = 0
	}

	if offset == 0 && runeCount(parts) <= cols {
		return parts
	}

	var out []DiffPart

	skip := offset
	remain := cols
	for _, part := range parts {
		if remain <= 0 {
			break
		}

		runes := []rune(part.Text)
		if skip >= len(runes) {
			skip -= len(runes)

			continue
		}

		runes = runes[skip:]
		skip = 0
		if len(runes) > remain {
			runes = runes[:remain]
		}

		out = appendPart(out, string(runes), part.Highlight)
		remain -= len(runes)
	}

	if out == nil {
		return []DiffPart{}
	}

	return out
}

// ellipsizeEnd shortens s with a trailing ellipsis so it is at most maxRunes.
func ellipsizeEnd(s string, maxRunes int) string {
	runes := []rune(s)
	if maxRunes <= 0 {
		return ""
	}

	if len(runes) <= maxRunes {
		return s
	}

	if maxRunes == 1 {
		return ellipsis
	}

	return string(runes[:maxRunes-1]) + ellipsis
}

// ellipsizePath shortens a path from the left, keeping the file name.
// A separator inside the kept tail is preferred so the text reads "…/name".
func ellipsizePath(path string, maxRunes int) string {
	runes := []rune(path)
	if maxRunes <= 0 {
		return ""
	}

	if len(runes) <= maxRunes {
		return path
	}

	if maxRunes == 1 {
		return ellipsis
	}

	tail := runes[len(runes)-(maxRunes-1):]
	cut := 0
	found := false
	for i, r := range tail {
		if (r == '/' || r == '\\') && i < len(tail)-1 {
			cut = i
			found = true
		}
	}

	if found {
		return ellipsis + string(tail[cut:])
	}

	return ellipsis + string(tail)
}

func colsIn(width, charW int) int {
	if charW < 1 {
		charW = 1
	}

	cols := width / charW
	if cols < minShownCols {
		return minShownCols
	}

	return cols
}

func fileNameCols(paneW int) int {
	return colsIn(paneW-fileNameChrome, fileNameCharW)
}

func sideFileCols(sidebarW int) int {
	return colsIn(sidebarW-sideFileChrome, sideNameCharW)
}

func textCols(paneW, charW int) int {
	width := paneW - detailTextPad
	if width < 1 {
		width = 1
	}

	return colsIn(width, charW)
}

// detailClipCharW is the column width for rows that must stay inside the pane.
// File rows and diff code are fitted separately.
func detailClipCharW(row DetailLine) (int, bool) {
	switch {
	case row.Class == "title":
		return titleCharW, true
	case row.Class == "mono":
		return monoCharW, true
	case row.Class == "diff-hunk":
		return hunkCharW, true
	case strings.HasPrefix(row.Text, "author: "):
		return bodyCharW, true
	default:
		return 0, false
	}
}

// fitDetailLine truncates one non-diff row to the pane. The full string stays
// in Label. Paths lose their prefix; titles, the author, the hash, and hunk
// headers lose their suffix.
func fitDetailLine(row DetailLine, paneW int) DetailLine {
	if row.File {
		full := row.Text
		row.Text = ellipsizePath(full, fileNameCols(paneW))
		if row.Label == "" {
			row.Label = full
		}

		return row
	}

	charW, ok := detailClipCharW(row)
	if !ok {
		return row
	}

	full := row.Text
	if row.Label == "" {
		row.Label = full
	}

	row.Text = ellipsizeEnd(full, textCols(paneW, charW))

	return row
}

func detailRowTop(index, offset int) int {
	return index*DetailRowH - offset + detailTopInset
}

func detailRowShown(top, paneH int) bool {
	usable := detailUsableH(paneH)

	return top >= detailTopInset && top-detailTopInset+DetailRowH <= usable
}

// longestVisibleDiff is the rune length of the longest diff line fully inside
// the pane. Sideways scroll stops at the end of that line.
func longestVisibleDiff(lines []DetailLine, lay paneLayout, offset int) int {
	longest := 0
	for i := range lines {
		top := detailRowTop(i, offset)
		if !detailRowShown(top, lay.Detail.H) || !lines[i].Diff {
			continue
		}

		if n := runeCount(lines[i].Parts); n > longest {
			longest = n
		}
	}

	return longest
}

// buildDetailLines windows detail rows. Diff code keeps its gutter and shows
// the columns from scrollX; other rows are ellipsized to the pane width.
func buildDetailLines(entries []DetailLine, lay paneLayout, offset, scrollX int) []DetailLine {
	start, end := rowWindow(offset, lay.Detail.H, DetailRowH, len(entries), RowOverscan)
	out := make([]DetailLine, 0, end-start)
	codeCols := diffWrapCols(lay.Detail.W)

	for i := start; i < end; i++ {
		top := detailRowTop(i, offset)
		// Render only rows fully inside the pane. Partial rows let inner
		// bars such as the file stat bar paint above the pane, over the
		// toolbar. The top inset is clipped like a negative top; the
		// usable viewport is the pane height minus that inset.
		if !detailRowShown(top, lay.Detail.H) {
			continue
		}

		row := entries[i]
		row.Top = top
		row.H = DetailRowH
		if row.Diff {
			row.CodeX = DiffCodeLeft
			row.Parts = sliceParts(row.Parts, scrollX, codeCols)
		} else {
			row = fitDetailLine(row, lay.Detail.W)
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
