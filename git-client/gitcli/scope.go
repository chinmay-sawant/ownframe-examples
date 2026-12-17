package gitcli

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

const (
	scopeLogCap    = 500
	scopeTopAuthor = 5
	scopeTopExt    = 4
	scopeDayHours  = 24
	revMissing     = 1
	shortstatWords = 2
	scopeBaseTries = 4
)

// ScopeRequest selects the range Scope reads.
type ScopeRequest struct {
	Base string
	Head string
	// Merge selects a two-dot diff (base..head). False uses three dots so a
	// branch is compared from the merge base.
	Merge    bool
	Upstream string
}

// ScopeAuthor is one author in a range, with how many commits they made.
type ScopeAuthor struct {
	Name  string
	Count int
}

// ScopeExt is one file extension ranked by lines touched.
type ScopeExt struct {
	Ext   string
	Lines int
}

// ScopeStats is the local comparison of Head against Base.
// Heat is the range log, newest first, capped at scopeLogCap.
type ScopeStats struct {
	Base        string
	Head        string
	Ahead       int
	Behind      int
	Count       int
	AuthorCount int
	Files       int
	Insertions  int
	Deletions   int
	Merges      int
	First       time.Time
	Last        time.Time
	Pace        string
	Largest     string
	LargestAdd  int
	LargestDel  int
	Authors     []ScopeAuthor
	Extensions  []ScopeExt
	Heat        []Commit
}

type counted struct {
	name  string
	count int
}

// ParsePRSubject reads a GitHub merge subject.
// "Merge pull request #15 from ada/feature" yields 15 and "ada/feature".
func ParsePRSubject(subject string) (int, string, bool) {
	re := regexp.MustCompile(`(?i)^Merge pull request #(\d+)(?: from (\S+))?`)
	match := re.FindStringSubmatch(subject)
	if match == nil {
		return 0, "", false
	}

	number, err := strconv.Atoi(match[1])
	if err != nil {
		return 0, "", false
	}

	return number, match[2], true
}

// Scope compares Head with Base using local git only.
// An empty Base is resolved in order: Upstream, origin/HEAD, main, master.
// Empty Head, or a base that still cannot be resolved, returns zero stats and a nil error.
func (r *Repo) Scope(ctx context.Context, req ScopeRequest) (ScopeStats, error) {
	stats := emptyScope()
	if req.Head == "" {
		return stats, nil
	}

	base := req.Base
	if base == "" {
		resolved, err := r.resolveScopeBase(ctx, req.Upstream)
		if err != nil {
			return emptyScope(), err
		}

		base = resolved
	}

	if base == "" {
		return stats, nil
	}

	twoDot := base + ".." + req.Head
	ahead, err := r.revCount(ctx, twoDot)
	if err != nil {
		return emptyScope(), err
	}

	behind, err := r.revCount(ctx, req.Head+".."+base)
	if err != nil {
		return emptyScope(), err
	}

	merges, err := r.revCount(ctx, "--merges", twoDot)
	if err != nil {
		return emptyScope(), err
	}

	commits, err := r.scopeCommits(ctx, twoDot)
	if err != nil {
		return emptyScope(), err
	}

	diffSpec := twoDot
	if !req.Merge {
		diffSpec = base + "..." + req.Head
	}

	files, insertions, deletions, err := r.scopeShortstat(ctx, diffSpec)
	if err != nil {
		return emptyScope(), err
	}

	exts, err := r.scopeExts(ctx, diffSpec)
	if err != nil {
		return emptyScope(), err
	}

	authors, authorCount, largest, haveLargest := summarizeCommits(commits)
	first, last := spanTimes(commits)
	if ahead > len(commits) {
		if oldest, ok := r.oldestInRange(ctx, twoDot); ok && (first.IsZero() || oldest.Before(first)) {
			first = oldest
		}
	}

	stats = emptyScope()
	stats.Base = base
	stats.Head = req.Head
	stats.Ahead = ahead
	stats.Behind = behind
	stats.Count = ahead
	stats.AuthorCount = authorCount
	stats.Files = files
	stats.Insertions = insertions
	stats.Deletions = deletions
	stats.Merges = merges
	stats.Authors = authors
	stats.Extensions = exts
	stats.Heat = commits
	if !first.IsZero() {
		stats.First = first
		stats.Last = last
		stats.Pace = pacePhrase(ahead, first, last)
	}

	if haveLargest {
		stats.Largest = largest.Subject
		stats.LargestAdd = largest.Added
		stats.LargestDel = largest.Removed
	}

	return stats, nil
}

func emptyScope() ScopeStats {
	return ScopeStats{
		Authors:    []ScopeAuthor{},
		Extensions: []ScopeExt{},
		Heat:       []Commit{},
	}
}

// resolveScopeBase returns the first ref that exists. upstream may be empty.
func (r *Repo) resolveScopeBase(ctx context.Context, upstream string) (string, error) {
	candidates := make([]string, 0, scopeBaseTries)
	if upstream != "" {
		candidates = append(candidates, upstream)
	}

	candidates = append(candidates, "origin/HEAD", "main", "master")
	for _, ref := range candidates {
		_, err := r.run(ctx, "", "rev-parse", "--verify", "--quiet", ref+"^{commit}")
		if err == nil {
			return ref, nil
		}

		if missingRevision(err) {
			continue
		}

		return "", err
	}

	return "", nil
}

func missingRevision(err error) bool {
	var exit *exec.ExitError

	return errors.As(err, &exit) && exit.ExitCode() == revMissing
}

func (r *Repo) revCount(ctx context.Context, extra ...string) (int, error) {
	args := make([]string, 0, len(extra)+shortstatWords)
	args = append(args, "rev-list", "--count")
	args = append(args, extra...)

	out, err := r.run(ctx, "", args...)
	if err != nil {
		return 0, err
	}

	count, err := strconv.Atoi(strings.TrimSpace(out))
	if err != nil {
		return 0, fmt.Errorf("gitcli: rev-list count %q", strings.TrimSpace(out))
	}

	return count, nil
}

func (r *Repo) scopeCommits(ctx context.Context, twoDot string) ([]Commit, error) {
	out, err := r.run(ctx, "", "log", "--topo-order", "--format="+logFormat, "--numstat",
		"--diff-merges=first-parent", "-n", strconv.Itoa(scopeLogCap), twoDot)
	if err != nil {
		return nil, err
	}

	commits := ParseLog(out)
	if commits == nil {
		return []Commit{}, nil
	}

	return commits, nil
}

func (r *Repo) scopeShortstat(ctx context.Context, spec string) (int, int, int, error) {
	out, err := r.run(ctx, "", "diff", "--no-color", "--shortstat", spec)
	if err != nil {
		return 0, 0, 0, err
	}

	files, insertions, deletions := parseShortstat(out)

	return files, insertions, deletions, nil
}

func (r *Repo) scopeExts(ctx context.Context, spec string) ([]ScopeExt, error) {
	out, err := r.run(ctx, "", "diff", "--no-color", "--numstat", spec)
	if err != nil {
		return nil, err
	}

	return parseExtStat(out), nil
}

func (r *Repo) oldestInRange(ctx context.Context, twoDot string) (time.Time, bool) {
	out, err := r.run(ctx, "", "log", "-1", "--reverse", "--format=%at", twoDot)
	if err != nil {
		return time.Time{}, false
	}

	sec, err := strconv.ParseInt(strings.TrimSpace(out), decimal, 64)
	if err != nil {
		return time.Time{}, false
	}

	return time.Unix(sec, 0).UTC(), true
}

func summarizeCommits(commits []Commit) ([]ScopeAuthor, int, Commit, bool) {
	counts := map[string]int{}
	var largest Commit

	best := 0
	found := false
	for _, c := range commits {
		name := c.Author
		if name == "" {
			name = "unknown"
		}

		counts[name]++
		touched := c.Added + c.Removed
		if !found || touched > best {
			found = true
			best = touched
			largest = c
		}
	}

	ranked := rankCounts(counts, scopeTopAuthor)
	authors := make([]ScopeAuthor, 0, len(ranked))
	for _, item := range ranked {
		authors = append(authors, ScopeAuthor{Name: item.name, Count: item.count})
	}

	return authors, len(counts), largest, found
}

func spanTimes(commits []Commit) (time.Time, time.Time) {
	var first, last time.Time

	for i, c := range commits {
		if i == 0 || c.When.Before(first) {
			first = c.When
		}

		if i == 0 || c.When.After(last) {
			last = c.When
		}
	}

	return first, last
}

func pacePhrase(count int, first, last time.Time) string {
	if count <= 0 {
		return ""
	}

	days := int(last.Sub(first) / (scopeDayHours * time.Hour))
	if days < 1 {
		days = 1
	}

	return countNoun(count, "commit", "commits") + " over " + countNoun(days, "day", "days")
}

func countNoun(n int, one, many string) string {
	word := many
	if n == 1 {
		word = one
	}

	return strconv.Itoa(n) + " " + word
}

func parseShortstat(out string) (int, int, int) {
	files, insertions, deletions := 0, 0, 0
	out = strings.TrimSpace(out)
	if out == "" {
		return files, insertions, deletions
	}

	for _, part := range strings.Split(out, ",") {
		fields := strings.Fields(part)
		if len(fields) < shortstatWords {
			continue
		}

		n, err := strconv.Atoi(fields[0])
		if err != nil {
			continue
		}

		switch {
		case strings.HasPrefix(fields[1], "file"):
			files = n
		case strings.HasPrefix(fields[1], "insertion"):
			insertions = n
		case strings.HasPrefix(fields[1], "deletion"):
			deletions = n
		}
	}

	return files, insertions, deletions
}

func parseExtStat(out string) []ScopeExt {
	counts := map[string]int{}
	for _, line := range strings.Split(out, "\n") {
		if line == "" {
			continue
		}

		parts := strings.SplitN(line, "\t", numstatFields)
		if len(parts) != numstatFields {
			continue
		}

		added, addedErr := strconv.Atoi(parts[0])
		removed, removedErr := strconv.Atoi(parts[1])
		if addedErr != nil || removedErr != nil {
			continue
		}

		touched := added + removed
		if touched == 0 {
			continue
		}

		ext := filepath.Ext(strings.TrimSpace(parts[2]))
		if ext == "" {
			ext = "(none)"
		}

		counts[ext] += touched
	}

	ranked := rankCounts(counts, scopeTopExt)
	exts := make([]ScopeExt, 0, len(ranked))
	for _, item := range ranked {
		exts = append(exts, ScopeExt{Ext: item.name, Lines: item.count})
	}

	return exts
}

func rankCounts(counts map[string]int, limit int) []counted {
	ranked := make([]counted, 0, len(counts))
	for name, count := range counts {
		ranked = append(ranked, counted{name: name, count: count})
	}

	sort.Slice(ranked, func(i, j int) bool {
		if ranked[i].count != ranked[j].count {
			return ranked[i].count > ranked[j].count
		}

		return ranked[i].name < ranked[j].name
	})

	if len(ranked) > limit {
		ranked = ranked[:limit]
	}

	return ranked
}
