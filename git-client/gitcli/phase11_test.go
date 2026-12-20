package gitcli

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"
)

func TestStashApplyPopDrop(t *testing.T) {
	ctx := context.Background()
	r := newRepo(t)
	write(t, r, "f.txt", "one\n")
	commitAll(t, r, 1, "base")
	write(t, r, "f.txt", "one\ntwo\n")
	g(t, r, "stash", "push", "-q", "-m", "wip")

	list, err := r.Stashes(ctx)
	if err != nil || len(list) != 1 || list[0].Ref != "stash@{0}" {
		t.Fatalf("stashes = %+v err=%v", list, err)
	}

	if err := r.StashApply(ctx, list[0].Ref); err != nil {
		t.Fatal(err)
	}

	if got := string(mustRead(t, r, "f.txt")); got != "one\ntwo\n" {
		t.Fatalf("applied file = %q", got)
	}

	kept, err := r.Stashes(ctx)
	if err != nil || len(kept) != 1 {
		t.Fatalf("stash after apply = %+v err=%v", kept, err)
	}

	g(t, r, "checkout", "--", "f.txt")
	if err := r.StashDrop(ctx, "stash@{0}"); err != nil {
		t.Fatal(err)
	}

	empty, err := r.Stashes(ctx)
	if err != nil || len(empty) != 0 {
		t.Fatalf("stash after drop = %+v err=%v", empty, err)
	}

	write(t, r, "f.txt", "one\nthree\n")
	g(t, r, "stash", "push", "-q", "-m", "again")
	popped, err := r.Stashes(ctx)
	if err != nil || len(popped) != 1 {
		t.Fatalf("stash before pop = %+v err=%v", popped, err)
	}

	if err := r.StashPop(ctx, popped[0].Ref); err != nil {
		t.Fatal(err)
	}

	after, err := r.Stashes(ctx)
	if err != nil || len(after) != 0 {
		t.Fatalf("stash after pop = %+v err=%v", after, err)
	}

	if got := string(mustRead(t, r, "f.txt")); got != "one\nthree\n" {
		t.Fatalf("popped file = %q", got)
	}

	if err := r.StashDrop(ctx, "nope"); err == nil {
		t.Fatal("bad stash ref was accepted")
	}
}

func TestBlameTwoAuthors(t *testing.T) {
	ctx := context.Background()
	r := newRepo(t)
	t.Setenv("GIT_AUTHOR_NAME", "Ada")
	t.Setenv("GIT_COMMITTER_NAME", "Ada")
	write(t, r, "a.txt", "one\n")
	commitAll(t, r, 1, "ada line")

	t.Setenv("GIT_AUTHOR_NAME", "Grace")
	t.Setenv("GIT_COMMITTER_NAME", "Grace")
	write(t, r, "a.txt", "one\ntwo\n")
	commitAll(t, r, 2, "grace line")

	lines, err := r.Blame(ctx, "HEAD", "a.txt")
	if err != nil {
		t.Fatal(err)
	}

	if len(lines) != 2 {
		t.Fatalf("blame lines = %+v", lines)
	}

	if lines[0].Author != "Ada" || lines[0].Line != 1 || lines[0].Text != "one" || len(lines[0].Hash) != 40 {
		t.Fatalf("line 1 = %+v", lines[0])
	}

	if lines[1].Author != "Grace" || lines[1].Line != 2 || lines[1].Text != "two" || lines[1].Hash == lines[0].Hash {
		t.Fatalf("line 2 = %+v", lines[1])
	}
}

func TestLogPathAndPickaxe(t *testing.T) {
	ctx := context.Background()
	r := newRepo(t)
	write(t, r, "a.txt", "alpha\n")
	commitAll(t, r, 1, "add a")
	write(t, r, "b.txt", "unique-needle-xyz\n")
	commitAll(t, r, 2, "add needle")
	write(t, r, "c.txt", "plain\n")
	commitAll(t, r, 3, "add plain")

	byPath, err := r.Log(ctx, LogOptions{Path: "a.txt"})
	if err != nil {
		t.Fatal(err)
	}

	if len(byPath) != 1 || byPath[0].Subject != "add a" {
		t.Fatalf("path log = %+v", subjects(byPath))
	}

	found, err := r.Log(ctx, LogOptions{Pickaxe: "unique-needle-xyz"})
	if err != nil {
		t.Fatal(err)
	}

	if len(found) != 1 || found[0].Subject != "add needle" {
		t.Fatalf("pickaxe log = %+v", subjects(found))
	}

	miss, err := r.Log(ctx, LogOptions{Pickaxe: "not-in-any-commit"})
	if err != nil {
		t.Fatal(err)
	}

	if len(miss) != 0 {
		t.Fatalf("unexpected pickaxe hits = %+v", subjects(miss))
	}
}

func TestCompareBranches(t *testing.T) {
	ctx := context.Background()
	r := newRepo(t)
	write(t, r, "base.txt", "base\n")
	commitAll(t, r, 1, "base")
	g(t, r, "switch", "-q", "-c", "feature")
	write(t, r, "feature.txt", "from feature\n")
	commitAll(t, r, 2, "feature work")
	g(t, r, "switch", "-q", "main")
	write(t, r, "main.txt", "from main\n")
	commitAll(t, r, 3, "main work")

	got, err := r.Compare(ctx, "main", "feature")
	if err != nil {
		t.Fatal(err)
	}

	if got.Left != "main" || got.Right != "feature" {
		t.Fatalf("refs = %+v", got)
	}

	subj := subjects(got.Commits)
	if len(subj) != 2 || !contains(subj, "feature work") || !contains(subj, "main work") || contains(subj, "base") {
		t.Fatalf("compare commits = %+v", subj)
	}

	var sawFeature bool
	for _, f := range got.Diffs {
		if f.Path() == "feature.txt" {
			sawFeature = true
		}
	}

	if !sawFeature {
		t.Fatalf("compare diffs = %+v", got.Diffs)
	}
}

func TestCherryPickAndRevert(t *testing.T) {
	ctx := context.Background()
	r := newRepo(t)
	write(t, r, "f.txt", "one\n")
	commitAll(t, r, 1, "base")
	base := strings.TrimSpace(g(t, r, "rev-parse", "HEAD"))
	write(t, r, "f.txt", "one\ntwo\n")
	commitAll(t, r, 2, "second")
	second := strings.TrimSpace(g(t, r, "rev-parse", "HEAD"))

	g(t, r, "switch", "-q", "-c", "side", base)
	if err := r.CherryPick(ctx, second); err != nil {
		t.Fatal(err)
	}

	if got := string(mustRead(t, r, "f.txt")); got != "one\ntwo\n" {
		t.Fatalf("cherry-picked file = %q", got)
	}

	g(t, r, "switch", "-q", "main")
	if err := r.Revert(ctx, second); err != nil {
		t.Fatal(err)
	}

	if got := string(mustRead(t, r, "f.txt")); got != "one\n" {
		t.Fatalf("reverted file = %q", got)
	}

	log, err := r.Log(ctx, LogOptions{Rev: "main", Max: 1})
	if err != nil || len(log) != 1 || !strings.Contains(log[0].Subject, "Revert") {
		t.Fatalf("revert log = %+v err=%v", log, err)
	}
}

func TestCreateAndDeleteTag(t *testing.T) {
	ctx := context.Background()
	r := newRepo(t)
	write(t, r, "f.txt", "one\n")
	commitAll(t, r, 1, "base")
	hash := strings.TrimSpace(g(t, r, "rev-parse", "HEAD"))

	if err := r.CreateTag(ctx, "  ", hash); !errors.Is(err, ErrEmptyTag) {
		t.Fatalf("empty tag err = %v", err)
	}

	if err := r.CreateTag(ctx, "v1", hash); err != nil {
		t.Fatal(err)
	}

	if !hasTag(t, r, "v1") {
		t.Fatal("tag v1 missing")
	}

	if err := r.DeleteTag(ctx, "v1"); err != nil {
		t.Fatal(err)
	}

	if hasTag(t, r, "v1") {
		t.Fatal("tag v1 still present")
	}

	if err := r.DeleteTag(ctx, ""); !errors.Is(err, ErrEmptyTag) {
		t.Fatalf("empty delete err = %v", err)
	}
}

func TestFormatPatchContainsSubjectAndSavePath(t *testing.T) {
	ctx := context.Background()
	r := newRepo(t)
	write(t, r, "f.txt", "hello\n")
	commitAll(t, r, 1, "add file")
	hash := strings.TrimSpace(g(t, r, "rev-parse", "HEAD"))

	patch, err := r.FormatPatch(ctx, hash)
	if err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(patch, "add file") {
		t.Fatalf("patch missing subject:\n%s", patch)
	}

	path, err := r.SavePatch(ctx, hash)
	if err != nil {
		t.Fatal(err)
	}

	if !strings.HasSuffix(path, hash+".patch") || !strings.Contains(path, ".git") {
		t.Fatalf("save path = %q", path)
	}

	data, err := os.ReadFile(path) //nolint:gosec // reason: test reads back the patch SavePatch just wrote under the temp repo.
	if err != nil {
		t.Fatal(err)
	}

	if string(data) != patch {
		t.Fatal("saved patch does not match FormatPatch")
	}
}

func mustRead(t *testing.T, r *Repo, name string) []byte {
	t.Helper()

	data, err := os.ReadFile(r.Dir + "/" + name) //nolint:gosec // reason: test helper reads a fixed name inside the temp repo.
	if err != nil {
		t.Fatal(err)
	}

	return data
}

func subjects(commits []Commit) []string {
	out := make([]string, 0, len(commits))
	for _, c := range commits {
		out = append(out, c.Subject)
	}

	return out
}

func contains(list []string, want string) bool {
	for _, s := range list {
		if s == want {
			return true
		}
	}

	return false
}

func hasTag(t *testing.T, r *Repo, name string) bool {
	t.Helper()

	branches, err := r.Branches(context.Background())
	if err != nil {
		t.Fatal(err)
	}

	for _, b := range branches {
		if b.Kind == RefTag && b.Name == name {
			return true
		}
	}

	return false
}
