//go:build !js

package main

import "testing"

func TestUndoRedoShortcuts(t *testing.T) {
	s := openDesktop(t)
	n := len(s.Layers)
	s.record()
	s.insert("Box", 10, 10)
	s.refresh()
	must(t, s.page.Edit().Undo(t.Context()))
	if len(s.Layers) != n {
		t.Fatal("ctrl+z did not undo", len(s.Layers))
	}
	must(t, s.page.Edit().Redo(t.Context()))
	if len(s.Layers) != n+1 {
		t.Fatal("ctrl+y did not redo", len(s.Layers))
	}
}

func TestCopyCutPasteShortcuts(t *testing.T) {
	s := openDesktop(t)
	n := len(s.Layers)
	name := s.Active().Name
	text, ok, err := s.page.Edit().Copy(t.Context())
	must(t, err)
	if !ok || text == "" || len(s.Layers) != n {
		t.Fatal("copy should keep the layer and fill the clipboard", ok)
	}
	must(t, s.page.Edit().Paste(t.Context(), text))
	if len(s.Layers) != n+1 || s.Active().Name == name {
		t.Fatal("paste did not add a renamed copy", len(s.Layers))
	}
	must(t, s.page.Edit().Paste(t.Context(), text))
	if len(s.Layers) != n+2 {
		t.Fatal("second paste missing")
	}
	if _, ok, err := s.page.Edit().Cut(t.Context()); err != nil || !ok || len(s.Layers) != n+1 {
		t.Fatal("cut should remove the layer", ok, err)
	}
	must(t, s.page.Edit().Paste(t.Context(), "Hello from outside"))
	if s.Active().Text != "Hello from outside" {
		t.Fatal("plain text should become a text layer:", s.Active().Text)
	}
	before := len(s.Layers)
	must(t, s.key(t.Context(), "delete"))
	if len(s.Layers) != before-1 {
		t.Fatal("delete key did not remove the layer")
	}
}

func TestShortcutsLeaveDialogsAlone(t *testing.T) {
	s := openDesktop(t)
	click(t, s, "file")
	n := len(s.Layers)
	must(t, s.page.Edit().Undo(t.Context()))
	must(t, s.page.Edit().Paste(t.Context(), "x"))
	if _, ok, _ := s.page.Edit().Copy(t.Context()); ok || len(s.Layers) != n {
		t.Fatal("shortcuts must not act under an open menu")
	}
}
