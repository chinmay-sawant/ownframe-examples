package ui

import (
	"context"
	"errors"
	"time"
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

	a.pollWorkingTree()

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

// pollWorkingTree asks git for a fresh snapshot when the poll interval elapses.
func (a *App) pollWorkingTree() {
	if a.pollEvery <= 0 || a.loading || a.loadingMore || !a.work.idle() || len(a.work.out) > 0 {
		return
	}

	if a.page.Edit().FocusedField() != "" {
		return
	}

	if a.lastPoll.IsZero() {
		a.lastPoll = time.Now()

		return
	}

	if time.Since(a.lastPoll) < a.pollEvery {
		return
	}

	a.lastPoll = time.Now()
	a.startLoad(jobLoad)
}

// applyResult folds one worker answer into app state and reports whether the
// frame changed.
func (a *App) applyResult(r result) bool {
	switch r.kind {
	case jobLoad, jobFetch, jobStage, jobUnstage, jobStageAll, jobUnstageAll,
		jobDiscard, jobStageHunk, jobUnstageHunk, jobDiscardHunk, jobCommit:
		return a.applyLoad(r)
	case jobPage:
		return a.applyPage(r)
	case jobDetail:
		return a.applyDetail(r)
	case jobWTDetail:
		return a.applyWTDetail(r)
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

	if r.committed {
		a.commitSubj = ""
		a.commitBody = ""
		a.amend = false
		a.page.Form().SetFormValue("commit-subject", "")
		a.page.Form().SetFormValue("commit-body", "")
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
	a.syncWorkingView()

	return true
}

// applyWTDetail stores a working tree file diff when it still matches the open
// file view.
func (a *App) applyWTDetail(r result) bool {
	if r.hash != a.wtPath || r.staged != a.wtStaged {
		return false
	}

	a.lastCmd, a.lastMs = r.cmd, r.ms
	if r.err != nil {
		a.wtLoaded = true
		a.wtDiff = nil
		a.statusErr = r.err.Error()

		return true
	}

	a.wtLoaded = true
	if len(r.diffs) > 0 {
		d := r.diffs[0]
		a.wtDiff = &d
	} else {
		a.wtDiff = nil
	}

	a.statusErr = ""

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
