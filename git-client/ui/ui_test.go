package ui

import (
	"context"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/chinmay-sawant/ownframe-examples/git-client/gitcli"
)

func TestInitialLoadShowsSkeleton(t *testing.T) {
	repo := newRepo(t)
	commitAt(t, repo, testTime(), "first")

	app := newTestApp(t, repo, "")
	view := app.View()
	if !view.Loading || len(view.Skeleton) == 0 {
		t.Fatalf("initial view = loading %v skeleton %d rows, want loader rows", view.Loading, len(view.Skeleton))
	}

	if !displayHasText(t, app, "Loading repository...") {
		t.Fatal("initial load detail missing loading text")
	}

	if !strings.Contains(view.StatusText, "loading") {
		t.Fatalf("initial status = %q, want loading", view.StatusText)
	}

	flush(t, app)
	if app.View().Loading || len(app.View().Skeleton) != 0 {
		t.Fatal("skeleton stayed after the first load")
	}
}

func TestShellPanesAndCommits(t *testing.T) {
	repo := newRepo(t)
	base := testTime()
	commitAt(t, repo, base, "first")
	commitAt(t, repo, base.Add(time.Hour), "second")
	top := commitAt(t, repo, base.Add(2*time.Hour), "third")
	g(t, repo, "branch", "dev")
	g(t, repo, "tag", "v1")

	app := newTestApp(t, repo, "")
	app.now = func() time.Time { return base.Add(4 * time.Hour) }
	flush(t, app)

	view := app.View()
	if view.Sidebar.W != SidebarW || view.History.W <= 0 || view.Detail.W <= 0 {
		t.Fatalf("pane widths = %+v", view)
	}

	if view.Status.Y != view.History.Y+view.History.H || view.Toolbar.H != ToolbarH {
		t.Fatalf("pane heights = %+v", view)
	}

	if len(view.Rows) != 3 || view.Rows[0].Subject != "third" || view.Rows[0].Hash != top {
		t.Fatalf("rows = %+v", view.Rows)
	}

	if view.Rows[0].Class != "sel" {
		t.Fatalf("selected row class = %q", view.Rows[0].Class)
	}

	if !boxHasText(t, app, "c-"+top, "third") || !boxHasText(t, app, "detail", "Press Enter to open commit") {
		t.Fatal("row or detail box missing rendered text")
	}

	var haveMain, haveDev, haveTag, haveGroup bool

	for _, item := range view.SideItems {
		haveGroup = haveGroup || item.Class == "group"
		haveMain = haveMain || item.Text == "* main"
		haveDev = haveDev || item.Text == "dev"
		haveTag = haveTag || item.Text == "v1"
	}

	if !haveGroup || !haveMain || !haveDev || !haveTag {
		t.Fatalf("sidebar items = %+v", view.SideItems)
	}

	if len(view.Buttons) != 6 {
		t.Fatalf("buttons = %+v", view.Buttons)
	}

	if len(view.DetailLines) == 0 || view.DetailLines[0].Text != "third" {
		t.Fatalf("detail = %+v", view.DetailLines)
	}

	for _, id := range []string{"toolbar", "sidebar", "history", "detail", "statusbar"} {
		if _, ok := app.page.BoxByID(id); !ok {
			t.Fatalf("pane box %q missing", id)
		}
	}

	if !displayHasText(t, app, "third") {
		t.Fatal("display missing selected commit subject")
	}

	if view.StatusText == "" || !displayHasText(t, app, "3 commits") {
		t.Fatalf("status = %q", view.StatusText)
	}
}

func TestThemeToggleAndPersistence(t *testing.T) {
	repo := newRepo(t)
	commitAt(t, repo, testTime(), "first")
	dataDir := t.TempDir()

	app := newTestApp(t, repo, dataDir)
	app.now = func() time.Time { return testTime().Add(time.Hour) }
	flush(t, app)
	if app.dark {
		t.Fatal("default theme should be light")
	}

	view := app.View()
	historyBox := boxByID(t, app, "history")
	statusBox := boxByID(t, app, "statusbar")
	light := pixel(t, app, view.Sidebar.X+8, view.Sidebar.Y+view.Sidebar.H-8)
	clickAction(t, app, "theme")
	if !app.dark || !app.View().Dark {
		t.Fatal("click did not switch to dark")
	}

	if got, ok := readTheme(themePath(dataDir)); !ok || got != themeDarkName {
		t.Fatalf("stored theme = %q ok=%v", got, ok)
	}

	if after := boxByID(t, app, "history"); after.X != historyBox.X || after.Y != historyBox.Y || after.W != historyBox.W || after.H != historyBox.H {
		t.Fatalf("theme moved history pane: %+v -> %+v", historyBox, after)
	}

	if after := boxByID(t, app, "statusbar"); after.X != statusBox.X || after.Y != statusBox.Y || after.W != statusBox.W || after.H != statusBox.H {
		t.Fatalf("theme moved status bar: %+v -> %+v", statusBox, after)
	}

	dark := pixel(t, app, view.Sidebar.X+8, view.Sidebar.Y+view.Sidebar.H-8)
	if near(light, dark) {
		t.Fatalf("theme did not repaint: light=%v dark=%v", light, dark)
	}

	if near(dark, [3]uint8{0xff, 0xff, 0xff}) {
		t.Fatalf("dark sidebar is still white: %v", dark)
	}

	overrideLight, err := New(context.Background(), Options{
		Repo:    repo,
		Width:   testWidth,
		Height:  testHeight,
		Theme:   themeLightName,
		DataDir: dataDir,
	})
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = overrideLight.Close() })
	flush(t, overrideLight)
	if overrideLight.dark {
		t.Fatal("explicit light option should win over stored dark")
	}

	again := newTestApp(t, repo, dataDir)
	flush(t, again)
	if !again.dark || !again.View().Dark {
		t.Fatal("fresh screen did not restore dark theme")
	}

	pressKey(t, again, "t")
	if !again.dark {
		t.Fatal("plain t should not toggle the theme")
	}

	pressKey(t, again, "control")
	pressKey(t, again, "t")
	releaseKey(t, again, "control")
	if again.dark {
		t.Fatal("Ctrl+T did not switch back to light")
	}

	if got, ok := readTheme(themePath(dataDir)); !ok || got != themeLightName {
		t.Fatalf("stored theme after toggle = %q ok=%v", got, ok)
	}

	restored := newTestApp(t, repo, dataDir)
	flush(t, restored)
	if restored.dark {
		t.Fatal("fresh screen did not restore light theme")
	}

	pressKey(t, restored, "ctrl+t")
	if !restored.dark {
		t.Fatal("combined ctrl+t key name did not toggle theme")
	}

	pressKey(t, restored, "ctrl+t")

	badDir := t.TempDir()
	if err := os.WriteFile(themePath(badDir), []byte("{broken"), prefsFilePerm); err != nil {
		t.Fatal(err)
	}

	malformed := newTestApp(t, repo, badDir)
	flush(t, malformed)
	if malformed.dark {
		t.Fatal("malformed preference file should fall back to light")
	}

	appDark, err := New(context.Background(), Options{
		Repo:    repo,
		Width:   testWidth,
		Height:  testHeight,
		Theme:   themeDarkName,
		DataDir: dataDir,
	})
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = appDark.Close() })
	flush(t, appDark)
	if !appDark.dark {
		t.Fatal("explicit dark option should win over stored light")
	}
}

func TestCommitListWindowedAndWheelScrolls(t *testing.T) {
	repo := newRepo(t)
	base := testTime()
	for i := 1; i <= 80; i++ {
		commitAt(t, repo, base.Add(time.Duration(i)*time.Hour), fmt.Sprintf("commit %03d", i))
	}

	for i := 0; i < 40; i++ {
		g(t, repo, "branch", fmt.Sprintf("branch-%02d", i))
	}

	app := newTestApp(t, repo, "")
	app.now = func() time.Time { return base.Add(200 * time.Hour) }
	flush(t, app)

	view := app.View()
	lay := layoutFor(testWidth, testHeight)
	start, end := rowWindow(0, lay.History.H, CommitRowH, 80, RowOverscan)
	wantRows := 0
	for i := start; i < end; i++ {
		if top := i * CommitRowH; top+CommitRowH > 0 && top < lay.History.H {
			wantRows++
		}
	}

	if len(view.Rows) != wantRows {
		t.Fatalf("windowed rows = %d, want %d", len(view.Rows), wantRows)
	}

	if view.Rows[0].Hash != app.commits[start].Hash {
		t.Fatalf("first windowed row = %q, want %q", view.Rows[0].Subject, app.commits[start].Subject)
	}

	if !displayHasText(t, app, "commit 080") || displayHasText(t, app, "commit 001") {
		t.Fatal("initial window should show the newest rows only")
	}

	ctx := context.Background()
	took, err := app.onWheel(ctx, float64(lay.History.X+10), float64(lay.History.Y+10), 0, -5)
	if err != nil || !took {
		t.Fatalf("history wheel = %v, %v", took, err)
	}

	if app.listScroll != 5*WheelStep {
		t.Fatalf("history scroll = %d, want %d", app.listScroll, 5*WheelStep)
	}

	if displayHasText(t, app, "commit 079") {
		t.Fatal("scrolled window still shows the second commit")
	}

	start, end = rowWindow(app.listScroll, lay.History.H, CommitRowH, 80, RowOverscan)
	wantRows = 0
	firstIdx := start
	for i := start; i < end; i++ {
		if top := i*CommitRowH - app.listScroll; top+CommitRowH > 0 && top < lay.History.H {
			if wantRows == 0 {
				firstIdx = i
			}

			wantRows++
		}
	}

	firstShown := app.View().Rows[0]
	if len(app.View().Rows) != wantRows || firstShown.Hash != app.commits[firstIdx].Hash {
		t.Fatalf("scrolled window first row = %q, want %q", firstShown.Subject, app.commits[firstIdx].Subject)
	}

	took, err = app.onWheel(ctx, float64(lay.History.X+10), float64(lay.History.Y+10), 0, 5)
	if err != nil || !took || app.listScroll != 0 {
		t.Fatalf("wheel back = took %v scroll %d err %v", took, app.listScroll, err)
	}

	took, err = app.onWheel(ctx, float64(lay.History.X+10), float64(lay.History.Y+10), 0, 1)
	if err != nil || took {
		t.Fatalf("wheel at top = took %v err %v", took, err)
	}

	took, err = app.onWheel(ctx, float64(lay.Toolbar.X+5), float64(lay.Toolbar.Y+5), 0, -1)
	if err != nil || took {
		t.Fatalf("wheel outside panes = took %v err %v", took, err)
	}

	sideCount := len(sideEntries(app.branches, app.status))
	sideStart, sideEnd := rowWindow(0, sidebarListH(lay), SideRowH, sideCount, RowOverscan)
	wantSide := 0
	for i := sideStart; i < sideEnd; i++ {
		if top := i * SideRowH; top >= 0 && top+SideRowH <= sidebarListH(lay) {
			wantSide++
		}
	}

	if len(app.View().SideItems) != wantSide {
		t.Fatalf("windowed sidebar items = %d, want %d", len(app.View().SideItems), wantSide)
	}

	took, err = app.onWheel(ctx, float64(lay.Sidebar.X+10), float64(lay.Sidebar.Y+10), 0, 1)
	if err != nil || took {
		t.Fatalf("sidebar wheel at top = took %v err %v", took, err)
	}

	took, err = app.onWheel(ctx, float64(lay.Sidebar.X+10), float64(lay.Sidebar.Y+10), 0, -3)
	if err != nil || !took || app.sideScroll != 3*WheelStep {
		t.Fatalf("sidebar wheel = took %v scroll %d err %v", took, app.sideScroll, err)
	}
}

func TestClickAndKeyboardNavigation(t *testing.T) {
	repo := newRepo(t)
	base := testTime()
	first := commitAt(t, repo, base, "first")
	second := commitAt(t, repo, base.Add(time.Hour), "second", "second body line")
	third := commitAt(t, repo, base.Add(2*time.Hour), "third")

	app := newTestApp(t, repo, "")
	app.now = func() time.Time { return base.Add(3 * time.Hour) }
	flush(t, app)

	if app.selectedHash() != third {
		t.Fatalf("initial selection = %q, want %q", app.selectedHash(), third)
	}

	clickID(t, app, "c-"+second)
	flush(t, app)
	if app.selectedHash() != second || app.detailHash != second {
		t.Fatalf("after click selection=%q detail=%q", app.selectedHash(), app.detailHash)
	}

	if !displayHasText(t, app, "second body line") {
		t.Fatal("detail pane did not open the clicked commit")
	}

	pressKey(t, app, "k")
	if app.selectedHash() != third || app.detailHash != "" {
		t.Fatalf("after k selection=%q detail=%q", app.selectedHash(), app.detailHash)
	}

	if !displayHasText(t, app, "Press Enter to open commit") {
		t.Fatal("moving selection did not return to the summary")
	}

	pressKey(t, app, "j")
	if app.selectedHash() != second {
		t.Fatalf("after j selection = %q, want %q", app.selectedHash(), second)
	}

	pressKey(t, app, "enter")
	flush(t, app)
	if app.detailHash != second || !displayHasText(t, app, "second body line") {
		t.Fatal("Enter did not open the selected commit")
	}

	pressKey(t, app, "j")
	if app.selectedHash() != first {
		t.Fatalf("after j selection = %q, want %q", app.selectedHash(), first)
	}

	// Selection stays inside the history pane.
	var found bool
	for _, row := range app.View().Rows {
		if row.Hash == first {
			found = true
			if row.Top < 0 || row.Top+row.H > app.View().History.H {
				t.Fatalf("selected row out of view: %+v", row)
			}
		}
	}

	if !found {
		t.Fatal("selected commit missing from windowed rows")
	}
}

func TestKeyboardSelectionKeepsRowVisible(t *testing.T) {
	repo := newRepo(t)
	base := testTime()
	for i := 1; i <= 60; i++ {
		commitAt(t, repo, base.Add(time.Duration(i)*time.Hour), fmt.Sprintf("commit %03d", i))
	}

	app := newTestApp(t, repo, "")
	app.now = func() time.Time { return base.Add(100 * time.Hour) }
	flush(t, app)

	for i := 0; i < 30; i++ {
		pressKey(t, app, "j")
	}

	if app.selIdx != 30 {
		t.Fatalf("selection index = %d, want 30", app.selIdx)
	}

	if app.listScroll == 0 {
		t.Fatal("list did not scroll to keep selection visible")
	}

	selected := app.selectedHash()

	var found bool
	for _, row := range app.View().Rows {
		if row.Hash == selected {
			found = true
			if row.Top < 0 || row.Top+row.H > app.View().History.H {
				t.Fatalf("selected row is outside pane: %+v", row)
			}
		}
	}

	if !found {
		t.Fatal("selected commit missing from windowed rows")
	}
}

func TestRefreshReloadsHistory(t *testing.T) {
	repo := newRepo(t)
	base := testTime()
	old := commitAt(t, repo, base, "first", "first body")
	app := newTestApp(t, repo, "")
	app.now = func() time.Time { return base.Add(time.Hour) }
	flush(t, app)

	pressKey(t, app, "enter")
	flush(t, app)
	if app.detailHash != old {
		t.Fatalf("detail hash = %q, want %q", app.detailHash, old)
	}

	if len(app.commits) != 1 {
		t.Fatalf("initial commits = %d", len(app.commits))
	}

	commitAt(t, repo, base.Add(time.Hour), "after refresh")
	clickAction(t, app, "refresh")
	flush(t, app)

	if len(app.commits) != 2 || app.commits[0].Subject != "after refresh" {
		t.Fatalf("commits after refresh = %+v", app.commits)
	}

	if app.selectedHash() != old {
		t.Fatalf("refresh did not keep selection: %q", app.selectedHash())
	}

	if app.detailHash != old || !displayHasText(t, app, "first body") {
		t.Fatal("refresh closed the open detail for the selected commit")
	}

	if !displayHasText(t, app, "after refresh") {
		t.Fatal("refresh did not redraw the new commit")
	}
}

func TestEmptyRepoShowsNoCommits(t *testing.T) {
	repo := newRepo(t)
	app := newTestApp(t, repo, "")
	flush(t, app)

	if len(app.View().Rows) != 0 || len(app.commits) != 0 {
		t.Fatalf("empty repo rows=%d commits=%d", len(app.View().Rows), len(app.commits))
	}

	if !displayHasText(t, app, "No commits yet") {
		t.Fatal("empty repo detail missing placeholder")
	}

	pressKey(t, app, "j")
	pressKey(t, app, "k")
	pressKey(t, app, "enter")

	lay := layoutFor(testWidth, testHeight)
	took, err := app.onWheel(context.Background(), float64(lay.History.X+10), float64(lay.History.Y+10), 0, -1)
	if err != nil || took {
		t.Fatalf("empty history wheel = %v, %v", took, err)
	}
}

func TestResizeRebuildsPanes(t *testing.T) {
	repo := newRepo(t)
	base := testTime()
	commitAt(t, repo, base, "first")
	commitAt(t, repo, base.Add(time.Hour), "second")
	app := newTestApp(t, repo, "")
	app.now = func() time.Time { return base.Add(2 * time.Hour) }
	flush(t, app)

	old := app.View()
	app.page.SetSize(1200, 800)
	if err := app.page.Testing().Tick(context.Background()); err != nil {
		t.Fatal(err)
	}

	view := app.View()
	if view.Width != 1200 || view.Height != 800 || view.History.W == old.History.W {
		t.Fatalf("view after resize = %+v (old history width %d)", view, old.History.W)
	}

	if view.Status.Y != 800-StatusH || view.History.H != 800-ToolbarH-StatusH {
		t.Fatalf("resized panes = %+v", view)
	}

	box := boxByID(t, app, "statusbar")
	if box.Y+box.H != 800 || box.W != 1200 {
		t.Fatalf("statusbar box after resize = %+v", box)
	}
}

func TestRefreshKeepsSelectionVisible(t *testing.T) {
	repo := newRepo(t)
	base := testTime()
	first := commitAt(t, repo, base, "first")
	commitAt(t, repo, base.Add(time.Hour), "second")
	commitAt(t, repo, base.Add(2*time.Hour), "third")
	app := newTestApp(t, repo, "")
	app.now = func() time.Time { return base.Add(3 * time.Hour) }
	flush(t, app)

	clickID(t, app, "c-"+first)
	flush(t, app)
	for i := 1; i <= 30; i++ {
		commitAt(t, repo, base.Add(time.Duration(3+i)*time.Hour), fmt.Sprintf("new %03d", i))
	}

	clickAction(t, app, "refresh")
	flush(t, app)
	if app.selectedHash() != first {
		t.Fatalf("selection after refresh = %q, want %q", app.selectedHash(), first)
	}

	if app.detailHash != first {
		t.Fatalf("detail after refresh = %q, want %q", app.detailHash, first)
	}

	var found bool
	for _, row := range app.View().Rows {
		if row.Hash == first {
			found = true
			if row.Top < 0 || row.Top+row.H > app.View().History.H {
				t.Fatalf("selected row after refresh is outside pane: %+v", row)
			}
		}
	}

	if !found {
		t.Fatal("selected commit after refresh is not windowed")
	}
}

func TestStaleDetailResultIsIgnored(t *testing.T) {
	repo := newRepo(t)
	base := testTime()
	first := commitAt(t, repo, base, "first", "first body")
	second := commitAt(t, repo, base.Add(time.Hour), "second", "second body")
	app := newTestApp(t, repo, "")
	app.now = func() time.Time { return base.Add(2 * time.Hour) }
	flush(t, app)

	clickID(t, app, "c-"+first)
	clickID(t, app, "c-"+second)
	flush(t, app)

	if app.selectedHash() != second || app.detailHash != second {
		t.Fatalf("selection=%q detail=%q, want %q", app.selectedHash(), app.detailHash, second)
	}

	if !displayHasText(t, app, "second body") || displayHasText(t, app, "first body") {
		t.Fatal("stale detail result leaked into the current detail pane")
	}

	if app.statusErr != "" {
		t.Fatalf("stale detail set status error: %q", app.statusErr)
	}
}

func TestFetchLoadsRemoteCommit(t *testing.T) {
	repo := newRepo(t)
	base := testTime()
	commitAt(t, repo, base, "first")

	remoteDir := t.TempDir()
	g(t, repo, "init", "--bare", "-q", remoteDir)
	remote := &gitcli.Repo{Dir: remoteDir}
	g(t, remote, "symbolic-ref", "HEAD", "refs/heads/main")
	g(t, repo, "remote", "add", "origin", remoteDir)
	g(t, repo, "push", "-q", "-u", "origin", "main")

	otherDir := t.TempDir() + "/clone"
	g(t, repo, "clone", "-q", remoteDir, otherDir)
	other := &gitcli.Repo{Dir: otherDir}
	remoteTip := commitAt(t, other, base.Add(time.Hour), "remote update")
	g(t, other, "push", "-q", "origin", "main")

	app := newTestApp(t, repo, "")
	app.now = func() time.Time { return base.Add(2 * time.Hour) }
	flush(t, app)
	if len(app.commits) != 1 {
		t.Fatalf("before fetch commits = %d", len(app.commits))
	}

	clickAction(t, app, "fetch")
	flush(t, app)
	if app.statusErr != "" || app.View().StatusError {
		t.Fatalf("fetch error = %q", app.statusErr)
	}

	if got := strings.TrimSpace(g(t, repo, "rev-parse", "origin/main")); got != remoteTip {
		t.Fatalf("origin/main = %q, want %q", got, remoteTip)
	}

	if len(app.commits) != 2 || app.commits[0].Subject != "remote update" {
		t.Fatalf("commits after fetch = %+v", app.commits)
	}

	var remoteBadge bool
	for _, item := range app.View().SideItems {
		remoteBadge = remoteBadge || strings.Contains(item.Text, "origin/main")
	}

	if !remoteBadge {
		t.Fatal("sidebar missing fetched remote branch")
	}

	if !displayHasText(t, app, "remote update") {
		t.Fatal("fetched commit not redrawn")
	}
}

func TestCommitListLoadsNextPageNearBottom(t *testing.T) {
	repo := newRepo(t)
	base := testTime()
	for i := 1; i <= logPageSize+1; i++ {
		commitAt(t, repo, base.Add(time.Duration(i)*time.Hour), fmt.Sprintf("commit %03d", i))
	}

	app := newTestApp(t, repo, "")
	app.now = func() time.Time { return base.Add(300 * time.Hour) }
	flush(t, app)
	if len(app.commits) != logPageSize || app.noMore {
		t.Fatalf("first page = %d commits, noMore=%v", len(app.commits), app.noMore)
	}

	lay := layoutFor(testWidth, testHeight)
	ctx := context.Background()

	// A refresh in flight must block a stale page request from the old list.
	clickAction(t, app, "refresh")
	took, err := app.onWheel(ctx, float64(lay.History.X+10), float64(lay.History.Y+10), 0, -200)
	if err != nil || !took {
		t.Fatalf("wheel during refresh = %v, %v", took, err)
	}

	flush(t, app)
	if len(app.commits) != logPageSize || app.loading || app.loadingMore {
		t.Fatalf("after refresh commits=%d loading=%v more=%v", len(app.commits), app.loading, app.loadingMore)
	}

	took, err = app.onWheel(ctx, float64(lay.History.X+10), float64(lay.History.Y+10), 0, -200)
	if err != nil || !took {
		t.Fatalf("wheel to bottom = %v, %v", took, err)
	}

	flush(t, app)
	if len(app.commits) != logPageSize+1 || !app.noMore || app.loadingMore {
		t.Fatalf("after page load commits=%d noMore=%v loading=%v", len(app.commits), app.noMore, app.loadingMore)
	}

	took, err = app.onWheel(ctx, float64(lay.History.X+10), float64(lay.History.Y+10), 0, -1)
	if err != nil || !took {
		t.Fatalf("wheel after page load = %v, %v", took, err)
	}

	if !displayHasText(t, app, "commit 001") {
		t.Fatal("oldest commit missing after loading the second page")
	}

	oldest := app.commits[logPageSize].Hash

	var visible bool
	for _, row := range app.View().Rows {
		if row.Hash == oldest && row.Top >= 0 && row.Top+row.H <= app.View().History.H {
			visible = true
		}
	}

	if !visible {
		t.Fatal("oldest commit is emitted in overscan but not visible in the pane")
	}
}

func TestDetailPaneWheelWindow(t *testing.T) {
	repo := newRepo(t)
	body := make([]string, 0, 60)
	for i := 1; i <= 60; i++ {
		body = append(body, fmt.Sprintf("body line %03d", i))
	}

	commitAt(t, repo, testTime(), "long commit", strings.Join(body, "\n"))
	app := newTestApp(t, repo, "")
	app.now = func() time.Time { return testTime().Add(time.Hour) }
	flush(t, app)
	pressKey(t, app, "enter")
	flush(t, app)

	if !displayHasText(t, app, "body line 001") {
		t.Fatal("detail body did not open")
	}

	lay := layoutFor(testWidth, testHeight)
	ctx := context.Background()
	took, err := app.onWheel(ctx, float64(lay.Detail.X+10), float64(lay.Detail.Y+10), 0, -10)
	if err != nil || !took {
		t.Fatalf("detail wheel = %v, %v", took, err)
	}

	if app.detailScroll != 10*WheelStep {
		t.Fatalf("detail scroll = %d, want %d", app.detailScroll, 10*WheelStep)
	}

	if displayHasText(t, app, "body line 001") {
		t.Fatal("detail pane did not scroll the first line out")
	}

	if !displayHasText(t, app, "body line 030") {
		t.Fatal("detail pane did not scroll to the middle lines")
	}

	took, err = app.onWheel(ctx, float64(lay.Detail.X+10), float64(lay.Detail.Y+10), 0, -1000)
	if err != nil || !took {
		t.Fatalf("detail wheel to bottom = %v, %v", took, err)
	}

	maxOffset := len(app.detailLines())*DetailRowH - detailUsableH(lay.Detail.H)
	if maxOffset < 0 {
		maxOffset = 0
	}

	if app.detailScroll != maxOffset {
		t.Fatalf("detail bottom scroll = %d, want %d", app.detailScroll, maxOffset)
	}

	took, err = app.onWheel(ctx, float64(lay.Detail.X+10), float64(lay.Detail.Y+10), 0, -1)
	if err != nil || took {
		t.Fatalf("detail wheel at bottom = took %v err %v", took, err)
	}
}
