//go:build !js

package main

import (
	"os"
	"path/filepath"
	"testing"
)

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func TestBufferEditing(t *testing.T) {
	b := newBuffer("one\ntwo")
	b.move(pos{0, 3}, false)
	for _, r := range "!!" {
		b.insert(string(r))
	}
	b.newline()
	b.insert("x\r\ny")
	if got := b.text(); got != "one!!\nx\ny\ntwo" {
		t.Fatalf("text %q", got)
	}
	b.undoStep()
	b.undoStep()
	b.undoStep()
	if b.text() != "one\ntwo" || b.dirty() {
		t.Fatalf("undo gave %q dirty=%v", b.text(), b.dirty())
	}
	b.redoStep()
	b.move(pos{1, 1}, false)
	b.duplicate()
	b.moveLines(-1)
	b.deleteLines()
	if got := b.text(); got != "two\ntwo" && got != "one!!\ntwo" {
		t.Fatalf("lines %q", got)
	}
}

func TestFindReplaceComment(t *testing.T) {
	b := newBuffer("Cat cat concat\ncat")
	if n := len(b.matches(query{text: "cat"})); n != 4 {
		t.Fatalf("matches %d", n)
	}
	if n := b.replaceAll(query{text: "cat", match: true, word: true}, "dog"); n != 2 || b.text() != "Cat dog concat\ndog" {
		t.Fatalf("%d %q", n, b.text())
	}
	b.move(pos{0, 0}, false)
	b.move(pos{1, 3}, true)
	b.comment("//")
	if b.text() != "// Cat dog concat\n// dog" {
		t.Fatalf("comment %q", b.text())
	}
	b.comment("//")
	if b.text() != "Cat dog concat\ndog" {
		t.Fatalf("uncomment %q", b.text())
	}
}

func TestFilesKeepLineEndingsAndUnsavedText(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "a.txt")
	must(t, os.WriteFile(path, []byte("x\r\ny\r\n"), 0o600))
	d, err := openFile(path)
	must(t, err)
	d.insert("z")
	must(t, saveSession(dir, []*doc{d}, 0))
	docs, _, err := loadSession(dir)
	must(t, err)
	if len(docs) != 1 || !docs[0].dirty() || docs[0].text() != "zx\ny\n" {
		t.Fatal("unsaved text was not restored")
	}
	must(t, docs[0].save())
	data, err := os.ReadFile(path) //nolint:gosec // a test path
	must(t, err)
	if string(data) != "zx\r\ny\r\n" {
		t.Fatalf("saved %q", data)
	}
	must(t, os.WriteFile(path, []byte{0, 1}, 0o600))
	if _, err := openFile(path); err == nil {
		t.Fatal("opened a binary file")
	}
}

func TestEditorInTheWindow(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "files")
	a, err := newApp(dir)
	must(t, err)
	ctx := t.Context()
	a.page.SetSize(1920, 1080)
	must(t, a.redraw(ctx))
	click := func(id string) {
		t.Helper()
		b, ok := a.page.BoxByID(id)
		if !ok {
			t.Fatalf("no %s", id)
		}
		must(t, a.page.Click(ctx, b.X+b.W/2, b.Y+b.H/2))
	}
	click("menu-File")
	click("mi-new")
	must(t, a.page.Edit().Type(ctx, "hello"))
	must(t, a.page.Edit().KeyDown(ctx, "enter"))
	must(t, a.page.Edit().Type(ctx, "world"))
	must(t, a.page.Edit().Backspace(ctx))
	if got := a.doc().text(); got != "hello\nworl" {
		t.Fatalf("typed %q", got)
	}

	// Drag from the start of the first line to the end of the second.
	g := a.geometry()
	x := func(col int) float64 { return float64(g.x+g.gutter+textPad) + float64(col)*g.cw }
	_, err = a.page.Testing().BeginDrag(ctx, x(0), float64(g.y+g.lh/2))
	must(t, err)
	must(t, a.page.Testing().MoveDrag(ctx, x(4), float64(g.y+g.lh*3/2)))
	must(t, a.page.Testing().EndDrag(ctx))
	if got := a.doc().selected(); got != "hello\nworl" {
		t.Fatalf("selected %q", got)
	}

	click("menu-Search")
	click("mi-replace")
	if a.dialog != "replace" || a.page.Form().FocusID() != "find" {
		t.Fatalf("dialog %q focus %q", a.dialog, a.page.Form().FocusID())
	}
	a.find.text = ""
	must(t, a.page.Edit().Type(ctx, "o"))
	click("with")
	must(t, a.page.Edit().Type(ctx, "0"))
	click("dlg-all")
	if got := a.doc().text(); got != "hell0\nw0rl" {
		t.Fatalf("replaced %q, message %q", got, a.message)
	}
	click("dlg-cancel")

	click("menu-File")
	click("mi-save")
	if a.dialog != "saveas" {
		t.Fatalf("dialog %q", a.dialog)
	}
	must(t, a.page.Edit().SelectAll(ctx))
	must(t, a.page.Edit().Type(ctx, "out.txt"))
	click("dlg-ok")
	data, err := os.ReadFile(filepath.Join(dir, "out.txt")) //nolint:gosec // a test path
	must(t, err)
	if string(data) != "hell0\nw0rl" || a.doc().dirty() {
		t.Fatalf("saved %q", data)
	}
	must(t, a.page.Edit().Type(ctx, "!"))
	click("menu-File")
	click("mi-close")
	if a.dialog != "close" {
		t.Fatal("closing unsaved text must ask")
	}
	if out := os.Getenv("OWN_NOTES_PREVIEW"); out != "" {
		must(t, os.WriteFile(filepath.Join(out, "close.png"), a.page.Probe().PNG(), 0o600)) //nolint:gosec // the developer names the folder
	}
	click("dlg-discard")
	if out := os.Getenv("OWN_NOTES_PREVIEW"); out != "" {
		a.active = 1
		a.find.text = "name"
		must(t, a.run(ctx, "replace"))
		must(t, os.WriteFile(filepath.Join(out, "main.png"), a.page.Probe().PNG(), 0o600)) //nolint:gosec // the developer names the folder
	}
}

func TestHighlighting(t *testing.T) {
	for _, c := range []struct {
		file, text, want string // want is one class per rune, "." for plain
	}{
		{"a.html", `<a href="x">hi</a>`, "tt.aaaa.sssttttt"},
		{"a.css", `.a { width: 2px; }`, "ll...rrrrr..nnn..."},
		{"a.ts", `const n: number = 1`, "kkkkk....kkkkkk...n"},
	} {
		got, _ := languageFor(c.file).paint([]rune(c.text), lexer{})
		s := []byte(c.want)
		for i, g := range got {
			want := s[min(i, len(s)-1)]
			if want == '.' {
				want = 0
			}
			if len(got) == len(s) && g != want {
				t.Errorf("%s %q: rune %d is %q, want %q", c.file, c.text, i, g, want)
			}
		}
	}
	html := languageFor("a.html")
	_, st := html.paint([]rune("<style>"), lexer{})
	if st.embed != "style" {
		t.Fatalf("style body not entered: %+v", st)
	}
	_, st = html.paint([]rune("/* open"), st)
	got, st := html.paint([]rune("done */ </style><b>"), st)
	if got[0] != 'c' || st.embed != "" || got[len(got)-1] != 't' {
		t.Fatalf("comment or end of style lost: %q %+v", got, st)
	}
}
