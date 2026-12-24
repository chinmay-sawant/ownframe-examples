//go:build !js

//nolint:mnd // reason: layout pixels sit next to what they place.
package main

import (
	"context"
	"errors"
	"fmt"
	"html"
	"io/fs"
	"os"
	"slices"
	"strings"
	"unicode"

	"github.com/chinmay-sawant/ownframe"
)

const (
	zoomMin, zoomMax = -4, 12
	tabsName         = "tabs" // element id of the tab bar
)

// tabMenu is the right-click menu of tab n, or of the empty tab bar when n is
// -1. The window makes tab n active first, so the rows act on the active tab.
func (a *app) tabMenu(n int) []menuItem {
	cmd := func(label, hint, name string, off bool) menuItem {
		return menuItem{label: label, hint: hint, off: off, run: func(ctx context.Context) error { return a.run(ctx, name) }}
	}
	unsaved := func(d *doc) bool { return d.path != "" && d.dirty() }
	saveAll := cmd("Save All", "", "saveall", !slices.ContainsFunc(a.docs, unsaved))
	closeAll := cmd("Close All", "", "closeall", a.blank())
	open := cmd("Open...", "Ctrl+O", "open", false)
	create := cmd("New", "Ctrl+N", "new", false)
	if n < 0 {
		return []menuItem{create, open, {}, closeAll, saveAll}
	}
	d := a.docs[n]
	copyOf := func(label, text string) menuItem {
		return menuItem{label: label, off: d.path == "" && text == d.path, run: func(context.Context) error {
			a.setClipboard(text)
			return nil
		}}
	}
	return []menuItem{
		cmd("Close", "Ctrl+W", "close", a.blank()),
		closeAll,
		cmd("Close All But This", "", "closeothers", len(a.docs) == 1),
		cmd("Close All to the Left", "", "closeleft", n == 0),
		cmd("Close All to the Right", "", "closeright", n == len(a.docs)-1),
		cmd("Close All Unchanged", "", "closeunchanged", a.blank() || !slices.ContainsFunc(a.docs, func(o *doc) bool { return !needsAsk(o) })),
		{},
		cmd("Save", "Ctrl+S", "save", d.path != "" && !d.dirty()),
		cmd("Save As...", "Ctrl+Shift+S", "saveas", false),
		saveAll,
		{},
		create,
		open,
		copyOf("Copy Full Path", d.path),
		copyOf("Copy File Name", d.name),
		{},
		cmd("Zoom In", "Ctrl++", "zoomin", a.zoom >= zoomMax),
		cmd("Zoom Out", "Ctrl+-", "zoomout", a.zoom <= zoomMin),
	}
}

// editorMenu is the right-click menu of the text area.
func (a *app) editorMenu() []menuItem {
	d := a.doc()
	from, to := d.selection()
	none := from == to
	cmd := func(label, hint, name string, off bool) menuItem {
		return menuItem{label: label, hint: hint, off: off, run: func(ctx context.Context) error { return a.run(ctx, name) }}
	}
	return []menuItem{
		cmd("Undo", "Ctrl+Z", "undo", len(d.undo) == 0),
		cmd("Redo", "Ctrl+Y", "redo", len(d.redo) == 0),
		{},
		cmd("Cut", "Ctrl+X", "cut", none),
		cmd("Copy", "Ctrl+C", "copy", none),
		cmd("Paste", "Ctrl+V", "paste", a.clipboardText() == ""),
		cmd("Delete", "Del", "delete", none),
		{},
		cmd("Select All", "Ctrl+A", "selectall", len(d.lines) == 1 && len(d.lines[0]) == 0),
		cmd("Toggle Comment", "Ctrl+Q", "comment", languageFor(d.name).comment == ""),
		cmd("UPPERCASE", "Ctrl+Shift+U", "upper", none),
		cmd("lowercase", "Ctrl+U", "lower", none),
		{},
		cmd("Go to Line...", "Ctrl+G", "goto", false),
	}
}

// setClipboard keeps text in the app and, when there is one, in the system
// clipboard.
func (a *app) setClipboard(text string) {
	a.clipboard = text
	_ = ownframe.Write(text) // without a system clipboard the app's copy serves
}

func (a *app) clipboardText() string {
	if text, err := ownframe.Read(); err == nil {
		return text
	}
	return a.clipboard
}

// blank reports that the only tab is an empty, untitled one, so closing it
// would change nothing.
func (a *app) blank() bool {
	return len(a.docs) == 1 && a.docs[0].path == "" && a.docs[0].text() == ""
}

// needsAsk reports whether closing d would lose text.
func needsAsk(d *doc) bool {
	if d.path == "" {
		return d.dirty() && d.text() != ""
	}
	if d.dirty() {
		return true
	}
	// The file went away, so the tab holds the only copy.
	_, err := os.Stat(d.path)
	return errors.Is(err, fs.ErrNotExist) && d.text() != ""
}

// closeDocs closes the given tabs in order, asking about each one that has
// unsaved text. keep is the tab to show afterwards, when it survives.
func (a *app) closeDocs(ctx context.Context, docs []*doc, keep *doc) error {
	a.queue, a.keep = slices.Clone(docs), keep
	return a.nextClose(ctx)
}

// nextClose works through the queue until it has to ask.
func (a *app) nextClose(ctx context.Context) error {
	for len(a.queue) > 0 {
		d := a.queue[0]
		i := slices.Index(a.docs, d)
		if i >= 0 && needsAsk(d) {
			a.active, a.closing = i, i
			return a.show(ctx, "close", "", "")
		}
		a.queue = a.queue[1:]
		if i >= 0 {
			a.remove(i)
		}
	}
	if i := slices.Index(a.docs, a.keep); i >= 0 {
		a.active = i
	}
	a.keep = nil
	return a.redraw(ctx)
}

// closeMatching is the Close All family, relative to the active tab.
func (a *app) closeMatching(ctx context.Context, cmd string) error {
	var docs []*doc
	for i, d := range a.docs {
		var pick bool
		switch cmd {
		case "closeall":
			pick = true
		case "closeothers":
			pick = i != a.active
		case "closeleft":
			pick = i < a.active
		case "closeright":
			pick = i > a.active
		case "closeunchanged":
			pick = !needsAsk(d)
		}
		if pick {
			docs = append(docs, d)
		}
	}
	return a.closeDocs(ctx, docs, a.doc())
}

// cycleTab moves the active tab by step, wrapping around.
func (a *app) cycleTab(ctx context.Context, step int) error {
	a.active = (a.active + step + len(a.docs)) % len(a.docs)
	a.changed()
	return a.redraw(ctx)
}

// tabStrip is how the tabs share the bar: their width and how many fit.
func (a *app) tabStrip(g geometry) (width, shown, arrow int) {
	width, shown = min(g.ui*13, g.w/len(a.docs)), len(a.docs)
	if least := g.ui * 9; width < least {
		arrow = g.ui + 10
		width, shown = least, max(1, (g.w-2*arrow)/least)
	}
	return width, shown, arrow
}

// scrollTabs moves the visible window of tabs.
func (a *app) scrollTabs(ctx context.Context, step int) error {
	a.tabFirst += step // tabsHTML keeps it in range
	return a.redraw(ctx)
}

// cells counts the columns s takes; East Asian wide runes take two.
func cells(r rune) int {
	if unicode.In(r, unicode.Han, unicode.Hangul, unicode.Hiragana, unicode.Katakana) || r >= 0x1F300 {
		return 2
	}
	return 1
}

// clipMiddle shortens s to n columns, keeping its start and its extension.
func clipMiddle(s string, n int) string {
	r := []rune(s)
	total := 0
	for _, c := range r {
		total += cells(c)
	}
	if total <= n {
		return s
	}
	n = max(2, n) - 1 // room for the ellipsis
	tail, used := len(r), 0
	for tail > 0 && used+cells(r[tail-1]) <= n/2 {
		tail--
		used += cells(r[tail])
	}
	head := 0
	for head < tail && used+cells(r[head]) <= n {
		used += cells(r[head])
		head++
	}
	return string(r[:head]) + "…" + string(r[tail:])
}

func (a *app) tabsHTML(b *strings.Builder, g geometry) {
	tw, shown, arrow := a.tabStrip(g)
	// Bring the active tab into view when it or the room for tabs changes.
	if a.tabSeen != a.doc() || a.tabRoom != shown {
		a.tabFirst = max(min(a.tabFirst, a.active), a.active-shown+1)
		a.tabSeen, a.tabRoom = a.doc(), shown
	}
	a.tabFirst = max(0, min(a.tabFirst, len(a.docs)-shown))

	fmt.Fprintf(b, `<div id="%s" class="tabs" style="%s">`, tabsName, box(g.x, g.menu, g.w, g.tabs))
	for i := a.tabFirst; i < a.tabFirst+shown && i < len(a.docs); i++ {
		o, left := a.docs[i], (i-a.tabFirst)*tw
		cls, mark := "tab", ""
		if i == a.active {
			cls += " on"
		}
		if o.dirty() {
			cls, mark = cls+" dirty", "* "
		}
		room := tw - g.ui - 26 // the padding, and the close button
		name := mark + clipMiddle(o.name, room*10/(g.ui*6)-len(mark))
		fmt.Fprintf(b, `<div id="tab-%d" class="%s" style="%s;line-height:%dpx"><div class="tname" style="%s">%s</div></div>`,
			i, cls, box(left, 0, tw-2, g.tabs), g.tabs, box(9, 0, room, g.tabs-4), html.EscapeString(name))
		fmt.Fprintf(b, `<div id="x-%d" class="x" style="%s;line-height:%dpx">×</div>`, i, box(left+tw-g.ui-12, 6, g.ui+4, g.tabs-12), g.tabs-14)
	}
	if arrow > 0 {
		for i, v := range []struct {
			id, text string
			off      bool
		}{{"tabprev", "‹", a.tabFirst == 0}, {"tabnext", "›", a.tabFirst+shown >= len(a.docs)}} {
			cls := "tarrow"
			if v.off {
				cls += " off"
			}
			fmt.Fprintf(b, `<div id="%s" class="%s" style="%s;line-height:%dpx">%s</div>`, v.id, cls, box(g.w-(2-i)*arrow, 2, arrow, g.tabs-5), g.tabs-8, v.text)
		}
	}
	b.WriteString(`</div>`)
}
