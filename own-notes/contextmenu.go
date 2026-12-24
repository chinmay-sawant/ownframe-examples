//go:build !js

//nolint:mnd // reason: layout pixels sit next to what they place.
package main

import (
	"context"
	"fmt"
	"html"
	"strconv"
	"strings"

	"github.com/chinmay-sawant/ownframe"
)

// menuItem is one row of a right-click menu. A row with no label is a
// separator.
type menuItem struct {
	label, hint string
	off         bool
	run         func(ctx context.Context) error
}

type contextMenu struct {
	x, y  int
	items []menuItem
}

// contextTarget remembers which element was right-clicked. It returns a row so
// the window goes on to call presentMenu with the position.
func (a *app) contextTarget(id string) []ownframe.MenuItem {
	if id == "gutter" {
		id = "editor" // part of the editor; it only has its own cursor
	}
	a.ctxID = id
	return []ownframe.MenuItem{{ID: "own"}}
}

// presentMenu draws the menu in the page. Returning true stops the engine's own
// menu, which is painted over the window and can stay there after it closes.
func (a *app) presentMenu(x, y int, _ []ownframe.MenuItem) bool {
	a.menu, a.ctx = "", nil
	a.width, a.high = a.page.Size()
	if !a.modal() {
		a.aim(x, y)
		if items := a.contextItems(a.ctxID); len(items) > 0 {
			a.ctx = &contextMenu{x: x, y: y, items: items}
		}
	}
	if err := a.redraw(context.Background()); err != nil {
		a.ctx = nil
	}
	return true
}

// aim does what a right click does before its menu opens, as in Notepad++: it
// shows the tab under the pointer, and moves the caret there unless the
// pointer is inside the selection.
func (a *app) aim(x, y int) {
	kind, arg, _ := strings.Cut(a.ctxID, "-")
	n, _ := strconv.Atoi(arg)
	switch {
	case (kind == "tab" || kind == "x") && n < len(a.docs):
		a.active = n
		a.changed()
	case a.ctxID == "editor":
		// Menu commands act on the text, so a dialog field lets go of the keys.
		if err := a.page.Form().Focus(context.Background(), ""); err != nil {
			return
		}
		b, p := a.doc().buffer, a.posAt(float64(x), float64(y))
		if from, to := b.selection(); from == to || p.before(from) || to.before(p) {
			b.move(p, false)
		}
	}
}

// contextItems picks the menu for the element under the pointer.
func (a *app) contextItems(id string) []menuItem {
	kind, arg, _ := strings.Cut(id, "-")
	n, _ := strconv.Atoi(arg)
	switch {
	case (kind == "tab" || kind == "x") && n < len(a.docs):
		return a.tabMenu(n)
	case id == tabsName:
		return a.tabMenu(-1)
	case kind == "file" || kind == "ws":
		return a.workspaceMenu(id)
	case id == "editor":
		return a.editorMenu()
	}
	return nil
}

// runContext runs the clicked row and closes the menu.
func (a *app) runContext(ctx context.Context, i int) error {
	m := a.ctx
	if m != nil && i >= 0 && i < len(m.items) && m.items[i].off {
		return nil // a disabled row leaves the menu open
	}
	a.ctx = nil
	if m != nil && i >= 0 && i < len(m.items) && m.items[i].run != nil {
		if err := m.items[i].run(ctx); err != nil {
			return a.fail(ctx, err)
		}
	}
	return a.redraw(ctx)
}

func (a *app) contextHTML(b *strings.Builder, g geometry) {
	if a.ctx == nil {
		return
	}
	row, sep, w := g.ui+12, 9, g.ui*22
	h := 8
	for _, m := range a.ctx.items {
		if m.label == "" {
			h += sep
		} else {
			h += row
		}
	}
	x, y := max(0, min(a.ctx.x, g.W-w)), max(0, min(a.ctx.y, g.H-h))
	fmt.Fprintf(b, `<div id="ctxmenu" class="drop" style="%s">`, box(x, y, w, h))
	top := 4
	for i, m := range a.ctx.items {
		if m.label == "" {
			fmt.Fprintf(b, `<div class="msep" style="%s"></div>`, box(8, top+sep/2, w-16, 1))
			top += sep
			continue
		}
		cls, ink := "mitem", ""
		if m.off {
			cls, ink = "mitem off", " off"
		}
		fmt.Fprintf(b, `<div id="ctx-%d" class="%s" style="%s;line-height:%dpx"></div>`, i, cls, box(4, top, w-8, row), row)
		fmt.Fprintf(b, `<div class="mlabel%s" style="left:18px;top:%dpx;line-height:%dpx">%s</div>`, ink, top, row, html.EscapeString(m.label))
		fmt.Fprintf(b, `<div class="mkey%s" style="left:%dpx;top:%dpx;line-height:%dpx">%s</div>`, ink, w-g.ui*8, top, row, html.EscapeString(m.hint))
		top += row
	}
	b.WriteString(`</div>`)
}
