//go:build !js

package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestNativePaths(t *testing.T) {
	linux, win := host{"linux", "Ubuntu"}, host{"windows", "Ubuntu"}
	for _, c := range []struct {
		h        host
		in, want string
	}{
		{linux, `"C:\Users\x\a b.txt"`, "/mnt/c/Users/x/a b.txt"},
		{linux, `d:`, "/mnt/d"},
		{linux, `\\wsl.localhost\Ubuntu\home\x`, "/home/x"},
		{linux, `\\wsl$\ubuntu\etc\hosts`, "/etc/hosts"},
		{linux, "~/a", "/h/a"},
		{linux, "a.txt", "/w/a.txt"},
		{linux, `back\slash`, `/w/back\slash`},
		{win, "/mnt/c/Users/x", `C:\Users\x`},
		{win, "/home/x/a", `\\wsl.localhost\Ubuntu\home\x\a`},
	} {
		if got, err := c.h.native(c.in, "/w", "/h"); err != nil || got != c.want {
			t.Errorf("%s %q = %q, %v; want %q", c.h.goos, c.in, got, err, c.want)
		}
	}
	if _, err := linux.native(`\\wsl.localhost\Other\x`, "/w", "/h"); err == nil {
		t.Error("another distribution was accepted")
	}
}

func TestDialogOpensAnywhereAndPanelFollows(t *testing.T) {
	a, err := newApp(t.TempDir() + "/w")
	if err != nil {
		t.Fatal(err)
	}
	ctx := t.Context()
	other := t.TempDir()
	write(t, filepath.Join(other, "far.txt"), "far away")
	write(t, filepath.Join(other, ".secret"), "x")
	if err := os.Symlink(filepath.Join(other, "far.txt"), filepath.Join(other, "link.txt")); err != nil {
		t.Fatal(err)
	}
	home := a.dir
	if err := a.run(ctx, "open"); err != nil {
		t.Fatal(err)
	}
	a.pick.path = other
	if err := a.pickAddress(ctx); err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, e := range a.pick.entries {
		names = append(names, e.name)
	}
	if !slices.Equal(names, []string{"far.txt", "link.txt"}) {
		t.Fatalf("listed %v", names)
	}
	a.field = "missing.txt"
	if err := a.ok(ctx); err != nil || a.dialog != "open" || a.pick.note == "" {
		t.Fatalf("a wrong name: dialog %q note %q %v", a.dialog, a.pick.note, err)
	}
	a.field = "far.txt"
	if err := a.ok(ctx); err != nil {
		t.Fatal(err)
	}
	if a.doc().text() != "far away" || a.dir != other || a.recent[0] != filepath.Join(other, "far.txt") {
		t.Fatalf("text %q folder %q recent %v", a.doc().text(), a.dir, a.recent)
	}
	if !slices.ContainsFunc(a.ws.rows, func(r wsRow) bool { return r.path == "far.txt" }) {
		t.Fatal("the panel does not list it")
	}
	// The folder and the recent list come back; the tabs stay in the home folder.
	if err := a.flush(); err != nil {
		t.Fatal(err)
	}
	again, err := newApp(home)
	if err != nil {
		t.Fatal(err)
	}
	if again.dir != other || again.recent[0] != a.recent[0] || again.doc().path != a.doc().path {
		t.Fatalf("restored folder %q recent %v", again.dir, again.recent)
	}
}

func TestSaveThroughLinkKeepsIt(t *testing.T) {
	dir := t.TempDir()
	target, link := filepath.Join(dir, "real"), filepath.Join(dir, "link")
	write(t, target, "old")
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
	if err := writeAtomic(link, []byte("new")); err != nil {
		t.Fatal(err)
	}
	if info, err := os.Lstat(link); err != nil || info.Mode()&os.ModeSymlink == 0 || read(t, target) != "new" {
		t.Fatal("the link was replaced")
	}
}
