package ui

import (
	"context"
	"strconv"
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

	if rest, ok := strings.CutPrefix(box.Action, "file:"); ok {
		if idx, err := strconv.Atoi(rest); err == nil {
			a.openFile(idx)
			a.refresh()
		}

		return nil
	}

	switch box.Action {
	case "theme":
		a.toggleTheme()
	case "refresh":
		a.startLoad(jobLoad)
	case "fetch":
		a.startLoad(jobFetch)
	case "detail-back":
		a.closeDiff()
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
		a.resetDetail()
	}

	a.ensureVisible()
	a.work.post(job{kind: jobDetail, rev: hash})
}

// openSelected asks the worker for the selected commit's full detail, or
// returns to its changed-file list when the detail is already open.
func (a *App) openSelected() {
	hash := a.selectedHash()
	if hash == "" {
		return
	}

	if a.detail != nil && a.detailHash == hash {
		a.closeDiff()

		return
	}

	a.work.post(job{kind: jobDetail, rev: hash})
}

// resetDetail clears loaded commit detail, diffs, and scroll state.
func (a *App) resetDetail() {
	a.detail = nil
	a.detailHash = ""
	a.detailDiffs = nil
	a.detailFile = -1
	a.detailScroll = 0
	a.detailScrollX = 0
}

// openFile opens one changed file's diff in the detail pane.
func (a *App) openFile(idx int) {
	if a.detail == nil || a.detailHash != a.selectedHash() || idx < 0 || idx >= len(a.detailDiffs) {
		return
	}

	a.detailFile = idx
	a.detailScroll = 0
	a.detailScrollX = 0
}

// closeDiff returns from a file diff to the commit's changed-file list.
func (a *App) closeDiff() {
	if a.detailFile < 0 {
		return
	}

	a.detailFile = -1
	a.detailScroll = 0
	a.detailScrollX = 0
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
	case "escape":
		if a.detailFile >= 0 {
			a.closeDiff()

			return a.Redraw(ctx)
		}

		return nil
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
	a.resetDetail()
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
// start of the pane; dx scrolls an open diff sideways.
func (a *App) onWheel(ctx context.Context, x, y, dx, dy float64) (bool, error) {
	if dx == 0 && dy == 0 {
		return false, nil
	}

	w, h := a.page.Size()
	lay := layoutFor(w, h)
	changed := false

	if dx != 0 && pointIn(lay.Detail, x, y) && a.detailFile >= 0 {
		stepX := int(-dx * WheelStep)
		if stepX == 0 {
			if dx > 0 {
				stepX = -1
			} else {
				stepX = 1
			}
		}

		maxX := a.diffMaxX(lay.Detail.W)
		before := a.detailScrollX
		a.detailScrollX = clampScroll(a.detailScrollX+stepX, maxX+lay.Detail.W, lay.Detail.W)
		if a.detailScrollX != before {
			changed = true
		}
	}

	if dy != 0 {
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
			contentH := (len(a.branches) + sideGroupCount) * SideRowH
			before := a.sideScroll
			a.sideScroll = clampScroll(a.sideScroll+step, contentH, lay.Sidebar.H)
			changed = changed || a.sideScroll != before
		case pointIn(lay.History, x, y):
			contentH := len(a.commits) * CommitRowH
			before := a.listScroll
			a.listScroll = clampScroll(a.listScroll+step, contentH, lay.History.H)
			changed = changed || a.listScroll != before
			a.maybeLoadMore(lay)
		case pointIn(lay.Detail, x, y):
			contentH := len(a.detailLines()) * DetailRowH
			before := a.detailScroll
			a.detailScroll = clampScroll(a.detailScroll+step, contentH, lay.Detail.H)
			changed = changed || a.detailScroll != before
		}
	}

	if !changed {
		return false, nil
	}

	if err := a.Redraw(ctx); err != nil {
		return true, err
	}

	return true, nil
}
