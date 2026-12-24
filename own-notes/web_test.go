//go:build !js

package main

import (
	"testing"

	"github.com/chinmay-sawant/ownframe-examples/internal/webui"
)

// The browser drives the editor: right click, a shortcut and typing.
func TestWebRightClickAndShortcuts(t *testing.T) {
	a, err := newApp(t.TempDir() + "/w")
	if err != nil {
		t.Fatal(err)
	}
	a.browser = true
	ui, err := webui.New(t.Context(), webConfig(a))
	if err != nil {
		t.Fatal(err)
	}
	send := func(events ...webui.Event) {
		t.Helper()
		for _, e := range events {
			if _, err := ui.Handle(t.Context(), e); err != nil {
				t.Fatal(err)
			}
		}
	}
	for _, id := range []string{"tab-0", "editor", "ws-panel"} {
		box, ok := a.page.BoxByID(id)
		if !ok {
			t.Fatal("missing", id)
		}
		send(webui.Event{T: "menu", X: box.X + box.W/2, Y: box.Y + box.H - 3})
		if a.ctx == nil || a.ctxID != id {
			t.Fatalf("%s: menu target %q", id, a.ctxID)
		}
		send(webui.Event{T: "keydown", Key: "escape"})
		if a.ctx != nil {
			t.Fatal("escape left the menu open")
		}
	}
	send(webui.Event{T: "keydown", Key: "f", Ctrl: true})
	if a.dialog != "find" {
		t.Fatalf("Ctrl+F opened %q", a.dialog)
	}
}

// The engine presses twice for one click in the editor. That is not a double
// click; two clicks are.
func TestWebClickIsNotADoubleClick(t *testing.T) {
	a, err := newApp(t.TempDir() + "/w")
	if err != nil {
		t.Fatal(err)
	}
	a.browser = true
	ui, err := webui.New(t.Context(), webConfig(a))
	if err != nil {
		t.Fatal(err)
	}
	g := a.geometry()
	x, y := float64(g.x+g.gutter)+g.cw*3, float64(g.y+g.lh/2)
	click := func() {
		t.Helper()
		for _, e := range []webui.Event{{T: "down", X: x, Y: y}, {T: "up", X: x, Y: y}} {
			if _, err := ui.Handle(t.Context(), e); err != nil {
				t.Fatal(err)
			}
		}
	}
	click()
	if got := a.doc().selected(); got != "" {
		t.Fatalf("one click selected %q", got)
	}
	click()
	if a.doc().selected() == "" {
		t.Fatal("a double click selected nothing")
	}
}
