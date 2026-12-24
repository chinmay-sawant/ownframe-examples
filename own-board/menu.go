//go:build !js

//nolint:mnd // layout sizes are design values, written next to what they size
package main

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/chinmay-sawant/ownframe"
)

// menuItem is one row of a popup menu. A row with no label is a separator.
type menuItem struct {
	label      string
	on, danger bool
	run        func(ctx context.Context) error
}

// popup is the menu drawn in the page: a right-click menu or a filter list.
type popup struct {
	x, y  int
	items []menuItem
}

// contextTarget returns a row so the window goes on to call presentMenu. With
// no row it would show its own menu.
func (a *app) contextTarget(string) []ownframe.MenuItem { return []ownframe.MenuItem{{ID: "own"}} }

// presentMenu draws the right-click menu in the page. Returning true stops the
// engine's own menu, which is painted over the window and can leave a
// translucent box behind.
func (a *app) presentMenu(x, y int, _ []ownframe.MenuItem) bool {
	a.menu = nil
	if id := a.fieldAt(float64(x), float64(y)); id != "" {
		a.menu = &popup{x: x, y: y, items: a.fieldMenu(id)}
	} else if a.dialog == "" && a.drag == nil && a.view == viewBoard {
		if items := a.contextItems(x, y); len(items) > 0 {
			a.menu = &popup{x: x, y: y, items: items}
		}
	}
	if err := a.redraw(context.Background()); err != nil {
		a.menu, a.status = nil, err.Error()
	}
	return true
}

// fieldAt is the text field under a point, if any.
func (a *app) fieldAt(x, y float64) string {
	ids := []string{"search"}
	switch a.dialog {
	case dialogCreate:
		ids = []string{"c-title", "c-desc", "c-label"}
	case dialogIssue:
		ids = []string{"f-title", "f-desc", "f-label"}
	case "":
	default:
		return ""
	}
	for _, id := range ids {
		if b, ok := a.page.BoxByID(id); ok && x >= b.X && x < b.X+b.W && y >= b.Y && y < b.Y+b.H {
			return id
		}
	}
	return ""
}

// fieldMenu is the clipboard menu of a text field. Cut and Copy take the
// selection, or the whole text when nothing is selected.
func (a *app) fieldMenu(id string) []menuItem {
	// Read now: choosing a row takes the focus, and the selection with it.
	from, to := 0, 0
	if a.page.Form().FocusID() == id {
		_, from, to = a.page.Edit().Selection()
	}
	on := func(act func(context.Context) error) func(context.Context) error {
		return func(ctx context.Context) error {
			// Choosing a row took the focus from the field.
			if a.page.Form().FocusID() != id {
				if err := a.page.Form().Focus(ctx, id); err != nil {
					return err
				}
				if from != to {
					if err := a.reselect(ctx, from, to); err != nil {
						return err
					}
				}
			}
			return act(ctx)
		}
	}
	take := func(cut bool) func(context.Context) error {
		return on(func(ctx context.Context) error {
			edit := a.page.Edit()
			if _, from, to := edit.Selection(); from == to {
				if err := edit.SelectAll(ctx); err != nil {
					return err
				}
			}
			read := edit.Copy
			if cut {
				read = edit.Cut
			}
			text, ok, err := read(ctx)
			if ok && text != "" {
				a.clipboard = text
				_ = ownframe.Write(text) // without a system clipboard ours still works
			}
			return err
		})
	}
	return []menuItem{
		{label: "Cut", run: take(true)},
		{label: "Copy", run: take(false)},
		{label: "Paste", run: on(func(ctx context.Context) error {
			text, err := ownframe.Read()
			if err != nil || text == "" {
				text = a.clipboard
			}
			return a.page.Edit().Paste(ctx, text)
		})},
		{},
		{label: "Select All", run: on(a.page.Edit().SelectAll)},
	}
}

// reselect selects the runes from..to of the focused field again. OwnFrame
// has no call for it, so it moves the caret as the arrow keys would.
func (a *app) reselect(ctx context.Context, from, to int) error {
	edit := a.page.Edit()
	move := func(target int, mod string) error {
		for range utf8.RuneCountInString(a.page.Form().FormValue(a.page.Form().FocusID())) + 1 {
			caret, _, _ := edit.Selection()
			if caret == target {
				break
			}
			key := "arrowleft"
			if caret < target {
				key = "arrowright"
			}
			if err := edit.KeyDown(ctx, mod+key); err != nil {
				return err
			}
		}
		return nil
	}
	if err := move(from, ""); err != nil {
		return err
	}
	return move(to, "shift+")
}

// contextItems picks the menu for the point. It asks the layout, not the drawn
// boxes, because an open menu covers them.
func (a *app) contextItems(x, y int) []menuItem {
	b := a.layout()
	i := b.columnAt(float64(x))
	if i < 0 || y < b.cols[i].Y || y >= b.cols[i].Y+b.cols[i].H {
		return nil
	}
	if body := b.cols[i].Body; y >= body.Y && y < body.Y+body.H {
		for _, c := range b.cols[i].Cards {
			r := b.cardRect(i, c)
			if x >= r.X && x < r.X+r.W && y >= r.Y && y < r.Y+r.H {
				return a.cardMenu(c.Card, i)
			}
		}
	}
	id := a.cols[i].ID
	return []menuItem{{label: "Create issue", run: func(ctx context.Context) error { return a.openCreate(ctx, id) }}}
}

func (a *app) cardMenu(c Card, from int) []menuItem {
	id := c.ID
	items := []menuItem{{label: "Open", run: func(ctx context.Context) error { return a.openCard(ctx, id) }}, {}}
	for i, col := range a.cols {
		if i == from {
			continue
		}
		to, end := col.ID, len(col.Cards)
		items = append(items, menuItem{label: "Move to " + col.Title, run: func(context.Context) error {
			a.commit(a.store.MoveCard(id, to, end))
			return nil
		}})
	}
	items = append(items, menuItem{})
	current := personOf(c.Assignee).ID
	for _, p := range team() {
		if p.ID == current {
			continue
		}
		label, value := "Assign to "+p.Name, p.ID
		if p.ID == nobody {
			label, value = "Unassign", ""
		}
		items = append(items, menuItem{label: label, run: func(context.Context) error {
			if card, _, ok := a.findCard(id); ok {
				card.Assignee = value
				a.commit(a.store.UpdateCard(card))
			}
			return nil
		}})
	}
	return append(items, menuItem{}, menuItem{label: "Delete…", danger: true, run: func(ctx context.Context) error {
		a.editing, a.fromMenu = id, true
		return a.open(ctx, dialogDelete, nil, "keep", "del-ok")
	}})
}

// filterMenu drops a list of choices below the filter button with id. The first
// choice, "", shows everything.
func (a *app) filterMenu(ctx context.Context, id string, list []choice, current string, set func(string)) error {
	box, ok := a.page.BoxByID(id)
	if !ok {
		return nil
	}
	a.menu = &popup{x: int(box.X), y: int(box.Y+box.H) + 2}
	for _, c := range append([]choice{{name: "All"}}, list...) {
		a.menu.items = append(a.menu.items, menuItem{label: c.name, on: c.value == current, run: func(context.Context) error {
			set(c.value)
			clear(a.scroll)
			return nil
		}})
	}
	return a.redraw(ctx)
}

// clickFilter handles the filter bar.
func (a *app) clickFilter(ctx context.Context, id string) error {
	if v, ok := strings.CutPrefix(id, "who-"); ok {
		if a.who[v] {
			delete(a.who, v)
		} else {
			a.who[v] = true
		}
		clear(a.scroll)
		return a.redraw(ctx)
	}
	if id == "f-type" {
		return a.filterMenu(ctx, id, types(), a.kind, func(v string) { a.kind = v })
	}
	current := ""
	if a.prio > 0 {
		current = strconv.Itoa(a.prio)
	}
	return a.filterMenu(ctx, id, slices.Clone(priorities()), current, func(v string) {
		a.prio, _ = strconv.Atoi(v) // "" is every priority
	})
}

// runMenu runs the clicked row and closes the menu. Other targets only close it.
func (a *app) runMenu(ctx context.Context, id string) error {
	m := a.menu
	a.menu = nil
	v, ok := strings.CutPrefix(id, "ctx-")
	i, err := strconv.Atoi(v)
	if ok && err == nil && i >= 0 && i < len(m.items) && m.items[i].run != nil {
		if err := m.items[i].run(ctx); err != nil {
			return err
		}
	}
	return a.redraw(ctx)
}

func (a *app) renderMenu(s *strings.Builder, b boardLayout) {
	if a.menu == nil {
		return
	}
	row, sep, w := b.px(28), b.px(9), b.px(210)
	h := b.px(8) + 2
	for _, m := range a.menu.items {
		if m.label == "" {
			h += sep
		} else {
			h += row
		}
	}
	x, y := max(0, min(a.menu.x, b.W-w)), max(0, min(a.menu.y, b.H-h))
	// The catcher takes the click that closes the menu.
	fmt.Fprintf(s, `<div id="ctx-catch" class="abs" style="%s"></div><div id="ctxmenu" class="menu" style="%s">`,
		place(rect{0, 0, b.W, b.H}), place(rect{x, y, w, h}))
	for i, m := range a.menu.items {
		if m.label == "" {
			fmt.Fprintf(s, `<div style="height:%dpx;padding-top:%dpx"><div style="height:1px;background:#dfe1e6"></div></div>`, sep, sep/2)
			continue
		}
		class := "mitem" + on(m.on)
		if m.danger {
			class += " red"
		}
		fmt.Fprintf(s, `<button id="ctx-%d" class="%s">%s</button>`, i, class, esc(m.label))
	}
	s.WriteString(`</div>`)
}
