package ui

import (
	"context"
	"errors"
)

// drainBudget bounds the worker answers one tick applies so a burst cannot
// stall a frame.
const drainBudget = 32

// tick applies worker results on the UI loop and redraws once if anything
// changed, including a frame resize.
func (a *App) tick(ctx context.Context) error {
	changed := false
	if w, h := a.page.Size(); w != a.viewW || h != a.viewH {
		changed = true
	}

	for range drainBudget {
		select {
		case r := <-a.work.out:
			if a.applyResult(r) {
				changed = true
			}
		default:
			if changed {
				return a.Redraw(ctx)
			}

			return nil
		}
	}

	if changed {
		return a.Redraw(ctx)
	}

	return nil
}

// applyResult folds one worker answer into app state and reports whether the
// frame changed.
func (a *App) applyResult(r result) bool {
	switch r.kind {
	case jobLoad, jobFetch:
		return a.applyLoad(r)
	case jobPage:
		return a.applyPage(r)
	case jobDetail:
		return a.applyDetail(r)
	default:
		return false
	}
}

// applyLoad replaces the repository snapshot while keeping the selected
// commit and any open detail when they still exist.
func (a *App) applyLoad(r result) bool {
	if r.gen != a.loadGen {
		return false
	}

	a.loading = false
	a.lastCmd, a.lastMs = r.cmd, r.ms
	if r.err != nil {
		a.statusErr = r.err.Error()

		return true
	}

	oldHash := a.selectedHash()
	oldDetail := a.detail
	oldDetailHash := a.detailHash
	oldDiffs := a.detailDiffs
	oldFile := a.detailFile
	oldScrollX := a.detailScrollX

	a.statusErr = ""
	a.status = r.status
	a.commits = r.commits
	a.branches = r.branches
	a.graphRows = layoutGraph(r.commits)
	a.loadingMore = false
	a.noMore = len(r.commits) < logPageSize

	a.selIdx = -1
	if oldHash != "" {
		a.selIdx = a.indexByHash(oldHash)
	}

	if a.selIdx < 0 && len(a.commits) > 0 {
		a.selIdx = 0
	}

	a.detail = nil
	a.detailHash = ""
	a.detailDiffs = nil
	a.detailFile = -1
	a.detailScrollX = 0
	if oldDetail != nil && oldDetailHash != "" && a.selectedHash() == oldDetailHash {
		a.detail = oldDetail
		a.detailHash = oldDetailHash
		a.detailDiffs = oldDiffs
		a.detailFile = oldFile
		a.detailScrollX = oldScrollX
	} else {
		a.detailScroll = 0
	}

	a.ensureVisible()

	return true
}

// applyPage appends the next history page and relays its lanes.
func (a *App) applyPage(r result) bool {
	if r.gen != a.loadGen {
		return false
	}

	a.lastCmd, a.lastMs = r.cmd, r.ms
	a.loadingMore = false

	if r.err != nil {
		a.statusErr = r.err.Error()

		return true
	}

	a.statusErr = ""
	if len(r.commits) > 0 {
		a.commits = append(a.commits, r.commits...)
		a.graphRows = layoutGraph(a.commits)
	}

	a.noMore = len(r.commits) < logPageSize

	return true
}

// applyDetail stores full commit detail when it still matches the selection.
func (a *App) applyDetail(r result) bool {
	if r.hash != a.selectedHash() {
		return false
	}

	a.lastCmd, a.lastMs = r.cmd, r.ms
	if r.err != nil {
		if !errors.Is(r.err, context.Canceled) {
			a.statusErr = r.err.Error()
		}

		return !errors.Is(r.err, context.Canceled)
	}

	a.detail = &r.detail
	a.detailHash = r.hash
	a.detailDiffs = r.diffs
	a.detailFile = -1
	a.detailScroll = 0
	a.detailScrollX = 0
	a.statusErr = ""

	return true
}
