package ui

import (
	"context"
	"testing"
)

func TestSplitterDragResizesPanes(t *testing.T) {
	repo := newRepo(t)
	commitAt(t, repo, testTime(), "first")
	dataDir := t.TempDir()
	app := newTestApp(t, repo, dataDir)
	flush(t, app)

	before := app.View().Sidebar.W
	if app.sidebarW != 0 || before != SidebarW {
		t.Fatalf("sidebar start stored=%d view=%d", app.sidebarW, before)
	}

	dragSplit(t, app, splitSideID, 80)
	if app.sidebarW != before+80 {
		t.Fatalf("sidebarW = %d, want %d", app.sidebarW, before+80)
	}

	view := app.View()
	if view.Sidebar.W != app.sidebarW {
		t.Fatalf("view sidebar %d != stored %d", view.Sidebar.W, app.sidebarW)
	}

	if view.Sidebar.W+view.History.W+view.Detail.W != testWidth {
		t.Fatalf("widths after sidebar drag = %+v", view)
	}

	detailBefore := view.Detail.W
	dragSplit(t, app, splitDetailID, 40)
	view = app.View()
	if app.detailW != detailBefore-40 || view.Detail.W != app.detailW {
		t.Fatalf("detail stored=%d view=%d, want %d", app.detailW, view.Detail.W, detailBefore-40)
	}

	if view.Sidebar.W != app.sidebarW {
		t.Fatalf("detail drag moved sidebar to %d, stored %d", view.Sidebar.W, app.sidebarW)
	}

	if err := writeTheme(app.prefsPath, themeDarkName); err != nil {
		t.Fatal(err)
	}

	prefs, ok := readPrefs(app.prefsPath)
	if !ok || prefs.Theme != themeDarkName || prefs.SidebarW != app.sidebarW || prefs.DetailW != app.detailW {
		t.Fatalf("prefs = %+v ok=%v", prefs, ok)
	}

	again := newTestApp(t, repo, dataDir)
	flush(t, again)
	if !again.dark || again.sidebarW != app.sidebarW || again.detailW != app.detailW {
		t.Fatalf("reloaded dark=%v side=%d detail=%d", again.dark, again.sidebarW, again.detailW)
	}

	if again.View().Sidebar.W != again.sidebarW || again.View().Detail.W != again.detailW {
		t.Fatalf("reloaded view side=%d detail=%d", again.View().Sidebar.W, again.View().Detail.W)
	}
}

func dragSplit(t *testing.T, app *App, id string, dx float64) {
	t.Helper()

	box := boxByID(t, app, id)
	ctx := context.Background()
	x := box.X + box.W/2
	y := box.Y + box.H/2
	claimed, err := app.page.Testing().BeginDrag(ctx, x, y)
	if err != nil || !claimed {
		t.Fatalf("BeginDrag %s at %v,%v claimed=%v err=%v box=%+v", id, x, y, claimed, err, box)
	}

	if err := app.page.Testing().MoveDrag(ctx, x+dx, y); err != nil {
		t.Fatal(err)
	}

	if err := app.page.Testing().EndDrag(ctx); err != nil {
		t.Fatal(err)
	}
}
