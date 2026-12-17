package ui

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/chinmay-sawant/ownframe-examples/git-client/gitcli"
	"github.com/chinmay-sawant/ownframe-examples/git-client/graph"
)

const (
	sideGroupCount = 3
	minGraphLanes  = 1
)

// sideGroup is one sidebar section.
type sideGroup struct {
	name string
	kind gitcli.RefKind
}

// sideEntry is one flattened sidebar row before windowing.
type sideEntry struct {
	Text  string
	Class string
}

// detailEntry is one detail pane line before windowing.
type detailEntry struct {
	Text  string
	Class string
}

// buildView fills a View from the app state and the current frame size.
func (a *App) buildView() View {
	w, h := a.page.Size()
	a.viewW, a.viewH = w, h
	lay := layoutFor(w, h)
	entries := sideEntries(a.branches)
	lines := a.detailLines()

	a.listScroll = clampScroll(a.listScroll, len(a.commits)*CommitRowH, lay.History.H)
	a.sideScroll = clampScroll(a.sideScroll, len(entries)*SideRowH, lay.Sidebar.H)
	a.detailScroll = clampScroll(a.detailScroll, len(lines)*DetailRowH, lay.Detail.H)

	v := View{
		Dark:        a.dark,
		Width:       w,
		Height:      h,
		Toolbar:     lay.Toolbar,
		Sidebar:     lay.Sidebar,
		History:     lay.History,
		Detail:      lay.Detail,
		Status:      lay.Status,
		RepoName:    repoName(a.repo),
		Branch:      branchLabel(a.status),
		Buttons:     a.buildButtons(),
		SideItems:   buildSideItems(entries, lay, a.sideScroll),
		Rows:        a.buildRows(lay),
		DetailLines: buildDetailLines(lines, lay, a.detailScroll),
		StatusText:  a.statusText(),
		StatusError: a.statusErr != "",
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

	return []Button{
		{ID: "btn-fetch", Action: act("fetch"), Text: "Fetch", Label: "Fetch remote branches"},
		{ID: "btn-refresh", Action: act("refresh"), Text: "Refresh", Label: "Refresh repository"},
		{ID: "btn-theme", Action: act("theme"), Text: themeText, Label: "Toggle light and dark theme"},
	}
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

	if a.loadingMore {
		parts = append(parts, "loading more")
	}

	if a.lastCmd != "" {
		parts = append(parts, fmt.Sprintf("%s %d ms", a.lastCmd, a.lastMs))
	}

	if a.statusErr != "" {
		parts = append(parts, "error: "+a.statusErr)
	}

	return joinStatus(parts...)
}

// sideGroups returns the three sidebar sections in display order.
func sideGroups() [sideGroupCount]sideGroup {
	return [sideGroupCount]sideGroup{
		{name: "Local", kind: gitcli.RefLocal},
		{name: "Remote", kind: gitcli.RefRemote},
		{name: "Tags", kind: gitcli.RefTag},
	}
}

// sideEntries flattens branches into group headers and branch rows.
func sideEntries(branches []gitcli.Branch) []sideEntry {
	groups := sideGroups()
	entries := make([]sideEntry, 0, len(branches)+len(groups))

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

// buildSideItems windows the sidebar entries for the sidebar pane.
func buildSideItems(entries []sideEntry, lay paneLayout, offset int) []SideItem {
	start, end := rowWindow(offset, lay.Sidebar.H, SideRowH, len(entries), RowOverscan)
	out := make([]SideItem, 0, end-start)

	for i := start; i < end; i++ {
		out = append(out, SideItem{
			Top:   i*SideRowH - offset,
			H:     SideRowH,
			Class: entries[i].Class,
			Text:  entries[i].Text,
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

	graphW := maxLanes * LanePitch
	dotY := CommitRowH / rowCenterDiv
	now := a.now()
	out := make([]RowView, 0, end-start)

	for i := start; i < end; i++ {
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

		out = append(out, RowView{
			Hash:    c.Hash,
			Class:   class,
			Action:  act("commit:" + c.Hash),
			Top:     i*CommitRowH - a.listScroll,
			H:       CommitRowH,
			GraphW:  graphW,
			DotX:    dotX,
			DotY:    dotY,
			Color:   paletteIndex(g.Color),
			Merge:   g.Merge,
			Segs:    graphSegs(g.Segs, dotX, dotY, maxLanes),
			Badges:  refBadges(c.Refs),
			Subject: c.Subject,
			Author:  c.Author,
			Short:   c.Short(),
			When:    relativeTime(c.When, now),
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

// detailLines returns the full detail pane text for the selected commit.
func (a *App) detailLines() []detailEntry {
	if len(a.commits) == 0 {
		return []detailEntry{{Text: "No commits yet", Class: "muted"}}
	}

	idx := a.selIdx
	if idx < 0 || idx >= len(a.commits) {
		idx = 0
	}

	c := a.commits[idx]
	if a.detail != nil && a.detailHash == c.Hash {
		d := a.detail
		entries := []detailEntry{
			{Text: d.Subject, Class: "title"},
			{Text: "author: " + d.Author + " <" + d.Email + ">", Class: "muted"},
			{Text: "committer: " + d.Committer, Class: "muted"},
			{Text: "date: " + formatDate(d.Committed), Class: "muted"},
			{Text: "hash: " + d.Hash, Class: "mono"},
			{Text: " ", Class: ""},
		}

		lines := strings.Split(d.Message, "\n")
		if len(lines) > 0 && lines[0] == d.Subject {
			lines = lines[1:]
		}

		for _, line := range lines {
			if line == "" {
				line = " "
			}

			entries = append(entries, detailEntry{Text: line})
		}

		return entries
	}

	return []detailEntry{
		{Text: c.Subject, Class: "title"},
		{Text: "author: " + c.Author, Class: "muted"},
		{Text: "date: " + formatDate(c.When), Class: "muted"},
		{Text: "hash: " + c.Hash, Class: "mono"},
		{Text: " ", Class: ""},
		{Text: "Press Enter to open commit", Class: "muted"},
	}
}

// buildDetailLines windows the detail pane lines.
func buildDetailLines(entries []detailEntry, lay paneLayout, offset int) []DetailLine {
	start, end := rowWindow(offset, lay.Detail.H, DetailRowH, len(entries), RowOverscan)
	out := make([]DetailLine, 0, end-start)

	for i := start; i < end; i++ {
		out = append(out, DetailLine{
			Top:   i*DetailRowH - offset,
			H:     DetailRowH,
			Class: entries[i].Class,
			Text:  entries[i].Text,
		})
	}

	return out
}
