package gitcli

import (
	"context"
	"fmt"
	"os"
	"strings"
	"testing"
)

func TestParsePRSubject(t *testing.T) {
	tests := []struct {
		subject string
		number  int
		source  string
		ok      bool
	}{
		{subject: "Merge pull request #15 from ada/feature", number: 15, source: "ada/feature", ok: true},
		{subject: "merge pull request #3 from Ada/Fix", number: 3, source: "Ada/Fix", ok: true},
		{subject: "Merge pull request #15", number: 15, ok: true},
		{subject: "Merge branch 'feature'"},
		{subject: "pull request #15 from ada/feature"},
	}

	for _, tt := range tests {
		number, source, ok := ParsePRSubject(tt.subject)
		if number != tt.number || source != tt.source || ok != tt.ok {
			t.Fatalf("%q: got %d %q %v, want %d %q %v", tt.subject, number, source, ok, tt.number, tt.source, tt.ok)
		}
	}
}

func TestParseShortstat(t *testing.T) {
	files, insertions, deletions := parseShortstat(" 2 files changed, 10 insertions(+), 3 deletions(-)\n")
	if files != 2 || insertions != 10 || deletions != 3 {
		t.Fatalf("full = %d %d %d", files, insertions, deletions)
	}

	files, insertions, deletions = parseShortstat(" 1 file changed, 1 insertion(+)\n")
	if files != 1 || insertions != 1 || deletions != 0 {
		t.Fatalf("insert only = %d %d %d", files, insertions, deletions)
	}

	files, insertions, deletions = parseShortstat(" 1 file changed, 4 deletions(-)\n")
	if files != 1 || insertions != 0 || deletions != 4 {
		t.Fatalf("delete only = %d %d %d", files, insertions, deletions)
	}

	files, insertions, deletions = parseShortstat("")
	if files != 0 || insertions != 0 || deletions != 0 {
		t.Fatalf("empty = %d %d %d", files, insertions, deletions)
	}
}

func TestParseExtStat(t *testing.T) {
	exts := parseExtStat("1\t2\tmain.go\n3\t0\tpage.html\n-\t-\tbin.dat\n4\t0\tREADME\n1\t0\tdir/util.go\n")
	if len(exts) != 3 {
		t.Fatalf("exts = %+v", exts)
	}

	if exts[0].Ext != "(none)" || exts[0].Lines != 4 {
		t.Fatalf("top = %+v", exts[0])
	}

	if exts[1].Ext != ".go" || exts[1].Lines != 4 || exts[2].Ext != ".html" || exts[2].Lines != 3 {
		t.Fatalf("order = %+v", exts)
	}
}

func TestScopeMergeAndBranch(t *testing.T) {
	ctx := context.Background()
	r := newRepo(t)

	blank, err := r.Scope(ctx, ScopeRequest{})
	if err != nil {
		t.Fatal(err)
	}

	if blank.Base != "" || blank.Heat == nil || blank.Authors == nil || blank.Extensions == nil {
		t.Fatalf("empty request = %+v", blank)
	}

	write(t, r, "a.go", "a\n")
	commitAll(t, r, 1, "one")
	write(t, r, "b.go", "b\n")
	commitAll(t, r, 2, "two")
	g(t, r, "switch", "-q", "-c", "feature")
	write(t, r, "c.go", "c\n")
	commitAll(t, r, 3, "three")
	write(t, r, "d.html", "d\n")
	commitAll(t, r, 4, "four")

	branch, err := r.Scope(ctx, ScopeRequest{Head: "HEAD", Upstream: "origin/nope"})
	if err != nil {
		t.Fatal(err)
	}

	if branch.Base != "main" || branch.Ahead != 2 || branch.Behind != 0 || branch.Count != 2 {
		t.Fatalf("branch range = %+v", branch)
	}

	if branch.Files != 2 || branch.Insertions != 2 || branch.Deletions != 0 || branch.Merges != 0 {
		t.Fatalf("branch diff = %+v", branch)
	}

	if len(branch.Heat) != 2 || branch.Pace != "2 commits over 1 day" {
		t.Fatalf("branch pace = %q heat %d", branch.Pace, len(branch.Heat))
	}

	g(t, r, "switch", "-q", "main")
	g(t, r, "merge", "-q", "--no-ff", "-m", "Merge pull request #15 from ada/feature", "feature")

	number, source, ok := ParsePRSubject("Merge pull request #15 from ada/feature")
	if !ok || number != 15 || source != "ada/feature" {
		t.Fatalf("parse = %d %q %v", number, source, ok)
	}

	head := strings.TrimSpace(g(t, r, "rev-parse", "HEAD"))
	parent := strings.TrimSpace(g(t, r, "rev-parse", "HEAD^1"))
	merged, err := r.Scope(ctx, ScopeRequest{Base: parent, Head: head, Merge: true})
	if err != nil {
		t.Fatal(err)
	}

	if merged.Ahead != 3 || merged.Behind != 0 || merged.Count != 3 || merged.Merges != 1 {
		t.Fatalf("merge counts = %+v", merged)
	}

	if merged.Files != 2 || merged.Insertions != 2 || merged.Deletions != 0 {
		t.Fatalf("merge diff = %+v", merged)
	}

	if merged.AuthorCount != 1 || len(merged.Authors) != 1 ||
		merged.Authors[0].Name != "Ada" || merged.Authors[0].Count != 3 {
		t.Fatalf("authors = %+v", merged.Authors)
	}

	if len(merged.Heat) != 3 || !strings.Contains(merged.Largest, "Merge pull request #15") || merged.LargestAdd != 2 {
		t.Fatalf("largest = %q +%d heat %d", merged.Largest, merged.LargestAdd, len(merged.Heat))
	}

	if merged.Pace != "3 commits over 1 day" {
		t.Fatalf("pace = %q", merged.Pace)
	}

	if _, err := r.Scope(ctx, ScopeRequest{Base: "no-such-ref", Head: head}); err == nil {
		t.Fatal("expected error for a missing base")
	}

	if len(merged.Sides) != 1 || merged.Sides[0].Name != "feature" || merged.Sides[0].Commits != 2 || merged.Sides[0].Files != 2 {
		t.Fatalf("merge sides = %+v target %q", merged.Sides, merged.Target)
	}

	if merged.Target != "main" {
		t.Fatalf("merge target = %q", merged.Target)
	}
}

func TestScopeRecentOnMain(t *testing.T) {
	ctx := context.Background()
	r := newRepo(t)
	write(t, r, "a.go", "a\n")
	commitAll(t, r, 1, "one")
	write(t, r, "pkg/b.go", "b\n")
	commitAll(t, r, 2, "two")
	write(t, r, "pkg/b_test.go", "t\n")
	commitAll(t, r, 3, "tests")

	recent, err := r.Scope(ctx, ScopeRequest{Head: "HEAD"})
	if err != nil {
		t.Fatal(err)
	}

	if !recent.Recent || recent.Base != "main" || recent.Files != 3 || recent.Insertions != 3 {
		t.Fatalf("recent = %+v", recent)
	}

	if recent.TestFiles != 1 || recent.CodeFiles != 2 {
		t.Fatalf("tests = %d code = %d", recent.TestFiles, recent.CodeFiles)
	}

	if recent.HotDir != "pkg" || recent.HotShare < 40 {
		t.Fatalf("hot dir = %q %d%% dirs %+v", recent.HotDir, recent.HotShare, recent.Dirs)
	}
}

func TestScopeOctopusSides(t *testing.T) {
	ctx := context.Background()
	r := newRepo(t)
	write(t, r, "a.go", "a\n")
	commitAll(t, r, 1, "one")
	g(t, r, "switch", "-q", "-c", "feature")
	write(t, r, "c.go", "c\n")
	commitAll(t, r, 2, "feature")
	g(t, r, "switch", "-q", "main")
	g(t, r, "switch", "-q", "-c", "other")
	write(t, r, "d.go", "d\n")
	commitAll(t, r, 3, "other")
	g(t, r, "switch", "-q", "main")
	g(t, r, "merge", "-q", "--no-ff", "-m", "merge both", "feature", "other")

	head := strings.TrimSpace(g(t, r, "rev-parse", "HEAD"))
	parent := strings.TrimSpace(g(t, r, "rev-parse", "HEAD^1"))
	merged, err := r.Scope(ctx, ScopeRequest{Base: parent, Head: head, Merge: true})
	if err != nil {
		t.Fatal(err)
	}

	if len(merged.Sides) != 2 || merged.Sides[0].Name != "feature" || merged.Sides[1].Name != "other" {
		t.Fatalf("sides = %+v", merged.Sides)
	}

	if len(merged.Shared) != 0 {
		t.Fatalf("shared = %+v", merged.Shared)
	}
}

func TestSummarizeNumstatAndOverlap(t *testing.T) {
	summary := summarizeNumstat("10\t0\tui/view.go\n2\t1\tui/view_test.go\n3\t0\ttest/a.txt\n4\t1\tdir/{old => new}/file.go\n")
	if summary.testFiles != 2 || summary.codeFiles != 2 {
		t.Fatalf("files = %+v test %d code %d", summary.paths, summary.testFiles, summary.codeFiles)
	}

	if cleanDiffPath("dir/{old => new}/file.go") != "dir/new/file.go" {
		t.Fatalf("brace path = %q", cleanDiffPath("dir/{old => new}/file.go"))
	}

	if cleanDiffPath("old.go => ui/new.go") != "ui/new.go" {
		t.Fatalf("rename path = %q", cleanDiffPath("old.go => ui/new.go"))
	}

	shared := overlapping([][]string{{"a.go", "b.go"}, {"b.go", "c.go"}, {"b.go"}})
	if len(shared) != 1 || shared[0] != "b.go" {
		t.Fatalf("shared = %+v", shared)
	}
}

func TestScopeTrends(t *testing.T) {
	r := newRepo(t)
	write(t, r, "a.go", "1\n")
	g(t, r, "add", ".")
	g(t, r, "commit", "-q", "-m", "base")
	g(t, r, "checkout", "-q", "-b", "feat")

	for i := 0; i < 3; i++ {
		write(t, r, "a.go", strings.Repeat("x\n", i+2))
		write(t, r, "a_test.go", strings.Repeat("y\n", i+1))
		g(t, r, "add", ".")
		g(t, r, "commit", "-q", "-m", fmt.Sprintf("c%d", i))
	}

	s, err := r.Scope(context.Background(), ScopeRequest{Base: "main", Head: "feat"})
	if err != nil {
		t.Fatal(err)
	}

	if len(s.Weeks) == 0 || s.Weeks[len(s.Weeks)-1].Commits != 3 {
		t.Fatalf("weeks %+v", s.Weeks)
	}

	if len(s.Hotspots) == 0 || s.Hotspots[0].Commits != 3 {
		t.Fatalf("hotspots %+v", s.Hotspots)
	}

	if len(s.BusFiles) == 0 || s.BusFiles[0].Share != 100 {
		t.Fatalf("bus %+v", s.BusFiles)
	}

	total := 0
	for _, z := range s.Sizes {
		total += z.Count
	}

	if total != 3 || len(s.Hours) == 0 {
		t.Fatalf("sizes %+v hours %+v", s.Sizes, s.Hours)
	}

	path, err := s.WriteReport(t.TempDir(), "Report")
	if err != nil {
		t.Fatal(err)
	}

	body, _ := os.ReadFile(path) //nolint:gosec // reason: test reads back the report WriteReport just wrote under t.TempDir.
	if !strings.Contains(string(body), "Churn hotspots") {
		t.Fatal(string(body))
	}
}
