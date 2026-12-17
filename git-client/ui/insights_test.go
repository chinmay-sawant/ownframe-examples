package ui

import (
	"strings"
	"testing"
	"time"

	"github.com/chinmay-sawant/ownframe-examples/git-client/gitcli"
)

func setAuthor(t *testing.T, name string) {
	t.Helper()

	email := strings.ToLower(name) + "@example.com"
	t.Setenv("GIT_AUTHOR_NAME", name)
	t.Setenv("GIT_AUTHOR_EMAIL", email)
	t.Setenv("GIT_COMMITTER_NAME", name)
	t.Setenv("GIT_COMMITTER_EMAIL", email)
}

func TestInsightsHeatmapAndContributors(t *testing.T) {
	repo := newRepo(t)
	base := testTime()

	setAuthor(t, "Ada")
	commitAt(t, repo, base, "ada 1")
	setAuthor(t, "Bob")
	commitAt(t, repo, base.Add(time.Hour), "bob 1")
	setAuthor(t, "Ada")
	commitAt(t, repo, base.Add(2*time.Hour), "ada 2")
	setAuthor(t, "Cy")
	commitAt(t, repo, base.Add(24*time.Hour), "cy 1")
	setAuthor(t, "Bob")
	commitAt(t, repo, base.Add(25*time.Hour), "bob 2")
	setAuthor(t, "Ada")
	commitAt(t, repo, base.Add(48*time.Hour), "ada 3")

	app := newTestApp(t, repo, "")
	app.now = func() time.Time { return base.Add(5 * 24 * time.Hour) }
	flush(t, app)
	clickAction(t, app, "insights")

	loading := app.View()
	if loading.Insights == nil {
		t.Fatal("insights view missing while the comparison loads")
	}

	if loading.Insights.Title != "" || len(loading.Insights.Bars) != 0 {
		t.Fatalf("insights loading painted content = %+v", loading.Insights)
	}

	if boxHasText(t, app, "detail", "Activity (last 53 weeks)") || boxHasText(t, app, "detail", "Ahead 0") {
		t.Fatal("loading insights painted the old heatmap or zero counts")
	}

	flush(t, app)
	view := app.View()
	if view.Insights == nil {
		t.Fatalf("insights after load = %+v", view.Insights)
	}

	ins := view.Insights
	if ins.Title != "Recent work" || ins.Section != "Who wrote it" {
		t.Fatalf("insights title = %q section = %q", ins.Title, ins.Section)
	}

	if len(ins.Bars) != 3 {
		t.Fatalf("author bars = %+v", ins.Bars)
	}

	if ins.Bars[0].Name != "Ada" || ins.Bars[0].Count != 3 ||
		ins.Bars[1].Name != "Bob" || ins.Bars[1].Count != 2 ||
		ins.Bars[2].Name != "Cy" || ins.Bars[2].Count != 1 {
		t.Fatalf("author order = %+v", ins.Bars)
	}

	if ins.Bars[0].BarW <= ins.Bars[1].BarW || ins.Bars[1].BarW <= ins.Bars[2].BarW || ins.Bars[2].BarW <= 0 {
		t.Fatalf("bar widths not descending: %+v", ins.Bars)
	}

	for _, want := range []string{"Recent work", "Who wrote it", "Ada", "Bob", "Cy", "No file changes in this range"} {
		if !boxHasText(t, app, "detail", want) {
			t.Fatalf("insights display missing %q", want)
		}
	}

	if boxHasText(t, app, "detail", "Activity (last 53 weeks)") {
		t.Fatal("heatmap title still rendered")
	}

	// Escape returns from the insights view.
	pressKey(t, app, "escape")
	if app.View().Insights != nil {
		t.Fatal("escape did not close insights")
	}
}

func TestInsightsPRScope(t *testing.T) {
	repo := newRepo(t)
	base := testTime()
	writeFile(t, repo, "a.go", "a\n")
	g(t, repo, "add", "-A")
	commitAt(t, repo, base, "main one")
	writeFile(t, repo, "b.go", "b\n")
	g(t, repo, "add", "-A")
	commitAt(t, repo, base.Add(time.Hour), "main two")

	g(t, repo, "switch", "-q", "-c", "feature")
	writeFile(t, repo, "c.go", "c\n")
	g(t, repo, "add", "-A")
	commitAt(t, repo, base.Add(2*time.Hour), "feature one")
	writeFile(t, repo, "d.html", "d\n")
	g(t, repo, "add", "-A")
	commitAt(t, repo, base.Add(3*time.Hour), "feature two")

	g(t, repo, "switch", "-q", "main")
	g(t, repo, "merge", "-q", "--no-ff", "-m", "Merge pull request #15 from ada/feature", "feature")

	app := newTestApp(t, repo, "")
	app.now = func() time.Time { return base.Add(5 * 24 * time.Hour) }
	flush(t, app)

	mergeAt := -1
	for i, commit := range app.commits {
		if commit.Subject == "Merge pull request #15 from ada/feature" {
			mergeAt = i
		}
	}

	if mergeAt < 0 {
		t.Fatal("merge commit was not loaded")
	}

	app.selIdx = mergeAt
	clickAction(t, app, "insights")
	flush(t, app)

	view := app.View()
	if view.Insights == nil || view.Insights.Title != "PR #15" {
		t.Fatalf("insights = %+v", view.Insights)
	}

	if view.Insights.Subtitle != "from ada/feature" {
		t.Fatalf("subtitle = %q", view.Insights.Subtitle)
	}

	if view.Insights.Section != "How this merges" {
		t.Fatalf("section = %q", view.Insights.Section)
	}

	if !boxHasText(t, app, "detail", "PR #15") || !boxHasText(t, app, "detail", "feature lands on") {
		t.Fatal("rendered insights missing the merge story")
	}
}

func TestCommitGraphLanesBadgesAndStats(t *testing.T) {
	repo := newRepo(t)
	base := testTime()
	writeFile(t, repo, "a.txt", "a\n")
	g(t, repo, "add", "-A")
	commitAt(t, repo, base, "base")

	g(t, repo, "switch", "-q", "-c", "feature")
	writeFile(t, repo, "b.txt", "b\n")
	writeFile(t, repo, "a.txt", "changed\n")
	g(t, repo, "add", "-A")
	commitAt(t, repo, base.Add(time.Hour), "feature work")

	g(t, repo, "switch", "-q", "main")
	writeFile(t, repo, "c.txt", "c\n")
	g(t, repo, "add", "-A")
	commitAt(t, repo, base.Add(2*time.Hour), "main work")

	g(t, repo, "merge", "-q", "--no-ff", "-m", "merge feature", "feature")
	g(t, repo, "tag", "v1")
	mergeHash := strings.TrimSpace(g(t, repo, "rev-parse", "HEAD"))

	app := newTestApp(t, repo, "")
	app.now = func() time.Time { return base.Add(3 * time.Hour) }
	flush(t, app)

	view := app.View()
	var mergeRow *RowView

	for i := range view.Rows {
		if view.Rows[i].Hash == mergeHash {
			mergeRow = &view.Rows[i]
		}
	}

	if mergeRow == nil || !mergeRow.Merge {
		t.Fatalf("merge row = %+v", mergeRow)
	}

	if mergeRow.GraphW <= LanePitch || len(mergeRow.Segs) == 0 {
		t.Fatalf("merge graph width=%d segs=%+v", mergeRow.GraphW, mergeRow.Segs)
	}

	if mergeRow.Added != 2 || mergeRow.Removed != 1 {
		t.Fatalf("merge row counts = +%d -%d, want +2 -1", mergeRow.Added, mergeRow.Removed)
	}

	if !boxHasText(t, app, "c-"+mergeHash, "+2") || !boxHasText(t, app, "c-"+mergeHash, "-1") {
		t.Fatal("merge added/removed counts missing beside the time in the history row")
	}

	if !strings.Contains(mergeRow.Label, "+2 added, -1 removed") {
		t.Fatalf("merge row label = %q", mergeRow.Label)
	}

	for _, seg := range mergeRow.Segs {
		if seg.Color < 0 || seg.Color >= paletteSize {
			t.Fatalf("segment color out of palette: %+v", seg)
		}
	}

	var haveHead, haveTag bool
	for _, badge := range mergeRow.Badges {
		haveHead = haveHead || (badge.Text == "main" && strings.Contains(badge.Class, "head"))
		haveTag = haveTag || (badge.Text == "v1" && strings.Contains(badge.Class, "tag"))
	}

	if !haveHead || !haveTag {
		t.Fatalf("merge badges = %+v", mergeRow.Badges)
	}

	if !boxHasText(t, app, "c-"+mergeHash, "main") || !boxHasText(t, app, "c-"+mergeHash, "v1") {
		t.Fatal("ref badges missing from rendered merge row")
	}

	laneColors := [paletteSize][3]uint8{
		{0x09, 0x69, 0xda}, {0x1a, 0x7f, 0x37}, {0xbf, 0x39, 0x89}, {0x9a, 0x67, 0x00},
		{0x82, 0x50, 0xdf}, {0xcf, 0x22, 0x2e}, {0x0a, 0x7e, 0x8c}, {0x6e, 0x77, 0x81},
	}
	x := view.History.X + 10 + mergeRow.DotX
	y := view.History.Y + mergeRow.Top + mergeRow.DotY
	if got := pixel(t, app, x, y); !near(got, laneColors[mergeRow.Color]) {
		t.Fatalf("merge dot pixel = %v, want lane color %v", got, laneColors[mergeRow.Color])
	}

	// Open main work and check its file stat bar row.
	pressKey(t, app, "j")
	pressKey(t, app, "j")
	if app.selectedHash() == "" {
		t.Fatal("no commit selected")
	}

	pressKey(t, app, "enter")
	flush(t, app)
	var fileRow *DetailLine
	for i := range app.View().DetailLines {
		if app.View().DetailLines[i].File && app.View().DetailLines[i].Text == "c.txt" {
			fileRow = &app.View().DetailLines[i]
		}
	}

	if fileRow == nil || fileRow.AddW == 0 || fileRow.Removed != 0 {
		t.Fatalf("stat bar row = %+v", fileRow)
	}

	if !boxHasText(t, app, fileRow.ID, "+1 -0") {
		t.Fatal("stat counts missing from rendered file row")
	}
}

func TestTrendLines(t *testing.T) {
	s := gitcli.ScopeStats{
		Weeks:    []gitcli.WeekTrend{{Week: "2026-W01", Commits: 1}, {Week: "2026-W02", Commits: 4}},
		Hotspots: []gitcli.Hotspot{{Path: "a.go", Commits: 3}},
		BusFiles: []gitcli.BusFile{{Path: "a.go", Author: "Ada", Share: 90}},
		Sizes:    []gitcli.SizeBucket{{Label: "1–10", Count: 2}},
		Hours:    []gitcli.HourCount{{Hour: 9, Count: 2}},
	}

	lines := trendLines(s)
	if len(lines) != 5 || !strings.Contains(lines[0], "█") {
		t.Fatalf("lines %q", lines)
	}
}
