package ui

import (
	"context"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/chinmay-sawant/ownframe"
)

const (
	splitSideID   = "split-side"
	splitDetailID = "split-detail"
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

	if rest, ok := strings.CutPrefix(box.Action, "change:"); ok {
		if scope, enc, ok := strings.Cut(rest, ":"); ok {
			a.openWorking(decodePath(enc), scope == "staged")
			a.invalidateDetailLines()
			a.refresh()
		}

		return nil
	}

	if path, ok := pathAction(box.Action, "stage-file:"); ok {
		a.queueMutation(job{kind: jobStage, path: path})
		a.refresh()

		return nil
	}

	if path, ok := pathAction(box.Action, "unstage-file:"); ok {
		a.queueMutation(job{kind: jobUnstage, path: path})
		a.refresh()

		return nil
	}

	if path, ok := pathAction(box.Action, "discard-file:"); ok {
		a.askDiscardFile(path)
		a.refresh()

		return nil
	}

	if path, idx, ok := hunkAction(box.Action, "stage-hunk:"); ok {
		a.queueHunk(jobStageHunk, path, idx)
		a.refresh()

		return nil
	}

	if path, idx, ok := hunkAction(box.Action, "unstage-hunk:"); ok {
		a.queueHunk(jobUnstageHunk, path, idx)
		a.refresh()

		return nil
	}

	if path, idx, ok := hunkAction(box.Action, "discard-hunk:"); ok {
		a.askDiscardHunk(path, idx)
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
	case "detail-back":
		a.closeDiff()
	case "stage-all":
		a.queueMutation(job{kind: jobStageAll})
	case "unstage-all":
		a.queueMutation(job{kind: jobUnstageAll})
	case "discard-all":
		a.askDiscardAll()
	case "confirm-discard":
		a.confirmDiscard()
	case "cancel-discard":
		a.confirm = nil
		a.invalidateDetailLines()
	case "wt-close":
		a.closeWorking()
		a.invalidateDetailLines()
	case "commit-submit":
		a.submitCommit()
	case "amend-toggle":
		a.amend = !a.amend
	case "insights":
		a.keyInsights()
	case "report":
		a.saveReport()
	default:
		if !a.phase11Click(box.Action) {
			return nil
		}
	}

	a.refresh()

	return nil
}

// pathAction reads one path argument from a data-action token.
func pathAction(action, prefix string) (string, bool) {
	rest, ok := strings.CutPrefix(action, prefix)
	if !ok {
		return "", false
	}

	return decodePath(rest), true
}

// hunkAction reads a path and hunk index from a data-action token.
func hunkAction(action, prefix string) (string, int, bool) {
	rest, ok := strings.CutPrefix(action, prefix)
	if !ok {
		return "", 0, false
	}

	cut := strings.LastIndexByte(rest, ':')
	if cut < 0 {
		return "", 0, false
	}

	idx, err := strconv.Atoi(rest[cut+1:])
	if err != nil || idx < 0 {
		return "", 0, false
	}

	return decodePath(rest[:cut]), idx, true
}

// queueMutation sends one write job to the worker and marks a reload pending.
func (a *App) queueMutation(j job) {
	j.gen = a.loadGen
	j.histPath, j.pickaxe = a.histPath, a.pickaxe
	a.statusErr = ""
	a.loading = true
	a.work.post(j)
}

// queueHunk stages or unstages one hunk of the open working diff.
func (a *App) queueHunk(kind jobKind, path string, idx int) {
	if a.wtPath != path {
		return
	}

	patch, ok := a.workingPatch(idx)
	if !ok {
		return
	}

	a.queueMutation(job{kind: kind, patch: patch})
}

// askDiscardFile shows the confirm prompt before discarding a file.
func (a *App) askDiscardFile(path string) {
	untracked := false
	if f, ok := a.fileInScope(path, false); ok {
		untracked = f.Untracked()
	}

	a.confirm = &discardReq{file: true, path: path, untracked: untracked}
	a.detailScroll = 0
	a.invalidateDetailLines()
}

// askDiscardHunk shows the confirm prompt before discarding a hunk.
func (a *App) askDiscardHunk(path string, idx int) {
	patch, ok := a.workingPatch(idx)
	if !ok {
		return
	}

	untracked := false
	if f, ok := a.fileInScope(path, false); ok {
		untracked = f.Untracked()
	}

	a.confirm = &discardReq{path: path, untracked: untracked, hunk: idx, patch: patch}
	a.detailScroll = 0
	a.invalidateDetailLines()
}

// askDiscardAll shows the confirm prompt before discarding every unstaged change.
func (a *App) askDiscardAll() {
	a.showInsights = false
	a.confirm = &discardReq{all: true}
	a.detailScroll = 0
	a.invalidateDetailLines()
}

// confirmDiscard runs the pending discard after the confirm click.
func (a *App) confirmDiscard() {
	req := a.confirm
	a.confirm = nil
	a.invalidateDetailLines()
	if req == nil {
		return
	}

	if req.stashRef != "" {
		a.queueMutation(job{kind: jobStashDrop, rev: req.stashRef})

		return
	}

	if req.tag != "" {
		a.queueMutation(job{kind: jobTagDelete, name: req.tag})

		return
	}

	if req.all {
		a.queueMutation(job{kind: jobDiscardAll})

		return
	}

	if req.file {
		a.queueMutation(job{kind: jobDiscard, path: req.path, untracked: req.untracked})

		return
	}

	a.queueMutation(job{kind: jobDiscardHunk, patch: req.patch})
}

// submitCommit reads the commit box and queues a commit.
func (a *App) submitCommit() {
	a.commitSubj = a.page.Form().FormValue("commit-subject")
	a.commitBody = a.page.Form().FormValue("commit-body")

	subject := strings.TrimSpace(a.commitSubj)
	body := strings.TrimSpace(a.commitBody)
	if subject == "" {
		a.statusErr = "commit subject is empty"

		return
	}

	msg := subject
	if body != "" {
		msg = subject + "\n\n" + body
	}

	a.queueMutation(job{kind: jobCommit, message: msg, amend: a.amend})
}

// onChange keeps the commit box state and subject hint in sync with edits.
func (a *App) onChange(_ context.Context, box ownframe.Box) error {
	switch box.ID {
	case "commit-subject":
		a.commitSubj = a.page.Form().FormValue("commit-subject")
		a.view.CommitSubject = a.commitSubj
		n := utf8.RuneCountInString(a.commitSubj)
		a.view.SubjectHint = fmt.Sprintf("Subject %d/%d", n, commitSubjectLimit)
		a.view.SubjectWarn = n > commitSubjectLimit
	case "commit-body":
		a.commitBody = a.page.Form().FormValue("commit-body")
		a.view.CommitBody = a.commitBody
	}

	return nil
}

// onSubmit commits on Enter in the subject field or Ctrl+Enter in the body.
func (a *App) onSubmit(ctx context.Context) error {
	field := a.page.Edit().FocusedField()
	if field != "commit-subject" && field != "commit-body" {
		return nil
	}

	a.submitCommit()

	return a.Redraw(ctx)
}

// startLoad queues a full repository load or fetch.
func (a *App) startLoad(kind jobKind) {
	a.loadGen++
	a.loading = true
	a.loadingMore = false
	a.noMore = false
	a.statusErr = ""
	a.lastPoll = time.Now()
	a.work.post(job{kind: kind, gen: a.loadGen, histPath: a.histPath, pickaxe: a.pickaxe})
}

// openCommit selects a commit and asks the worker for its full detail. It
// reuses an already loaded detail and ignores a repeat while the same commit
// is in flight.
func (a *App) openCommit(hash string) {
	idx := a.indexByHash(hash)
	if idx < 0 {
		return
	}

	a.closeWorking()
	a.showInsights = false
	a.selIdx = idx
	a.invalidateDetailLines()
	if a.detail != nil && a.detailHash == hash {
		a.ensureVisible()

		return
	}

	if a.detailLoading && a.detailPending == hash {
		a.ensureVisible()

		return
	}

	a.resetDetail()
	a.detailPending = hash
	a.detailLoading = true
	a.ensureVisible()
	a.work.post(job{kind: jobDetail, rev: hash})
}

// openSelected asks the worker for the selected commit's full detail, or
// returns to its changed-file list when the detail is already open.
func (a *App) openSelected() {
	a.showInsights = false
	if a.wtPath != "" {
		a.closeWorking()
		a.invalidateDetailLines()

		return
	}

	hash := a.selectedHash()
	if hash == "" {
		return
	}

	if a.detail != nil && a.detailHash == hash {
		a.closeDiff()

		return
	}

	if a.detailLoading && a.detailPending == hash {
		return
	}

	if a.detailHash != hash {
		a.resetDetail()
	}

	a.detailPending = hash
	a.detailLoading = true
	a.work.post(job{kind: jobDetail, rev: hash})
}

// resetDetail clears loaded commit detail, diffs, pending request, and scroll
// state.
func (a *App) resetDetail() {
	a.detail = nil
	a.detailHash = ""
	a.detailDiffs = nil
	a.detailFile = -1
	a.detailScroll = 0
	a.detailScrollX = 0
	a.detailLoading = false
	a.detailPending = ""
	a.invalidateDetailLines()
}

// openFile opens one changed file's diff in the detail pane.
func (a *App) openFile(idx int) {
	if a.detail == nil || a.detailHash != a.selectedHash() || idx < 0 || idx >= len(a.detailDiffs) {
		return
	}

	a.detailFile = idx
	a.detailScroll = 0
	a.detailScrollX = 0
	a.invalidateDetailLines()
}

// closeDiff returns from a file diff to the commit's changed-file list.
func (a *App) closeDiff() {
	if a.detailFile < 0 {
		return
	}

	a.detailFile = -1
	a.detailScroll = 0
	a.detailScrollX = 0
	a.invalidateDetailLines()
}

// onKeyDown maps j/k to history movement, Enter to opening the selected commit,
// and Ctrl+T to switching the theme.
func (a *App) onKeyDown(ctx context.Context, key string) error {
	switch key {
	case "control", "controlleft", "controlright", "meta", "metaleft", "metaright":
		a.ctrl = true

		return nil
	case "shift", "shiftleft", "shiftright":
		a.shift = true

		return nil
	case "alt", "altleft", "altright":
		return nil
	}

	if key == "ctrl+t" || (a.ctrl && key == "t") {
		a.toggleTheme()

		return a.Redraw(ctx)
	}

	if a.page.Edit().FocusedField() != "" {
		return nil
	}

	switch key {
	case "escape":
		switch {
		case a.confirm != nil:
			a.confirm = nil
			a.invalidateDetailLines()
		case a.wtPath != "":
			a.closeWorking()
			a.invalidateDetailLines()
		case a.detailFile >= 0:
			a.closeDiff()
		case a.showInsights:
			a.showInsights = false
		default:
			return nil
		}

		return a.Redraw(ctx)
	case "j", "arrowdown":
		return a.moveSelection(ctx, 1)
	case "k", "arrowup":
		return a.moveSelection(ctx, -1)
	case "enter", "numpadenter":
		a.openSelected()

		return a.Redraw(ctx)
	case "r":
		a.startLoad(jobLoad)

		return a.Redraw(ctx)
	case "f":
		a.startLoad(jobFetch)

		return a.Redraw(ctx)
	case "i":
		a.keyInsights()

		return a.Redraw(ctx)
	case "s":
		a.keyStage()

		return a.Redraw(ctx)
	case "u":
		a.keyUnstage()

		return a.Redraw(ctx)
	case "d":
		if a.wtPath != "" && !a.wtStaged {
			a.askDiscardFile(a.wtPath)

			return a.Redraw(ctx)
		}

		return nil
	default:
		return nil
	}
}

// keyInsights toggles the insights view from the keyboard.
func (a *App) keyInsights() {
	a.showInsights = !a.showInsights
	if a.showInsights {
		a.closeWorking()
		a.closeDiff()
		a.confirm = nil
		a.requestScope(true)
	}

	a.detailScroll = 0
	a.detailScrollX = 0
}

// keyStage stages the open working file or all unstaged changes.
func (a *App) keyStage() {
	if a.wtPath != "" {
		if !a.wtStaged {
			a.queueMutation(job{kind: jobStage, path: a.wtPath})
		}

		return
	}

	a.queueMutation(job{kind: jobStageAll})
}

// keyUnstage unstages the open working file or all staged changes.
func (a *App) keyUnstage() {
	if a.wtPath != "" {
		if a.wtStaged {
			a.queueMutation(job{kind: jobUnstage, path: a.wtPath})
		}

		return
	}

	a.queueMutation(job{kind: jobUnstageAll})
}

// onKeyUp releases the modifier keys tracked by onKeyDown.
func (a *App) onKeyUp(_ context.Context, key string) error {
	switch key {
	case "control", "controlleft", "controlright", "meta", "metaleft", "metaright":
		a.ctrl = false
	case "shift", "shiftleft", "shiftright":
		a.shift = false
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
	a.closeWorking()
	a.resetDetail()
	a.ensureVisible()
	if a.showInsights {
		a.requestScope(false)
	}

	return a.Redraw(ctx)
}

// ensureVisible scrolls the commit list so the selected row is inside the
// history pane.
func (a *App) ensureVisible() {
	lay := a.layout()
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

const percentFull = 100

// maybeLoadMore asks the worker for the next history page near the end.
func (a *App) maybeLoadMore(lay paneLayout) {
	if a.loading || a.loadingMore || a.noMore || len(a.commits) < logPageSize {
		return
	}

	contentH := len(a.commits) * CommitRowH
	if (a.listScroll+lay.History.H)*percentFull < contentH*pageLoadAtPercent {
		return
	}

	a.loadingMore = true
	a.work.post(job{kind: jobPage, gen: a.loadGen, skip: len(a.commits), histPath: a.histPath, pickaxe: a.pickaxe})
}

// wheelMinStep is the smallest pixel step when a wheel delta rounds to zero.
const wheelMinStep = 1

// wheelPixels converts one wheel delta into a pixel step. Positive delta
// moves toward the start, matching the negated deltas ownframe forwards.
func wheelPixels(delta float64) int {
	step := int(-delta * float64(WheelStep))
	if step != 0 || delta == 0 {
		return step
	}

	if delta > 0 {
		return -wheelMinStep
	}

	return wheelMinStep
}

// diffColumnStep converts one wheel delta into diff columns. A notch moves
// about as far sideways as a vertical notch moves in pixels.
func diffColumnStep(delta float64) int {
	pixels := wheelPixels(delta)
	if pixels == 0 {
		return 0
	}

	step := pixels / diffCharW
	if step != 0 {
		return step
	}

	if pixels > 0 {
		return wheelMinStep
	}

	return pixels
}

// onWheel scrolls the pane under the pointer. Positive dy rolls up toward the
// start of the pane. Over the detail pane, Shift+wheel or a horizontal delta
// scrolls diff code sideways by columns. A vertical wheel still scrolls vertically.
func (a *App) onWheel(ctx context.Context, x, y, dx, dy float64) (bool, error) {
	if dx == 0 && dy == 0 {
		return false, nil
	}

	lay := a.layout()
	changed := false
	overDetail := pointIn(lay.Detail, x, y) && !a.showInsights
	vert, horiz := dy, dx
	if overDetail && a.shift {
		if horiz == 0 {
			horiz = dy
		}

		vert = 0
	}

	if vert != 0 {
		step := wheelPixels(vert)

		switch {
		case pointIn(lay.Sidebar, x, y) && !pointIn(lay.CommitBox, x, y):
			contentH := len(sideEntries(a.branches, a.status)) * SideRowH
			before := a.sideScroll
			a.sideScroll = clampScroll(a.sideScroll+step, contentH, sidebarListH(lay))
			changed = changed || a.sideScroll != before
		case pointIn(lay.History, x, y):
			contentH := len(a.commits) * CommitRowH
			before := a.listScroll
			a.listScroll = clampScroll(a.listScroll+step, contentH, lay.History.H)
			changed = changed || a.listScroll != before
			a.maybeLoadMore(lay)
		case overDetail:
			// One source line is one row. Sideways scrolling does not add rows.
			contentH := len(a.detailLines()) * DetailRowH
			before := a.detailScroll
			a.detailScroll = clampScroll(a.detailScroll+step, contentH, detailUsableH(lay.Detail.H))
			changed = changed || a.detailScroll != before
		}
	}

	if overDetail && horiz != 0 {
		lines := a.detailLines()
		longest := longestVisibleDiff(lines, lay, a.detailScroll)
		before := a.detailScrollX
		next := a.detailScrollX + diffColumnStep(horiz)
		a.detailScrollX = clampScroll(next, longest, diffWrapCols(lay.Detail.W))
		changed = changed || a.detailScrollX != before
	}

	if !changed {
		return false, nil
	}

	if err := a.Redraw(ctx); err != nil {
		return true, err
	}

	return true, nil
}

// onDragStart claims a pane splitter. Other boxes keep the ordinary gesture.
func (a *App) onDragStart(_ context.Context, box ownframe.Box) (bool, error) {
	if box.ID != splitSideID && box.ID != splitDetailID {
		return false, nil
	}

	lay := a.layout()
	a.splitID = box.ID
	a.splitDX = 0
	a.splitSide = lay.Sidebar.W
	a.splitDetail = lay.Detail.W

	return true, nil
}

// onDragMove resizes the captured splitter. A positive dx grows the sidebar,
// or shrinks the detail pane when the pointer moves right into it. DragMove
// does not redraw on its own, so this paints the new widths.
func (a *App) onDragMove(ctx context.Context, dx, _ float64) error {
	if a.splitID == "" {
		return nil
	}

	a.splitDX += dx
	delta := int(math.Round(a.splitDX))
	moveSide := a.splitID == splitSideID
	side := a.splitSide
	detail := a.splitDetail
	if moveSide {
		side += delta
	} else {
		detail -= delta
	}

	w, _ := a.page.Size()
	side, detail = clampSplit(w, side, detail, moveSide)
	if moveSide {
		if side == a.view.Sidebar.W {
			return nil
		}

		a.sidebarW = side
	} else {
		if detail == a.view.Detail.W {
			return nil
		}

		a.detailW = detail
	}

	if err := a.Redraw(ctx); err != nil {
		return err
	}

	if moveSide {
		a.sidebarW = a.view.Sidebar.W
	} else {
		a.detailW = a.view.Detail.W
	}

	return nil
}

// onDragEnd releases the splitter and stores the widths next to the theme.
func (a *App) onDragEnd(context.Context) error {
	if a.splitID == "" {
		return nil
	}

	a.splitID = ""
	a.splitDX = 0

	return writeWidths(a.prefsPath, a.sidebarW, a.detailW)
}
