//go:build !js

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/chinmay-sawant/ownframe"
)

func write(t *testing.T, path, text string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
}

func read(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path) //nolint:gosec // a test path
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestOutsideChangeIsNeverLost(t *testing.T) {
	dir := t.TempDir() + "/w"
	a, err := newApp(dir)
	if err != nil {
		t.Fatal(err)
	}
	ctx := t.Context()
	file := filepath.Join(a.dir, "n.txt")
	write(t, file, "mine")
	if err := a.open(file); err != nil {
		t.Fatal(err)
	}
	d := a.doc()

	// Saving over an outside change asks first.
	write(t, file, "theirs, longer")
	d.saved = -1
	if err := a.save(ctx); err != nil {
		t.Fatal(err)
	}
	if a.dialog != "clobber" || read(t, file) != "theirs, longer" {
		t.Fatalf("dialog=%q file=%q", a.dialog, read(t, file))
	}
	// Reload takes the file, and Undo brings the old text back.
	if err := a.ok(ctx); err != nil {
		t.Fatal(err)
	}
	if d.text() != "theirs, longer" || d.dirty() {
		t.Fatalf("reloaded %q dirty=%v", d.text(), d.dirty())
	}
	d.undoStep()
	if d.text() != "mine" {
		t.Fatalf("undo gave %q", d.text())
	}

	// The poll notices a change; keeping mine leaves the tab unsaved.
	write(t, file, "theirs again, longer still")
	a.wsRefresh()
	if !d.conflict {
		t.Fatal("change not noticed")
	}
	d.keepMine()
	a.wsRefresh()
	if d.conflict || !d.dirty() {
		t.Fatal("asked twice, or forgot the tab is unsaved")
	}
	if err := a.save(ctx); err != nil || read(t, file) != "mine" {
		t.Fatalf("save: %v, file %q", err, read(t, file))
	}

	// A change made while the app was closed is noticed too.
	d.saved = -1
	d.insert("x")
	if err := a.flush(); err != nil {
		t.Fatal(err)
	}
	write(t, file, "changed while closed")
	again, err := newApp(dir)
	if err != nil {
		t.Fatal(err)
	}
	again.wsRefresh()
	if o := again.doc(); o.path != file || !o.conflict {
		t.Fatalf("restored %q without noticing", o.path)
	}
}

func TestDeleteCanBeRestored(t *testing.T) {
	a, err := newApp(t.TempDir() + "/w")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(a.dir, "lib"), 0o700); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(a.dir, "lib", "a.txt")
	write(t, file, "keep me")
	if err := a.wsDelete("lib/a.txt", false); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(file); err == nil {
		t.Fatal("still there")
	}
	if err := a.wsDelete("lib", true); err != nil {
		t.Fatal(err)
	}
	for range 2 { // the folder, then the file
		if err := a.wsRestore(); err != nil {
			t.Fatal(err)
		}
	}
	if read(t, file) != "keep me" || !a.wsNothingDeleted() {
		t.Fatal("not restored")
	}
}

// opened makes an app with one file open and its tab in view.
func opened(t *testing.T, text string) (*app, *doc, string) {
	t.Helper()
	a, err := newApp(t.TempDir() + "/w")
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(a.dir, "n.txt")
	write(t, file, text)
	if err := a.open(file); err != nil {
		t.Fatal(err)
	}
	return a, a.doc(), file
}

func press(t *testing.T, a *app, id string) {
	t.Helper()
	if err := a.click(t.Context(), ownframe.Box{ID: id}); err != nil {
		t.Fatal(err)
	}
}

// tick looks at the disk now rather than in a second.
func tick(t *testing.T, a *app) {
	t.Helper()
	a.ws.next = time.Time{}
	if err := a.wsTick(t.Context()); err != nil {
		t.Fatal(err)
	}
}

// A change that keeps the size and time is still not overwritten.
func TestSaveReadsTheFile(t *testing.T) {
	a, d, file := opened(t, "aaaa")
	info, err := os.Stat(file)
	if err != nil {
		t.Fatal(err)
	}
	write(t, file, "bbbb")
	if err := os.Chtimes(file, info.ModTime(), info.ModTime()); err != nil {
		t.Fatal(err)
	}
	d.insert("x")
	if err := a.save(t.Context()); err != nil {
		t.Fatal(err)
	}
	if a.dialog != "clobber" || read(t, file) != "bbbb" {
		t.Fatalf("dialog=%q file=%q", a.dialog, read(t, file))
	}
}

func TestDecliningDoesNotAskAgain(t *testing.T) {
	a, d, file := opened(t, "one")
	d.insert("x")
	write(t, file, "theirs")
	if err := a.save(t.Context()); err != nil {
		t.Fatal(err)
	}
	press(t, a, "dlg-cancel")
	tick(t, a)
	if a.dialog != "" {
		t.Fatalf("asked again with %q", a.dialog)
	}
	// A file that cannot be reloaded must not bring the question round again.
	write(t, file, "bin\x00ary")
	if err := a.save(t.Context()); err != nil {
		t.Fatal(err)
	}
	press(t, a, "dlg-reload")
	if a.dialog != "error" {
		t.Fatalf("dialog=%q", a.dialog)
	}
	press(t, a, "dlg-ok")
	tick(t, a)
	if a.dialog != "" || d.text() != "xone" {
		t.Fatalf("dialog=%q text=%q", a.dialog, d.text())
	}
}

// Overwrite works on a file that has grown past what can be opened.
func TestOverwriteHugeFile(t *testing.T) {
	a, d, file := opened(t, "small")
	d.insert("x")
	write(t, file, strings.Repeat("y", maxFile+1))
	if err := a.save(t.Context()); err != nil {
		t.Fatal(err)
	}
	press(t, a, "dlg-overwrite")
	if a.dialog != "" || read(t, file) != "xsmall" {
		t.Fatalf("dialog=%q size=%d", a.dialog, len(read(t, file)))
	}
}

func TestSaveAllWritesTheRestAndAsksForEach(t *testing.T) {
	a, _, _ := opened(t, "n")
	a.docs, a.active = nil, 0
	var files []string
	for _, name := range []string{"a", "b", "c"} {
		file := filepath.Join(a.dir, name)
		write(t, file, name)
		if err := a.open(file); err != nil {
			t.Fatal(err)
		}
		a.doc().insert("x")
		files = append(files, file)
	}
	write(t, files[0], "theirs a")
	write(t, files[1], "theirs b")
	if err := a.run(t.Context(), "saveall"); err != nil {
		t.Fatal(err)
	}
	if a.dialog != "clobber" || a.active != 0 || read(t, files[2]) != "xc" {
		t.Fatalf("dialog=%q tab=%d c=%q", a.dialog, a.active, read(t, files[2]))
	}
	press(t, a, "dlg-overwrite")
	if a.dialog != "clobber" || a.active != 1 || read(t, files[0]) != "xa" {
		t.Fatalf("dialog=%q tab=%d a=%q", a.dialog, a.active, read(t, files[0]))
	}
	press(t, a, "dlg-reload")
	if a.dialog != "" || a.docs[1].text() != "theirs b" || read(t, files[1]) != "theirs b" {
		t.Fatalf("dialog=%q b=%q", a.dialog, a.docs[1].text())
	}
}

func TestDeletedThenRecreated(t *testing.T) {
	a, d, file := opened(t, "mine")
	write(t, file, "theirs")
	a.wsRefresh()
	if err := os.Remove(file); err != nil {
		t.Fatal(err)
	}
	a.wsRefresh()
	if d.conflict || !d.dirty() {
		t.Fatal("a missing file leaves unsaved text and no question")
	}
	write(t, file, "different")
	tick(t, a)
	if a.dialog != "reload" {
		t.Fatalf("dialog=%q", a.dialog)
	}
}

func TestReloadKeepsLoneCR(t *testing.T) {
	a, d, file := opened(t, "a")
	write(t, file, "a\rb\r\nc")
	a.wsRefresh()
	tick(t, a)
	press(t, a, "dlg-reload")
	d.seq++
	d.rev = d.seq
	if err := a.save(t.Context()); err != nil {
		t.Fatal(err)
	}
	if got := read(t, file); got != "a\rb\r\nc" {
		t.Fatalf("saved %q", got)
	}
}

// Unsaved work comes back as it was, line ends and all, and an undecided tab
// keeps its text.
func TestSessionKeepsTheChoiceOpen(t *testing.T) {
	a, d, file := opened(t, "one\ntwo")
	if err := a.run(t.Context(), "eol"); err != nil {
		t.Fatal(err)
	}
	restore := func() *doc {
		t.Helper()
		if err := a.flush(); err != nil {
			t.Fatal(err)
		}
		again, err := newApp(a.dir)
		if err != nil {
			t.Fatal(err)
		}
		return again.doc()
	}
	if o := restore(); !o.crlf || !o.dirty() {
		t.Fatalf("crlf=%v dirty=%v", o.crlf, o.dirty())
	}
	d.crlf, d.saved = false, d.rev
	write(t, file, "theirs")
	a.wsRefresh()
	if o := restore(); o.text() != "one\ntwo" || !o.conflict {
		t.Fatalf("restored %q conflict=%v", o.text(), o.conflict)
	}
}

func TestTrashLinkIsRefused(t *testing.T) {
	a, _, file := opened(t, "keep")
	out := t.TempDir()
	if err := os.Symlink(out, filepath.Join(a.dir, wsTrash)); err != nil {
		t.Skip(err)
	}
	write(t, filepath.Join(out, "x"), "outside")
	if !a.wsNothingDeleted() {
		t.Fatal("reads through the link")
	}
	if err := a.wsDelete("n.txt", false); err == nil || read(t, file) != "keep" {
		t.Fatalf("deleted through the link: %v", err)
	}
}
