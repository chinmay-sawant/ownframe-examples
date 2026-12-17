package ui

import (
	"bytes"
	"context"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/chinmay-sawant/ownframe"
	"github.com/chinmay-sawant/ownframe-examples/git-client/gitcli"
)

const (
	testWidth    = 1000
	testHeight   = 700
	settleBudget = 5 * time.Second
)

// newRepo makes an empty repository in a temporary directory with fixed git
// identity and dates.
func newRepo(t *testing.T) *gitcli.Repo {
	t.Helper()

	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	t.Setenv("GIT_AUTHOR_NAME", "Ada")
	t.Setenv("GIT_AUTHOR_EMAIL", "ada@example.com")
	t.Setenv("GIT_COMMITTER_NAME", "Ada")
	t.Setenv("GIT_COMMITTER_EMAIL", "ada@example.com")

	r := &gitcli.Repo{Dir: t.TempDir()}
	g(t, r, "init", "-q", "-b", "main")

	return r
}

// g runs git in the repository and fails the test on error.
func g(t *testing.T, r *gitcli.Repo, args ...string) string {
	t.Helper()

	cmd := exec.CommandContext(context.Background(), "git", args...) //nolint:gosec // reason: test helper runs the fixed git binary on a temp repo
	cmd.Dir = r.Dir
	cmd.Env = append(os.Environ(), "LC_ALL=C", "GIT_PAGER=cat", "GIT_TERMINAL_PROMPT=0")

	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}

	return string(out)
}

// writeFile creates or replaces a file inside the repository.
func writeFile(t *testing.T, r *gitcli.Repo, name, content string) {
	t.Helper()

	path := filepath.Join(r.Dir, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

// commitAt records an empty commit with a fixed author date.
func commitAt(t *testing.T, r *gitcli.Repo, when time.Time, subject string, body ...string) string {
	t.Helper()

	date := when.Format(time.RFC3339)
	t.Setenv("GIT_AUTHOR_DATE", date)
	t.Setenv("GIT_COMMITTER_DATE", date)

	args := []string{"commit", "-q", "--allow-empty", "-m", subject}
	for _, b := range body {
		args = append(args, "-m", b)
	}

	g(t, r, args...)

	return strings.TrimSpace(g(t, r, "rev-parse", "HEAD"))
}

// testTime is a fixed base timestamp for commits and relative dates.
func testTime() time.Time {
	return time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
}

// newTestApp builds a screen over repo at a fixed size.
func newTestApp(t *testing.T, repo *gitcli.Repo, dataDir string) *App {
	t.Helper()

	if dataDir == "" {
		dataDir = t.TempDir()
	}

	app, err := New(context.Background(), Options{
		Repo:    repo,
		Width:   testWidth,
		Height:  testHeight,
		DataDir: dataDir,
	})
	if err != nil {
		t.Fatal(err)
	}

	app.pollEvery = 0
	t.Cleanup(func() { _ = app.Close() })

	return app
}

// flush drains worker results until the worker is idle and redraws.
func flush(t *testing.T, app *App) {
	t.Helper()

	deadline := time.Now().Add(settleBudget)
	for {
		if err := app.page.Testing().Tick(context.Background()); err != nil {
			t.Fatal(err)
		}

		if app.work.idle() && len(app.work.out) == 0 {
			break
		}

		if time.Now().After(deadline) {
			t.Fatal("worker did not settle")
		}

		time.Sleep(time.Millisecond)
	}

	if err := app.Redraw(context.Background()); err != nil {
		t.Fatal(err)
	}
}

// displayHasText reports whether any display operation contains want.
func displayHasText(t *testing.T, app *App, want string) bool {
	t.Helper()

	d := app.page.Probe().Display()
	if d == nil {
		t.Fatal("no display list")
	}

	for _, op := range d.Ops {
		if strings.Contains(op.Text, want) {
			return true
		}
	}

	return false
}

// boxHasText reports whether the element with id owns display text containing
// want.
func boxHasText(t *testing.T, app *App, id, want string) bool {
	t.Helper()

	box := boxByID(t, app, id)
	d := app.page.Probe().Display()
	if d == nil {
		t.Fatal("no display list")
	}

	owned := make(map[uint64]struct{}, len(box.OperationIDs))
	for _, opID := range box.OperationIDs {
		owned[opID] = struct{}{}
	}

	var text strings.Builder
	for i := range d.Ops {
		if _, ok := owned[d.Ops[i].ID]; ok {
			text.WriteString(d.Ops[i].Text)
		}
	}

	return strings.Contains(text.String(), want)
}

// boxByID returns one placed box by element id.
func boxByID(t *testing.T, app *App, id string) ownframe.Box {
	t.Helper()

	box, ok := app.page.BoxByID(id)
	if !ok {
		t.Fatalf("box %q not found", id)
	}

	return box
}

// clickBox clicks the centre of one box.
func clickBox(t *testing.T, app *App, box ownframe.Box) {
	t.Helper()

	if err := app.page.Click(context.Background(), box.X+box.W/2, box.Y+box.H/2); err != nil {
		t.Fatal(err)
	}
}

// clickID clicks the box with one element id.
func clickID(t *testing.T, app *App, id string) {
	t.Helper()

	clickBox(t, app, boxByID(t, app, id))
}

// clickAction clicks the first box with one data-action value.
func clickAction(t *testing.T, app *App, action string) {
	t.Helper()

	for _, box := range app.page.Boxes() {
		if box.Action == action {
			clickBox(t, app, box)

			return
		}
	}

	t.Fatalf("action %q not found", action)
}

// pressKey sends one key press to the page and requires no error.
func pressKey(t *testing.T, app *App, key string) {
	t.Helper()

	if err := app.page.Edit().KeyDown(context.Background(), key); err != nil {
		t.Fatal(err)
	}
}

// releaseKey sends one key release to the page.
func releaseKey(t *testing.T, app *App, key string) {
	t.Helper()

	if err := app.page.Edit().KeyUp(context.Background(), key); err != nil {
		t.Fatal(err)
	}
}

// pixel decodes the last PNG and returns one pixel.
func pixel(t *testing.T, app *App, x, y int) [3]uint8 {
	t.Helper()

	data := app.page.Probe().PNG()
	if len(data) == 0 {
		t.Fatal("no PNG")
	}

	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}

	b := img.Bounds()
	if x < b.Min.X || y < b.Min.Y || x >= b.Max.X || y >= b.Max.Y {
		t.Fatalf("pixel %d,%d outside %v", x, y, b)
	}

	r, g, bb, _ := img.At(b.Min.X+x, b.Min.Y+y).RGBA()

	return [3]uint8{uint8(r >> 8), uint8(g >> 8), uint8(bb >> 8)} //nolint:gosec // reason: RGBA>>8 yields 0-255 which always fits in uint8
}

// near reports whether two colors are within a tolerance per channel.
func near(a, b [3]uint8) bool {
	for i := range a {
		d := int(a[i]) - int(b[i])
		if d < -8 || d > 8 {
			return false
		}
	}

	return true
}
