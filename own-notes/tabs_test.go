//go:build !js

package main

import (
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/chinmay-sawant/ownframe"
)

// Tests must not touch the desktop clipboard.
func init() { ownframe.UseMemory(true) }

type ui struct {
	t *testing.T
	a *app
}

func newUI(t *testing.T) ui {
	t.Helper()
	a, err := newApp(filepath.Join(t.TempDir(), "files"))
	must(t, err)
	a.page.SetSize(1280, 820)
	must(t, a.redraw(t.Context()))
	return ui{t, a}
}

func (u ui) center(id string) (float64, float64) {
	u.t.Helper()
	b, ok := u.a.page.BoxByID(id)
	if !ok {
		u.t.Fatalf("no %s", id)
	}
	return b.X + b.W/2, b.Y + b.H/2
}

func (u ui) click(id string) {
	u.t.Helper()
	x, y := u.center(id)
	u.clickAt(x, y)
}

// clickAt presses and releases, as the window does.
func (u ui) clickAt(x, y float64) {
	u.t.Helper()
	_, err := u.a.page.Testing().BeginDrag(u.t.Context(), x, y)
	must(u.t, err)
	must(u.t, u.a.page.Testing().EndDrag(u.t.Context()))
	must(u.t, u.a.page.Click(u.t.Context(), x, y))
}

// rightAt is a right click on the element id: the window asks for rows, then
// lets the page draw at the pointer.
func (u ui) rightAt(id string, x, y float64) {
	u.t.Helper()
	items := u.a.contextTarget(id)
	if !u.a.presentMenu(int(x), int(y), items) {
		u.t.Fatal("the engine would paint its own menu")
	}
}

func (u ui) right(id string) {
	u.t.Helper()
	x, y := u.center(id)
	u.rightAt(id, x, y)
}

// row finds a row of the open right-click menu.
func (u ui) row(label string) (int, menuItem) {
	u.t.Helper()
	if u.a.ctx == nil {
		u.t.Fatalf("no menu for %q", label)
	}
	i := slices.IndexFunc(u.a.ctx.items, func(m menuItem) bool { return m.label == label })
	if i < 0 {
		u.t.Fatalf("no row %q", label)
	}
	return i, u.a.ctx.items[i]
}

func (u ui) pick(label string) {
	u.t.Helper()
	i, m := u.row(label)
	if m.off {
		u.t.Fatalf("%q is disabled", label)
	}
	u.click("ctx-" + strconv.Itoa(i))
}

func (u ui) names() string {
	var out []string
	for _, d := range u.a.docs {
		out = append(out, d.name)
	}
	return strings.Join(out, ",")
}

// tabs replaces the open tabs with n new ones.
func (u ui) tabs(n int) {
	u.t.Helper()
	u.a.docs = nil
	for range n {
		u.a.newDoc()
	}
	u.a.active = 0
	must(u.t, u.a.redraw(u.t.Context()))
}

func TestCloseFamily(t *testing.T) {
	u := newUI(t)
	u.tabs(5)
	u.right("tab-2")
	if u.a.active != 2 {
		t.Fatalf("right click showed tab %d", u.a.active)
	}
	u.pick("Close All to the Left")
	if u.names() != "new 3,new 4,new 5" {
		t.Fatal(u.names())
	}
	u.right("tab-0")
	if _, m := u.row("Close All to the Left"); !m.off {
		t.Fatal("close left on the first tab")
	}
	u.pick("Close All to the Right")
	if u.names() != "new 3" {
		t.Fatal(u.names())
	}
	u.tabs(4)
	u.right("tab-1")
	u.pick("Close All But This")
	if u.names() != "new 2" {
		t.Fatal(u.names())
	}
	u.tabs(2)
	u.right("tab-0")
	u.pick("Close All")
	if u.names() != "new 1" {
		t.Fatal(u.names())
	}
	u.right("tab-0")
	for _, label := range []string{"Close", "Close All", "Close All But This", "Close All to the Right", "Copy Full Path"} {
		if _, m := u.row(label); !m.off {
			t.Fatalf("%q should be disabled on a lone empty tab", label)
		}
	}
}

func TestCloseAllNeverLosesText(t *testing.T) {
	u := newUI(t)
	ctx := t.Context()
	u.tabs(4)
	u.a.docs[0].insert("one")
	u.a.docs[2].insert("three")
	must(t, u.a.redraw(ctx))

	// Cancel stops the whole operation.
	must(t, u.a.run(ctx, "closeall"))
	if u.a.dialog != "close" || u.a.active != 0 {
		t.Fatalf("dialog %q active %d", u.a.dialog, u.a.active)
	}
	// Nothing else may run while it asks.
	u.a.ctrl = true
	must(t, u.a.keyDown(ctx, "w"))
	must(t, u.a.keyDown(ctx, "n"))
	u.a.ctrl = false
	must(t, u.a.keyDown(ctx, "f3"))
	if u.a.dialog != "close" || len(u.a.docs) != 4 {
		t.Fatalf("dialog %q tabs %s", u.a.dialog, u.names())
	}
	u.click("dlg-cancel")
	if u.a.dialog != "" || u.names() != "new 1,new 2,new 3,new 4" || u.a.queue != nil {
		t.Fatalf("after cancel %q %s", u.a.dialog, u.names())
	}

	// Yes saves under a name and goes on; No drops and goes on.
	must(t, u.a.run(ctx, "closeall"))
	u.click("dlg-ok")
	if u.a.dialog != "saveas" {
		t.Fatalf("dialog %q", u.a.dialog)
	}
	u.click("dlg-ok")
	if u.a.dialog != "close" || u.a.doc().text() != "three" {
		t.Fatalf("dialog %q tabs %s", u.a.dialog, u.names())
	}
	u.click("dlg-discard")
	if u.a.dialog != "" || u.names() != "new 1" || u.a.doc().text() != "" {
		t.Fatalf("dialog %q tabs %s", u.a.dialog, u.names())
	}
	data, err := os.ReadFile(filepath.Join(u.a.dir, "new 1.txt"))
	must(t, err)
	if string(data) != "one" {
		t.Fatalf("saved %q", data)
	}

	// A clean tab whose file has gone holds the only copy.
	must(t, u.a.open("new 1.txt"))
	must(t, os.Remove(filepath.Join(u.a.dir, "new 1.txt")))
	must(t, u.a.closeTab(ctx, u.a.active))
	if u.a.dialog != "close" {
		t.Fatal("closed the only copy")
	}
	u.click("dlg-cancel")
	must(t, u.a.run(ctx, "closeunchanged"))
	if u.names() != "new 1.txt" {
		t.Fatal(u.names())
	}
}

func TestOneTabPerFile(t *testing.T) {
	u := newUI(t)
	must(t, u.a.open("readme.md"))
	n := len(u.a.docs)
	must(t, os.Symlink(filepath.Join(u.a.dir, "readme.md"), filepath.Join(u.a.dir, "link.md")))
	for _, path := range []string{"./readme.md", u.a.dir + "/../files/readme.md", "link.md"} {
		must(t, u.a.open(path))
		if len(u.a.docs) != n {
			t.Fatalf("%s opened twice: %s", path, u.names())
		}
	}
}

func TestEditorMenu(t *testing.T) {
	u := newUI(t)
	ctx := t.Context()
	u.tabs(1)
	u.a.doc().insert("alpha beta\ngamma")
	u.a.doc().move(pos{0, 0}, false)
	u.a.doc().move(pos{0, 5}, true)
	must(t, u.a.redraw(ctx))
	g := u.a.geometry()
	at := func(line, col int) (float64, float64) {
		return float64(g.x+g.gutter+textPad) + float64(col)*g.cw, float64(g.y + line*g.lh + g.lh/2)
	}

	x, y := at(0, 2) // inside the selection keeps it
	u.rightAt("editor", x, y)
	u.pick("Copy")
	if u.a.doc().selected() != "alpha" || u.a.clipboardText() != "alpha" {
		t.Fatalf("selected %q clipboard %q", u.a.doc().selected(), u.a.clipboardText())
	}
	x, y = at(1, 5) // outside moves the caret
	u.rightAt("editor", x, y)
	if _, m := u.row("Cut"); !m.off || u.a.doc().caret != (pos{1, 5}) {
		t.Fatalf("caret %+v", u.a.doc().caret)
	}
	u.pick("Paste")
	if got := u.a.doc().text(); got != "alpha beta\ngammaalpha" {
		t.Fatalf("%q", got)
	}
	u.rightAt("editor", x, y)
	u.pick("Undo")
	u.rightAt("editor", x, y)
	u.pick("Select All")
	u.rightAt("editor", x, y)
	u.pick("UPPERCASE")
	u.rightAt("editor", x, y)
	u.pick("Cut")
	if u.a.doc().text() != "" || u.a.clipboardText() != "ALPHA BETA\nGAMMA" {
		t.Fatalf("%q %q", u.a.doc().text(), u.a.clipboardText())
	}
}

func TestMenusClose(t *testing.T) {
	u := newUI(t)
	ctx := t.Context()
	g := u.a.geometry()
	status := float64(g.H - g.status/2)
	open := func() {
		t.Helper()
		u.right("editor")
		if u.a.ctx == nil {
			t.Fatal("no menu")
		}
	}
	closed := func(how string) {
		t.Helper()
		if u.a.ctx != nil || u.a.menu != "" {
			t.Fatalf("menu still open after %s", how)
		}
		if _, ok := u.a.page.BoxByID("ctxmenu"); ok {
			t.Fatalf("menu still painted after %s", how)
		}
	}
	open()
	u.clickAt(600, status)
	closed("a click on the status bar")
	open()
	u.click("menu-File")
	closed("a click on the menu bar")
	open()
	must(t, u.a.keyDown(ctx, "escape"))
	closed("Escape")
	open()
	must(t, u.a.page.Edit().Type(ctx, "x"))
	closed("typing")
	open()
	must(t, u.a.page.Edit().KeyDown(ctx, "arrowleft"))
	closed("an arrow key")
	open()
	_, err := u.a.wheel(ctx, 600, 400, 0, -1)
	must(t, err)
	closed("the wheel")
	open()
	u.a.page.SetSize(1000, 700)
	must(t, u.a.tick(ctx))
	closed("a resize")
	open()
	u.rightAt("app", 600, status)
	closed("a right click on the status bar")

	// The drop-down follows the pointer, and closes on a click elsewhere.
	u.click("menu-File")
	x, y := u.center("menu-Edit")
	must(t, u.a.page.Edit().Hover(ctx, x, y))
	if u.a.menu != "Edit" {
		t.Fatalf("hover left %q open", u.a.menu)
	}
	g = u.a.geometry() // the window is smaller now
	status = float64(g.H - g.status/2)
	u.clickAt(600, status)
	closed("a click on the status bar")

	// No menu at all over a modal dialog or its field.
	must(t, u.a.run(ctx, "goto"))
	for _, id := range []string{"field", "dialog", "menu-File", "file-0"} {
		if _, ok := u.a.page.BoxByID(id); ok {
			u.right(id)
			closed("a right click on " + id)
		}
	}
}

func TestManyTabs(t *testing.T) {
	u := newUI(t)
	ctx := t.Context()
	u.tabs(30)
	visible := func(i int) bool {
		_, ok := u.a.page.BoxByID("tab-" + strconv.Itoa(i))
		return ok
	}
	if !visible(0) || visible(29) {
		t.Fatal("wrong tabs shown")
	}
	u.a.active = 29
	must(t, u.a.redraw(ctx))
	if !visible(29) || visible(0) {
		t.Fatal("the active tab is not in view")
	}
	u.click("tabprev")
	g := u.a.geometry()
	for range 40 {
		_, err := u.a.wheel(ctx, float64(g.x+50), float64(g.menu+5), 0, 1)
		must(t, err)
	}
	if !visible(0) || u.a.active != 29 {
		t.Fatal("scrolling must not change the active tab")
	}
	u.a.ctrl = true
	must(t, u.a.keyDown(ctx, "tab"))
	u.a.ctrl = false
	if u.a.active != 0 || u.a.doc().text() != "" {
		t.Fatalf("Ctrl+Tab went to %d", u.a.active)
	}

	if got := clipMiddle("a_very_long_file_name.go", 11); got != "a_ver…me.go" {
		t.Fatalf("clipped %q", got)
	}
	if out := os.Getenv("OWN_NOTES_PREVIEW"); out != "" {
		png := func(name string) {
			must(t, os.WriteFile(filepath.Join(out, name), u.a.page.Probe().PNG(), 0o600)) //nolint:gosec // the developer names the folder
		}
		for i, d := range u.a.docs {
			if i%2 == 0 {
				d.name = "a_very_long_file_name_WWWWWWWW.typescript"
				d.insert("x")
			}
		}
		u.a.active = 4
		must(t, u.a.redraw(ctx))
		png("many.png")
		u.right("tab-4")
		png("tabmenu.png")
		u.tabs(3)
		u.right("tabs")
		u.a.ctx = nil
		u.rightAt("tabs", float64(g.x+g.w-100), float64(g.menu+10))
		png("barmenu.png")
		u.a.doc().insert("alpha beta")
		u.right("editor")
		png("editormenu.png")
		u.a.ctx = nil
		u.click("menu-File")
		png("filemenu.png")
	}
}
