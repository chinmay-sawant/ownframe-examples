package ui

import (
	"context"
	"strings"

	"github.com/chinmay-sawant/ownframe"
)

// onClick runs the action of the clicked box and refreshes the template data
// for the page's own redraw.
func (a *App) onClick(_ context.Context, box ownframe.Box) error {
	if hash, ok := strings.CutPrefix(box.Action, "commit:"); ok {
		a.openCommit(hash)
		a.refresh()

		return nil
	}

	switch box.Action {
	case "theme":
		a.toggleTheme()
	case "refresh":
		a.startLoad(jobLoad)
	case "fetch":
		a.startLoad(jobFetch)
	default:
		return nil
	}

	a.refresh()

	return nil
}

// startLoad queues a full repository load or fetch.
func (a *App) startLoad(kind jobKind) {
	a.loadGen++
	a.loading = true
	a.loadingMore = false
	a.noMore = false
	a.statusErr = ""
	a.work.post(job{kind: kind, gen: a.loadGen})
}

// openCommit selects a commit and asks the worker for its full detail.
func (a *App) openCommit(hash string) {
	idx := a.indexByHash(hash)
	if idx < 0 {
		return
	}

	a.selIdx = idx
	if a.detailHash != hash {
		a.detail = nil
		a.detailHash = ""
		a.detailScroll = 0
	}

	a.ensureVisible()
	a.work.post(job{kind: jobDetail, rev: hash})
}

// openSelected asks the worker for the selected commit's full detail.
func (a *App) openSelected() {
	hash := a.selectedHash()
	if hash == "" {
		return
	}

	a.work.post(job{kind: jobDetail, rev: hash})
}

// onKeyDown maps j/k to history movement, Enter to opening the selected commit,
// and Ctrl+T to switching the theme.
func (a *App) onKeyDown(ctx context.Context, key string) error {
	switch key {
	case "control", "controlleft", "controlright", "meta", "metaleft", "metaright":
		a.ctrl = true

		return nil
	case "shift", "shiftleft", "shiftright", "alt", "altleft", "altright":
		return nil
	}

	if key == "ctrl+t" || (a.ctrl && key == "t") {
		a.toggleTheme()

		return a.Redraw(ctx)
	}

	switch key {
	case "j", "arrowdown":
		return a.moveSelection(ctx, 1)
	case "k", "arrowup":
		return a.moveSelection(ctx, -1)
	case "enter", "numpadenter":
		a.openSelected()

		return a.Redraw(ctx)
	default:
		return nil
	}
}

// onKeyUp releases the modifier keys tracked by onKeyDown.
func (a *App) onKeyUp(_ context.Context, key string) error {
	switch key {
	case "control", "controlleft", "controlright", "meta", "metaleft", "metaright":
		a.ctrl = false
	}

	return nil
}

// moveSelection moves the selected commit by delta and keeps it in view.
func (a *App) moveSelection(ctx context.Context, delta int) error {
	if len(a.commits) == 0 {
		return nil
	}

	next := a.selIdx + delta
	if next < 0 {
		next = 0
	}

	if next >= len(a.commits) {
		next = len(a.commits) - 1
	}

	if next == a.selIdx {
		return nil
	}

	a.selIdx = next
	a.detail = nil
	a.detailHash = ""
	a.detailScroll = 0
	a.ensureVisible()

	return a.Redraw(ctx)
}

// ensureVisible scrolls the commit list so the selected row is inside the
// history pane.
func (a *App) ensureVisible() {
	w, h := a.page.Size()
	lay := layoutFor(w, h)
	contentH := len(a.commits) * CommitRowH
	a.listScroll = clampScroll(a.listScroll, contentH, lay.History.H)

	if a.selIdx < 0 || a.selIdx >= len(a.commits) {
		return
	}

	top := a.selIdx * CommitRowH
	if top < a.listScroll {
		a.listScroll = top
	} else if top+CommitRowH > a.listScroll+lay.History.H {
		a.listScroll = top + CommitRowH - lay.History.H
	}

	a.listScroll = clampScroll(a.listScroll, contentH, lay.History.H)
	a.maybeLoadMore(lay)
}

// maybeLoadMore asks the worker for the next history page near the end.
func (a *App) maybeLoadMore(lay paneLayout) {
	if a.loading || a.loadingMore || a.noMore || len(a.commits) < logPageSize {
		return
	}

	contentH := len(a.commits) * CommitRowH
	if a.listScroll+lay.History.H+pageLoadAhead*CommitRowH < contentH {
		return
	}

	a.loadingMore = true
	a.work.post(job{kind: jobPage, gen: a.loadGen, skip: len(a.commits)})
}

// onWheel scrolls the pane under the pointer. Positive dy rolls up toward the
// start of the pane.
func (a *App) onWheel(ctx context.Context, x, y, _ float64, dy float64) (bool, error) {
	if dy == 0 {
		return false, nil
	}

	w, h := a.page.Size()
	lay := layoutFor(w, h)
	step := int(-dy * WheelStep)
	if step == 0 {
		if dy > 0 {
			step = -1
		} else {
			step = 1
		}
	}

	switch {
	case pointIn(lay.Sidebar, x, y):
		before := a.sideScroll
		contentH := (len(a.branches) + sideGroupCount) * SideRowH
		a.sideScroll = clampScroll(a.sideScroll+step, contentH, lay.Sidebar.H)
		if a.sideScroll == before {
			return false, nil
		}
	case pointIn(lay.History, x, y):
		before := a.listScroll
		contentH := len(a.commits) * CommitRowH
		a.listScroll = clampScroll(a.listScroll+step, contentH, lay.History.H)
		if a.listScroll == before {
			return false, nil
		}

		a.maybeLoadMore(lay)
	case pointIn(lay.Detail, x, y):
		before := a.detailScroll
		contentH := len(a.detailLines()) * DetailRowH
		a.detailScroll = clampScroll(a.detailScroll+step, contentH, lay.Detail.H)
		if a.detailScroll == before {
			return false, nil
		}
	default:
		return false, nil
	}

	if err := a.Redraw(ctx); err != nil {
		return true, err
	}

	return true, nil
}
