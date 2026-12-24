//go:build !js

package main

import (
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/chinmay-sawant/ownframe"
)

func TestWorkspacePanel(t *testing.T) {
	ownframe.UseMemory(true)
	top := t.TempDir()
	dir := filepath.Join(top, "files")
	outside := filepath.Join(top, "outside")
	must(t, os.MkdirAll(filepath.Join(dir, "sub", "deep"), dirPerm))
	must(t, os.MkdirAll(outside, dirPerm))
	must(t, os.MkdirAll(filepath.Join(dir, "empty"), dirPerm))
	write := func(rel, text string) {
		t.Helper()
		must(t, os.WriteFile(filepath.Join(dir, filepath.FromSlash(rel)), []byte(text), filePerm))
	}
	write("a.go", "package a\n")
	write("sub/a.go", "package sub\n")
	write("sub/deep/a very long file name that cannot possibly fit in the panel.md", "x")
	write(".hidden", "x")
	must(t, os.Symlink(outside, filepath.Join(dir, "link")))

	a, err := newApp(dir)
	must(t, err)
	ctx := t.Context()
	a.page.SetSize(1280, 820)
	must(t, a.redraw(ctx))

	paths := func() string {
		var out []string
		for _, r := range a.ws.rows {
			out = append(out, r.path)
		}
		return strings.Join(out, " ")
	}
	id := func(rel string) string {
		t.Helper()
		i := slices.IndexFunc(a.ws.rows, func(r wsRow) bool { return r.path == rel })
		if i < 0 {
			t.Fatalf("no row %s in %s", rel, paths())
		}
		if a.ws.rows[i].dir {
			return "ws-dir-" + strconv.Itoa(i)
		}
		return "file-" + strconv.Itoa(i)
	}
	click := func(element string) {
		t.Helper()
		b, ok := a.page.BoxByID(element)
		if !ok {
			t.Fatalf("no %s", element)
		}
		must(t, a.page.Click(ctx, b.X+b.W/2, b.Y+b.H/2))
	}
	// pick right-clicks an element and clicks a row of its menu.
	pick := func(element, label string) {
		t.Helper()
		b, ok := a.page.BoxByID(element)
		if !ok {
			t.Fatalf("no %s", element)
		}
		x, y := b.X+b.W/2, b.Y+b.H/2
		if element == "ws-panel" {
			y = b.Y + b.H - 20
		}
		a.contextTarget(element)
		a.presentMenu(int(x), int(y), nil)
		if a.ctx == nil {
			t.Fatalf("no menu on %s (%q)", element, a.ctxID)
		}
		i := slices.IndexFunc(a.ctx.items, func(m menuItem) bool { return m.label == label })
		if i < 0 {
			t.Fatalf("no %q on %s", label, a.ctxID)
		}
		click("ctx-" + strconv.Itoa(i))
	}
	shot := func(name string) {
		if out := os.Getenv("OWN_NOTES_PREVIEW"); out != "" {
			must(t, os.WriteFile(filepath.Join(out, name), a.page.Probe().PNG(), 0o600)) //nolint:gosec // the developer names the folder
		}
	}

	if got := paths(); got != "empty sub a.go" {
		t.Fatalf("rows %q", got)
	}
	click(id("sub"))
	click(id("sub/deep"))
	click(id("sub/a.go"))
	if a.doc().path != filepath.Join(dir, "sub", "a.go") {
		t.Fatalf("opened %q", a.doc().path)
	}
	shot("tree.png")

	// Rename a folder: the open tab follows and the tree stays expanded.
	pick(id("sub"), "Rename...")
	a.field = "a.go"
	must(t, a.ok(ctx))
	if a.dialog != "wsname" || a.message == "" {
		t.Fatalf("rename over a file: %q %q", a.dialog, a.message)
	}
	for _, bad := range []string{"..", "../x", `a\b`, "x/y", ".x", ""} {
		a.field = bad
		must(t, a.ok(ctx))
		if a.dialog != "wsname" {
			t.Fatalf("accepted %q", bad)
		}
	}
	a.field = "lib"
	must(t, a.ok(ctx))
	if a.doc().path != filepath.Join(dir, "lib", "a.go") || !strings.Contains(paths(), "lib/deep/") {
		t.Fatalf("after rename: %q, rows %q", a.doc().path, paths())
	}

	// New files are never made over old ones.
	pick(id("lib"), "New File...")
	a.field = "a.go"
	must(t, a.ok(ctx))
	if data, _ := os.ReadFile(filepath.Join(dir, "lib", "a.go")); string(data) != "package sub\n" || a.dialog != "wsname" { //nolint:gosec // a test path
		t.Fatalf("overwritten: %q", data)
	}
	a.field = "n.txt"
	must(t, a.ok(ctx))
	if a.doc().name != "n.txt" || a.dialog != "" {
		t.Fatalf("new file: %q %q", a.doc().name, a.message)
	}
	pick("ws-panel", "New Folder...")
	shot("dialog.png")
	a.field = "made"
	must(t, a.ok(ctx))
	id("made")

	pick(id("lib"), "Delete")
	must(t, a.ok(ctx))
	if a.dialog != "error" {
		t.Fatal("deleted a folder with files in it")
	}
	must(t, a.dismiss(ctx))
	pick(id("made"), "Delete")
	must(t, a.ok(ctx))
	if strings.Contains(paths(), "made") {
		t.Fatal("empty folder not deleted")
	}

	// Deleting an open file keeps its text.
	pick(id("lib/a.go"), "Delete")
	shot("delete.png")
	must(t, a.ok(ctx))
	i := slices.IndexFunc(a.docs, func(d *doc) bool { return d.path == filepath.Join(dir, "lib", "a.go") })
	if i < 0 || !a.docs[i].dirty() || a.docs[i].text() != "package sub\n" {
		t.Fatalf("lost the text of a deleted file (%d)", i)
	}

	pick(id("a.go"), "Copy Full Path")
	if a.clipboard != filepath.Join(dir, "a.go") {
		t.Fatalf("clipboard %q", a.clipboard)
	}
	pick(id("a.go"), "Open")
	pick("ws-panel", "Collapse All")
	if got := paths(); got != "empty lib a.go" {
		t.Fatalf("collapsed %q", got)
	}
	pick("ws-panel", "Expand All")
	id("lib/n.txt")
	shot("expanded.png")
	a.contextTarget("ws-panel")
	a.presentMenu(100, 200, nil)
	shot("menu.png")
	a.ctx = nil

	// Changes made outside the app show up on the next poll.
	tick := func() { t.Helper(); a.ws.next = time.Time{}; must(t, a.wsTick(ctx)) }
	write("lib/outside.txt", "x")
	tick()
	id("lib/outside.txt")
	must(t, os.Remove(filepath.Join(dir, "a.go")))
	tick()
	d := a.doc()
	if d.name != "a.go" || !d.dirty() || strings.Contains(" "+paths()+" ", " a.go ") {
		t.Fatalf("vanished file: %q dirty=%v", paths(), d.dirty())
	}
	write("a.go", "package a\n")
	tick()
	if d.dirty() {
		t.Fatal("a file that came back unchanged is still unsaved")
	}
	must(t, os.RemoveAll(filepath.Join(dir, "lib")))
	tick()
	if got := paths(); got != "empty a.go" {
		t.Fatalf("rows %q", got)
	}

	// More rows than fit: the wheel scrolls, and stops at the end.
	for i := range 80 {
		write("z"+strconv.Itoa(i+100)+".txt", "x")
	}
	tick()
	for range 40 {
		handled, err := a.wheel(ctx, 50, 300, 0, -1)
		must(t, err)
		if !handled {
			t.Fatal("wheel not taken")
		}
	}
	id("z179.txt")
	click(id("z179.txt"))
	if a.doc().name != "z179.txt" {
		t.Fatalf("opened %q", a.doc().name)
	}
	shot("scrolled.png")

	must(t, os.Chmod(filepath.Join(dir, "empty"), 0))
	defer func() { _ = os.Chmod(filepath.Join(dir, "empty"), dirPerm) }()
	a.ws.top, a.ws.open = 0, nil
	a.wsRefresh()
	must(t, a.redraw(ctx))
	if os.Getuid() != 0 {
		click(id("empty"))
		if a.dialog != "error" {
			t.Fatal("an unreadable folder must say so")
		}
		shot("error.png")
	}
}
