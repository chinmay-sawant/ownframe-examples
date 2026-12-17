package ui

import (
	"context"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/chinmay-sawant/ownframe-examples/git-client/gitcli"
)

func numberedLines(n int) string {
	var b strings.Builder
	for i := 1; i <= n; i++ {
		b.WriteString("line ")
		b.WriteString(strconv.Itoa(i))
		b.WriteByte('\n')
	}

	return b.String()
}

func findSideItem(t *testing.T, view View, pred func(SideItem) bool) SideItem {
	t.Helper()

	for _, item := range view.SideItems {
		if pred(item) {
			return item
		}
	}

	t.Fatalf("sidebar item not found in %+v", view.SideItems)

	return SideItem{}
}

func sideItemByID(t *testing.T, view View, id string) SideItem {
	t.Helper()

	return findSideItem(t, view, func(item SideItem) bool { return item.ID == id })
}

func TestWorkingTreeListsCountsAndStageUnstage(t *testing.T) {
	repo := newRepo(t)
	base := testTime()
	writeFile(t, repo, "keep.txt", "one\n")
	writeFile(t, repo, "gone.txt", "bye\n")
	writeFile(t, repo, "staged.txt", "base\n")
	g(t, repo, "add", "-A")
	commitAt(t, repo, base, "base")

	writeFile(t, repo, "keep.txt", "two\n")
	if err := os.Remove(filepath.Join(repo.Dir, "gone.txt")); err != nil {
		t.Fatal(err)
	}

	writeFile(t, repo, "staged.txt", "staged\n")
	g(t, repo, "add", "staged.txt")
	writeFile(t, repo, "staged.txt", "staged\nmore\n")
	writeFile(t, repo, "untracked.txt", "new\n")

	app := newTestApp(t, repo, "")
	app.now = func() time.Time { return base.Add(2 * time.Hour) }
	flush(t, app)

	view := app.View()
	stagedGroup := sideItemByID(t, view, "group-staged")
	unstagedGroup := sideItemByID(t, view, "group-unstaged")
	if stagedGroup.Text != "Staged (1)" || stagedGroup.Hint != "Unstage all" || string(stagedGroup.Action) != "unstage-all" {
		t.Fatalf("staged group = %+v", stagedGroup)
	}

	if unstagedGroup.Text != "Unstaged (4)" || unstagedGroup.Hint != "Stage all" || string(unstagedGroup.Action) != "stage-all" {
		t.Fatalf("unstaged group = %+v", unstagedGroup)
	}

	unstageAll := sideItemByID(t, view, "unstage-all")
	if unstageAll.Text != "Unstage all" || unstageAll.Class != "action" || string(unstageAll.Action) != "unstage-all" {
		t.Fatalf("unstage all row = %+v", unstageAll)
	}

	discardAll := sideItemByID(t, view, "discard-all")
	if discardAll.Text != "Discard all" || discardAll.Class != "action" || string(discardAll.Action) != "discard-all" {
		t.Fatalf("discard all row = %+v", discardAll)
	}

	if !boxHasText(t, app, "group-staged", "Staged (1)") || !boxHasText(t, app, "group-unstaged", "Unstaged (4)") {
		t.Fatal("counts missing from rendered sidebar")
	}

	stagedFile := findSideItem(t, view, func(item SideItem) bool {
		return item.File && item.Text == "staged.txt" && strings.HasPrefix(string(item.Action), "change:staged:")
	})
	if stagedFile.Status != "M" || stagedFile.StClass != "m" {
		t.Fatalf("staged file row = %+v", stagedFile)
	}

	unstaged := map[string]SideItem{}
	for _, item := range view.SideItems {
		if item.File && strings.HasPrefix(string(item.Action), "change:unstaged:") {
			unstaged[item.Text] = item
		}
	}

	wantStatus := map[string]string{"keep.txt": "M", "gone.txt": "D", "staged.txt": "M", "untracked.txt": "?"}
	if len(unstaged) != len(wantStatus) {
		t.Fatalf("unstaged files = %+v", unstaged)
	}

	for path, st := range wantStatus {
		if unstaged[path].Status != st {
			t.Fatalf("%s status = %q, want %q", path, unstaged[path].Status, st)
		}
	}

	// Open the file diff and stage it from the detail actions.
	clickID(t, app, unstaged["keep.txt"].ID)
	flush(t, app)
	if app.wtPath != "keep.txt" || app.wtStaged || !boxHasText(t, app, "wt-stage-file", "Stage file") {
		t.Fatalf("working view = path %q staged %v", app.wtPath, app.wtStaged)
	}

	clickID(t, app, "wt-stage-file")
	flush(t, app)
	if _, ok := app.fileInScope("keep.txt", true); !ok {
		t.Fatal("keep.txt not staged after stage file")
	}

	if _, ok := app.fileInScope("keep.txt", false); ok {
		t.Fatal("keep.txt still unstaged after stage file")
	}

	if app.wtPath != "keep.txt" || !app.wtStaged || !boxHasText(t, app, "wt-unstage-file", "Unstage file") {
		t.Fatalf("working view did not switch to staged: path %q staged %v", app.wtPath, app.wtStaged)
	}

	clickID(t, app, "wt-unstage-file")
	flush(t, app)
	if _, ok := app.fileInScope("keep.txt", false); !ok || app.wtStaged {
		t.Fatal("unstage file did not return keep.txt to unstaged")
	}

	// Stage everything from the group header, then unstage everything.
	clickID(t, app, "group-unstaged")
	flush(t, app)
	if len(app.status.Unstaged()) != 0 || len(app.status.Staged()) == 0 {
		t.Fatalf("after stage all staged=%d unstaged=%d", len(app.status.Staged()), len(app.status.Unstaged()))
	}

	clickID(t, app, "group-staged")
	flush(t, app)
	if len(app.status.Staged()) != 0 || len(app.status.Unstaged()) == 0 {
		t.Fatalf("after unstage all staged=%d unstaged=%d", len(app.status.Staged()), len(app.status.Unstaged()))
	}
}

func TestHunkStageUnstageAndDiscardConfirm(t *testing.T) {
	repo := newRepo(t)
	base := testTime()
	writeFile(t, repo, "f.txt", numberedLines(40))
	g(t, repo, "add", "-A")
	commitAt(t, repo, base, "base")

	edited := strings.Replace(numberedLines(40), "line 3\n", "line three\n", 1)
	edited = strings.Replace(edited, "line 37\n", "line thirty-seven\n", 1)
	writeFile(t, repo, "f.txt", edited)

	app := newTestApp(t, repo, "")
	app.now = func() time.Time { return base.Add(2 * time.Hour) }
	flush(t, app)
	ctx := context.Background()

	fRow := findSideItem(t, app.View(), func(item SideItem) bool {
		return item.File && item.Text == "f.txt" && strings.HasPrefix(string(item.Action), "change:unstaged:")
	})
	clickID(t, app, fRow.ID)
	flush(t, app)

	if !boxHasText(t, app, "wt-hunk-0-stage", "Stage hunk 1") || !boxHasText(t, app, "wt-hunk-1-discard", "Discard hunk 2") {
		t.Fatal("working diff missing hunk actions")
	}

	clickID(t, app, "wt-hunk-0-stage")
	flush(t, app)
	staged, err := repo.Diff(ctx, gitcli.DiffOptions{Staged: true})
	if err != nil || len(staged) != 1 || len(staged[0].Hunks) != 1 {
		t.Fatalf("staged diff after hunk stage = %+v, %v", staged, err)
	}

	work, err := repo.Diff(ctx, gitcli.DiffOptions{})
	if err != nil || len(work) != 1 || len(work[0].Hunks) != 1 {
		t.Fatalf("work diff after hunk stage = %+v, %v", work, err)
	}

	// Discard the remaining unstaged hunk after a confirm step.
	clickID(t, app, "wt-hunk-0-discard")
	if app.confirm == nil || !boxHasText(t, app, "confirm-yes", "Confirm discard") {
		t.Fatal("discard hunk did not ask for confirmation")
	}

	clickID(t, app, "confirm-no")
	if app.confirm != nil {
		t.Fatal("cancel did not clear the confirm prompt")
	}

	work, _ = repo.Diff(ctx, gitcli.DiffOptions{})
	if len(work) != 1 {
		t.Fatal("cancel discarded the hunk")
	}

	clickID(t, app, "wt-hunk-0-discard")
	clickID(t, app, "confirm-yes")
	flush(t, app)
	work, _ = repo.Diff(ctx, gitcli.DiffOptions{})
	if len(work) != 0 {
		t.Fatalf("work diff after hunk discard = %+v", work)
	}

	// Open the staged side of the file and unstage the staged hunk.
	view := app.View()
	stagedRow := findSideItem(t, view, func(item SideItem) bool {
		return item.File && item.Text == "f.txt" && strings.HasPrefix(string(item.Action), "change:staged:")
	})
	clickID(t, app, stagedRow.ID)
	flush(t, app)

	if !boxHasText(t, app, "wt-hunk-0-unstage", "Unstage hunk 1") {
		t.Fatal("staged working diff missing unstage hunk action")
	}

	clickID(t, app, "wt-hunk-0-unstage")
	flush(t, app)
	staged, _ = repo.Diff(ctx, gitcli.DiffOptions{Staged: true})
	work, _ = repo.Diff(ctx, gitcli.DiffOptions{})
	if len(staged) != 0 || len(work) != 1 {
		t.Fatalf("after hunk unstage staged=%+v work=%+v", staged, work)
	}
}

func TestDiscardFileConfirmAndCancel(t *testing.T) {
	repo := newRepo(t)
	base := testTime()
	writeFile(t, repo, "keep.txt", "original\n")
	g(t, repo, "add", "-A")
	commitAt(t, repo, base, "base")
	writeFile(t, repo, "keep.txt", "changed\n")

	app := newTestApp(t, repo, "")
	app.now = func() time.Time { return base.Add(time.Hour) }
	flush(t, app)

	row := findSideItem(t, app.View(), func(item SideItem) bool {
		return item.File && item.Text == "keep.txt"
	})
	clickID(t, app, row.ID)
	flush(t, app)
	clickID(t, app, "wt-discard-file")
	if app.confirm == nil || !boxHasText(t, app, "confirm-yes", "Confirm discard") {
		t.Fatal("discard file did not ask for confirmation")
	}

	clickID(t, app, "confirm-no")
	if app.confirm != nil {
		t.Fatal("cancel did not clear file confirm")
	}

	if got := readRepoFile(t, repo, "keep.txt"); got != "changed\n" {
		t.Fatalf("cancel changed file to %q", got)
	}

	clickID(t, app, "wt-discard-file")
	clickID(t, app, "confirm-yes")
	flush(t, app)
	if got := readRepoFile(t, repo, "keep.txt"); got != "original\n" {
		t.Fatalf("confirm did not discard file: %q", got)
	}

	if len(app.status.Unstaged()) != 0 || app.wtPath != "" {
		t.Fatalf("after discard unstaged=%d wtPath=%q", len(app.status.Unstaged()), app.wtPath)
	}
}

func TestDiscardAllConfirmAndCancel(t *testing.T) {
	repo := newRepo(t)
	base := testTime()
	writeFile(t, repo, "keep.txt", "original\n")
	g(t, repo, "add", "-A")
	commitAt(t, repo, base, "base")
	writeFile(t, repo, "keep.txt", "changed\n")

	app := newTestApp(t, repo, "")
	app.now = func() time.Time { return base.Add(time.Hour) }
	flush(t, app)

	view := app.View()
	header := -1
	rowAt := -1
	for i, item := range view.SideItems {
		if item.ID == "group-unstaged" {
			header = i
		}

		if item.ID == "discard-all" {
			rowAt = i
		}
	}

	row := sideItemByID(t, view, "discard-all")
	if header < 0 || rowAt != header+1 || row.Text != "Discard all" || string(row.Action) != "discard-all" {
		t.Fatalf("discard all row = %+v header %d row %d", row, header, rowAt)
	}

	clickID(t, app, "discard-all")
	if app.confirm == nil || !app.confirm.all || !boxHasText(t, app, "confirm-yes", "Confirm discard") {
		t.Fatal("discard all did not ask for confirmation")
	}

	if !displayHasText(t, app, "Discard all unstaged changes? This cannot be undone.") {
		t.Fatal("discard all prompt missing")
	}

	if got := readRepoFile(t, repo, "keep.txt"); got != "changed\n" {
		t.Fatalf("prompt changed file to %q", got)
	}

	clickID(t, app, "confirm-no")
	if app.confirm != nil {
		t.Fatal("cancel did not clear discard all confirm")
	}

	if got := readRepoFile(t, repo, "keep.txt"); got != "changed\n" {
		t.Fatalf("cancel changed file to %q", got)
	}

	clickID(t, app, "discard-all")
	clickID(t, app, "confirm-yes")
	flush(t, app)
	if app.statusErr != "" {
		t.Fatalf("discard all failed: %s", app.statusErr)
	}

	if got := readRepoFile(t, repo, "keep.txt"); got != "original\n" {
		t.Fatalf("confirm did not discard all: %q", got)
	}

	if len(app.status.Unstaged()) != 0 {
		t.Fatalf("after discard all unstaged=%d", len(app.status.Unstaged()))
	}
}

func readRepoFile(t *testing.T, repo *gitcli.Repo, name string) string {
	t.Helper()

	data, err := os.ReadFile(filepath.Join(repo.Dir, name)) //nolint:gosec // reason: test reads a file inside the temp repo it created
	if err != nil {
		t.Fatal(err)
	}

	return string(data)
}

func TestCommitBoxHintCommitAndAmend(t *testing.T) {
	repo := newRepo(t)
	base := testTime()
	writeFile(t, repo, "a.txt", "a\n")
	g(t, repo, "add", "-A")
	commitAt(t, repo, base, "base")
	writeFile(t, repo, "a.txt", "b\n")
	g(t, repo, "add", "a.txt")

	app := newTestApp(t, repo, "")
	app.now = func() time.Time { return base.Add(time.Hour) }
	flush(t, app)
	if !boxHasText(t, app, "commit-hint", "Subject 0/72") {
		t.Fatal("initial subject hint missing")
	}

	ctx := context.Background()
	clickBox(t, app, boxByID(t, app, "commit-subject"))
	long := strings.Repeat("a", 80)
	if err := app.page.Edit().Type(ctx, long); err != nil {
		t.Fatal(err)
	}

	if app.commitSubj != long || !app.View().SubjectWarn {
		t.Fatalf("typed subject len=%d warn=%v", len(app.commitSubj), app.View().SubjectWarn)
	}

	if !boxHasText(t, app, "commit-hint", "Subject 80/72") {
		t.Fatal("warning hint not redrawn")
	}

	if err := app.page.Edit().SelectAll(ctx); err != nil {
		t.Fatal(err)
	}

	if err := app.page.Edit().Type(ctx, "commit subject"); err != nil {
		t.Fatal(err)
	}

	clickBox(t, app, boxByID(t, app, "commit-body"))
	if err := app.page.Edit().Type(ctx, "commit body"); err != nil {
		t.Fatal(err)
	}

	clickID(t, app, "commit-btn")
	flush(t, app)
	if app.statusErr != "" {
		t.Fatalf("commit failed: %s", app.statusErr)
	}

	detail, err := repo.Show(ctx, "HEAD")
	if err != nil {
		t.Fatal(err)
	}

	if detail.Subject != "commit subject" || !strings.Contains(detail.Message, "commit body") {
		t.Fatalf("commit detail = %+v", detail)
	}

	if len(app.status.Unstaged()) != 0 || len(app.status.Staged()) != 0 {
		t.Fatalf("tree not clean after commit: %+v", app.status.Files)
	}

	if app.commitSubj != "" || app.View().CommitSubject != "" || app.View().SubjectHint != "Subject 0/72" {
		t.Fatalf("commit box not cleared: %q %q %q", app.commitSubj, app.View().CommitSubject, app.View().SubjectHint)
	}

	// Amend the last commit with a new subject.
	writeFile(t, repo, "a.txt", "c\n")
	g(t, repo, "add", "a.txt")
	clickAction(t, app, "amend-toggle")
	if !app.amend || !app.View().Amend {
		t.Fatal("amend toggle did not set")
	}

	clickBox(t, app, boxByID(t, app, "commit-subject"))
	if err := app.page.Edit().Type(ctx, "amended subject"); err != nil {
		t.Fatal(err)
	}

	clickID(t, app, "commit-btn")
	flush(t, app)
	detail, err = repo.Show(ctx, "HEAD")
	if err != nil {
		t.Fatal(err)
	}

	if detail.Subject != "amended subject" || app.amend {
		t.Fatalf("amend failed: subject=%q amend=%v", detail.Subject, app.amend)
	}

	commits, _ := repo.Log(ctx, gitcli.LogOptions{})
	if len(commits) != 2 {
		t.Fatalf("amend changed commit count to %d", len(commits))
	}

	// An empty subject is refused without committing.
	clickID(t, app, "commit-btn")
	if app.statusErr != "commit subject is empty" {
		t.Fatalf("empty subject status = %q", app.statusErr)
	}
}

func TestAutoRefreshUnchangedStatusDoesNotRedraw(t *testing.T) {
	repo := newRepo(t)
	base := testTime()
	writeFile(t, repo, "keep.txt", "original\n")
	g(t, repo, "add", "-A")
	commitAt(t, repo, base, "base")

	app := newTestApp(t, repo, "")
	app.now = func() time.Time { return base.Add(time.Hour) }
	flush(t, app)
	app.pollEvery = autoPollEvery
	app.lastPoll = time.Now().Add(-2 * autoPollEvery)

	redraws := app.page.Probe().Stats().Redraws
	loads := app.page.Probe().Stats().FullLayouts
	if err := app.page.Testing().Tick(context.Background()); err != nil {
		t.Fatal(err)
	}

	deadline := time.Now().Add(settleBudget)
	for {
		if err := app.page.Testing().Tick(context.Background()); err != nil {
			t.Fatal(err)
		}

		if app.work.idle() && len(app.work.out) == 0 {
			break
		}

		if time.Now().After(deadline) {
			t.Fatal("status poll did not settle")
		}

		time.Sleep(time.Millisecond)
	}

	if got := app.page.Probe().Stats().Redraws; got != redraws {
		t.Fatalf("unchanged status poll redrew: %d -> %d", redraws, got)
	}

	if got := app.page.Probe().Stats().FullLayouts; got != loads {
		t.Fatalf("unchanged status poll relaid out: %d -> %d", loads, got)
	}
}

func TestAutoRefreshDetectsWorkingTreeChange(t *testing.T) {
	repo := newRepo(t)
	base := testTime()
	writeFile(t, repo, "keep.txt", "original\n")
	g(t, repo, "add", "-A")
	commitAt(t, repo, base, "base")

	app := newTestApp(t, repo, "")
	app.now = func() time.Time { return base.Add(time.Hour) }
	flush(t, app)
	app.pollEvery = autoPollEvery
	app.lastPoll = time.Now().Add(-2 * autoPollEvery)

	writeFile(t, repo, "keep.txt", "external change\n")
	if err := app.page.Testing().Tick(context.Background()); err != nil {
		t.Fatal(err)
	}

	flush(t, app)
	if _, ok := app.fileInScope("keep.txt", false); !ok {
		t.Fatalf("auto refresh missed working tree change: %+v", app.status.Files)
	}

	if !boxHasText(t, app, "group-unstaged", "Unstaged (1)") {
		t.Fatal("auto refresh did not redraw counts")
	}
}

func TestDiscardUntrackedFile(t *testing.T) {
	repo := newRepo(t)
	base := testTime()
	writeFile(t, repo, "base.txt", "base\n")
	g(t, repo, "add", "-A")
	commitAt(t, repo, base, "base")
	writeFile(t, repo, "loose.txt", "temp\n")

	app := newTestApp(t, repo, "")
	app.now = func() time.Time { return base.Add(time.Hour) }
	flush(t, app)
	row := findSideItem(t, app.View(), func(item SideItem) bool {
		return item.File && item.Text == "loose.txt" && item.Status == "?"
	})
	clickID(t, app, row.ID)
	flush(t, app)
	clickID(t, app, "wt-discard-file")
	clickID(t, app, "confirm-yes")
	flush(t, app)

	if _, err := os.Stat(filepath.Join(repo.Dir, "loose.txt")); !os.IsNotExist(err) {
		t.Fatalf("untracked file still exists: %v", err)
	}
}

func TestSidebarWheelSkipsCommitBox(t *testing.T) {
	repo := newRepo(t)
	base := testTime()
	writeFile(t, repo, "a.txt", "a\n")
	g(t, repo, "add", "-A")
	commitAt(t, repo, base, "base")
	writeFile(t, repo, "a.txt", "b\n")

	app := newTestApp(t, repo, "")
	app.now = func() time.Time { return base.Add(time.Hour) }
	flush(t, app)
	lay := layoutFor(testWidth, testHeight)
	ctx := context.Background()

	// The commit box sits inside the sidebar rect; the wheel there must not
	// scroll the list underneath.
	took, err := app.onWheel(ctx, float64(lay.CommitBox.X+10), float64(lay.CommitBox.Y+10), 0, -1)
	if err != nil || took || app.sideScroll != 0 {
		t.Fatalf("wheel over commit box = took %v scroll %d err %v", took, app.sideScroll, err)
	}
}
