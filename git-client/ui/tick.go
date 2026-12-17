package ui

import (
	"context"
	"errors"
	"slices"
	"time"

	"github.com/chinmay-sawant/ownframe-examples/git-client/gitcli"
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

// pollWorkingTree asks git for a status-only snapshot when the poll interval
// elapses. The status result is compared with the loaded status; only a real
// change starts a full log and branch reload and redraw.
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
	a.work.post(job{kind: jobPoll, gen: a.loadGen})
}

// applyResult folds one worker answer into app state and reports whether the
// frame changed.
func (a *App) applyResult(r result) bool {
	switch r.kind {
	case jobPoll:
		return a.applyPoll(r)
	case jobLoad, jobFetch, jobStage, jobUnstage, jobStageAll, jobUnstageAll,
		jobDiscard, jobDiscardAll, jobStageHunk, jobUnstageHunk, jobDiscardHunk, jobCommit,
		jobStashApply, jobStashPop, jobStashDrop, jobCherryPick, jobRevert, jobTagCreate, jobTagDelete:
		return a.applyMutation(r)
	case jobStashList:
		return a.applyStashList(r)
	case jobBlame:
		return a.applyBlame(r)
	case jobCompare:
		return a.applyCompare(r)
	case jobPatchCopy, jobPatchSave:
		return a.applyPatch(r)
	case jobPage:
		return a.applyPage(r)
	case jobDetail:
		return a.applyDetail(r)
	case jobWTDetail:
		return a.applyWTDetail(r)
	case jobScope:
		return a.applyScope(r)
	default:
		return false
	}
}

// statusEqual reports whether two status snapshots would render the same
// working tree state.
func statusEqual(a, b gitcli.Status) bool {
	return a.OID == b.OID &&
		a.Branch == b.Branch &&
		a.Upstream == b.Upstream &&
		a.Ahead == b.Ahead &&
		a.Behind == b.Behind &&
		a.Detached == b.Detached &&
		slices.Equal(a.Files, b.Files)
}

// applyPoll handles a status-only poll. An unchanged status returns false so
// the frame is not redrawn or relaid out.
func (a *App) applyPoll(r result) bool {
	if r.err != nil {
		a.lastPoll = time.Now()

		return false
	}

	if statusEqual(a.status, r.status) {
		a.lastPoll = time.Now()

		return false
	}

	if a.loading || a.loadingMore {
		return false
	}

	a.status = r.status
	a.statusErr = ""
	a.startLoad(jobLoad)

	return true
}

// applyLoad replaces the repository snapshot while keeping the selected
// commit and any open detail when they still exist.
func (a *App) applyLoad(r result) bool {
	if r.gen != a.loadGen {
		return false
	}

	a.loading = false
	a.loaded = true
	a.lastPoll = time.Now()
	a.lastCmd, a.lastMs = r.cmd, r.ms
	if r.err != nil {
		a.statusErr = r.err.Error()
		a.invalidateDetailLines()

		return true
	}

	oldHash := a.selectedHash()
	oldDetail := a.detail
	oldDetailHash := a.detailHash
	oldDiffs := a.detailDiffs
	oldFile := a.detailFile
	oldScrollX := a.detailScrollX
	oldLoading := a.detailLoading
	oldPending := a.detailPending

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

	selected := a.selectedHash()
	a.detail = nil
	a.detailHash = ""
	a.detailDiffs = nil
	a.detailFile = -1
	a.detailScrollX = 0
	a.detailLoading = false
	a.detailPending = ""

	switch {
	case oldDetail != nil && oldDetailHash != "" && selected == oldDetailHash:
		a.detail = oldDetail
		a.detailHash = oldDetailHash
		a.detailDiffs = oldDiffs
		a.detailFile = oldFile
		a.detailScrollX = oldScrollX
	case oldLoading && oldPending != "" && selected == oldPending:
		a.detailLoading = true
		a.detailPending = oldPending
		a.detailScroll = 0
	default:
		a.detailScroll = 0
	}

	a.invalidateDetailLines()
	a.ensureVisible()
	a.syncWorkingView()
	if a.showInsights {
		a.requestScope(true)
	}

	return true
}

// applyScope stores one insights comparison and drops a stale answer.
// A missing base or a git error clears the scope so the pane can load again.
func (a *App) applyScope(r result) bool {
	if r.gen != a.scopeGen {
		return false
	}

	a.scopeLoading = false
	a.lastCmd, a.lastMs = r.cmd, r.ms
	if r.err != nil || r.scope.Base == "" {
		a.scope = gitcli.ScopeStats{}
		a.scopeKey = ""

		return true
	}

	a.scope = r.scope
	a.scopeKey = a.scopeQuery().key()

	return true
}

// applyWTDetail stores a working tree file diff when it still matches the open
// file view.
func (a *App) applyWTDetail(r result) bool {
	if r.hash != a.wtPath || r.staged != a.wtStaged {
		return false
	}

	a.lastCmd, a.lastMs = r.cmd, r.ms
	a.invalidateDetailLines()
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
		a.invalidateDetailLines()
	}

	a.noMore = len(r.commits) < logPageSize

	return true
}

// applyDetail stores full commit detail when it still matches the selection.
func (a *App) applyDetail(r result) bool {
	a.lastCmd, a.lastMs = r.cmd, r.ms
	if r.hash != a.selectedHash() {
		if r.hash == a.detailPending {
			a.detailLoading = false
			a.detailPending = ""
		}

		return false
	}

	wasLoading := a.detailLoading
	a.detailLoading = false
	a.detailPending = ""
	if r.err != nil {
		if !errors.Is(r.err, context.Canceled) {
			a.statusErr = r.err.Error()
		} else if !wasLoading && a.detailHash == r.hash {
			return false
		}

		a.invalidateDetailLines()

		return true
	}

	a.detail = &r.detail
	a.detailHash = r.hash
	a.detailDiffs = r.diffs
	a.detailFile = -1
	a.detailScroll = 0
	a.detailScrollX = 0
	a.statusErr = ""
	a.invalidateDetailLines()

	return true
}
