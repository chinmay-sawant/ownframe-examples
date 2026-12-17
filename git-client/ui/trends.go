package ui

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/chinmay-sawant/ownframe-examples/git-client/gitcli"
)

const sparkLevels = "▁▂▃▄▅▆▇█"

// sparkline draws values as one block character each.
func sparkline(values []int) string {
	top := 0
	for _, v := range values {
		top = max(top, v)
	}

	if top == 0 {
		return ""
	}

	runes := []rune(sparkLevels)

	var b strings.Builder

	for _, v := range values {
		b.WriteRune(runes[v*(len(runes)-1)/top])
	}

	return b.String()
}

// trendLines are the short Insights facts for the weekly, hotspot, bus-factor,
// size and time-of-day data.
func trendLines(s gitcli.ScopeStats) []string {
	var lines []string

	if len(s.Weeks) > 1 {
		commits := make([]int, len(s.Weeks))
		for i, w := range s.Weeks {
			commits[i] = w.Commits
		}

		lines = append(lines, fmt.Sprintf("Weekly commits · %s · %d weeks", sparkline(commits), len(s.Weeks)))
	}

	if len(s.Hotspots) > 0 && s.Hotspots[0].Commits > 1 {
		h := s.Hotspots[0]
		lines = append(lines, fmt.Sprintf("Churn hotspot · %s · %d commits", clip(h.Path, insightPathClip), h.Commits))
	}

	if len(s.BusFiles) > 0 {
		f := s.BusFiles[0]
		lines = append(lines, fmt.Sprintf("Bus factor · %s · %d%% %s", clip(f.Path, insightPathClip), f.Share, clip(f.Author, insightClip)))
	}

	if len(s.Sizes) > 0 {
		parts := make([]string, 0, len(s.Sizes))
		for _, z := range s.Sizes {
			parts = append(parts, fmt.Sprintf("%s: %d", z.Label, z.Count))
		}

		lines = append(lines, "Commit size · "+strings.Join(parts, " · "))
	}

	if len(s.Hours) > 0 {
		best := s.Hours[0]
		for _, h := range s.Hours {
			if h.Count > best.Count {
				best = h
			}
		}

		lines = append(lines, fmt.Sprintf("Busiest hour · %02d:00 UTC · %s", best.Hour, countNoun(best.Count, "commit", "commits")))
	}

	return lines
}

// saveReport writes the current insights as Markdown into the user's
// Downloads folder, falling back to the home directory.
func (a *App) saveReport() {
	if a.scopeKey == "" {
		return
	}

	dir, err := os.UserHomeDir()
	if err != nil {
		a.reportNote = "report failed: " + err.Error()

		return
	}

	if dl := filepath.Join(dir, "Downloads"); dirExists(dl) {
		dir = dl
	}

	path, err := a.scope.WriteReport(dir, a.scopeQuery().title)
	if err != nil {
		a.reportNote = "report failed: " + err.Error()

		return
	}

	a.reportNote = "saved " + path
}

func dirExists(p string) bool {
	st, err := os.Stat(p)

	return err == nil && st.IsDir()
}
