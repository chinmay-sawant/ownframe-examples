package ui

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestWordDiffHighlightsChangedWord(t *testing.T) {
	oldParts, newParts := wordDiff("line 10", "line ten")
	if !hasHighlight(oldParts, "10") || !hasHighlight(newParts, "ten") {
		t.Fatalf("changed word not highlighted: old=%+v new=%+v", oldParts, newParts)
	}

	if hasHighlight(oldParts, "line") || hasHighlight(newParts, "line") {
		t.Fatalf("common word highlighted: old=%+v new=%+v", oldParts, newParts)
	}

	sameOld, sameNew := wordDiff("same line", "same line")
	if hasAnyHighlight(sameOld) || hasAnyHighlight(sameNew) {
		t.Fatalf("identical lines highlighted: old=%+v new=%+v", sameOld, sameNew)
	}
}

func hasHighlight(parts []DiffPart, text string) bool {
	for _, p := range parts {
		if p.Highlight && strings.Contains(p.Text, text) {
			return true
		}
	}

	return false
}

func hasAnyHighlight(parts []DiffPart) bool {
	for _, p := range parts {
		if p.Highlight {
			return true
		}
	}

	return false
}

func findFileRow(t *testing.T, view View, path string) DetailLine {
	t.Helper()

	for _, row := range view.DetailLines {
		if row.File && strings.Contains(row.Text, path) {
			return row
		}
	}

	t.Fatalf("file row %q missing from detail: %+v", path, view.DetailLines)

	return DetailLine{}
}

func detailText(view View) string {
	var b strings.Builder
	for _, row := range view.DetailLines {
		b.WriteString(row.Text)

		for _, p := range row.Parts {
			b.WriteString(p.Text)
		}

		b.WriteByte('\n')
	}

	return b.String()
}

func TestCommitDetailShowsMergeStatsAgainstFirstParent(t *testing.T) {
	repo := newRepo(t)
	base := testTime()
	writeFile(t, repo, "base.txt", "base\n")
	g(t, repo, "add", "-A")
	commitAt(t, repo, base, "base")

	g(t, repo, "switch", "-q", "-c", "feature")
	writeFile(t, repo, "b.txt", "one\ntwo\n")
	writeFile(t, repo, "d.txt", "new\n")
	g(t, repo, "add", "-A")
	commitAt(t, repo, base.Add(time.Hour), "feature work")

	g(t, repo, "switch", "-q", "main")
	writeFile(t, repo, "c.txt", "main\n")
	g(t, repo, "add", "-A")
	commitAt(t, repo, base.Add(2*time.Hour), "main work")

	g(t, repo, "merge", "-q", "--no-ff", "-m", "merge feature", "feature")
	merge := strings.TrimSpace(g(t, repo, "rev-parse", "HEAD"))

	app := newTestApp(t, repo, "")
	app.now = func() time.Time { return base.Add(3 * time.Hour) }
	flush(t, app)

	if app.selectedHash() != merge {
		t.Fatalf("selected = %q, want merge %q", app.selectedHash(), merge)
	}

	pressKey(t, app, "enter")
	flush(t, app)
	if app.detailHash != merge {
		t.Fatalf("merge detail hash = %q, want %q", app.detailHash, merge)
	}

	text := detailText(app.View())
	for _, want := range []string{
		"merge commit (2 parents) · changes vs first parent",
		"2 files changed, +3 added, -0 removed",
		"Changed files (2)",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("merge detail missing %q:\n%s", want, text)
		}
	}

	if !boxHasText(t, app, "detail", "merge commit (2 parents)") {
		t.Fatal("merge info missing from rendered detail")
	}

	var bRow DetailLine
	for _, row := range app.View().DetailLines {
		if row.File && row.Text == "b.txt" {
			bRow = row
		}
	}

	if !bRow.File || bRow.Added != 2 || bRow.Removed != 0 {
		t.Fatalf("b.txt merge stats = %+v", bRow)
	}

	if !boxHasText(t, app, bRow.ID, "+2 added, -0 removed") {
		t.Fatal("merge file row missing explicit added/removed counts")
	}
}

func TestDetailScrollingReusesCachedLinesAndLazyWordDiff(t *testing.T) {
	repo := newRepo(t)
	base := testTime()
	writeFile(t, repo, "f.txt", "line one\n")
	g(t, repo, "add", "-A")
	commitAt(t, repo, base, "base")

	var big strings.Builder
	big.WriteString("line one\n")
	for i := 0; i < 400; i++ {
		fmt.Fprintf(&big, "filler %03d\n", i)
	}

	writeFile(t, repo, "f.txt", big.String())
	g(t, repo, "add", "-A")
	top := commitAt(t, repo, base.Add(time.Hour), "big diff")

	app := newTestApp(t, repo, "")
	app.now = func() time.Time { return base.Add(2 * time.Hour) }
	flush(t, app)
	pressKey(t, app, "enter")
	flush(t, app)
	if app.detailHash != top {
		t.Fatalf("detail hash = %q, want %q", app.detailHash, top)
	}

	fileRow := findFileRow(t, app.View(), "f.txt")
	clickID(t, app, fileRow.ID)
	first := app.detailLines()
	if len(first) == 0 {
		t.Fatal("empty diff detail")
	}

	// Scrolling must not rebuild the detail line slice.
	lay := layoutFor(testWidth, testHeight)
	before := &first[0]
	if _, err := app.onWheel(context.Background(),
		float64(lay.Detail.X+10), float64(lay.Detail.Y+10), 0, -5); err != nil {
		t.Fatal(err)
	}

	after := app.detailLines()
	if len(after) != len(first) || &after[0] != before {
		t.Fatal("detail wheel rebuilt cached detail lines")
	}

	// Visible paired diff rows still receive word highlights from the lazy path.
	writeFile(t, repo, "f.txt", strings.Replace(big.String(), "line one\n", "line 1\n", 1))
	g(t, repo, "add", "-A")
	top2 := commitAt(t, repo, base.Add(3*time.Hour), "word change")
	clickAction(t, app, "refresh")
	flush(t, app)
	if app.selectedHash() != top2 {
		clickID(t, app, "c-"+top2)
		flush(t, app)
	}

	if app.selectedHash() != top2 {
		t.Fatalf("selected = %q, want %q", app.selectedHash(), top2)
	}

	pressKey(t, app, "enter")
	flush(t, app)
	row := findFileRow(t, app.View(), "f.txt")
	clickID(t, app, row.ID)

	var delHighlight, addHighlight bool
	for _, line := range app.View().DetailLines {
		if !line.Diff {
			continue
		}

		switch line.Sign {
		case "-":
			delHighlight = delHighlight || hasAnyHighlight(line.Parts)
		case "+":
			addHighlight = addHighlight || hasAnyHighlight(line.Parts)
		}
	}

	if !delHighlight || !addHighlight {
		t.Fatalf("lazy word highlight missing: del=%v add=%v", delHighlight, addHighlight)
	}
}

func TestCommitDetailShowsFilesStatsAndDiff(t *testing.T) {
	repo := newRepo(t)
	base := testTime()
	writeFile(t, repo, "keep.txt", "line 1\nline 2\nline 3\nline 4\nline 5\n")
	writeFile(t, repo, "gone.txt", "bye\n")
	writeFile(t, repo, "old-name.txt", "renamed content\n")
	g(t, repo, "add", "-A")
	commitAt(t, repo, base, "base")

	writeFile(t, repo, "keep.txt", "line 1\nline 2\nline 3\nline 4\nline five\n")
	writeFile(t, repo, "added.txt", "new file\n"+strings.Repeat("x", 160)+"\n")
	writeFile(t, repo, "img.bin", "\x00\x01\x02\x03")
	if err := os.Remove(filepath.Join(repo.Dir, "gone.txt")); err != nil {
		t.Fatal(err)
	}

	g(t, repo, "mv", "old-name.txt", "new-name.txt")
	g(t, repo, "add", "-A")
	top := commitAt(t, repo, base.Add(time.Hour), "change files", "body line one", "body line two")

	app := newTestApp(t, repo, "")
	app.now = func() time.Time { return base.Add(2 * time.Hour) }
	flush(t, app)
	pressKey(t, app, "enter")
	flush(t, app)

	if app.detailHash != top || len(app.detailDiffs) != 5 {
		t.Fatalf("detail hash=%q diffs=%d", app.detailHash, len(app.detailDiffs))
	}

	view := app.View()
	text := detailText(view)
	for _, want := range []string{
		"change files",
		"author: Ada <ada@example.com>",
		"committer: Ada",
		"hash: " + top,
		"5 files changed, +3 added, -2 removed",
		"body line one",
		"body line two",
		"Changed files (5)",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("detail missing %q:\n%s", want, text)
		}
	}

	checks := []struct {
		path   string
		status string
	}{
		{"keep.txt", "M"},
		{"added.txt", "A"},
		{"gone.txt", "D"},
		{"new-name.txt", "R"},
		{"img.bin", "A"},
	}

	for _, tc := range checks {
		row := findFileRow(t, view, tc.path)
		if row.Status != tc.status || row.StClass != strings.ToLower(tc.status) {
			t.Fatalf("%s status = %q/%q, want %q", tc.path, row.Status, row.StClass, tc.status)
		}

		if !boxHasText(t, app, row.ID, tc.status) || !boxHasText(t, app, row.ID, tc.path) {
			t.Fatalf("%s file row missing rendered status or path", tc.path)
		}
	}

	keep := findFileRow(t, view, "keep.txt")
	if keep.AddW != 22 || keep.DelW != 22 {
		t.Fatalf("keep stat bar = %d/%d, want 22/22", keep.AddW, keep.DelW)
	}

	clickID(t, app, keep.ID)
	if app.detailFile < 0 {
		t.Fatal("file click did not open the diff")
	}

	diffView := app.View()
	var delHighlight, addHighlight, hunk, hasOld5, hasNew5 bool
	var delRow, addRow, ctxRow DetailLine
	var haveDel, haveAdd, haveCtx bool

	for _, row := range diffView.DetailLines {
		if row.Class == "diff-hunk" && strings.HasPrefix(row.Text, "@@") {
			hunk = true
		}

		if !row.Diff {
			continue
		}

		switch row.Sign {
		case "-":
			delHighlight = delHighlight || hasAnyHighlight(row.Parts)
			hasOld5 = hasOld5 || row.OldNo == "5"
			delRow, haveDel = row, true
		case "+":
			addHighlight = addHighlight || hasAnyHighlight(row.Parts)
			hasNew5 = hasNew5 || row.NewNo == "5"
			addRow, haveAdd = row, true
		default:
			if !haveCtx {
				ctxRow, haveCtx = row, true
			}
		}
	}

	if !hunk || !delHighlight || !addHighlight || !hasOld5 || !hasNew5 || !haveDel || !haveAdd || !haveCtx {
		t.Fatalf("diff view missing parts: hunk=%v delHL=%v addHL=%v old5=%v new5=%v\n%s",
			hunk, delHighlight, addHighlight, hasOld5, hasNew5, detailText(diffView))
	}

	if !boxHasText(t, app, "detail", "@@") || !boxHasText(t, app, "detail", "line five") {
		t.Fatal("diff hunk or changed line missing from display")
	}

	x := diffView.Detail.X + 3
	if got := pixel(t, app, x, diffView.Detail.Y+addRow.Top+3); !near(got, [3]uint8{0xe6, 0xff, 0xec}) {
		t.Fatalf("added line background = %v", got)
	}

	if got := pixel(t, app, x, diffView.Detail.Y+delRow.Top+3); !near(got, [3]uint8{0xff, 0xeb, 0xe9}) {
		t.Fatalf("removed line background = %v", got)
	}

	if got := pixel(t, app, x, diffView.Detail.Y+ctxRow.Top+3); !near(got, [3]uint8{0xff, 0xff, 0xff}) {
		t.Fatalf("context line background = %v", got)
	}

	clickID(t, app, "detail-back")
	if app.detailFile != -1 {
		t.Fatalf("back did not close diff: file=%d", app.detailFile)
	}

	added := findFileRow(t, app.View(), "added.txt")
	clickID(t, app, added.ID)
	if app.detailFile < 0 {
		t.Fatal("added file click did not open diff")
	}

	var longLine bool
	for _, row := range app.View().DetailLines {
		if row.Diff && strings.Contains(partsText(row.Parts), strings.Repeat("x", 160)) {
			longLine = true
		}
	}

	if !longLine {
		t.Fatal("long added line missing from diff")
	}

	lay := layoutFor(testWidth, testHeight)
	took, err := app.onWheel(context.Background(),
		float64(lay.Detail.X+10), float64(lay.Detail.Y+10), -2, 0)
	if err != nil || !took || app.detailScrollX <= 0 {
		t.Fatalf("horizontal diff wheel = took %v scrollX %d err %v", took, app.detailScrollX, err)
	}

	var shifted bool
	for _, row := range app.View().DetailLines {
		if row.Diff && row.CodeX == DiffCodeLeft-app.detailScrollX {
			shifted = true
		}
	}

	if !shifted {
		t.Fatalf("diff code did not shift with scrollX=%d", app.detailScrollX)
	}

	clickID(t, app, "detail-back")
	img := findFileRow(t, app.View(), "img.bin")
	clickID(t, app, img.ID)
	if !boxHasText(t, app, "detail", "Binary file changed") {
		t.Fatal("binary file diff did not show the binary notice")
	}

	for _, row := range app.View().DetailLines {
		if row.Diff {
			t.Fatal("binary file diff emitted content lines")
		}
	}
}

func TestFileDiffHeaderHasInsetAndSpacer(t *testing.T) {
	repo := newRepo(t)
	base := testTime()
	writeFile(t, repo, "keep.txt", "line 1\n")
	g(t, repo, "add", "-A")
	commitAt(t, repo, base, "base")

	writeFile(t, repo, "keep.txt", "line 2\n")
	g(t, repo, "add", "-A")
	commitAt(t, repo, base.Add(time.Hour), "edit keep")

	app := newTestApp(t, repo, "")
	app.now = func() time.Time { return base.Add(2 * time.Hour) }
	flush(t, app)
	pressKey(t, app, "enter")
	flush(t, app)

	row := findFileRow(t, app.View(), "keep.txt")
	clickID(t, app, row.ID)
	if app.detailFile < 0 {
		t.Fatal("file click did not open the diff")
	}

	view := app.View()
	var back, path DetailLine
	var haveBack, havePath bool
	for _, line := range view.DetailLines {
		if line.ID == "detail-back" {
			back, haveBack = line, true
		}

		if line.Class == "title" && strings.Contains(line.Text, "keep.txt") {
			path, havePath = line, true
		}
	}

	if !haveBack || !havePath {
		t.Fatalf("diff header missing back=%v path=%v\n%s", haveBack, havePath, detailText(view))
	}

	wantTop := detailTopInset + DetailRowH
	if back.Top < wantTop {
		t.Fatalf("back link top = %d, want at least %d", back.Top, wantTop)
	}

	var blankBetween bool
	for _, line := range view.DetailLines {
		if line.Diff || strings.TrimSpace(line.Text) != "" {
			continue
		}

		if line.Top > back.Top && line.Top < path.Top {
			blankBetween = true
		}
	}

	if !blankBetween {
		t.Fatalf("no blank row between back link and path: %+v", view.DetailLines)
	}
}

func partsText(parts []DiffPart) string {
	var b strings.Builder
	for _, p := range parts {
		b.WriteString(p.Text)
	}

	return b.String()
}
