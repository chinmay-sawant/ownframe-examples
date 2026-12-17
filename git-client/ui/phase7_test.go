package ui

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/chinmay-sawant/ownframe"
)

func focusNextUntil(t *testing.T, app *App, id string) {
	t.Helper()

	ctx := context.Background()
	for i := 0; i < 300; i++ {
		if app.page.Form().FocusID() == id {
			return
		}

		if err := app.page.Form().FocusNext(ctx); err != nil {
			t.Fatal(err)
		}
	}

	t.Fatalf("focus never reached %q (last %q)", id, app.page.Form().FocusID())
}

func TestOptionsFlags(t *testing.T) {
	repo := newRepo(t)
	commitAt(t, repo, testTime(), "base")

	app, err := New(context.Background(), Options{
		Repo:          repo,
		Width:         testWidth,
		Height:        testHeight,
		DataDir:       t.TempDir(),
		Perf:          true,
		NoAnimations:  true,
		DisableCull:   true,
		DisableRetain: true,
	})
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = app.Close() })
	flush(t, app)

	if !app.page.Window().Perf() {
		t.Fatal("Perf option did not enable pipeline timing")
	}

	if app.page.Window().Animations() || app.page.Window().Transitions() {
		t.Fatal("NoAnimations option did not turn the motion drivers off")
	}
}

func TestKeyboardShortcutsAndFieldGuard(t *testing.T) {
	repo := newRepo(t)
	base := testTime()
	writeFile(t, repo, "a.txt", "a\n")
	g(t, repo, "add", "-A")
	commitAt(t, repo, base, "base")
	writeFile(t, repo, "a.txt", "changed\n")

	app := newTestApp(t, repo, "")
	app.now = func() time.Time { return base.Add(time.Hour) }
	flush(t, app)
	ctx := context.Background()

	selected := app.selectedHash()

	// Typing shortcut letters into the commit subject must stay text.
	clickBox(t, app, boxByID(t, app, "commit-subject"))
	if err := app.page.Edit().Type(ctx, "jsurfi"); err != nil {
		t.Fatal(err)
	}

	if app.commitSubj != "jsurfi" {
		t.Fatalf("subject = %q", app.commitSubj)
	}

	if app.selectedHash() != selected || len(app.status.Unstaged()) != 1 || app.showInsights {
		t.Fatal("typing in the subject triggered a shortcut")
	}

	if err := app.page.Form().Focus(ctx, ""); err != nil {
		t.Fatal(err)
	}

	pressKey(t, app, "i")
	if app.View().Insights == nil {
		t.Fatal("i did not open insights")
	}

	pressKey(t, app, "i")
	if app.View().Insights != nil {
		t.Fatal("i did not close insights")
	}

	pressKey(t, app, "s")
	flush(t, app)
	if len(app.status.Unstaged()) != 0 || len(app.status.Staged()) == 0 {
		t.Fatal("s did not stage all changes")
	}

	pressKey(t, app, "u")
	flush(t, app)
	if len(app.status.Staged()) != 0 || len(app.status.Unstaged()) == 0 {
		t.Fatal("u did not unstage all changes")
	}

	// Tab focus reaches the toolbar button; Space activates it.
	focusNextUntil(t, app, "btn-theme")
	if err := app.page.Edit().KeyDown(ctx, "space"); err != nil {
		t.Fatal(err)
	}

	if !app.dark {
		t.Fatal("Space on focused theme button did not toggle the theme")
	}

	// Tab focus reaches a change row; Enter opens its working diff.
	row := findSideItem(t, app.View(), func(item SideItem) bool {
		return item.File && item.Text == "a.txt" && strings.HasPrefix(string(item.Action), "change:unstaged:")
	})
	focusNextUntil(t, app, row.ID)
	if err := app.page.Edit().Submit(ctx); err != nil {
		t.Fatal(err)
	}

	flush(t, app)
	if app.wtPath != "a.txt" || app.wtStaged {
		t.Fatalf("keyboard activation did not open a.txt: %q", app.wtPath)
	}

	pressKey(t, app, "s")
	flush(t, app)
	if app.wtPath != "a.txt" || !app.wtStaged {
		t.Fatal("s on working view did not stage the file")
	}

	pressKey(t, app, "u")
	flush(t, app)
	if app.wtPath != "a.txt" || app.wtStaged {
		t.Fatal("u on working view did not unstage the file")
	}

	// d asks to discard; Tab focus and Enter confirm it.
	pressKey(t, app, "d")
	if app.confirm == nil {
		t.Fatal("d did not ask to discard")
	}

	focusNextUntil(t, app, "confirm-yes")
	if err := app.page.Edit().Submit(ctx); err != nil {
		t.Fatal(err)
	}

	flush(t, app)
	if got := readRepoFile(t, repo, "a.txt"); got != "a\n" {
		t.Fatalf("keyboard discard left %q", got)
	}
}

func TestAccessibilityNamesForRowsButtonsAndDiffs(t *testing.T) {
	repo := newRepo(t)
	base := testTime()
	writeFile(t, repo, "keep.txt", "line 1\nline 2\nline 3\n")
	g(t, repo, "add", "-A")
	commitAt(t, repo, base, "base")
	writeFile(t, repo, "keep.txt", "line 1\nline two\nline 3\n")
	g(t, repo, "add", "-A")
	commitAt(t, repo, base.Add(time.Hour), "change line")
	writeFile(t, repo, "keep.txt", "line 1\nline two\nline 3\nworking\n")

	app := newTestApp(t, repo, "")
	app.now = func() time.Time { return base.Add(2 * time.Hour) }
	flush(t, app)

	tree, err := app.page.Access().AccessibilityTree()
	if err != nil {
		t.Fatal(err)
	}

	if !treeHas(tree, "button", "Toggle light and dark theme") {
		t.Fatal("theme button missing accessible name")
	}

	if !treeHas(tree, "button", "Commit ") {
		t.Fatal("commit row missing accessible name")
	}

	if !treeHas(tree, "button", "Unstaged M keep.txt") {
		t.Fatal("working file row missing accessible name")
	}

	pressKey(t, app, "enter")
	flush(t, app)
	fileRow := findFileRow(t, app.View(), "keep.txt")
	clickID(t, app, fileRow.ID)

	tree, err = app.page.Access().AccessibilityTree()
	if err != nil {
		t.Fatal(err)
	}

	for _, want := range []string{"Hunk @@", "Removed line 2: line 2", "Added line 2: line two", "Line 1: line 1"} {
		if !treeHas(tree, "paragraph", want) {
			t.Fatalf("diff line missing accessible name %q", want)
		}
	}
}

func treeHas(tree ownframe.AccessibilityTree, role, name string) bool {
	for _, n := range tree.Nodes {
		if string(n.Role) == role && strings.Contains(n.Name, name) {
			return true
		}
	}

	return false
}
