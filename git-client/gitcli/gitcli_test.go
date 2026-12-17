package gitcli

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseStatusFixture(t *testing.T) {
	out := "# branch.oid abc123\x00# branch.head main\x00# branch.upstream origin/main\x00# branch.ab +2 -1\x00" +
		"1 M. N... 100644 100644 100644 aaa bbb staged.go\x00" +
		"1 .M N... 100644 100644 100644 aaa bbb work.go\x00" +
		"2 R. N... 100644 100644 100644 aaa bbb R100 new.go\x00old.go\x00" +
		"? notes.txt\x00"

	st := ParseStatus(out)
	if st.Branch != "main" || st.Upstream != "origin/main" || st.Ahead != 2 || st.Behind != 1 {
		t.Fatalf("header = %+v", st)
	}

	if len(st.Files) != 4 {
		t.Fatalf("files = %+v", st.Files)
	}

	if st.Files[2].Path != "new.go" || st.Files[2].OrigPath != "old.go" {
		t.Fatalf("rename = %+v", st.Files[2])
	}

	if got := len(st.Staged()); got != 2 {
		t.Fatalf("staged = %d, want 2", got)
	}

	if got := len(st.Unstaged()); got != 2 {
		t.Fatalf("unstaged = %d, want 2 (work.go and the untracked file)", got)
	}
}

func TestStatusOnRealRepo(t *testing.T) {
	ctx := context.Background()
	r := newRepo(t)
	write(t, r, "a.txt", lines(3))
	commitAll(t, r, 1, "first")

	write(t, r, "a.txt", lines(4))
	write(t, r, "new.txt", "x\n")
	write(t, r, "staged.txt", "y\n")
	g(t, r, "add", "staged.txt")

	st, err := r.Status(ctx)
	if err != nil {
		t.Fatal(err)
	}

	if st.Branch != "main" || st.Detached {
		t.Fatalf("branch = %q detached=%v", st.Branch, st.Detached)
	}

	if len(st.Staged()) != 1 || st.Staged()[0].Path != "staged.txt" {
		t.Fatalf("staged = %+v", st.Staged())
	}

	if len(st.Unstaged()) != 2 {
		t.Fatalf("unstaged = %+v", st.Unstaged())
	}
}

func TestStageUnstageBeforeFirstCommit(t *testing.T) {
	ctx := context.Background()
	r := newRepo(t)
	write(t, r, "a.txt", "a\n")

	if err := r.Stage(ctx, "a.txt"); err != nil {
		t.Fatal(err)
	}

	st, _ := r.Status(ctx)
	if len(st.Staged()) != 1 {
		t.Fatalf("after stage: %+v", st.Files)
	}

	if err := r.Unstage(ctx, "a.txt"); err != nil {
		t.Fatal(err)
	}

	st, _ = r.Status(ctx)
	if len(st.Staged()) != 0 || !st.Files[0].Untracked() {
		t.Fatalf("after unstage: %+v", st.Files)
	}
}

func TestLogMergeAndRefs(t *testing.T) {
	ctx := context.Background()
	r := newRepo(t)
	write(t, r, "a.txt", "1\n")
	commitAll(t, r, 1, "root")
	g(t, r, "switch", "-q", "-c", "feature")
	write(t, r, "b.txt", "b\n")
	write(t, r, "a.txt", "one\n")
	commitAll(t, r, 2, "feature work")
	g(t, r, "switch", "-q", "main")
	write(t, r, "c.txt", "c\n")
	commitAll(t, r, 3, "main work")
	g(t, r, "merge", "-q", "--no-ff", "-m", "merge feature", "feature")
	g(t, r, "tag", "v1")

	log, err := r.Log(ctx, LogOptions{})
	if err != nil {
		t.Fatal(err)
	}

	if len(log) != 4 {
		t.Fatalf("commits = %d, want 4", len(log))
	}

	top := log[0]
	if top.Subject != "merge feature" || len(top.Parents) != 2 {
		t.Fatalf("top = %+v", top)
	}

	if top.Added != 2 || top.Removed != 1 {
		t.Fatalf("merge counts = +%d -%d, want +2 -1", top.Added, top.Removed)
	}

	bySubject := map[string]Commit{}
	for _, c := range log {
		bySubject[c.Subject] = c
	}

	if c := bySubject["feature work"]; c.Added != 2 || c.Removed != 1 {
		t.Fatalf("feature counts = +%d -%d, want +2 -1", c.Added, c.Removed)
	}

	if c := bySubject["root"]; c.Added != 1 || c.Removed != 0 {
		t.Fatalf("root counts = +%d -%d, want +1 -0", c.Added, c.Removed)
	}

	if c := bySubject["main work"]; c.Added != 1 || c.Removed != 0 {
		t.Fatalf("main counts = +%d -%d, want +1 -0", c.Added, c.Removed)
	}

	var head, tag bool

	for _, ref := range top.Refs {
		head = head || (ref.Name == "main" && ref.Head && ref.Kind == RefLocal)
		tag = tag || (ref.Name == "v1" && ref.Kind == RefTag)
	}

	if !head || !tag {
		t.Fatalf("refs = %+v", top.Refs)
	}

	if len(log[len(log)-1].Parents) != 0 {
		t.Fatalf("root has parents: %+v", log[len(log)-1])
	}

	page2, err := r.Log(ctx, LogOptions{Max: 2, Skip: 2})
	if err != nil || len(page2) != 2 {
		t.Fatalf("page 2 = %d, %v", len(page2), err)
	}

	byAuthor, _ := r.Log(ctx, LogOptions{Author: "nobody"})
	if len(byAuthor) != 0 {
		t.Fatalf("author filter kept %d", len(byAuthor))
	}
}

func TestLogEmptyRepo(t *testing.T) {
	log, err := newRepo(t).Log(context.Background(), LogOptions{})
	if err != nil || len(log) != 0 {
		t.Fatalf("empty repo log = %v, %v", log, err)
	}
}

func TestBranches(t *testing.T) {
	ctx := context.Background()
	r := newRepo(t)
	write(t, r, "a.txt", "1\n")
	commitAll(t, r, 1, "root")
	g(t, r, "branch", "dev")
	g(t, r, "tag", "v0.1")

	branches, err := r.Branches(ctx)
	if err != nil {
		t.Fatal(err)
	}

	seen := map[string]Branch{}
	for _, b := range branches {
		seen[b.Name] = b
	}

	if !seen["main"].Current || seen["dev"].Kind != RefLocal || seen["v0.1"].Kind != RefTag {
		t.Fatalf("branches = %+v", branches)
	}

	if err := r.Checkout(ctx, "dev"); err != nil {
		t.Fatal(err)
	}

	st, _ := r.Status(ctx)
	if st.Branch != "dev" {
		t.Fatalf("branch after checkout = %q", st.Branch)
	}
}

func TestDiffKinds(t *testing.T) {
	ctx := context.Background()
	r := newRepo(t)
	write(t, r, "keep.txt", lines(20))
	write(t, r, "gone.txt", "bye\n")
	write(t, r, "old-name.txt", lines(30))
	commitAll(t, r, 1, "base")

	write(t, r, "keep.txt", strings.Replace(lines(20), "line 10\n", "line ten\n", 1))
	write(t, r, "added.txt", "new\n")
	g(t, r, "rm", "-q", "gone.txt")
	g(t, r, "mv", "old-name.txt", "new-name.txt")
	commitAll(t, r, 2, "change")

	files, err := r.Diff(ctx, DiffOptions{Commit: "HEAD"})
	if err != nil {
		t.Fatal(err)
	}

	got := map[string]FileDiff{}
	for _, f := range files {
		got[f.Path()] = f
	}

	if got["keep.txt"].Status != 'M' || got["keep.txt"].Added != 1 || got["keep.txt"].Removed != 1 {
		t.Fatalf("keep.txt = %+v", got["keep.txt"])
	}

	if got["added.txt"].Status != 'A' || got["gone.txt"].Status != 'D' {
		t.Fatalf("added/gone = %+v / %+v", got["added.txt"], got["gone.txt"])
	}

	if rn := got["new-name.txt"]; rn.Status != 'R' || rn.OldPath != "old-name.txt" {
		t.Fatalf("rename = %+v", rn)
	}

	h := got["keep.txt"].Hunks[0]
	var del, add Line

	for _, l := range h.Lines {
		switch l.Kind {
		case '-':
			del = l
		case '+':
			add = l
		}
	}

	if del.Old != 10 || add.New != 10 || del.Text != "line 10" {
		t.Fatalf("line numbers: del=%+v add=%+v", del, add)
	}
}

func TestDiffBinaryAndUntracked(t *testing.T) {
	ctx := context.Background()
	r := newRepo(t)
	write(t, r, "a.txt", "a\n")
	commitAll(t, r, 1, "base")
	write(t, r, "img.bin", "\x00\x01\x02\x03")
	g(t, r, "add", "img.bin")

	files, err := r.Diff(ctx, DiffOptions{Staged: true})
	if err != nil || len(files) != 1 || !files[0].Binary {
		t.Fatalf("binary diff = %+v, %v", files, err)
	}

	write(t, r, "loose.txt", "one\ntwo\n")

	files, err = r.DiffUntracked(ctx, "loose.txt")
	if err != nil || len(files) != 1 || files[0].Status != 'A' || files[0].Added != 2 {
		t.Fatalf("untracked diff = %+v, %v", files, err)
	}
}

func TestHunkStaging(t *testing.T) {
	ctx := context.Background()
	r := newRepo(t)
	write(t, r, "f.txt", lines(40))
	commitAll(t, r, 1, "base")

	edited := strings.Replace(lines(40), "line 3\n", "line three\n", 1)
	edited = strings.Replace(edited, "line 37\n", "line thirty-seven\n", 1)
	write(t, r, "f.txt", edited)

	files, err := r.Diff(ctx, DiffOptions{})
	if err != nil || len(files) != 1 || len(files[0].Hunks) != 2 {
		t.Fatalf("want one file with two hunks, got %+v, %v", files, err)
	}

	if err := r.ApplyPatch(ctx, files[0].Patch(0), false); err != nil {
		t.Fatal(err)
	}

	staged, _ := r.Diff(ctx, DiffOptions{Staged: true})
	work, _ := r.Diff(ctx, DiffOptions{})

	if len(staged) != 1 || len(staged[0].Hunks) != 1 || len(work) != 1 || len(work[0].Hunks) != 1 {
		t.Fatalf("staged=%+v work=%+v", staged, work)
	}

	if staged[0].Hunks[0].Lines[len(staged[0].Hunks[0].Lines)/2].Text == "" {
		t.Fatal("staged hunk lost its lines")
	}

	if err := r.ApplyPatch(ctx, staged[0].Patch(0), true); err != nil {
		t.Fatal(err)
	}

	staged, _ = r.Diff(ctx, DiffOptions{Staged: true})
	if len(staged) != 0 {
		t.Fatalf("hunk still staged: %+v", staged)
	}
}

func TestCommitAmendDiscard(t *testing.T) {
	ctx := context.Background()
	r := newRepo(t)
	write(t, r, "a.txt", "a\n")
	commitAll(t, r, 1, "base")

	if err := r.Commit(ctx, "  \n", false); !errors.Is(err, ErrEmptyMessage) {
		t.Fatalf("empty message err = %v", err)
	}

	write(t, r, "b.txt", "b\n")

	if err := r.Stage(ctx, "b.txt"); err != nil {
		t.Fatal(err)
	}

	if err := r.Commit(ctx, "add b\n\nlonger body", false); err != nil {
		t.Fatal(err)
	}

	if err := r.Commit(ctx, "add b, reworded", true); err != nil {
		t.Fatal(err)
	}

	log, _ := r.Log(ctx, LogOptions{})
	if len(log) != 2 || log[0].Subject != "add b, reworded" {
		t.Fatalf("log after amend = %+v", log)
	}

	d, err := r.Show(ctx, "HEAD")
	if err != nil || d.Message != "add b, reworded" || d.Committer != "Ada" {
		t.Fatalf("show = %+v, %v", d, err)
	}

	write(t, r, "a.txt", "changed\n")
	write(t, r, "junk.txt", "junk\n")

	if err := r.Discard(ctx, "a.txt", false); err != nil {
		t.Fatal(err)
	}

	if err := r.Discard(ctx, "junk.txt", true); err != nil {
		t.Fatal(err)
	}

	st, _ := r.Status(ctx)
	if len(st.Files) != 0 {
		t.Fatalf("tree not clean: %+v", st.Files)
	}
}

func TestDiscardAll(t *testing.T) {
	ctx := context.Background()
	r := newRepo(t)
	write(t, r, "tracked.txt", "base\n")
	write(t, r, "staged.txt", "base\n")
	write(t, r, ".gitignore", "*.log\n")
	commitAll(t, r, 1, "base")

	write(t, r, "tracked.txt", "edited\n")
	write(t, r, "staged.txt", "indexed\n")
	g(t, r, "add", "staged.txt")
	write(t, r, "loose.txt", "temp\n")
	write(t, r, "keep.log", "ignored\n")

	if err := r.DiscardAll(ctx); err != nil {
		t.Fatal(err)
	}

	if got := readTestFile(t, r, "tracked.txt"); got != "base\n" {
		t.Fatalf("tracked edit = %q", got)
	}

	if _, err := os.Stat(filepath.Join(r.Dir, "loose.txt")); !os.IsNotExist(err) {
		t.Fatalf("untracked file still present: %v", err)
	}

	if got := readTestFile(t, r, "keep.log"); got != "ignored\n" {
		t.Fatalf("ignored file = %q", got)
	}

	if got := readTestFile(t, r, "staged.txt"); got != "indexed\n" {
		t.Fatalf("staged worktree = %q", got)
	}

	st, err := r.Status(ctx)
	if err != nil {
		t.Fatal(err)
	}

	if len(st.Files) != 1 || st.Files[0].Path != "staged.txt" || !st.Files[0].Staged() || st.Files[0].Unstaged() {
		t.Fatalf("status after discard all = %+v", st.Files)
	}
}

func readTestFile(t *testing.T, r *Repo, name string) string {
	t.Helper()

	data, err := os.ReadFile(filepath.Join(r.Dir, name)) //nolint:gosec // reason: reads a file in the temp repo
	if err != nil {
		t.Fatal(err)
	}

	return string(data)
}

func TestErrorCarriesStderr(t *testing.T) {
	r := newRepo(t)

	err := r.Checkout(context.Background(), "no-such-branch")

	var ge *Error
	if !errors.As(err, &ge) || !strings.Contains(ge.Stderr, "no-such-branch") {
		t.Fatalf("err = %v", err)
	}
}

func TestOpenFindsTopLevel(t *testing.T) {
	r := newRepo(t)
	write(t, r, "sub/a.txt", "a\n")

	got, err := Open(context.Background(), r.Dir+"/sub")
	if err != nil {
		t.Fatal(err)
	}

	want, _ := filepath.EvalSymlinks(r.Dir)

	have, _ := filepath.EvalSymlinks(got.Dir)
	if have != want {
		t.Fatalf("top level = %q, want %q", have, want)
	}
}
