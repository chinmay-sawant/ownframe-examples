//go:build !js

package main

import (
	"testing"

	"github.com/chinmay-sawant/ownframe-examples/internal/webui"
)

func TestTextFieldMenu(t *testing.T) {
	a, _ := setup(t)
	click(t, a, "create")
	form := a.page.Form()
	must(t, a.page.Edit().Type(t.Context(), "Ship it"))
	choose := func(row string) {
		t.Helper()
		box := boxOf(t, a, "c-title")
		a.presentMenu(int(box.X)+20, int(box.Y)+10, nil)
		if a.menu == nil {
			t.Fatal("no menu on the field")
		}
		click(t, a, row)
		if a.dialog != dialogCreate {
			t.Fatal("the menu closed the dialog")
		}
	}
	choose("ctx-0") // Cut
	if got := form.FormValue("c-title"); got != "" {
		t.Fatalf("cut left %q", got)
	}
	choose("ctx-2") // Paste
	if got := form.FormValue("c-title"); got != "Ship it" {
		t.Fatalf("paste gave %q", got)
	}
}

// In a browser the card is drawn there, so the app only draws new drop slots.
func TestWebDragDrawsOnlyNewSlots(t *testing.T) {
	b, _ := openBrowser(t)
	x, y := b.centre("card-" + b.a.cols[1].Cards[0].ID)
	b.send(webui.Event{T: "down", X: x, Y: y})
	b.send(webui.Event{T: "move", X: x + 40, Y: y})
	version := b.ui.Version()
	for i := range 10 {
		b.send(webui.Event{T: "move", X: x + 41 + float64(i), Y: y})
	}
	if got := b.ui.Version(); got != version {
		t.Fatalf("%d pictures for moves that changed nothing", got-version)
	}
	b.send(webui.Event{T: "move", X: x + 600, Y: y}, webui.Event{T: "up", X: x + 600, Y: y})
	if b.ui.Version() == version {
		t.Fatal("the drop was not drawn")
	}
}

// A window draws after the click handler returns, so the handler cannot set the
// values of fields it has just added. They must come from the markup.
func TestIssueFieldsComeFromMarkup(t *testing.T) {
	a, _ := setup(t)
	c := a.cols[0].Cards[0]
	c.Title, c.Label = `"Quoted" <title> & more`, `a "b"`
	c.Description = "\nsecond line\n</textarea>"
	a.commit(a.store.UpdateCard(c))
	a.dialog, a.editing = dialogIssue, c.ID
	must(t, a.redraw(t.Context()))
	for id, want := range map[string]string{"f-title": c.Title, "f-desc": c.Description, "f-label": c.Label} {
		if got := a.page.Form().FormValue(id); got != want {
			t.Errorf("%s = %q, want %q", id, got, want)
		}
	}
}

// Choosing a row takes the focus from the field, as it does in a window, and
// the menu must still act on what was selected.
func TestTextFieldMenuKeepsSelection(t *testing.T) {
	a, _ := setup(t)
	click(t, a, "create")
	edit, form := a.page.Edit(), a.page.Form()
	must(t, edit.Type(t.Context(), "Ship it now"))
	for range 4 {
		must(t, edit.KeyDown(t.Context(), "arrowleft"))
	}
	for range 3 {
		must(t, edit.KeyDown(t.Context(), "shift+arrowleft"))
	}
	choose := func(row string) {
		t.Helper()
		box := boxOf(t, a, "c-title")
		a.presentMenu(int(box.X)+20, int(box.Y)+10, nil)
		click(t, a, row)
	}
	choose("ctx-0") // Cut " it"
	if got := form.FormValue("c-title"); got != "Ship now" || a.clipboard != " it" {
		t.Fatalf("cut left %q and took %q", got, a.clipboard)
	}
	choose("ctx-4") // Select All
	choose("ctx-1") // Copy
	if a.clipboard != "Ship now" {
		t.Fatalf("copied %q", a.clipboard)
	}
}
