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
	scopeRecentCap = 40
	scopeTopAuthor = 5
	scopeTopExt    = 4
	scopeTopDir    = 6
	scopeTopFile   = 5
	scopeDayHours  = 24
	revMissing     = 1
	shortstatWords = 2
	scopeBaseTries = 4
	hotDirPercent  = 100
	shortRevLen    = 7
	busFactorMin   = 80
	sizeSmallMax   = 10
	sizeMidMax     = 50
	sizeLargeMax   = 200
	reportPerm     = 0o600
	mergeParents   = 2 // a merge commit has at least two parents
	pathDirSegs    = 2 // directory segments pathDir keeps
	overlapMinSets = 2 // a path must appear in at least this many sets to overlap

	sizeLabelSmall = "1–10"
	sizeLabelMid   = "11–50"
	sizeLabelLarge = "51–200"
	sizeLabelHuge  = "201+"
	reportName     = "git-client-report.md"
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

// ScopePath is a directory or file ranked by lines touched.
type ScopePath struct {
	Path    string
	Lines   int
	Added   int
	Removed int
}

// MergeSide is one branch a merge brings in, besides the first parent.
type MergeSide struct {
	Name    string
	Hash    string
	Commits int
	Files   int
	Added   int
	Removed int
}

// ScopeStats is the local comparison of Head against Base.
// Heat is the range log, newest first, capped at scopeLogCap.
// Recent is set when Head has no commits against the default branch, so the
// stats describe the latest commits on Head instead of an empty range.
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
	Recent      bool
	Dirs        []ScopePath
	HotFiles    []ScopePath
	HotDir      string
	HotShare    int
	TestFiles   int
	CodeFiles   int
	Target      string
	Sides       []MergeSide
	Shared      []string
	// Weeks groups the range by ISO week in UTC, oldest week first.
	// Lines is added plus removed. TestFiles and CodeFiles are distinct
	// paths touched that week.
	Weeks []WeekTrend
	// Hotspots are the files changed in the most commits, capped like HotFiles.
	// The count is commits, not the line totals in HotFiles.
	Hotspots []Hotspot
	// BusFiles are files whose line touches belong at least 80% to one author,
	// or that have only one author. Share is that percent. Capped like HotFiles.
	BusFiles []BusFile
	// Sizes counts commits by lines changed (added plus removed):
	// 1–10, 11–50, 51–200, 201+. Zero-line commits are left out.
	// Empty when the range has no commits.
	Sizes []SizeBucket
	// Hours counts commits by hour of day in UTC, hour ascending.
	// Hours with no commits are omitted.
	Hours []HourCount
}

// WeekTrend is one ISO week of a scope, in the oldest-first Weeks slice.
type WeekTrend struct {
	Week      string
	Commits   int
	Lines     int
	TestFiles int
	CodeFiles int
}

// Hotspot is a file ranked by how many commits in the range touch it.
type Hotspot struct {
	Path    string
	Commits int
}

// BusFile is a file written mostly by one author.
// Share is that author's percent of the file's line touches.
type BusFile struct {
	Path   string
	Author string
	Share  int
}

// SizeBucket is one commit-size band. Label is stable: 1–10, 11–50, 51–200, 201+.
type SizeBucket struct {
	Label string
	Count int
}

// HourCount is how many commits fall in one UTC hour. Hour is 0 through 23.
type HourCount struct {
	Hour  int
	Count int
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

	summary, err := r.scopeSummary(ctx, diffSpec)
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
	stats.Heat = commits
	applySummary(&stats, summary)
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

	applyTrends(&stats, commits)

	if req.Merge {
		if err := r.attachMergeSides(ctx, &stats); err != nil {
			return emptyScope(), err
		}
	}

	// An in-sync branch, or the default branch itself, has an empty range.
	// Describe the latest commits instead of reporting zeros.
	if !req.Merge && stats.Count == 0 && stats.Files == 0 {
		if err := r.fillRecent(ctx, req.Head, &stats); err != nil {
			return emptyScope(), err
		}
	}

	return stats, nil
}

func emptyScope() ScopeStats {
	return ScopeStats{
		Authors:    []ScopeAuthor{},
		Extensions: []ScopeExt{},
		Heat:       []Commit{},
		Dirs:       []ScopePath{},
		HotFiles:   []ScopePath{},
		Sides:      []MergeSide{},
		Shared:     []string{},
		Weeks:      []WeekTrend{},
		Hotspots:   []Hotspot{},
		BusFiles:   []BusFile{},
		Sizes:      []SizeBucket{},
		Hours:      []HourCount{},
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

func (r *Repo) scopeSummary(ctx context.Context, spec string) (pathSummary, error) {
	out, err := r.run(ctx, "", "diff", "--no-color", "--numstat", spec)
	if err != nil {
		return pathSummary{}, err
	}

	return summarizeNumstat(out), nil
}

// fillRecent replaces an empty range with the latest commits on head.
func (r *Repo) fillRecent(ctx context.Context, head string, stats *ScopeStats) error {
	out, err := r.logRange(ctx, head, scopeRecentCap)
	if err != nil {
		return err
	}

	commits := ParseLog(out)
	if commits == nil {
		commits = []Commit{}
	}

	summary := summarizeNumstat(out)
	authors, authorCount, largest, haveLargest := summarizeCommits(commits)
	first, last := spanTimes(commits)
	stats.Recent = true
	stats.Count = len(commits)
	stats.AuthorCount = authorCount
	stats.Authors = authors
	stats.Heat = commits
	stats.Files = summary.files
	stats.Insertions = summary.insertions
	stats.Deletions = summary.deletions
	applySummary(stats, summary)
	stats.Pace = ""
	stats.First = time.Time{}
	stats.Last = time.Time{}
	if !first.IsZero() {
		stats.First = first
		stats.Last = last
		stats.Pace = pacePhrase(len(commits), first, last)
	}

	stats.Largest = ""
	stats.LargestAdd = 0
	stats.LargestDel = 0
	if haveLargest && largest.Added+largest.Removed > 0 {
		stats.Largest = largest.Subject
		stats.LargestAdd = largest.Added
		stats.LargestDel = largest.Removed
	}

	applyTrends(stats, commits)

	return nil
}

func (r *Repo) logRange(ctx context.Context, spec string, n int) (string, error) {
	return r.run(ctx, "", "log", "--topo-order", "--format="+logFormat, "--numstat",
		"--diff-merges=first-parent", "-n", strconv.Itoa(n), spec)
}

// attachMergeSides names each parent after the first and the files they share.
func (r *Repo) attachMergeSides(ctx context.Context, stats *ScopeStats) error {
	out, err := r.run(ctx, "", "log", "-1", "--format=%P", stats.Head)
	if err != nil {
		return err
	}

	parents := strings.Fields(strings.TrimSpace(out))
	if len(parents) < mergeParents {
		return nil
	}

	stats.Target = r.refName(ctx, parents[0])
	sides := make([]MergeSide, 0, len(parents)-1)
	sets := make([][]string, 0, len(parents)-1)
	for _, parent := range parents[1:] {
		side, paths, err := r.oneSide(ctx, parents[0], parent)
		if err != nil {
			return err
		}

		sides = append(sides, side)
		sets = append(sets, paths)
	}

	stats.Sides = sides
	stats.Shared = overlapping(sets)

	return nil
}

func (r *Repo) oneSide(ctx context.Context, target, parent string) (MergeSide, []string, error) {
	commits, err := r.revCount(ctx, target+".."+parent)
	if err != nil {
		return MergeSide{}, nil, err
	}

	summary, err := r.scopeSummary(ctx, target+"..."+parent)
	if err != nil {
		return MergeSide{}, nil, err
	}

	side := MergeSide{
		Name:    r.refName(ctx, parent),
		Hash:    parent,
		Commits: commits,
		Files:   summary.files,
		Added:   summary.insertions,
		Removed: summary.deletions,
	}

	return side, summary.paths, nil
}

// refName is a branch name for rev, or a short hash when it has none.
func (r *Repo) refName(ctx context.Context, rev string) string {
	name, ok := r.nameRev(ctx, rev, "refs/heads/*")
	if !ok {
		name, ok = r.nameRev(ctx, rev, "refs/remotes/*")
	}

	if !ok || name == "" || name == "undefined" {
		return shortRev(rev)
	}

	name = strings.TrimSuffix(name, "^0")
	if i := strings.IndexAny(name, "~^"); i > 0 {
		name = name[:i]
	}

	if name == "" {
		return shortRev(rev)
	}

	return name
}

func (r *Repo) nameRev(ctx context.Context, rev, refs string) (string, bool) {
	out, err := r.run(ctx, "", "name-rev", "--name-only", "--no-undefined", "--refs="+refs, rev)
	if err != nil {
		return "", false
	}

	return strings.TrimSpace(out), true
}

func shortRev(rev string) string {
	if len(rev) < shortRevLen {
		return rev
	}

	return rev[:shortRevLen]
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
	return summarizeNumstat(out).exts
}

// pathSummary is the code shape of one numstat, or of a log that includes it.
type pathSummary struct {
	files      int
	insertions int
	deletions  int
	exts       []ScopeExt
	dirs       []ScopePath
	hotFiles   []ScopePath
	paths      []string
	hotDir     string
	hotShare   int
	testFiles  int
	codeFiles  int
}

func applySummary(stats *ScopeStats, summary pathSummary) {
	stats.Extensions = summary.exts
	stats.Dirs = summary.dirs
	stats.HotFiles = summary.hotFiles
	stats.HotDir = summary.hotDir
	stats.HotShare = summary.hotShare
	stats.TestFiles = summary.testFiles
	stats.CodeFiles = summary.codeFiles
}

func summarizeNumstat(out string) pathSummary {
	extCounts := map[string]int{}
	dirCounts := map[string]int{}
	fileAdd := map[string]int{}
	fileDel := map[string]int{}
	seen := map[string]bool{}
	summary := pathSummary{
		exts:     []ScopeExt{},
		dirs:     []ScopePath{},
		hotFiles: []ScopePath{},
		paths:    []string{},
	}

	for _, line := range strings.Split(out, "\n") {
		row, ok := parseNumstatLine(line)
		if !ok {
			continue
		}

		touched := row.add + row.del
		if touched == 0 {
			continue
		}

		path := cleanDiffPath(row.path)
		ext := filepath.Ext(path)
		if ext == "" {
			ext = "(none)"
		}

		extCounts[ext] += touched
		dirCounts[pathDir(path)] += touched
		fileAdd[path] += row.add
		fileDel[path] += row.del
		summary.insertions += row.add
		summary.deletions += row.del
		if seen[path] {
			continue
		}

		seen[path] = true
		summary.paths = append(summary.paths, path)
		if isTestPath(path) {
			summary.testFiles++
		} else {
			summary.codeFiles++
		}
	}

	summary.files = len(seen)
	for _, item := range rankCounts(extCounts, scopeTopExt) {
		summary.exts = append(summary.exts, ScopeExt{Ext: item.name, Lines: item.count})
	}

	for _, item := range rankCounts(dirCounts, scopeTopDir) {
		summary.dirs = append(summary.dirs, ScopePath{Path: item.name, Lines: item.count})
	}

	fileLines := map[string]int{}
	for path, added := range fileAdd {
		fileLines[path] = added + fileDel[path]
	}

	for _, item := range rankCounts(fileLines, scopeTopFile) {
		summary.hotFiles = append(summary.hotFiles, ScopePath{
			Path:    item.name,
			Lines:   item.count,
			Added:   fileAdd[item.name],
			Removed: fileDel[item.name],
		})
	}

	total := summary.insertions + summary.deletions
	if len(summary.dirs) > 0 && total > 0 {
		summary.hotDir = summary.dirs[0].Path
		summary.hotShare = summary.dirs[0].Lines * hotDirPercent / total
	}

	return summary
}

type numstatLine struct {
	add  int
	del  int
	path string
}

func parseNumstatLine(line string) (numstatLine, bool) {
	if line == "" {
		return numstatLine{}, false
	}

	parts := strings.SplitN(line, "\t", numstatFields)
	if len(parts) != numstatFields {
		return numstatLine{}, false
	}

	added, addedErr := strconv.Atoi(parts[0])
	removed, removedErr := strconv.Atoi(parts[1])
	if addedErr != nil || removedErr != nil {
		return numstatLine{}, false
	}

	return numstatLine{add: added, del: removed, path: parts[2]}, true
}

// cleanDiffPath keeps the destination of a rename numstat path.
func cleanDiffPath(p string) string {
	p = strings.TrimSpace(p)
	for strings.Contains(p, "=>") {
		open := strings.Index(p, "{")
		arrow := strings.Index(p, "=>")
		close := strings.Index(p, "}")
		if open >= 0 && arrow > open && close > arrow {
			repl := strings.TrimSpace(p[arrow+2 : close])
			p = p[:open] + repl + p[close+1:]

			continue
		}

		if arrow >= 0 {
			p = strings.TrimSpace(p[arrow+2:])

			continue
		}

		break
	}

	return strings.TrimSpace(p)
}

// pathDir is the first two directory segments, the only directory, or "(root)".
func pathDir(p string) string {
	parts := strings.Split(filepath.ToSlash(p), "/")
	switch {
	case len(parts) > pathDirSegs:
		return parts[0] + "/" + parts[1]
	case len(parts) == pathDirSegs:
		return parts[0]
	default:
		return "(root)"
	}
}

func isTestPath(p string) bool {
	p = filepath.ToSlash(p)
	base := p
	if i := strings.LastIndex(p, "/"); i >= 0 {
		base = p[i+1:]
	}

	if strings.Contains(base, "_test.") {
		return true
	}

	if strings.HasPrefix(p, "test/") || strings.Contains(p, "/test/") || strings.Contains(p, "/testdata/") {
		return true
	}

	return false
}

// overlapping returns paths that appear in at least two sets, in name order.
func overlapping(sets [][]string) []string {
	counts := map[string]int{}
	for _, set := range sets {
		seen := map[string]bool{}
		for _, path := range set {
			if seen[path] {
				continue
			}

			seen[path] = true
			counts[path]++
		}
	}

	names := make([]string, 0, len(counts))
	for name, n := range counts {
		if n >= overlapMinSets {
			names = append(names, name)
		}
	}

	sort.Strings(names)
	if len(names) > scopeTopFile {
		names = names[:scopeTopFile]
	}

	return names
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
