package gitcli

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

const (
	trendCap    = 8
	weeksCap    = 26
	busMinTouch = 3
)

// applyTrends fills the weekly, hotspot, bus-factor, size and hour fields of
// stats from the range log. Commits arrive newest first.
func applyTrends(stats *ScopeStats, commits []Commit) {
	if len(commits) == 0 {
		return
	}

	stats.Weeks = weekTrends(commits)
	stats.Hotspots, stats.BusFiles = fileTrends(commits)
	stats.Sizes = sizeBuckets(commits)
	stats.Hours = hourCounts(commits)
}

type weekAcc struct {
	commits int
	lines   int
	tests   map[string]struct{}
	code    map[string]struct{}
}

func weekTrends(commits []Commit) []WeekTrend {
	acc := map[string]*weekAcc{}

	for _, c := range commits {
		if c.When.IsZero() {
			continue
		}

		year, week := c.When.UTC().ISOWeek()
		key := fmt.Sprintf("%d-W%02d", year, week)

		w := acc[key]
		if w == nil {
			w = &weekAcc{tests: map[string]struct{}{}, code: map[string]struct{}{}}
			acc[key] = w
		}

		w.commits++
		w.lines += c.Added + c.Removed

		for _, f := range c.Files {
			if isTestPath(f.Path) {
				w.tests[f.Path] = struct{}{}
			} else {
				w.code[f.Path] = struct{}{}
			}
		}
	}

	keys := make([]string, 0, len(acc))
	for k := range acc {
		keys = append(keys, k)
	}

	sort.Strings(keys)

	if len(keys) > weeksCap {
		keys = keys[len(keys)-weeksCap:]
	}

	out := make([]WeekTrend, 0, len(keys))
	for _, k := range keys {
		w := acc[k]
		out = append(out, WeekTrend{Week: k, Commits: w.commits, Lines: w.lines, TestFiles: len(w.tests), CodeFiles: len(w.code)})
	}

	return out
}

func fileTrends(commits []Commit) ([]Hotspot, []BusFile) {
	touches := map[string]int{}
	byAuthor := map[string]map[string]int{}

	for _, c := range commits {
		for _, f := range c.Files {
			touches[f.Path]++

			m := byAuthor[f.Path]
			if m == nil {
				m = map[string]int{}
				byAuthor[f.Path] = m
			}

			m[c.Author] += f.Added + f.Removed + 1
		}
	}

	hot := make([]Hotspot, 0, len(touches))
	for p, n := range touches {
		hot = append(hot, Hotspot{Path: p, Commits: n})
	}

	sort.Slice(hot, func(i, j int) bool {
		if hot[i].Commits != hot[j].Commits {
			return hot[i].Commits > hot[j].Commits
		}

		return hot[i].Path < hot[j].Path
	})

	if len(hot) > trendCap {
		hot = hot[:trendCap]
	}

	var bus []BusFile

	for p, authors := range byAuthor {
		if touches[p] < busMinTouch {
			continue
		}

		total, top, name := 0, 0, ""
		for a, n := range authors {
			total += n
			if n > top || (n == top && a < name) {
				top, name = n, a
			}
		}

		share := top * hotDirPercent / total
		if share >= busFactorMin {
			bus = append(bus, BusFile{Path: p, Author: name, Share: share})
		}
	}

	sort.Slice(bus, func(i, j int) bool {
		if bus[i].Share != bus[j].Share {
			return bus[i].Share > bus[j].Share
		}

		return bus[i].Path < bus[j].Path
	})

	if len(bus) > trendCap {
		bus = bus[:trendCap]
	}

	if hot == nil {
		hot = []Hotspot{}
	}

	if bus == nil {
		bus = []BusFile{}
	}

	return hot, bus
}

func sizeBuckets(commits []Commit) []SizeBucket {
	out := []SizeBucket{{Label: sizeLabelSmall}, {Label: sizeLabelMid}, {Label: sizeLabelLarge}, {Label: sizeLabelHuge}}

	for _, c := range commits {
		n := c.Added + c.Removed

		switch {
		case n == 0:
		case n <= sizeSmallMax:
			out[0].Count++
		case n <= sizeMidMax:
			out[1].Count++
		case n <= sizeLargeMax:
			out[2].Count++
		default:
			out[3].Count++
		}
	}

	return out
}

func hourCounts(commits []Commit) []HourCount {
	var counts [24]int

	for _, c := range commits {
		if !c.When.IsZero() {
			counts[c.When.UTC().Hour()]++
		}
	}

	out := make([]HourCount, 0, len(counts))

	for h, n := range counts {
		if n > 0 {
			out = append(out, HourCount{Hour: h, Count: n})
		}
	}

	return out
}

// Markdown renders the scope as a report a person can paste into a PR.
func (s ScopeStats) Markdown(title string) string {
	var b strings.Builder

	if title == "" {
		title = "Insights"
	}

	fmt.Fprintf(&b, "# %s\n\n", title)
	fmt.Fprintf(&b, "`%s` against `%s`\n\n", s.Head, s.Base)
	fmt.Fprintf(&b, "- Commits: %d (%d ahead, %d behind, %d merges)\n", s.Count, s.Ahead, s.Behind, s.Merges)
	fmt.Fprintf(&b, "- Files: %d, +%d −%d\n", s.Files, s.Insertions, s.Deletions)
	fmt.Fprintf(&b, "- Authors: %d\n", s.AuthorCount)

	if s.Pace != "" {
		fmt.Fprintf(&b, "- Pace: %s\n", s.Pace)
	}

	if len(s.Authors) > 0 {
		b.WriteString("\n## Authors\n\n")

		for _, a := range s.Authors {
			fmt.Fprintf(&b, "- %s: %d commits\n", a.Name, a.Count)
		}
	}

	if len(s.Weeks) > 0 {
		b.WriteString("\n## Weekly trend\n\n| Week | Commits | Lines | Code files | Test files |\n|---|---|---|---|---|\n")

		for _, w := range s.Weeks {
			fmt.Fprintf(&b, "| %s | %d | %d | %d | %d |\n", w.Week, w.Commits, w.Lines, w.CodeFiles, w.TestFiles)
		}
	}

	if len(s.Hotspots) > 0 {
		b.WriteString("\n## Churn hotspots\n\n")

		for _, h := range s.Hotspots {
			fmt.Fprintf(&b, "- `%s`: %d commits\n", h.Path, h.Commits)
		}
	}

	if len(s.BusFiles) > 0 {
		b.WriteString("\n## Bus factor\n\n")

		for _, f := range s.BusFiles {
			fmt.Fprintf(&b, "- `%s`: %s wrote %d%%\n", f.Path, f.Author, f.Share)
		}
	}

	b.WriteString("\n## Commit size\n\n")

	for _, z := range s.Sizes {
		fmt.Fprintf(&b, "- %s lines: %d\n", z.Label, z.Count)
	}

	if len(s.Hours) > 0 {
		b.WriteString("\n## Time of day (UTC)\n\n")

		for _, h := range s.Hours {
			fmt.Fprintf(&b, "- %02d:00: %d\n", h.Hour, h.Count)
		}
	}

	return b.String()
}

// WriteReport saves the Markdown report in dir and returns its path.
func (s ScopeStats) WriteReport(dir, title string) (string, error) {
	path := filepath.Join(dir, reportName)

	if err := os.WriteFile(path, []byte(s.Markdown(title)), reportPerm); err != nil {
		return "", fmt.Errorf("gitcli: write report: %w", err)
	}

	return path, nil
}
