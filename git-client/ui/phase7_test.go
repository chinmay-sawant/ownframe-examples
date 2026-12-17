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

func TestTypingUsesRealKeySequence(t *testing.T) {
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

	clickBox(t, app, boxByID(t, app, "commit-subject"))
	if got := app.page.Edit().FocusedField(); got != "commit-subject" {
		t.Fatalf("focused field = %q, want commit-subject", got)
	}

	text := "jsurfi typed"
	for _, ch := range text {
		key := string(ch)
		if ch == ' ' {
			key = "space"
		}

		if err := app.page.Edit().KeyDown(ctx, key); err != nil {
			t.Fatal(err)
		}

		if err := app.page.Edit().Type(ctx, string(ch)); err != nil {
			t.Fatal(err)
		}
	}

	if app.commitSubj != text {
		t.Fatalf("subject = %q, want %q", app.commitSubj, text)
	}

	if app.selectedHash() != selected || app.showInsights || len(app.status.Staged()) != 0 {
		t.Fatal("typing in the subject triggered a shortcut")
	}

	clickBox(t, app, boxByID(t, app, "commit-body"))
	if got := app.page.Edit().FocusedField(); got != "commit-body" {
		t.Fatalf("focused field = %q, want commit-body", got)
	}

	for _, part := range []string{"line one", "\n", "line two"} {
		if part == "\n" {
			if err := app.page.Edit().KeyDown(ctx, "enter"); err != nil {
				t.Fatal(err)
			}

			continue
		}

		if err := app.page.Edit().Type(ctx, part); err != nil {
			t.Fatal(err)
		}
	}

	if !strings.Contains(app.commitBody, "line one") || !strings.Contains(app.commitBody, "line two") {
		t.Fatalf("body = %q", app.commitBody)
	}

	if err := app.page.Edit().Backspace(ctx); err != nil {
		t.Fatal(err)
	}

	if strings.HasSuffix(app.commitBody, "\n") {
		t.Fatalf("backspace did not edit body: %q", app.commitBody)
	}
}

func TestEnterShowsLoadingAndDoesNotDuplicateDetailRequests(t *testing.T) {
	repo := newRepo(t)
	base := testTime()
	commitAt(t, repo, base, "first", "first body")
	top := commitAt(t, repo, base.Add(time.Hour), "second", "second body")

	app := newTestApp(t, repo, "")
	app.now = func() time.Time { return base.Add(2 * time.Hour) }
	flush(t, app)
	ctx := context.Background()

	if err := app.page.Edit().KeyDown(ctx, "enter"); err != nil {
		t.Fatal(err)
	}

	if !app.detailLoading || app.detailPending != top {
		t.Fatalf("after Enter loading=%v pending=%q, want true/%q", app.detailLoading, app.detailPending, top)
	}

	if !displayHasText(t, app, "Loading commit...") {
		t.Fatal("Enter did not show the loading hint immediately")
	}

	if err := app.page.Edit().KeyDown(ctx, "enter"); err != nil {
		t.Fatal(err)
	}

	if !app.detailLoading || app.detailPending != top {
		t.Fatalf("repeat Enter changed loading=%v pending=%q", app.detailLoading, app.detailPending)
	}

	flush(t, app)
	if app.detailLoading || app.detailPending != "" || app.detailHash != top {
		t.Fatalf("after load loading=%v pending=%q hash=%q", app.detailLoading, app.detailPending, app.detailHash)
	}

	if !displayHasText(t, app, "second body") {
		t.Fatal("Enter did not open the selected commit detail")
	}
}

func TestEnterInSubjectSubmitsCommit(t *testing.T) {
	repo := newRepo(t)
	base := testTime()
	writeFile(t, repo, "a.txt", "a\n")
	g(t, repo, "add", "-A")
	commitAt(t, repo, base, "base")
	writeFile(t, repo, "a.txt", "b\n")
	g(t, repo, "add", "a.txt")

	app := newTestApp(t, repo, "")
	app.now = func() time.Time { return base.Add(time.Hour) }
	flush(t, app)
	ctx := context.Background()

	clickBox(t, app, boxByID(t, app, "commit-subject"))
	if err := app.page.Edit().Type(ctx, "enter subject"); err != nil {
		t.Fatal(err)
	}

	// A single-line input does not consume Enter as a newline; the host
	// follows the key with Submit, which invokes the page submit handler.
	if err := app.page.Edit().KeyDown(ctx, "enter"); err != nil {
		t.Fatal(err)
	}

	if err := app.page.Edit().Submit(ctx); err != nil {
		t.Fatal(err)
	}

	flush(t, app)
	if app.statusErr != "" {
		t.Fatalf("Enter submit failed: %s", app.statusErr)
	}

	detail, err := repo.Show(ctx, "HEAD")
	if err != nil {
		t.Fatal(err)
	}

	if detail.Subject != "enter subject" {
		t.Fatalf("HEAD subject = %q, want enter subject", detail.Subject)
	}

	if app.commitSubj != "" {
		t.Fatalf("commit subject not cleared: %q", app.commitSubj)
	}
}

func TestInitialLoadSkeletonAnimates(t *testing.T) {
	repo := newRepo(t)
	commitAt(t, repo, testTime(), "first")

	app := newTestApp(t, repo, "")
	stats := app.page.Probe().Motion()
	if stats.Bound == 0 {
		t.Fatalf("skeleton animation not bound: %+v", stats)
	}

	if stats.LastError != "" {
		t.Fatalf("skeleton animation bind error: %q gaps=%v", stats.LastError, stats.Gaps)
	}

	if err := app.page.Testing().Tick(context.Background()); err != nil {
		t.Fatal(err)
	}

	stats = app.page.Probe().Motion()
	if stats.Active == 0 {
		t.Fatalf("skeleton animation not active after tick: %+v", stats)
	}
}

func TestTypingSurvivesRedrawAndPolling(t *testing.T) {
	repo := newRepo(t)
	base := testTime()
	writeFile(t, repo, "a.txt", "a\n")
	g(t, repo, "add", "-A")
	commitAt(t, repo, base, "base")

	app := newTestApp(t, repo, "")
	app.now = func() time.Time { return base.Add(time.Hour) }
	flush(t, app)
	ctx := context.Background()

	clickBox(t, app, boxByID(t, app, "commit-subject"))
	if err := app.page.Edit().Type(ctx, "abc"); err != nil {
		t.Fatal(err)
	}

	// Auto polling must skip while a form field has focus.
	app.pollEvery = autoPollEvery
	app.lastPoll = time.Now().Add(-2 * autoPollEvery)
	if err := app.page.Testing().Tick(ctx); err != nil {
		t.Fatal(err)
	}

	if !app.work.idle() || app.loading {
		t.Fatal("polling ran while the commit subject was focused")
	}

	if err := app.Redraw(ctx); err != nil {
		t.Fatal(err)
	}

	if got := app.page.Edit().FocusedField(); got != "commit-subject" {
		t.Fatalf("focus lost after redraw: %q", got)
	}

	if err := app.page.Edit().Type(ctx, "d"); err != nil {
		t.Fatal(err)
	}

	if app.commitSubj != "abcd" {
		t.Fatalf("subject after redraw = %q, want abcd", app.commitSubj)
	}
}

func TestOptionsFlags(t *testing.T) {
	repo := newRepo(t)
	commitAt(t, repo, testTime(), "base")

	app, err := New(context.Background(), Options{
		Repo:          repo,
		Width:         testWidth,
		Height:        testHeight,
		DataDir:       t.TempDir(),
		DevTools:      true,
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

	if !app.page.Testing().DevTools() {
		t.Fatal("DevTools option did not open the developer overlay")
	}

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
