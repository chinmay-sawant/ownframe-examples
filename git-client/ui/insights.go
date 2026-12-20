package ui

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/chinmay-sawant/ownframe-examples/git-client/gitcli"
)

const (
	heatPad          = 12
	heatPadSides     = 2
	heatTitleY       = 10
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
	insightStartY    = 20
	insightFactStep  = 16
	insightHeaderGap = 12
	insightClip      = 42
	insightPathClip  = 36
	hotShareMin      = 40
	rewriteBand      = 4
	scopeFactCap     = 12

	scopeKindBranch = "branch"
	scopeKindPR     = "pr"
	scopeKindMerge  = "merge"
	scopeHead       = "HEAD"
)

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

// InsightsView is the code and merge story for the open insights pane.
type InsightsView struct {
	Title     string
	TitleY    int
	Subtitle  string
	SubtitleY int
	Facts     []InsightFact
	Section   string
	SectionY  int
	Bars      []InsightBar
	FooterY   int
	Footer    string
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

// buildInsights lays out code insights for the open comparison.
// A comparison that has not arrived yet leaves the pane empty. The history
// skeleton stays on the commit list; it does not belong in this pane.
func (a *App) buildInsights(lay paneLayout) *InsightsView {
	if a.scopeLoading && a.scopeKey == "" {
		return &InsightsView{}
	}

	if a.scopeKey == "" {
		return &InsightsView{
			Title:  "Insights",
			TitleY: heatTitleY,
			Facts:  []InsightFact{{Text: "No comparison for this commit yet", Y: heatTitleY + insightFactStep}},
		}
	}

	q := a.scopeQuery()
	title := q.title
	if a.scope.Recent && q.kind == scopeKindBranch {
		title = "Recent work"
	}

	subtitle := a.scopeSubtitle(q)
	lines := a.scopeFactLines(q, lay.Detail.W)
	titleY, subY, nextY, facts := placeInsightHeader(title, subtitle, lines)
	section, counts := insightBars(a.scope)
	sectionY := nextY
	barY := nextY
	if section != "" {
		barY = nextY + insightStartY
	}

	v := &InsightsView{
		Title:     title,
		TitleY:    titleY,
		Subtitle:  subtitle,
		SubtitleY: subY,
		Facts:     facts,
		Section:   section,
		SectionY:  sectionY,
		Bars:      layoutAuthorBars(counts, lay.Detail.W, barY),
		Footer:    a.scopeFooter(q, subtitle),
	}
	if len(v.Bars) == 0 {
		v.FooterY = barY + insightRowH
	} else {
		v.FooterY = v.Bars[len(v.Bars)-1].NameY + insightRowH + insightFooterGap
	}

	return v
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

	// Leave the base empty so Scope compares against the default branch
	// (origin/HEAD, then main, then master). The tracking branch is often
	// the same commit, which made every insight read as zero.
	return scopeQuery{
		kind:  scopeKindBranch,
		head:  scopeHead,
		title: "Branch insights",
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
		if a.scope.Recent {
			return branch + " · latest commits"
		}

		base := a.scope.Base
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

func (a *App) scopeFactLines(q scopeQuery, paneW int) []string {
	s := a.scope
	lines := make([]string, 0, scopeFactCap)
	lines = append(lines, a.diffInsightLines(paneW)...)
	if q.kind == scopeKindBranch {
		if c, ok := a.focusedCommit(); ok && !mergeLike(c) {
			lines = append(lines, fmt.Sprintf("Selected · %s · +%d −%d", clip(c.Subject, insightClip), c.Added, c.Removed))
		}
	}

	switch {
	case s.Recent:
		lines = append(lines, "Latest "+countNoun(s.Count, "commit", "commits")+" on this branch")
	case s.Count > 0 || s.Files > 0:
		lines = append(lines, countNoun(s.Ahead, "commit", "commits")+" ahead · "+countNoun(s.Behind, "commit", "commits")+" behind")
	}

	if s.Files == 0 {
		lines = append(lines, "No file changes in this range")
	} else {
		lines = append(lines, fmt.Sprintf("%d files · +%d −%d", s.Files, s.Insertions, s.Deletions))
		if shape := changeShape(s); shape != "" {
			lines = append(lines, shape)
		}
	}

	if line := hotDirLine(s); line != "" {
		lines = append(lines, line)
	}

	if line := testFact(s); line != "" {
		lines = append(lines, line)
	}

	if ext := extLine(s.Extensions); ext != "" {
		lines = append(lines, ext)
	}

	if len(s.HotFiles) > 0 && s.Files > 0 {
		f := s.HotFiles[0]
		lines = append(lines, fmt.Sprintf("Busiest file · %s · +%d −%d", clip(f.Path, insightPathClip), f.Added, f.Removed))
	}

	lines = append(lines, trendLines(s)...)

	if len(s.Sides) > 0 {
		lines = append(lines, mergeStory(s))
		for _, side := range s.Sides {
			lines = append(lines, fmt.Sprintf("%s · %s · %d files · +%d −%d",
				side.Name, countNoun(side.Commits, "commit", "commits"), side.Files, side.Added, side.Removed))
		}

		if len(s.Shared) > 0 {
			lines = append(lines, "Shared files · "+strings.Join(s.Shared, ", "))
		}
	}

	return lines
}

// diffInsightLines describes the file diff currently open under insights.
func (a *App) diffInsightLines(paneW int) []string {
	f := a.activeDiff()
	if f == nil {
		return nil
	}

	lines := []string{"Open diff · " + clip(f.Path(), insightClip)}
	if f.Binary {
		return append(lines, "Binary file, so there are no lines to read")
	}

	lines = append(lines, fmt.Sprintf("%s · +%d −%d", countNoun(len(f.Hunks), "hunk", "hunks"), f.Added, f.Removed))
	if sig := addedSignature(f); sig != "" {
		lines = append(lines, "Introduces "+clip(sig, insightClip))
	} else if longest, sample := longestAdded(f); longest > 0 {
		if longest > diffWrapCols(paneW) {
			lines = append(lines, fmt.Sprintf("Longest added line is %d characters and wraps here", longest))
		} else {
			lines = append(lines, fmt.Sprintf("Longest added line is %d characters", longest))
		}

		if sample != "" {
			lines = append(lines, "“"+clip(sample, insightClip)+"”")
		}
	}

	switch {
	case f.Removed == 0 && f.Added > 0:
		lines = append(lines, "New lines only, nothing deleted")
	case f.Added > 0 && f.Removed > 0 && f.Added <= f.Removed*2 && f.Removed <= f.Added*2:
		lines = append(lines, "Edits sit inside existing lines")
	}

	return lines
}

func addedSignature(f *gitcli.FileDiff) string {
	for _, h := range f.Hunks {
		for _, line := range h.Lines {
			if line.Kind != '+' {
				continue
			}

			text := strings.TrimSpace(line.Text)
			switch {
			case strings.HasPrefix(text, "func "),
				strings.HasPrefix(text, "def "),
				strings.HasPrefix(text, "function "),
				strings.HasPrefix(text, "class "):
				return text
			}
		}
	}

	return ""
}

func longestAdded(f *gitcli.FileDiff) (int, string) {
	longest := 0
	sample := ""
	for _, h := range f.Hunks {
		for _, line := range h.Lines {
			if line.Kind != '+' {
				continue
			}

			n := utf8.RuneCountInString(line.Text)
			if n > longest {
				longest = n
				sample = strings.TrimSpace(line.Text)
			}
		}
	}

	return longest, sample
}

func changeShape(s gitcli.ScopeStats) string {
	add, del := s.Insertions, s.Deletions
	switch {
	case add == 0 && del == 0:
		return "Touched files without line changes"
	case del == 0:
		return "Entirely new lines"
	case add == 0:
		return "Mostly deletions"
	case del*rewriteBand <= add:
		return "Mostly new code"
	case add*rewriteBand <= del:
		return "Mostly deletions"
	default:
		return "A rewrite of existing lines"
	}
}

func hotDirLine(s gitcli.ScopeStats) string {
	if s.HotDir == "" || s.HotShare < hotShareMin {
		return ""
	}

	if s.HotShare >= hotDirFull(s) {
		return "All of this change sits in " + s.HotDir
	}

	return fmt.Sprintf("%d%% of the lines are in %s", s.HotShare, s.HotDir)
}

func hotDirFull(s gitcli.ScopeStats) int {
	if len(s.Dirs) <= 1 {
		return hotShareMin
	}

	return percentBase
}

func testFact(s gitcli.ScopeStats) string {
	if s.TestFiles == 0 && s.CodeFiles == 0 {
		return ""
	}

	if s.TestFiles == 0 {
		return "No tests among " + countNoun(s.CodeFiles, "code file", "code files")
	}

	return countNoun(s.TestFiles, "test file", "test files") + " alongside " + countNoun(s.CodeFiles, "code file", "code files")
}

func mergeStory(s gitcli.ScopeStats) string {
	if len(s.Sides) == 0 {
		return ""
	}

	target := s.Target
	if target == "" {
		target = "the first parent"
	}

	if len(s.Sides) == 1 {
		return s.Sides[0].Name + " lands on " + target
	}

	names := make([]string, 0, len(s.Sides))
	for _, side := range s.Sides {
		names = append(names, side.Name)
	}

	return fmt.Sprintf("%d branches land together on %s: %s", len(s.Sides), target, strings.Join(names, " · "))
}

func insightBars(s gitcli.ScopeStats) (string, []authorCount) {
	if len(s.Sides) > 0 {
		counts := make([]authorCount, 0, len(s.Sides))
		for _, side := range s.Sides {
			n := side.Added + side.Removed
			if n == 0 {
				n = side.Commits
			}

			if n == 0 {
				n = 1
			}

			counts = append(counts, authorCount{name: side.Name, count: n})
		}

		return "How this merges", counts
	}

	if len(s.Dirs) > 1 {
		counts := make([]authorCount, 0, len(s.Dirs))
		for _, dir := range s.Dirs {
			counts = append(counts, authorCount{name: dir.Path, count: dir.Lines})
		}

		return "Where the code changed", counts
	}

	authors := authorsFromScope(s.Authors)
	if len(authors) == 0 {
		return "", nil
	}

	return "Who wrote it", authors
}

func clip(s string, n int) string {
	s = strings.TrimSpace(strings.ReplaceAll(s, "\n", " "))
	runes := []rune(s)
	if len(runes) <= n {
		return s
	}

	if n <= 1 {
		return string(runes[:n])
	}

	return string(runes[:n-1]) + "…"
}

func (a *App) scopeFooter(q scopeQuery, subtitle string) string {
	switch q.kind {
	case scopeKindPR:
		authors := countNoun(a.scope.AuthorCount, "author", "authors")

		return fmt.Sprintf("PR #%d · %d commits · %s", q.prNumber, a.scope.Count, authors)
	case scopeKindMerge:
		return fmt.Sprintf("Merge · %d commits · %s", a.scope.Count, countNoun(a.scope.AuthorCount, "author", "authors"))
	default:
		if a.scope.Recent {
			return "Recent work · " + countNoun(a.scope.Count, "commit", "commits")
		}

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
		parts = append(parts, fmt.Sprintf("%s %d", languageName(ext.Ext), ext.Lines))
	}

	return "Languages · " + strings.Join(parts, " · ")
}

func languageName(ext string) string {
	switch ext {
	case ".go":
		return "Go"
	case ".html", ".htm":
		return "HTML"
	case ".css":
		return "CSS"
	case ".js":
		return "JavaScript"
	case ".ts", ".tsx":
		return "TypeScript"
	case ".py":
		return "Python"
	case ".rs":
		return "Rust"
	case ".md":
		return "Markdown"
	case "(none)":
		return "other"
	default:
		return strings.TrimPrefix(ext, ".")
	}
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
