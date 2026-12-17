package ui

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/chinmay-sawant/ownframe-examples/git-client/gitcli"
)

const (
	heatWeeks        = 53
	heatGap          = 1
	heatMinCell      = 3
	heatMaxCell      = 12
	heatLevelOne     = 1
	heatLevelTwo     = 2
	heatLevelThree   = 3
	heatLevelFour    = 4
	heatTwoMax       = 3
	heatThreeMax     = 6
	heatPad          = 12
	heatPadSides     = 2
	heatTitleY       = 10
	heatGridY        = 30
	heatGapY         = 18
	insightLabelMin  = 70
	insightLabelMax  = 96
	insightNarrowW   = 220
	insightLabelGap  = 8
	insightCountW    = 36
	insightRowH      = 22
	insightBarH      = 12
	insightBarTop    = 2
	insightBarMin    = 20
	insightFooterGap = 6
	insightBars      = 8
	insightStartY    = 20
	insightFactStep  = 16
	insightHeaderGap = 12
	insightFactLines = 8

	scopeKindBranch = "branch"
	scopeKindPR     = "pr"
	scopeKindMerge  = "merge"
	loadingInsights = "Loading insights..."
	unknownAuthor   = "unknown"
	scopeHead       = "HEAD"
)

// HeatCell is one heatmap square in detail-pane pixels.
type HeatCell struct {
	X     int
	Y     int
	W     int
	H     int
	Level int
}

// InsightBar is one contributor row in detail-pane pixels.
type InsightBar struct {
	Name   string
	NameX  int
	NameY  int
	NameW  int
	BarX   int
	BarY   int
	BarW   int
	BarH   int
	CountX int
	CountY int
	CountW int
	Count  int
}

// InsightFact is one absolute text row in the insights pane.
type InsightFact struct {
	Text string
	Y    int
}

// InsightsView is the activity heatmap and contributors chart.
type InsightsView struct {
	Title         string
	TitleY        int
	Subtitle      string
	SubtitleY     int
	Facts         []InsightFact
	HeatTitleY    int
	HeatX         int
	HeatY         int
	HeatW         int
	HeatH         int
	Cells         []HeatCell
	ContribTitleY int
	Bars          []InsightBar
	FooterY       int
	Footer        string
}

// scopeQuery is the comparison the open insights pane is asking for.
type scopeQuery struct {
	kind     string
	base     string
	head     string
	upstream string
	merge    bool
	title    string
	source   string
	subject  string
	prNumber int
}

func (q scopeQuery) key() string {
	return q.kind + "|" + q.base + "|" + q.head
}

// buildInsights lays out the activity heatmap and contributors bar chart.
// With a loaded scope the rows describe that range; otherwise they describe
// the commits already on screen.
func (a *App) buildInsights(lay paneLayout) *InsightsView {
	cell := heatCellSize(lay.Detail.W)
	scoped := a.scopeKey != ""
	q := scopeQuery{}
	if scoped || a.scopeLoading {
		q = a.scopeQuery()
	}

	title, subtitle, lines := "", "", []string{}
	if scoped {
		title = q.title
		subtitle = a.scopeSubtitle(q)
		lines = a.scopeFactLines(q)
		if a.scopeLoading {
			lines = append([]string{loadingInsights}, lines...)
		}
	}

	titleY, subY, heatTitle, facts := placeInsightHeader(title, subtitle, lines)
	commits := a.commits
	if scoped {
		commits = a.scope.Heat
	}

	v := &InsightsView{
		Title:      title,
		TitleY:     titleY,
		Subtitle:   subtitle,
		SubtitleY:  subY,
		Facts:      facts,
		HeatTitleY: heatTitle,
		HeatX:      heatPad,
		HeatY:      heatTitle + heatGridY - heatTitleY,
		HeatW:      heatWeeks*cell + (heatWeeks-1)*heatGap,
		HeatH:      daysPerWeek*cell + (daysPerWeek-1)*heatGap,
	}
	v.Cells = a.heatCells(commits, cell)
	v.ContribTitleY = v.HeatY + v.HeatH + heatGapY
	if scoped {
		v.Bars = layoutAuthorBars(authorsFromScope(a.scope.Authors), lay.Detail.W, v.ContribTitleY+insightStartY)
	} else {
		v.Bars = buildContributorBars(commits, lay.Detail.W, v.ContribTitleY+insightStartY)
	}

	if len(v.Bars) == 0 {
		v.FooterY = v.ContribTitleY + insightStartY + insightRowH
	} else {
		v.FooterY = v.Bars[len(v.Bars)-1].NameY + insightRowH + insightFooterGap
	}

	if scoped {
		v.Footer = a.scopeFooter(q, subtitle)

		return v
	}

	v.Footer = fmt.Sprintf("Based on %d loaded commits", len(a.commits))
	if a.scopeLoading {
		a.pinLoading(v, q)
	}

	return v
}

func heatCellSize(detailW int) int {
	availW := detailW - heatPadSides*heatPad
	cell := (availW - (heatWeeks-1)*heatGap) / heatWeeks
	if cell < heatMinCell {
		cell = heatMinCell
	}

	if cell > heatMaxCell {
		cell = heatMaxCell
	}

	return cell
}

func placeInsightHeader(title, subtitle string, lines []string) (int, int, int, []InsightFact) {
	y := heatTitleY
	titleY := y
	if title != "" {
		y += insightFactStep
	}

	subY := y
	if subtitle != "" {
		y += insightFactStep
	}

	facts := make([]InsightFact, 0, len(lines))
	for _, line := range lines {
		facts = append(facts, InsightFact{Text: line, Y: y})
		y += insightFactStep
	}

	if y != heatTitleY {
		y += insightHeaderGap
	}

	return titleY, subY, y, facts
}

// pinLoading keeps the fallback heatmap put and names the request under it.
func (a *App) pinLoading(v *InsightsView, q scopeQuery) {
	v.Title = q.title
	v.TitleY = v.FooterY + insightFactStep
	v.Subtitle = a.scopeSubtitle(q)
	y := v.TitleY + insightFactStep
	if v.Subtitle != "" {
		v.SubtitleY = y
		y += insightFactStep
	}

	v.Facts = append(v.Facts, InsightFact{Text: loadingInsights, Y: y})
}

// requestScope queues a scope read unless the cache key is already loaded.
// force reloads even when the key matches, which a HEAD refresh needs.
func (a *App) requestScope(force bool) {
	if !a.showInsights {
		return
	}

	q := a.scopeQuery()
	if !force && q.key() == a.scopeKey {
		return
	}

	if q.merge && q.base == "" {
		a.scopeLoading = false
		a.scopeKey = ""
		a.scope = gitcli.ScopeStats{}

		return
	}

	base := ""
	if q.merge {
		base = q.base
	}

	a.scopeGen++
	a.scopeLoading = true
	if !a.work.post(job{
		kind:     jobScope,
		gen:      a.scopeGen,
		rev:      q.head,
		base:     base,
		merge:    q.merge,
		upstream: q.upstream,
	}) {
		a.scopeLoading = false
	}
}

func (a *App) scopeQuery() scopeQuery {
	if c, ok := a.focusedCommit(); ok && mergeLike(c) {
		return mergeScopeQuery(c)
	}

	return scopeQuery{
		kind:     scopeKindBranch,
		base:     a.status.Upstream,
		head:     scopeHead,
		upstream: a.status.Upstream,
		title:    "Branch insights",
	}
}

func mergeLike(c gitcli.Commit) bool {
	if len(c.Parents) > 1 {
		return true
	}

	_, _, ok := gitcli.ParsePRSubject(c.Subject)

	return ok
}

func mergeScopeQuery(c gitcli.Commit) scopeQuery {
	base := ""
	if len(c.Parents) > 0 {
		base = c.Parents[0]
	}

	q := scopeQuery{
		kind:    scopeKindMerge,
		base:    base,
		head:    c.Hash,
		merge:   true,
		title:   "Merge insights",
		subject: c.Subject,
	}
	number, source, ok := gitcli.ParsePRSubject(c.Subject)
	if !ok {
		return q
	}

	q.kind = scopeKindPR
	q.title = fmt.Sprintf("PR #%d", number)
	q.prNumber = number
	q.source = source

	return q
}

func (a *App) scopeSubtitle(q scopeQuery) string {
	if q.kind == scopeKindBranch {
		branch := branchLabel(a.status)
		base := a.scope.Base
		if base == "" {
			base = a.status.Upstream
		}

		if base == "" {
			return branch
		}

		return branch + " vs " + base
	}

	if q.source != "" {
		return "from " + q.source
	}

	if q.kind == scopeKindMerge {
		return q.subject
	}

	return ""
}

func (a *App) scopeFactLines(q scopeQuery) []string {
	lines := make([]string, 0, insightFactLines)
	if q.kind == scopeKindBranch {
		if c, ok := a.focusedCommit(); ok {
			lines = append(lines, "This commit")
			if c.Subject != "" {
				lines = append(lines, c.Subject)
			}

			who := c.Author
			if who == "" {
				who = unknownAuthor
			}

			lines = append(lines, fmt.Sprintf("%s · %s · +%d -%d", c.Short(), who, c.Added, c.Removed))
		}
	}

	s := a.scope
	lines = append(lines, fmt.Sprintf("Ahead %d · behind %d", s.Ahead, s.Behind))
	lines = append(lines, fmt.Sprintf("%d commits · %d files changed · +%d -%d",
		s.Count, s.Files, s.Insertions, s.Deletions))
	if s.Pace != "" {
		lines = append(lines, s.Pace)
	}

	if s.Largest != "" {
		lines = append(lines, fmt.Sprintf("Largest: %s (+%d -%d)", s.Largest, s.LargestAdd, s.LargestDel))
	}

	lines = append(lines, countNoun(s.Merges, "merge", "merges"))
	if ext := extLine(s.Extensions); ext != "" {
		lines = append(lines, ext)
	}

	return lines
}

func (a *App) scopeFooter(q scopeQuery, subtitle string) string {
	switch q.kind {
	case scopeKindPR:
		authors := countNoun(a.scope.AuthorCount, "author", "authors")

		return fmt.Sprintf("PR #%d · %d commits · %s", q.prNumber, a.scope.Count, authors)
	case scopeKindMerge:
		return fmt.Sprintf("Merge · %d commits · %s", a.scope.Count, countNoun(a.scope.AuthorCount, "author", "authors"))
	default:
		label := subtitle
		if label == "" {
			label = "Branch"
		}

		return fmt.Sprintf("%s · %d commits", label, a.scope.Count)
	}
}

func countNoun(n int, one, many string) string {
	word := many
	if n == 1 {
		word = one
	}

	return fmt.Sprintf("%d %s", n, word)
}

func extLine(exts []gitcli.ScopeExt) string {
	if len(exts) == 0 {
		return ""
	}

	parts := make([]string, 0, len(exts))
	for _, ext := range exts {
		parts = append(parts, fmt.Sprintf("%s %d", ext.Ext, ext.Lines))
	}

	return "Extensions " + strings.Join(parts, " · ")
}

// focusedCommit is the selected row, or the open detail when it is that commit.
// Show does not fill line counts, so a matching detail keeps the log's counts.
func (a *App) focusedCommit() (gitcli.Commit, bool) {
	if a.selIdx < 0 || a.selIdx >= len(a.commits) {
		if a.detail != nil && a.detail.Hash != "" {
			return a.detail.Commit, true
		}

		return gitcli.Commit{}, false
	}

	c := a.commits[a.selIdx]
	if a.detail == nil || a.detail.Hash != c.Hash {
		return c, true
	}

	added, removed := c.Added, c.Removed
	c = a.detail.Commit
	if c.Added == 0 && c.Removed == 0 {
		c.Added = added
		c.Removed = removed
	}

	return c, true
}

func (a *App) heatCells(commits []gitcli.Commit, cell int) []HeatCell {
	endDate := time.Date(a.now().Year(), a.now().Month(), a.now().Day(), 0, 0, 0, 0, time.UTC)
	for endDate.Weekday() != time.Saturday {
		endDate = endDate.AddDate(0, 0, 1)
	}

	startDate := endDate.AddDate(0, 0, -(heatWeeks*daysPerWeek - 1))
	dayCounts := make([]int, heatWeeks*daysPerWeek)
	for _, c := range commits {
		day := time.Date(c.When.Year(), c.When.Month(), c.When.Day(), 0, 0, 0, 0, time.UTC)
		idx := int(day.Sub(startDate) / (time.Duration(hoursPerDay) * time.Hour))
		if idx >= 0 && idx < len(dayCounts) {
			dayCounts[idx]++
		}
	}

	cells := make([]HeatCell, 0, len(dayCounts))
	for i, n := range dayCounts {
		col := i / daysPerWeek
		row := i % daysPerWeek
		cells = append(cells, HeatCell{
			X:     col * (cell + heatGap),
			Y:     row * (cell + heatGap),
			W:     cell,
			H:     cell,
			Level: heatLevel(n),
		})
	}

	return cells
}

// heatLevel maps a day's commit count to one of the five theme steps.
func heatLevel(n int) int {
	switch {
	case n <= 0:
		return 0
	case n == heatLevelOne:
		return heatLevelOne
	case n <= heatTwoMax:
		return heatLevelTwo
	case n <= heatThreeMax:
		return heatLevelThree
	default:
		return heatLevelFour
	}
}

// buildContributorBars counts authors in the loaded history and lays out the
// top rows.
func buildContributorBars(commits []gitcli.Commit, detailW, startY int) []InsightBar {
	return layoutAuthorBars(topAuthors(commits, insightBars), detailW, startY)
}

func topAuthors(commits []gitcli.Commit, limit int) []authorCount {
	counts := map[string]int{}
	for _, c := range commits {
		name := c.Author
		if name == "" {
			name = unknownAuthor
		}

		counts[name]++
	}

	authors := make([]authorCount, 0, len(counts))
	for name, count := range counts {
		authors = append(authors, authorCount{name: name, count: count})
	}

	sort.Slice(authors, func(i, j int) bool {
		if authors[i].count != authors[j].count {
			return authors[i].count > authors[j].count
		}

		return authors[i].name < authors[j].name
	})

	if len(authors) > limit {
		authors = authors[:limit]
	}

	return authors
}

func authorsFromScope(list []gitcli.ScopeAuthor) []authorCount {
	authors := make([]authorCount, 0, len(list))
	for _, author := range list {
		authors = append(authors, authorCount{name: author.Name, count: author.Count})
	}

	return authors
}

type authorCount struct {
	name  string
	count int
}

func layoutAuthorBars(authors []authorCount, detailW, startY int) []InsightBar {
	if len(authors) == 0 {
		return nil
	}

	availW := detailW - heatPadSides*heatPad
	labelW := insightLabelMax
	if availW < insightNarrowW {
		labelW = insightLabelMin
	}

	barX := heatPad + labelW + insightLabelGap
	countX := detailW - heatPad - insightCountW
	barMaxW := countX - insightLabelGap - barX
	if barMaxW < insightBarMin {
		barMaxW = insightBarMin
	}

	maxCount := authors[0].count
	bars := make([]InsightBar, 0, len(authors))
	for i, author := range authors {
		y := startY + i*insightRowH
		width := 1
		if maxCount > 0 {
			width = author.count * barMaxW / maxCount
		}

		if width < 1 {
			width = 1
		}

		bars = append(bars, InsightBar{
			Name:   author.name,
			NameX:  heatPad,
			NameY:  y,
			NameW:  labelW,
			BarX:   barX,
			BarY:   y + insightBarTop,
			BarW:   width,
			BarH:   insightBarH,
			CountX: countX,
			CountY: y,
			CountW: insightCountW,
			Count:  author.count,
		})
	}

	return bars
}
