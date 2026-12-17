package ui

import (
	"strings"
	"testing"
	"time"

	"github.com/chinmay-sawant/ownframe-examples/git-client/gitcli"
)

func TestSideBySideRowsPairChanges(t *testing.T) {
	h := gitcli.Hunk{Lines: []gitcli.Line{
		{Kind: ' ', Text: "keep", Old: 1, New: 1},
		{Kind: '-', Text: "old", Old: 2},
		{Kind: '+', Text: "new", New: 2},
		{Kind: '+', Text: "extra", New: 3},
	}}

	rows := sideBySideRows(h)
	if len(rows) != 3 {
		t.Fatalf("rows %+v", rows)
	}

	if rows[1].LeftText != "old" || rows[1].RightText != "new" || rows[1].LeftKind != "del" || rows[1].RightKind != "add" {
		t.Fatalf("pair %+v", rows[1])
	}

	if rows[2].LeftKind != "empty" || rows[2].RightText != "extra" {
		t.Fatalf("extra %+v", rows[2])
	}
}

func TestApplyBlameTagsRowsByNewLine(t *testing.T) {
	rows := []DetailLine{{NewNo: "2"}, {OldNo: "3"}}
	out := applyBlame(rows, []gitcli.BlameLine{{Line: 2, Author: "Ada", Hash: "abcdef0123"}})

	if out[0].Blame != "Ada abcdef0" || out[1].Blame != "" {
		t.Fatalf("blame %+v", out)
	}
}

func TestStashRefOK(t *testing.T) {
	for ref, want := range map[string]bool{"stash@{0}": true, "stash@{12}": true, "stash@{}": false, "HEAD": false, "stash@{1};rm": false} {
		if stashRefOK(ref) != want {
			t.Fatalf("%q want %v", ref, want)
		}
	}
}

func TestPhase11Flows(t *testing.T) {
	repo := newRepo(t)
	base := testTime()
	writeFile(t, repo, "a.txt", "one\ntwo\n")
	g(t, repo, "add", "-A")
	commitAt(t, repo, base, "base")
	writeFile(t, repo, "a.txt", "one\nTWO\n")
	g(t, repo, "add", "-A")
	top := commitAt(t, repo, base.Add(time.Hour), "change two")

	// A stash to list and drop.
	writeFile(t, repo, "a.txt", "one\nTWO\nthree\n")
	g(t, repo, "stash", "push", "-q")

	app := newTestApp(t, repo, "")
	flush(t, app)
	pressKey(t, app, "enter")
	flush(t, app)

	if !strings.Contains(detailText(app.View()), "Create tag") {
		t.Fatalf("commit actions missing: %s", detailText(app.View()))
	}

	// Stash view lists and drops.
	clickAction(t, app, "stash")
	flush(t, app)

	if !app.showStash || len(app.stashes) != 1 {
		t.Fatalf("stash state show=%v n=%d", app.showStash, len(app.stashes))
	}

	clickID(t, app, "stash-drop-0")
	flush(t, app)
	clickAction(t, app, "confirm-discard")
	flush(t, app)

	if len(app.stashes) != 0 {
		t.Fatalf("stash not dropped: %+v", app.stashes)
	}

	// Back to the commit, open the file diff in side-by-side mode with blame.
	clickAction(t, app, "stash-close")
	flush(t, app)
	pressKey(t, app, "enter")
	flush(t, app)
	app.openFile(0)
	app.refresh()
	flush(t, app)

	clickAction(t, app, "diff-mode")
	flush(t, app)

	if !app.splitDiff || !strings.Contains(detailText(app.View()), "Unified diff") {
		t.Fatalf("split mode not on: %s", detailText(app.View()))
	}

	clickAction(t, app, "blame-toggle")
	flush(t, app)

	if !app.blameReady || len(app.blame) == 0 {
		t.Fatalf("blame not loaded: %+v err=%q", app.blame, app.statusErr)
	}

	// Tag the commit.
	clickAction(t, app, "detail-back")
	flush(t, app)

	if !app.View().ShowTag {
		t.Fatal("tag field hidden")
	}

	app.page.Form().SetFormValue("tag-name", "v9")
	clickAction(t, app, "create-tag")
	flush(t, app)

	if out := g(t, repo, "tag", "--list", "v9"); !strings.Contains(out, "v9") {
		t.Fatalf("tag missing, err=%q", app.statusErr)
	}

	_ = top
}

func TestSearchHistoryAndCompare(t *testing.T) {
	repo := newRepo(t)
	base := testTime()
	writeFile(t, repo, "a.txt", "one\n")
	writeFile(t, repo, "b.txt", "b\n")
	g(t, repo, "add", "-A")
	commitAt(t, repo, base, "base")
	g(t, repo, "checkout", "-q", "-b", "feat")
	writeFile(t, repo, "a.txt", "one\nneedle\n")
	g(t, repo, "add", "-A")
	commitAt(t, repo, base.Add(time.Hour), "add needle")
	g(t, repo, "checkout", "-q", "main")
	writeFile(t, repo, "b.txt", "b\nmore\n")
	g(t, repo, "add", "-A")
	commitAt(t, repo, base.Add(2*time.Hour), "touch b")

	app := newTestApp(t, repo, "")
	flush(t, app)

	app.page.Form().SetFormValue("pickaxe", "needle")
	clickAction(t, app, "search-commits")
	flush(t, app)

	if len(app.commits) != 1 || app.commits[0].Subject != "add needle" {
		t.Fatalf("search commits %+v err=%q", app.commits, app.statusErr)
	}

	clickAction(t, app, "search-clear")
	flush(t, app)

	if len(app.commits) < 3 {
		t.Fatalf("clear search: %d commits", len(app.commits))
	}

	app.openFileHistory("b.txt")
	flush(t, app)

	if len(app.commits) != 2 {
		t.Fatalf("file history %d commits", len(app.commits))
	}

	app.clearFileHistory()
	flush(t, app)

	app.startCompare("main", "feat")
	flush(t, app)

	if app.compare == nil || len(app.compare.Diffs) == 0 {
		t.Fatalf("compare %+v err=%q", app.compare, app.statusErr)
	}
}
