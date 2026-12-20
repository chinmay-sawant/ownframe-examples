package ui

import (
	"fmt"
	"html/template"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/chinmay-sawant/ownframe-examples/git-client/gitcli"
	"github.com/chinmay-sawant/ownframe-examples/git-client/graph"
)

const (
	branchGroupCount = 3
	changeGroupCount = 2
	minGraphLanes    = 1
	sideHeaderCount  = 2 // the working-tree and branches group headers
)

// sideGroup is one sidebar section.
type sideGroup struct {
	name string
	kind gitcli.RefKind
}

// sideEntry is one flattened sidebar row before windowing.
type sideEntry struct {
	ID      string
	Action  template.URL
	Label   string
	Hint    string
	Text    string
	Class   string
	File    bool
	Status  string
	StClass string
}

// buildView fills a View from the app state and the current frame size.
func (a *App) buildView() View {
	w, h := a.page.Size()
	a.viewW, a.viewH = w, h
	lay := layoutForWidths(w, h, a.sidebarW, a.detailW)
	splitSide, splitDetail := splitterRects(lay)
	entries := sideEntries(a.branches, a.status)
	sideH := sidebarListH(lay)
	var lines []DetailLine
	if a.showInsights {
		a.detailScroll = 0
		a.detailScrollX = 0
	} else {
		lines = finishDiffLines(a.detailLines())
		a.detailScroll = clampScroll(a.detailScroll, len(lines)*DetailRowH, detailUsableH(lay.Detail.H))
		longest := longestVisibleDiff(lines, lay, a.detailScroll)
		a.detailScrollX = clampScroll(a.detailScrollX, longest, diffWrapCols(lay.Detail.W))
	}

	a.listScroll = clampScroll(a.listScroll, len(a.commits)*CommitRowH, lay.History.H)
	a.sideScroll = clampScroll(a.sideScroll, len(entries)*SideRowH, sideH)

	var insights *InsightsView
	if a.showInsights {
		insights = a.buildInsights(lay)
	}

	fieldW := lay.CommitBox.W - commitBoxSides*CommitPad
	if fieldW < 0 {
		fieldW = 0
	}

	commitBtnW, amendBtnX, amendBtnW := commitButtonWidths(fieldW)

	loading := a.loading && len(a.commits) == 0 && !a.loaded
	subjectLen := utf8.RuneCountInString(a.commitSubj)
	v := View{
		Dark:          a.dark,
		Width:         w,
		Height:        h,
		Toolbar:       lay.Toolbar,
		Sidebar:       lay.Sidebar,
		CommitBox:     lay.CommitBox,
		History:       lay.History,
		Detail:        lay.Detail,
		Status:        lay.Status,
		SplitSide:     splitSide,
		SplitDetail:   splitDetail,
		RepoName:      repoName(a.repo),
		Branch:        branchLabel(a.status),
		Buttons:       a.buildButtons(),
		SideItems:     buildSideItems(entries, lay, a.sideScroll),
		Rows:          a.buildRows(lay),
		DetailLines:   buildDetailLines(lines, lay, a.detailScroll, a.detailScrollX),
		Insights:      insights,
		Loading:       loading,
		Skeleton:      buildSkeleton(lay, loading),
		StatusText:    a.statusText(),
		StatusError:   a.statusErr != "",
		CommitFieldW:  fieldW,
		CommitBtnW:    commitBtnW,
		AmendBtnX:     amendBtnX,
		AmendBtnW:     amendBtnW,
		CommitSubject: a.commitSubj,
		CommitBody:    a.commitBody,
		SubjectHint:   fmt.Sprintf("Subject %d/%d", subjectLen, commitSubjectLimit),
		SubjectWarn:   subjectLen > commitSubjectLimit,
		Amend:         a.amend,
		Pickaxe:       a.pickaxeDraft,
		PickaxeOn:     a.pickaxe != "",
		TagName:       a.tagName,
	}
	v.ShowTag, v.TagTop, v.TagW = tagField(v.DetailLines, lay.Detail.W)
	if a.showStash || a.compareOn || a.showInsights || a.wtPath != "" {
		v.ShowTag = false
	}

	return v
}

// repoName is the folder name shown in the toolbar.
func repoName(repo *gitcli.Repo) string {
	if repo == nil || repo.Dir == "" {
		return "repository"
	}

	return filepath.Base(repo.Dir)
}

// buildButtons lays out the toolbar actions.
func (a *App) buildButtons() []Button {
	themeText := "Theme: Light"
	if a.dark {
		themeText = "Theme: Dark"
	}

	buttons := []Button{
		{ID: "btn-fetch", Action: act("fetch"), Text: "Fetch", Label: "Fetch remote branches"},
		{ID: "btn-refresh", Action: act("refresh"), Text: "Refresh", Label: "Refresh repository"},
		{ID: "btn-stash", Action: act("stash"), Text: "Stash", Label: "Show stashes", Active: a.showStash},
		{ID: "btn-compare", Action: act("compare"), Text: "Compare", Label: "Compare two branches", Active: a.compareOn},
		{ID: "btn-insights", Action: act("insights"), Text: "Insights", Label: "Toggle code and merge insights", Active: a.showInsights},
		{ID: "btn-theme", Action: act("theme"), Text: themeText, Label: "Toggle light and dark theme"},
	}

	if a.showInsights && a.scopeKey != "" {
		buttons = append(buttons, Button{ID: "btn-report", Action: act("report"), Text: "Report", Label: "Save the insights as a Markdown report"})
	}

	return buttons
}

// statusText builds the status bar line.
func (a *App) statusText() string {
	count := commitCount(len(a.commits))
	if !a.noMore && len(a.commits) >= logPageSize {
		count = fmt.Sprintf("%d+ commits", len(a.commits))
	}

	parts := []string{
		a.repo.Dir,
		branchLabel(a.status),
		count,
	}

	if a.loading {
		parts = append(parts, "loading")
	}

	if a.loadingMore {
		parts = append(parts, "loading more")
	}

	if a.lastCmd != "" {
		parts = append(parts, fmt.Sprintf("%s %d ms", a.lastCmd, a.lastMs))
	}

	if a.statusErr != "" {
		parts = append(parts, "error: "+a.statusErr)
	}

	if a.reportNote != "" {
		parts = append(parts, a.reportNote)
	}

	return joinStatus(parts...)
}

// sideGroups returns the three branch sidebar sections in display order.
func sideGroups() [branchGroupCount]sideGroup {
	return [branchGroupCount]sideGroup{
		{name: "Local", kind: gitcli.RefLocal},
		{name: "Remote", kind: gitcli.RefRemote},
		{name: "Tags", kind: gitcli.RefTag},
	}
}

// sideEntries flattens working tree changes and branches into group headers
// and rows.
func sideEntries(branches []gitcli.Branch, st gitcli.Status) []sideEntry {
	staged := st.Staged()
	unstaged := st.Unstaged()
	entries := make([]sideEntry, 0, len(branches)+len(staged)+len(unstaged)+branchGroupCount+changeGroupCount+sideHeaderCount)

	stagedHint := ""
	if len(staged) > 0 {
		stagedHint = "Unstage all"
	}

	entries = append(entries, sideEntry{
		ID:     "group-staged",
		Action: optionalAction("unstage-all", len(staged) > 0),
		Label:  "Unstage all staged changes",
		Hint:   stagedHint,
		Text:   fmt.Sprintf("Staged (%d)", len(staged)),
		Class:  "group",
	})

	if len(staged) > 0 {
		entries = append(entries, sideEntry{
			ID:     "unstage-all",
			Action: act("unstage-all"),
			Label:  "Unstage all staged changes",
			Text:   "Unstage all",
			Class:  "action",
		})
	}

	for i, f := range staged {
		letter := string(f.Index)
		entries = append(entries, sideEntry{
			ID:      fmt.Sprintf("staged-%d", i),
			Action:  act("change:staged:" + encodePath(f.Path)),
			Label:   fmt.Sprintf("Staged %s %s", letter, f.Path),
			Text:    f.Path,
			Class:   "file",
			File:    true,
			Status:  letter,
			StClass: strings.ToLower(letter),
		})
	}

	unstagedHint := ""
	if len(unstaged) > 0 {
		unstagedHint = "Stage all"
	}

	entries = append(entries, sideEntry{
		ID:     "group-unstaged",
		Action: optionalAction("stage-all", len(unstaged) > 0),
		Label:  "Stage all unstaged changes",
		Hint:   unstagedHint,
		Text:   fmt.Sprintf("Unstaged (%d)", len(unstaged)),
		Class:  "group",
	})

	if len(unstaged) > 0 {
		entries = append(entries, sideEntry{
			ID:     "discard-all",
			Action: act("discard-all"),
			Label:  "Discard all unstaged changes",
			Text:   "Discard all",
			Class:  "action",
		})
	}

	for i, f := range unstaged {
		letter := string(f.Work)
		if f.Untracked() {
			letter = "?"
		}

		entries = append(entries, sideEntry{
			ID:      fmt.Sprintf("unstaged-%d", i),
			Action:  act("change:unstaged:" + encodePath(f.Path)),
			Label:   fmt.Sprintf("Unstaged %s %s", letter, f.Path),
			Text:    f.Path,
			Class:   "file",
			File:    true,
			Status:  letter,
			StClass: strings.ToLower(letter),
		})
	}

	groups := sideGroups()
	for _, grp := range groups {
		count := 0
		for _, b := range branches {
			if b.Kind == grp.kind {
				count++
			}
		}

		entries = append(entries, sideEntry{
			Text:  fmt.Sprintf("%s (%d)", grp.name, count),
			Class: "group",
		})

		for _, b := range branches {
			if b.Kind != grp.kind {
				continue
			}

			text := b.Name
			class := ""
			if b.Current {
				text = "* " + text
				class = "current"
			}

			if b.Track != "" {
				text += " · " + b.Track
			}

			entries = append(entries, sideEntry{Text: text, Class: class})
		}
	}

	return entries
}

// optionalAction returns an action token when on is true.
func optionalAction(action string, on bool) template.URL {
	if !on {
		return ""
	}

	return act(action)
}

// buildSideItems windows the sidebar entries above the commit box. A row is
// omitted unless it fits entirely, so the last file is not cut in half. File
// paths are shortened from the left; other rows keep their text for a right ellipsis.
func buildSideItems(entries []sideEntry, lay paneLayout, offset int) []SideItem {
	listH := sidebarListH(lay)
	start, end := rowWindow(offset, listH, SideRowH, len(entries), RowOverscan)
	out := make([]SideItem, 0, end-start)
	nameCols := sideFileCols(lay.Sidebar.W)

	for i := start; i < end; i++ {
		top := i*SideRowH - offset
		if top < 0 || top+SideRowH > listH {
			continue
		}

		e := entries[i]
		text := e.Text
		label := e.Label
		if e.File {
			if label == "" {
				label = e.Text
			}

			text = ellipsizePath(text, nameCols)
		}

		out = append(out, SideItem{
			Top:     top,
			H:       SideRowH,
			ID:      e.ID,
			Action:  e.Action,
			Label:   label,
			Hint:    e.Hint,
			Class:   e.Class,
			Text:    text,
			File:    e.File,
			Status:  e.Status,
			StClass: e.StClass,
		})
	}

	return out
}

// commitLabel is the accessible name of one history row, including every ref.
func commitLabel(c gitcli.Commit) string {
	label := fmt.Sprintf(
		"Commit %s %s by %s, +%d added, -%d removed",
		c.Short(),
		c.Subject,
		c.Author,
		c.Added,
		c.Removed,
	)
	if len(c.Refs) == 0 {
		return label
	}

	names := make([]string, 0, len(c.Refs))
	for _, ref := range c.Refs {
		if ref.Name == "" {
			continue
		}

		names = append(names, ref.Name)
	}

	if len(names) == 0 {
		return label
	}

	return label + ", " + strings.Join(names, ", ")
}

// buildSkeleton returns placeholder rows for the first load, sized to fill
// the history pane when loading is true.
func buildSkeleton(lay paneLayout, loading bool) []SkeletonRow {
	if !loading {
		return nil
	}

	n := lay.History.H / CommitRowH
	if n > SkeletonMaxRows {
		n = SkeletonMaxRows
	}

	// One bar per row, sized as a percentage of the pane so the placeholder
	// scales with the window at any resolution.
	pcts := [4]int{62, 74, 55, 68}
	out := make([]SkeletonRow, 0, n)
	for i := range n {
		out = append(out, SkeletonRow{
			Top:     i * CommitRowH,
			H:       CommitRowH,
			Pct:     pcts[i%len(pcts)],
			DelayMs: (i % skeletonDelayRows) * skeletonDelayStepMs,
		})
	}

	return out
}

// layoutGraph runs the lane layout on the loaded commits.
func layoutGraph(commits []gitcli.Commit) []graph.Row {
	in := make([]graph.Commit, len(commits))
	for i, c := range commits {
		in[i] = graph.Commit{Hash: c.Hash, Parents: c.Parents}
	}

	return graph.Layout(in)
}

// buildRows windows the commit list for the history pane.
func (a *App) buildRows(lay paneLayout) []RowView {
	total := len(a.commits)
	start, end := rowWindow(a.listScroll, lay.History.H, CommitRowH, total, RowOverscan)
	if start >= end {
		return nil
	}

	compact := lay.History.W < CompactHistoryW
	maxLanes := minGraphLanes
	if len(a.graphRows) > 0 {
		maxLanes = graph.MaxWidth(a.graphRows)
		if maxLanes < minGraphLanes {
			maxLanes = minGraphLanes
		}

		if maxLanes > MaxGraphLanes {
			maxLanes = MaxGraphLanes
		}
	}

	if compact && maxLanes > CompactGraphLanes {
		maxLanes = CompactGraphLanes
	}

	graphW := maxLanes * LanePitch
	dotY := CommitRowH / rowCenterDiv
	now := a.now()
	out := make([]RowView, 0, end-start)

	for i := start; i < end; i++ {
		top := i*CommitRowH - a.listScroll
		if top+CommitRowH <= 0 || top >= lay.History.H {
			continue
		}

		c := a.commits[i]
		var g graph.Row
		if i < len(a.graphRows) {
			g = a.graphRows[i]
		}

		lane := g.Lane
		if lane < 0 {
			lane = 0
		}

		if lane >= maxLanes {
			lane = maxLanes - 1
		}

		dotX := laneCenter(lane)
		class := ""
		if i == a.selIdx {
			class = "sel"
		}

		if i%rowStripe == 1 {
			if class != "" {
				class += " "
			}

			class += "alt"
		}

		if top < 0 || top+CommitRowH > lay.History.H {
			if class != "" {
				class += " "
			}

			class += "partial"
		}

		segs := graphSegs(g.Segs, dotX, dotY, maxLanes)
		clipTop := max(0, -top)
		clipBottom := min(CommitRowH, lay.History.H-top)
		out = append(out, RowView{
			Hash:      c.Hash,
			Class:     class,
			Action:    act("commit:" + c.Hash),
			Label:     commitLabel(c),
			Top:       top,
			H:         CommitRowH,
			GraphW:    graphW,
			DotX:      dotX,
			DotY:      dotY,
			DotLeft:   dotX - rowDotRadius,
			DotTop:    dotY - rowDotRadius,
			RingLeft:  dotX - rowMergeOuter,
			RingTop:   dotY - rowMergeOuter,
			InnerLeft: dotX - rowMergeInner,
			InnerTop:  dotY - rowMergeInner,
			Color:     paletteIndex(g.Color),
			Merge:     g.Merge,
			DotShown:  top+dotY >= 0 && top+dotY < lay.History.H,
			Compact:   compact,
			Segs:      segs,
			Lines:     graphLines(segs, clipTop, clipBottom),
			Badges:    refBadges(c.Refs),
			Subject:   c.Subject,
			Author:    c.Author,
			Short:     c.Short(),
			Added:     c.Added,
			Removed:   c.Removed,
			When:      relativeTime(c.When, now),
		})
	}

	return out
}

// graphSegs converts graph segments to row-local line coordinates.
func graphSegs(segs []graph.Seg, dotX, dotY, maxLanes int) []GraphSeg {
	out := make([]GraphSeg, 0, len(segs))

	for _, s := range segs {
		x1, y1, ok := graphPoint(s.Top, dotX, dotY, 0, maxLanes)
		if !ok {
			continue
		}

		x2, y2, ok := graphPoint(s.Bottom, dotX, dotY, CommitRowH, maxLanes)
		if !ok {
			continue
		}

		out = append(out, GraphSeg{
			X1:    x1,
			Y1:    y1,
			X2:    x2,
			Y2:    y2,
			Color: paletteIndex(s.Color),
		})
	}

	return out
}

// graphPoint converts one segment endpoint to a row-local point.
func graphPoint(lane, dotX, dotY, y, maxLanes int) (int, int, bool) {
	if lane == graph.None {
		return dotX, dotY, true
	}

	if lane < 0 || lane >= maxLanes {
		return 0, 0, false
	}

	return laneCenter(lane), y, true
}

// paletteIndex maps a stable lane color to the eight palette variables.
func paletteIndex(c int) int {
	c %= paletteSize
	if c < 0 {
		c += paletteSize
	}

	return c
}

// refBadges turns commit refs into visible badges.
func refBadges(refs []gitcli.Ref) []BadgeView {
	out := make([]BadgeView, 0, len(refs))

	for _, ref := range refs {
		class := "badge"

		switch ref.Kind {
		case gitcli.RefRemote:
			class += " remote"
		case gitcli.RefTag:
			class += " tag"
		}

		if ref.Head {
			class += " head"
		}

		out = append(out, BadgeView{Class: class, Text: ref.Name})
	}

	return out
}
