package ui

import (
	"fmt"
	"net/url"

	"github.com/chinmay-sawant/ownframe-examples/git-client/gitcli"
)

// encodePath escapes a path for a data-action token.
func encodePath(path string) string { return url.QueryEscape(path) }

// decodePath reverses encodePath.
func decodePath(s string) string {
	path, err := url.QueryUnescape(s)
	if err != nil {
		return s
	}

	return path
}

// fileInScope finds a changed path in the staged or unstaged list.
func (a *App) fileInScope(path string, staged bool) (gitcli.FileChange, bool) {
	for _, f := range a.status.Files {
		if f.Path != path {
			continue
		}

		if staged && f.Staged() {
			return f, true
		}

		if !staged && f.Unstaged() {
			return f, true
		}
	}

	return gitcli.FileChange{}, false
}

// openWorking opens one working tree file diff in the detail pane.
func (a *App) openWorking(path string, staged bool) {
	a.showInsights = false
	a.wtPath = path
	a.wtStaged = staged
	a.wtDiff = nil
	a.wtLoaded = false
	a.confirm = nil
	a.detailScroll = 0
	a.detailScrollX = 0
	a.invalidateDetailLines()
	a.requestWTDetail()
}

// requestWTDetail asks the worker for the open working tree file diff.
func (a *App) requestWTDetail() {
	if a.wtPath == "" {
		return
	}

	untracked := false
	if !a.wtStaged {
		if f, ok := a.fileInScope(a.wtPath, false); ok {
			untracked = f.Untracked()
		}
	}

	a.wtLoaded = false
	a.invalidateDetailLines()
	a.work.post(job{
		kind:      jobWTDetail,
		path:      a.wtPath,
		staged:    a.wtStaged,
		untracked: untracked,
	})
}

// closeWorking leaves the working tree file view.
func (a *App) closeWorking() {
	a.wtPath = ""
	a.wtStaged = false
	a.wtDiff = nil
	a.wtLoaded = false
	a.confirm = nil
	a.detailScroll = 0
	a.detailScrollX = 0
	a.invalidateDetailLines()
}

// syncWorkingView refreshes or closes the open working tree view after a
// repository snapshot changes.
func (a *App) syncWorkingView() {
	if a.wtPath == "" {
		return
	}

	if _, ok := a.fileInScope(a.wtPath, a.wtStaged); ok {
		a.requestWTDetail()

		return
	}

	if _, ok := a.fileInScope(a.wtPath, !a.wtStaged); ok {
		a.wtStaged = !a.wtStaged
		a.wtDiff = nil
		a.detailScroll = 0
		a.detailScrollX = 0
		a.requestWTDetail()

		return
	}

	a.closeWorking()
}

// workingPatch returns the patch text for one hunk of the open working diff.
func (a *App) workingPatch(idx int) (string, bool) {
	if a.wtDiff == nil || idx < 0 || idx >= len(a.wtDiff.Hunks) {
		return "", false
	}

	return a.wtDiff.Patch(idx), true
}

// workingTreeLines renders the open working tree file diff and its actions.
func (a *App) workingTreeLines() []DetailLine {
	var rows []DetailLine

	if a.confirm != nil {
		rows = append(rows, confirmRows(a.confirm)...)
	}

	rows = append(rows, DetailLine{ID: "wt-back", Action: act("wt-close"), Label: "Back", Class: "link", Text: "<- Back"})

	if !a.wtLoaded {
		return append(rows, DetailLine{Text: "Loading diff...", Class: "muted"})
	}

	if a.wtDiff == nil {
		return append(rows,
			DetailLine{Text: a.wtPath, Class: "title"},
			DetailLine{Text: "No changes in this view", Class: "muted"},
		)
	}

	f := *a.wtDiff
	enc := encodePath(a.wtPath)
	rows = append(rows,
		DetailLine{Text: f.Path(), Class: "title"},
		DetailLine{Text: fileSummary(f), Class: "muted"},
	)

	if a.wtStaged {
		rows = append(rows, DetailLine{
			ID:     "wt-unstage-file",
			Action: act("unstage-file:" + enc),
			Label:  "Unstage file",
			Class:  "link",
			Text:   "Unstage file",
		})
	} else {
		rows = append(rows,
			DetailLine{
				ID:     "wt-stage-file",
				Action: act("stage-file:" + enc),
				Label:  "Stage file",
				Class:  "link",
				Text:   "Stage file",
			},
			DetailLine{
				ID:     "wt-discard-file",
				Action: act("discard-file:" + enc),
				Label:  "Discard file",
				Class:  "link",
				Text:   "Discard file",
			},
		)
	}

	rows = append(rows, DetailLine{Text: " ", Class: ""})

	if f.Binary {
		return append(rows, DetailLine{Text: "Binary file changed (size differs)", Class: "muted"})
	}

	if len(f.Hunks) == 0 {
		return append(rows, DetailLine{Text: "No text changes", Class: "muted"})
	}

	for i, h := range f.Hunks {
		rows = append(rows, DetailLine{Text: h.Header, Class: "diff-hunk", Label: "Hunk " + h.Header})
		if a.wtStaged {
			label := fmt.Sprintf("Unstage hunk %d", i+1)
			rows = append(rows, DetailLine{
				ID:     fmt.Sprintf("wt-hunk-%d-unstage", i),
				Action: act(fmt.Sprintf("unstage-hunk:%s:%d", enc, i)),
				Label:  label,
				Class:  "link",
				Text:   label,
			})
		} else {
			stage := fmt.Sprintf("Stage hunk %d", i+1)
			discard := fmt.Sprintf("Discard hunk %d", i+1)
			rows = append(rows,
				DetailLine{
					ID:     fmt.Sprintf("wt-hunk-%d-stage", i),
					Action: act(fmt.Sprintf("stage-hunk:%s:%d", enc, i)),
					Label:  stage,
					Class:  "link",
					Text:   stage,
				},
				DetailLine{
					ID:     fmt.Sprintf("wt-hunk-%d-discard", i),
					Action: act(fmt.Sprintf("discard-hunk:%s:%d", enc, i)),
					Label:  discard,
					Class:  "link",
					Text:   discard,
				},
			)
		}

		rows = append(rows, hunkLineRows(h)...)
	}

	return rows
}

// confirmRows builds the pending discard confirmation prompt.
func confirmRows(req *discardReq) []DetailLine {
	text := "Discard unstaged changes to " + req.path + "?"
	switch {
	case req.stashRef != "":
		text = "Drop " + req.stashRef + "? This cannot be undone."
	case req.tag != "":
		text = "Delete tag " + req.tag + "?"
	case req.all:
		text = "Discard all unstaged changes? This cannot be undone."
	case !req.file:
		text = fmt.Sprintf("Discard hunk %d of %s?", req.hunk+1, req.path)
	}

	return []DetailLine{
		{Text: text, Class: "warn"},
		{ID: "confirm-yes", Action: act("confirm-discard"), Label: "Confirm discard", Class: "link", Text: "Confirm discard"},
		{ID: "confirm-no", Action: act("cancel-discard"), Label: "Cancel", Class: "link", Text: "Cancel"},
		{Text: " ", Class: ""},
	}
}
