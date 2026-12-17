package ui

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"github.com/chinmay-sawant/ownframe"
	"github.com/chinmay-sawant/ownframe-examples/git-client/gitcli"
)

// phase11Click handles the phase 11 actions. The caller refreshes.
func (a *App) phase11Click(action string) bool {
	switch action {
	case "stash":
		a.openStash()
	case "stash-close":
		a.showStash = false
		a.invalidateDetailLines()
	case "compare":
		a.openCompare()
	case "compare-close":
		a.closeCompare()
	case "blame-toggle":
		a.toggleBlame()
	case "diff-mode":
		a.splitDiff = !a.splitDiff
		a.invalidateDetailLines()
	case "search-commits":
		a.submitSearch()
	case "search-clear":
		a.clearSearch()
	case "history-all":
		a.clearFileHistory()
	case "file-history-current":
		a.openFileHistory(a.currentDiffPath())
	case "cherry-pick":
		a.queueRev(jobCherryPick)
	case "revert":
		a.queueRev(jobRevert)
	case "copy-patch":
		a.queuePatch(jobPatchCopy)
	case "save-patch":
		a.queuePatch(jobPatchSave)
	case "create-tag":
		a.createTag()
	default:
		return a.phase11Prefixed(action)
	}

	return true
}

// unescapeArg undoes the URL escaping the page applies to action tokens.
func unescapeArg(s string) string {
	if u, err := url.PathUnescape(s); err == nil {
		return u
	}

	return s
}

func (a *App) phase11Prefixed(action string) bool {
	if ref, ok := strings.CutPrefix(action, "stash-apply:"); ok {
		a.queueStash(jobStashApply, unescapeArg(ref))

		return true
	}

	if ref, ok := strings.CutPrefix(action, "stash-pop:"); ok {
		a.queueStash(jobStashPop, unescapeArg(ref))

		return true
	}

	if ref, ok := strings.CutPrefix(action, "stash-drop:"); ok {
		a.askDropStash(unescapeArg(ref))

		return true
	}

	if rest, ok := strings.CutPrefix(action, "file-history:"); ok {
		a.openFileHistory(a.fileHistoryPath(rest))

		return true
	}

	if name, ok := strings.CutPrefix(action, "delete-tag:"); ok {
		a.askDeleteTag(unescapeArg(name))

		return true
	}

	if rest, ok := strings.CutPrefix(action, "compare-with:"); ok {
		left, right, ok := parseCompareAction(rest)
		if !ok {
			a.statusErr = "compare needs two refs"

			return true
		}

		a.startCompare(left, right)

		return true
	}

	if rest, ok := strings.CutPrefix(action, "compare-file:"); ok {
		idx, err := strconv.Atoi(rest)
		if err != nil {
			return true
		}

		a.openCompareFile(idx)

		return true
	}

	return false
}

func (a *App) openStash() {
	a.showStash = true
	a.compareOn = false
	a.showInsights = false
	a.closeWorking()
	a.confirm = nil
	a.detailScroll = 0
	a.stashLoaded = false
	a.invalidateDetailLines()
	a.work.post(job{kind: jobStashList})
}

func (a *App) queueStash(kind jobKind, ref string) {
	if !stashRefOK(ref) {
		a.statusErr = "unknown stash"

		return
	}

	a.queueMutation(job{kind: kind, rev: ref})
}

func (a *App) askDropStash(ref string) {
	if !stashRefOK(ref) {
		a.statusErr = "unknown stash"

		return
	}

	a.confirm = &discardReq{stashRef: ref}
	a.detailScroll = 0
	a.invalidateDetailLines()
}

func (a *App) askDeleteTag(name string) {
	name = strings.TrimSpace(name)
	if name == "" {
		a.statusErr = "tag name is empty"

		return
	}

	a.confirm = &discardReq{tag: name}
	a.detailScroll = 0
	a.invalidateDetailLines()
}

func (a *App) createTag() {
	name := strings.TrimSpace(a.page.Form().FormValue("tag-name"))
	a.tagName = name
	if name == "" {
		a.statusErr = "tag name is empty"
		a.invalidateDetailLines()

		return
	}

	hash := a.selectedHash()
	if hash == "" {
		return
	}

	a.queueMutation(job{kind: jobTagCreate, name: name, rev: hash})
}

func (a *App) submitSearch() {
	q := strings.TrimSpace(a.page.Form().FormValue("pickaxe"))
	a.pickaxeDraft = q
	if q == "" {
		a.statusErr = "search is empty"
		a.invalidateDetailLines()

		return
	}

	a.pickaxe = q
	a.statusErr = ""
	a.startLoad(jobLoad)
}

func (a *App) clearSearch() {
	a.pickaxe = ""
	a.pickaxeDraft = ""
	a.page.Form().SetFormValue("pickaxe", "")
	a.statusErr = ""
	a.startLoad(jobLoad)
}

func (a *App) openFileHistory(path string) {
	if path == "" {
		return
	}

	a.histPath = path
	a.showStash = false
	a.compareOn = false
	a.showInsights = false
	a.closeWorking()
	a.closeDiff()
	a.startLoad(jobLoad)
}

func (a *App) clearFileHistory() {
	if a.histPath == "" {
		return
	}

	a.histPath = ""
	a.startLoad(jobLoad)
}

func (a *App) fileHistoryPath(rest string) string {
	idx, err := strconv.Atoi(rest)
	if err != nil || idx < 0 || idx >= len(a.detailDiffs) {
		return ""
	}

	return a.detailDiffs[idx].Path()
}

func (a *App) queueRev(kind jobKind) {
	hash := a.selectedHash()
	if hash == "" || a.detail == nil {
		return
	}

	a.queueMutation(job{kind: kind, rev: hash})
}

func (a *App) queuePatch(kind jobKind) {
	hash := a.selectedHash()
	if a.detail != nil && a.detail.Hash != "" {
		hash = a.detail.Hash
	}

	if hash == "" {
		return
	}

	a.work.post(job{kind: kind, rev: hash})
}

func (a *App) openCompare() {
	a.compareOn = true
	a.compare = nil
	a.compareFile = -1
	a.compareLoading = false
	a.compareLeft = ""
	a.compareRight = ""
	a.showStash = false
	a.showInsights = false
	a.closeWorking()
	a.detailScroll = 0
	a.invalidateDetailLines()
}

func (a *App) closeCompare() {
	a.compareOn = false
	a.compare = nil
	a.compareFile = -1
	a.compareLoading = false
	a.detailScroll = 0
	a.invalidateDetailLines()
}

func (a *App) startCompare(left, right string) {
	if left == "" || right == "" {
		a.statusErr = "compare needs two refs"

		return
	}

	a.compareOn = true
	a.compare = nil
	a.compareFile = -1
	a.compareLeft = left
	a.compareRight = right
	a.compareLoading = true
	a.showStash = false
	a.showInsights = false
	a.detailScroll = 0
	a.invalidateDetailLines()
	a.work.post(job{kind: jobCompare, left: left, right: right})
}

func (a *App) openCompareFile(idx int) {
	if a.compare == nil || idx < 0 || idx >= len(a.compare.Diffs) {
		return
	}

	a.compareFile = idx
	a.detailScroll = 0
	a.invalidateDetailLines()
	if a.blameOn {
		a.requestBlame()
	}
}

func (a *App) toggleBlame() {
	a.blameOn = !a.blameOn
	a.invalidateDetailLines()
	if !a.blameOn {
		return
	}

	a.requestBlame()
}

func (a *App) requestBlame() {
	rev, path, ok := a.blameTarget()
	if !ok {
		a.blameOn = false
		a.statusErr = "no file to blame"

		return
	}

	if a.blamePath == path && a.blameRev == rev && (a.blameReady || a.blameLoading) {
		return
	}

	a.blameRev = rev
	a.blamePath = path
	a.blameReady = false
	a.blameLoading = true
	a.invalidateDetailLines()
	a.work.post(job{kind: jobBlame, rev: rev, path: path})
}

func (a *App) blameTarget() (string, string, bool) {
	if a.compareOn && a.compare != nil && a.compareFile >= 0 && a.compareFile < len(a.compare.Diffs) {
		return a.compare.Right, a.compare.Diffs[a.compareFile].Path(), true
	}

	if a.wtPath != "" {
		return "", a.wtPath, true
	}

	if a.detailFile >= 0 && a.detailFile < len(a.detailDiffs) {
		return a.detailHash, a.detailDiffs[a.detailFile].Path(), true
	}

	return "", "", false
}

func (a *App) currentDiffPath() string {
	_, path, ok := a.blameTarget()
	if !ok {
		return ""
	}

	return path
}

func (a *App) currentBlame(path string) []gitcli.BlameLine {
	if !a.blameOn || !a.blameReady || path != a.blamePath {
		return nil
	}

	return a.blame
}

// applyStashList stores a stash listing.
func (a *App) applyStashList(r result) bool {
	a.lastCmd, a.lastMs = r.cmd, r.ms
	a.stashLoaded = true
	a.invalidateDetailLines()
	if r.err != nil {
		a.statusErr = r.err.Error()

		return true
	}

	a.stashes = r.stashes
	a.statusErr = ""

	return true
}

// applyBlame stores blame for the file that is still open.
func (a *App) applyBlame(r result) bool {
	if r.file != a.blamePath || r.hash != a.blameRev {
		return false
	}

	a.blameLoading = false
	a.lastCmd, a.lastMs = r.cmd, r.ms
	a.invalidateDetailLines()
	if r.err != nil {
		a.blame = nil
		a.blameReady = false
		a.statusErr = r.err.Error()

		return true
	}

	a.blame = r.blame
	a.blameReady = true
	a.statusErr = ""

	return true
}

// applyCompare stores one branch comparison when it is still the one asked for.
func (a *App) applyCompare(r result) bool {
	if !a.compareOn || r.left != a.compareLeft || r.right != a.compareRight {
		return false
	}

	a.compareLoading = false
	a.lastCmd, a.lastMs = r.cmd, r.ms
	a.invalidateDetailLines()
	if r.err != nil {
		a.compare = nil
		a.statusErr = r.err.Error()

		return true
	}

	cmp := r.compare
	a.compare = &cmp
	a.statusErr = ""

	return true
}

// applyPatch copies a patch or reports the saved path.
func (a *App) applyPatch(r result) bool {
	hash := a.selectedHash()
	if a.detail != nil {
		hash = a.detail.Hash
	}

	if r.hash != "" && hash != "" && r.hash != hash {
		return false
	}

	a.lastCmd, a.lastMs = r.cmd, r.ms
	if r.err != nil {
		a.statusErr = r.err.Error()

		return true
	}

	if r.kind == jobPatchSave {
		a.statusErr = ""
		a.lastCmd = "saved " + r.saved

		return true
	}

	if err := ownframe.Write(r.patch); err != nil {
		a.statusErr = err.Error()

		return true
	}

	a.statusErr = ""
	a.lastCmd = "copied patch"

	return true
}

func (a *App) stashLines() []DetailLine {
	rows := []DetailLine{
		{ID: "stash-close", Action: act("stash-close"), Label: "Close stash", Class: "link", Text: "<- Back"},
		{Text: "Stashes", Class: "section"},
	}
	if !a.stashLoaded {
		return append(rows, DetailLine{Text: "Loading stashes...", Class: "muted"})
	}

	if len(a.stashes) == 0 {
		return append(rows, DetailLine{Text: "No stashes", Class: "muted"})
	}

	for _, s := range a.stashes {
		n := strconv.Itoa(s.Index)
		label := s.Ref + " " + s.Subject
		rows = append(rows,
			DetailLine{Text: label, Class: "title", Label: label},
			DetailLine{ID: "stash-apply-" + n, Action: act("stash-apply:" + s.Ref), Label: "Apply " + s.Ref, Class: "link", Text: "Apply"},
			DetailLine{ID: "stash-pop-" + n, Action: act("stash-pop:" + s.Ref), Label: "Pop " + s.Ref, Class: "link", Text: "Pop"},
			DetailLine{ID: "stash-drop-" + n, Action: act("stash-drop:" + s.Ref), Label: "Drop " + s.Ref, Class: "link", Text: "Drop"},
		)
	}

	return rows
}

func (a *App) compareLines() []DetailLine {
	if a.compareFile >= 0 && a.compare != nil && a.compareFile < len(a.compare.Diffs) {
		return a.diffLines(a.compare.Diffs[a.compareFile])
	}

	if a.compare == nil {
		if a.compareLoading {
			return []DetailLine{{Text: "Comparing...", Class: "muted"}}
		}

		return a.comparePickLines()
	}

	return a.compareResultLines()
}

func (a *App) comparePickLines() []DetailLine {
	left := a.compareLeftRef()
	rows := []DetailLine{
		{ID: "compare-close", Action: act("compare-close"), Label: "Close compare", Class: "link", Text: "<- Back"},
		{Text: "Compare " + left, Class: "title"},
	}
	if up := a.status.Upstream; up != "" {
		rows = append(rows, DetailLine{
			ID:     "compare-upstream",
			Action: compareAction(left, up),
			Label:  "Compare with upstream " + up,
			Class:  "link",
			Text:   "Compare upstream",
		})
	}

	n := 0
	for _, b := range a.branches {
		if b.Kind != gitcli.RefLocal || b.Current {
			continue
		}

		n++
		rows = append(rows, DetailLine{
			ID:     "compare-branch-" + strconv.Itoa(n),
			Action: compareAction(left, b.Name),
			Label:  "Compare with " + b.Name,
			Class:  "link",
			Text:   "Compare with " + b.Name,
		})
	}

	if n == 0 && a.status.Upstream == "" {
		rows = append(rows, DetailLine{Text: "No other branches", Class: "muted"})
	}

	return rows
}

func (a *App) compareResultLines() []DetailLine {
	c := a.compare
	rows := []DetailLine{
		{ID: "compare-close", Action: act("compare-close"), Label: "Close compare", Class: "link", Text: "<- Back"},
		{Text: c.Left + "..." + c.Right, Class: "title"},
		{Text: fmt.Sprintf("Commits (%d)", len(c.Commits)), Class: "section"},
	}
	if len(c.Commits) == 0 {
		rows = append(rows, DetailLine{Text: "No commits in this range", Class: "muted"})
	}

	for _, commit := range c.Commits {
		row := DetailLine{
			ID:    "compare-c-" + commit.Short(),
			Text:  commit.Short() + " " + commit.Subject,
			Label: "Open commit " + commit.Subject,
			Class: "link",
		}
		if a.indexByHash(commit.Hash) >= 0 {
			row.Action = act("commit:" + commit.Hash)
		}

		rows = append(rows, row)
	}

	rows = append(rows, DetailLine{Text: fmt.Sprintf("Changed files (%d)", len(c.Diffs)), Class: "section"})
	if len(c.Diffs) == 0 {
		return append(rows, DetailLine{Text: "No changed files", Class: "muted"})
	}

	maxTotal := minStatTotal
	for _, f := range c.Diffs {
		maxTotal = max(maxTotal, f.Added+f.Removed)
	}

	for i, f := range c.Diffs {
		addW, delW := statWidths(f.Added, f.Removed, maxTotal)
		name := f.Path()
		st := string(f.Status)
		rows = append(rows, DetailLine{
			ID:      "compare-file-" + strconv.Itoa(i),
			Action:  act("compare-file:" + strconv.Itoa(i)),
			Label:   fmt.Sprintf("%s %s, +%d added, -%d removed", st, name, f.Added, f.Removed),
			Class:   "file-row",
			Text:    name,
			File:    true,
			Status:  st,
			StClass: strings.ToLower(st),
			Added:   f.Added,
			Removed: f.Removed,
			AddW:    addW,
			DelW:    delW,
		})
	}

	return rows
}

func (a *App) compareLeftRef() string {
	if a.status.Detached || a.status.Branch == "" {
		return "HEAD"
	}

	return a.status.Branch
}

func (a *App) diffToggles(path string) []DetailLine {
	blame := "Show blame"
	if a.blameOn {
		blame = "Hide blame"
	}

	mode := "Side by side"
	label := "Show side by side diff"
	if a.splitDiff {
		mode = "Unified diff"
		label = "Show unified diff"
	}

	rows := []DetailLine{
		{ID: "blame-toggle", Action: act("blame-toggle"), Label: blame, Class: "link", Text: blame},
		{ID: "diff-mode", Action: act("diff-mode"), Label: label, Class: "link", Text: mode},
	}
	if path != "" {
		rows = append(rows, DetailLine{
			ID:     "file-history-current",
			Action: act("file-history-current"),
			Label:  "File history of " + path,
			Class:  "link",
			Text:   "File history",
		})
	}

	return rows
}

func (a *App) hunkRows(h gitcli.Hunk, path string) []DetailLine {
	var rows []DetailLine
	if a.splitDiff {
		rows = sideBySideRows(h)
	} else {
		rows = hunkLineRows(h)
	}

	if lines := a.currentBlame(path); len(lines) > 0 {
		rows = applyBlame(rows, lines)
	}

	return rows
}

func (a *App) withFilters(rows []DetailLine) []DetailLine {
	head := []DetailLine{}
	if a.pickaxe != "" {
		head = append(head, DetailLine{
			ID:     "search-clear",
			Action: act("search-clear"),
			Class:  "link",
			Text:   "Clear search",
			Label:  "Clear content search",
		})
	}

	if a.histPath != "" {
		head = append(head,
			DetailLine{
				ID:     "history-all",
				Action: act("history-all"),
				Class:  "link",
				Text:   "All commits",
				Label:  "Show all commits",
			},
			DetailLine{Text: "History of " + a.histPath, Class: "muted"},
		)
	}

	if len(head) == 0 {
		return rows
	}

	return append(head, rows...)
}

func commitActions(d *gitcli.Detail) []DetailLine {
	rows := []DetailLine{
		{ID: "cherry-pick", Action: act("cherry-pick"), Label: "Cherry-pick commit", Class: "link", Text: "Cherry-pick"},
		{ID: "revert", Action: act("revert"), Label: "Revert commit", Class: "link", Text: "Revert"},
		{ID: "copy-patch", Action: act("copy-patch"), Label: "Copy patch", Class: "link", Text: "Copy patch"},
		{ID: "save-patch", Action: act("save-patch"), Label: "Save patch", Class: "link", Text: "Save patch"},
		{ID: "tag-slot", Text: " ", Class: ""},
		{ID: "create-tag", Action: act("create-tag"), Label: "Create tag", Class: "link", Text: "Create tag"},
	}
	for _, ref := range d.Refs {
		if ref.Kind != gitcli.RefTag || ref.Name == "" {
			return rows
		}

		rows = append(rows, DetailLine{
			ID:     "delete-tag-" + ref.Name,
			Action: act("delete-tag:" + ref.Name),
			Label:  "Delete tag " + ref.Name,
			Class:  "link",
			Text:   "Delete tag " + ref.Name,
		})
	}

	return rows
}

func fileHistoryRow(i int, name string) DetailLine {
	return DetailLine{
		ID:     "file-history-" + strconv.Itoa(i),
		Action: act("file-history:" + strconv.Itoa(i)),
		Label:  "History of " + name,
		Class:  "link",
		Text:   "History",
	}
}

func compareAction(left, right string) templateURL {
	return act("compare-with:" + url.QueryEscape(left) + ":" + url.QueryEscape(right))
}

func parseCompareAction(rest string) (string, string, bool) {
	leftEnc, rightEnc, ok := strings.Cut(rest, ":")
	if !ok {
		return "", "", false
	}

	left, err1 := url.QueryUnescape(leftEnc)
	right, err2 := url.QueryUnescape(rightEnc)
	if err1 != nil || err2 != nil || left == "" || right == "" {
		return "", "", false
	}

	return left, right, true
}

func stashRefOK(ref string) bool {
	rest, ok := strings.CutPrefix(ref, "stash@{")
	if !ok || !strings.HasSuffix(rest, "}") {
		return false
	}

	n := strings.TrimSuffix(rest, "}")
	if n == "" {
		return false
	}

	for _, c := range n {
		if c < '0' || c > '9' {
			return false
		}
	}

	return true
}

func tagField(lines []DetailLine, paneW int) (bool, int, int) {
	for _, line := range lines {
		if line.ID != "tag-slot" {
			continue
		}

		w := paneW - 28
		if w < 40 {
			w = 40
		}

		return true, line.Top, w
	}

	return false, 0, 0
}

// applyMutation folds a snapshot-returning mutation and the extra state the
// phase 11 mutations carry.
func (a *App) applyMutation(r result) bool {
	changed := a.applyLoad(r)
	if r.err != nil || r.gen != a.loadGen {
		return changed
	}

	if r.stashOK {
		a.stashes = r.stashes
		a.stashLoaded = true
	}

	if r.kind == jobTagCreate {
		a.tagName = ""
		a.page.Form().SetFormValue("tag-name", "")
	}

	a.invalidateDetailLines()

	return true
}
