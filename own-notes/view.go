//go:build !js

//nolint:mnd // reason: layout pixels sit next to what they place.
package main

import (
	"cmp"
	"fmt"
	"html"
	"html/template"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

const textPad = 6

// geometry places the editor. Everything is sized in pixels from the window.
type geometry struct {
	W, H                         int
	menu, tabs, status, side     int
	x, y, w, h, gutter, lh, rows int
	cols, font, ui               int
	cw                           float64
	// tool was the toolbar's height. There is none now, so it stays zero.
	tool int
}

func (a *app) geometry() geometry {
	g := geometry{menu: 28, tabs: 30, status: 26, side: 230, font: 15, ui: 14}
	g.W, g.H = a.page.Size()
	if g.W >= 2200 {
		g = geometry{W: g.W, H: g.H, menu: 36, tabs: 40, status: 34, side: 320, font: 20, ui: 18}
	}
	g.font += a.zoom
	g.cw, g.lh = float64(g.font)*.6, g.font+6
	g.x, g.y = g.side, g.menu+g.tabs
	g.w, g.h = g.W-g.x, g.H-g.y-g.status
	digits := len(fmt.Sprint(len(a.doc().lines)))
	g.gutter = int(float64(max(3, digits)+2) * g.cw)
	g.rows = max(1, g.h/g.lh)
	g.cols = max(10, int(float64(g.w-g.gutter-textPad-16)/g.cw))
	return g
}

type view struct{ HTML template.HTML }

func box(x, y, w, h int) string {
	return fmt.Sprintf("left:%dpx;top:%dpx;width:%dpx;height:%dpx", x, y, w, h)
}

type item struct{ cmd, label, key string }

//nolint:gochecknoglobals // reason: read-only menu tables.
var (
	menuNames = []string{"File", "Edit", "Search", "View", "Help"}
	menus     = map[string][]item{
		"File":   {{"new", "New", "Ctrl+N"}, {"open", "Open...", "Ctrl+O"}, {"folder", "Open Folder as Workspace...", ""}, {"save", "Save", "Ctrl+S"}, {"saveas", "Save As...", "Ctrl+Shift+S"}, {"saveall", "Save All", ""}, {"close", "Close", "Ctrl+W"}, {"closeall", "Close All", ""}, {"closeothers", "Close All But This", ""}, {"closeleft", "Close All to the Left", ""}, {"closeright", "Close All to the Right", ""}, {"closeunchanged", "Close All Unchanged", ""}},
		"Edit":   {{"undo", "Undo", "Ctrl+Z"}, {"redo", "Redo", "Ctrl+Y"}, {"duplicate", "Duplicate Line", "Ctrl+D"}, {"delline", "Delete Line", "Ctrl+L"}, {"lineup", "Move Line Up", "Ctrl+Shift+Up"}, {"linedown", "Move Line Down", "Ctrl+Shift+Down"}, {"comment", "Toggle Comment", "Ctrl+Q"}, {"upper", "UPPERCASE", "Ctrl+Shift+U"}, {"lower", "lowercase", "Ctrl+U"}, {"eol", "Switch Line Endings", ""}},
		"Search": {{"find", "Find...", "Ctrl+F"}, {"findnext", "Find Next", "F3"}, {"findprev", "Find Previous", "Shift+F3"}, {"replace", "Replace...", "Ctrl+H"}, {"goto", "Go to Line...", "Ctrl+G"}},
		"View":   {{"zoomin", "Zoom In", "Ctrl++"}, {"zoomout", "Zoom Out", "Ctrl+-"}, {"zoomreset", "Default Zoom", "Ctrl+0"}},
		"Help":   {{"keys", "Shortcuts and About", ""}},
	}
)

func (a *app) view() view {
	g := a.geometry()
	d := a.doc()
	d.top = max(0, min(d.top, len(d.lines)-1))
	var b strings.Builder
	esc := html.EscapeString
	menuW := g.ui * 5

	// The id lets a click on any bare spot reach the handler, which closes menus.
	fmt.Fprintf(&b, `<div id="app" class="app" style="font-size:%dpx;width:%dpx;height:%dpx">`, g.ui, g.W, g.H)
	fmt.Fprintf(&b, `<div class="menubar" style="%s">`, box(0, 0, g.W, g.menu))
	for i, name := range menuNames {
		cls := "mname"
		if a.menu == name {
			cls += " open"
		}
		fmt.Fprintf(&b, `<div id="menu-%s" class="%s" style="%s;line-height:%dpx">%s</div>`, name, cls, box(i*menuW, 0, menuW, g.menu), g.menu, name)
	}
	b.WriteString(`</div>`)

	a.workspaceHTML(&b, g)

	a.tabsHTML(&b, g)

	a.editorHTML(&b, g)

	// Status bar.
	col := visual(d.lines[d.caret.line], d.caret.col)
	lang := languageFor(d.name)
	fmt.Fprintf(&b, `<div class="status" style="%s;line-height:%dpx">`, box(0, g.H-g.status, g.W, g.status), g.status)
	parts := []struct {
		at   int
		text string
	}{
		{0, lang.name + " file"},
		{18, fmt.Sprintf("length : %d    lines : %d", len([]rune(d.text())), len(d.lines))},
		{44, fmt.Sprintf("Ln : %d    Col : %d    Sel : %d", d.caret.line+1, col+1, len([]rune(d.selected())))},
		{70, d.eol()},
		{85, "UTF-8"},
		{93, "INS"},
	}
	for _, p := range parts {
		fmt.Fprintf(&b, `<div class="cell" style="left:%dpx">%s</div>`, g.W*p.at/100+10, esc(p.text))
	}
	b.WriteString(`</div>`)

	if a.menu != "" {
		a.menuHTML(&b, g, menuW)
	}
	a.dialogHTML(&b, g)
	a.contextHTML(&b, g)
	b.WriteString(`</div>`)
	return view{template.HTML(b.String())} //nolint:gosec // every piece of user text is escaped above.
}

func clip(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return string(r[:max(1, n-1)]) + "…"
	}
	return s
}

func (a *app) editorHTML(b *strings.Builder, g geometry) {
	d := a.doc()
	lang := languageFor(d.name)
	fmt.Fprintf(b, `<div id="editor" class="editor" style="%s;font-size:%dpx;line-height:%dpx">`, box(g.x, g.y, g.w, g.h), g.font, g.lh)
	fmt.Fprintf(b, `<div id="gutter" class="gutter" style="%s"></div>`, box(0, 0, g.gutter, g.h))
	from, to := d.selection()
	var found []pos
	if a.dialog == "find" || a.dialog == "replace" {
		found = d.matches(a.find)
	}
	var state lexer
	for i := range d.top {
		_, state = lang.paint(d.lines[i], state)
	}
	cell := func(col int) int { return g.gutter + textPad + int(float64(col-d.offset)*g.cw) }
	mark := func(cls string, row, a, z int) {
		a, z = max(a, d.offset), min(z, d.offset+g.cols)
		if z > a {
			fmt.Fprintf(b, `<div class="%s" style="%s"></div>`, cls, box(cell(a), row*g.lh, cell(z)-cell(a), g.lh))
		}
	}
	for row := 0; row < g.rows && d.top+row < len(d.lines); row++ {
		n := d.top + row
		line := d.lines[n]
		var classes []byte
		classes, state = lang.paint(line, state)
		if n == d.caret.line {
			fmt.Fprintf(b, `<div class="current" style="%s"></div>`, box(g.gutter, row*g.lh, g.w-g.gutter, g.lh))
		}
		for _, m := range found {
			if m.line == n {
				mark("found", row, visual(line, m.col), visual(line, m.col+len([]rune(a.find.text))))
			}
		}
		if from != to && n >= from.line && n <= to.line {
			a, z := 0, visual(line, len(line))+1
			if n == from.line {
				a = visual(line, from.col)
			}
			if n == to.line {
				z = visual(line, to.col)
			}
			mark("selection", row, a, z)
		}
		// Tabs become spaces on screen; each cell keeps its rune's colour.
		var shown []rune
		var paint []byte
		for i, r := range line {
			n := 1
			if r == '\t' {
				n, r = tabWidth-len(shown)%tabWidth, ' '
			}
			for range n {
				shown, paint = append(shown, r), append(paint, classes[i])
			}
		}
		fmt.Fprintf(b, `<div class="num" style="%s">%d</div>`, box(0, row*g.lh, g.gutter-int(g.cw), g.lh), n+1)
		if d.offset >= len(shown) {
			continue
		}
		fmt.Fprintf(b, `<div class="line" style="left:%dpx;top:%dpx;height:%dpx">`, g.gutter+textPad, row*g.lh, g.lh)
		end := min(len(shown), d.offset+g.cols)
		for i := d.offset; i < end; {
			j := i + 1
			for j < end && paint[j] == paint[i] {
				j++
			}
			cls := "p"
			if paint[i] != 0 {
				cls = string(paint[i])
			}
			fmt.Fprintf(b, `<span class="%s">%s</span>`, cls, html.EscapeString(string(shown[i:j])))
			i = j
		}
		b.WriteString(`</div>`)
	}
	if row := d.caret.line - d.top; row >= 0 && row < g.rows {
		if col := visual(d.lines[d.caret.line], d.caret.col); col >= d.offset && col <= d.offset+g.cols {
			fmt.Fprintf(b, `<div class="caret" style="%s"></div>`, box(cell(col), row*g.lh, 2, g.lh))
		}
	}
	if len(d.lines) > g.rows {
		size := max(24, g.h*g.rows/len(d.lines))
		at := (g.h - size) * d.top / max(1, len(d.lines)-1)
		fmt.Fprintf(b, `<div class="thumb" style="%s"></div>`, box(g.w-10, at, 8, size))
	}
	b.WriteString(`</div>`)
}

func (a *app) menuHTML(b *strings.Builder, g geometry, menuW int) {
	at := 0
	for i, name := range menuNames {
		if name == a.menu {
			at = i * menuW
		}
	}
	row, w := g.ui+14, g.ui*21
	list := menus[a.menu]
	if a.menu == "File" {
		// As many recent files as the window has room for.
		if n := min(len(a.recent), 8, (g.H-g.menu-16)/row-len(list)-1); n > 0 {
			list = slices.Clone(list)
			for i, p := range a.recent[:n] {
				label := fmt.Sprintf("%d  %s  (%s)", i+1, filepath.Base(p), filepath.Base(filepath.Dir(p)))
				list = append(list, item{"recent" + strconv.Itoa(i), html.EscapeString(clip(label, 36)), ""})
			}
			list = append(list, item{"clearrecent", "Clear Recent Files", ""})
		}
	}
	fmt.Fprintf(b, `<div class="drop" style="%s">`, box(at, g.menu, w, len(list)*row+8))
	for i, m := range list {
		fmt.Fprintf(b, `<div id="mi-%s" class="mitem" style="%s;line-height:%dpx"></div>`, m.cmd, box(4, 4+i*row, w-8, row), row)
		fmt.Fprintf(b, `<div class="mlabel" style="left:18px;top:%dpx;line-height:%dpx">%s</div>`, 4+i*row, row, m.label)
		fmt.Fprintf(b, `<div class="mkey" style="left:%dpx;top:%dpx;line-height:%dpx">%s</div>`, w-g.ui*9, 4+i*row, row, m.key)
	}
	b.WriteString(`</div>`)
}

func (a *app) dialogHTML(b *strings.Builder, g geometry) {
	if a.dialog == "" {
		return
	}
	if a.picking() {
		a.pickerHTML(b, g)
		return
	}
	u := g.ui
	w, h := u*30, u*12
	switch a.dialog {
	case "find":
		h = u * 14
	case "replace":
		h = u * 17
	case "keys":
		h = u * 26
	}
	x, y := (g.W-w)/2, (g.H-h)/3
	find := a.dialog == "find" || a.dialog == "replace"
	if find {
		x, y = g.W-w-30, g.y+10
	} else {
		fmt.Fprintf(b, `<div class="shade" style="%s"></div>`, box(0, 0, g.W, g.H))
	}
	titles := map[string]string{"find": "Find", "replace": "Replace", "goto": "Go to Line", "overwrite": "Confirm Save As", "close": "Save", "error": "OwnNotes", "reload": "File changed", "clobber": "File changed", "keys": "Shortcuts and About"}
	esc := html.EscapeString
	bh := u*2 + 2
	fmt.Fprintf(b, `<div id="dialog" class="dialog" style="%s"><div class="dtitle" style="%s;line-height:%dpx">%s</div>`, box(x, y, w, h), box(0, 0, w-2, bh), bh, cmp.Or(titles[a.dialog], a.ws.ask.title))
	fmt.Fprintf(b, `<div id="dlg-cancel" class="dclose" style="%s;line-height:%dpx">×</div>`, box(w-bh-2, 0, bh, bh), bh)
	label := func(top int, text string) {
		fmt.Fprintf(b, `<div class="dlabel" style="left:14px;top:%dpx;width:%dpx">%s</div>`, top, w-28, esc(text))
	}
	input := func(id, value string, top, left, width int) {
		// The engine does not place an input by itself, so a box places it.
		fmt.Fprintf(b, `<div style="%s"><input id="%s" class="field" type="text" style="width:%dpx;height:%dpx;padding:%dpx 6px" value="%s"></div>`, box(left, top, width, bh), id, width, bh, (bh-u*13/10)/2, esc(value))
	}
	button := func(id, text string, col, top int, primary bool) {
		cls := "btn"
		if primary {
			cls += " primary"
		}
		bw := (w - 14*5) / 4
		fmt.Fprintf(b, `<div id="%s" class="%s" style="%s;line-height:%dpx">%s</div>`, id, cls, box(14+col*(bw+14), top, bw, bh), bh-2, text)
	}
	check := func(id, text string, on bool, left, top int) {
		mark := ""
		if on {
			mark = "✓"
		}
		fmt.Fprintf(b, `<div class="check" style="%s;line-height:%dpx">%s</div><div class="dlabel" style="left:%dpx;top:%dpx">%s</div>`, box(left, top, u+4, u+4), u+2, mark, left+u+12, top+1, text)
		fmt.Fprintf(b, `<div id="%s" class="hit" style="%s"></div>`, id, box(left, top, u*11, u+6))
	}
	switch a.dialog {
	case "find", "replace":
		label(bh+18, "Find what:")
		input("find", a.find.text, bh+12, u*8, w-u*8-16)
		top := bh*2 + 22
		if a.dialog == "replace" {
			label(top+6, "Replace with:")
			input("with", a.with, top, u*8, w-u*8-16)
			top += bh + 10
		}
		check("opt-case", "Match case", a.find.match, 14, top)
		check("opt-word", "Whole word only", a.find.word, w/2, top)
		top += u + 18
		button("dlg-ok", "Find Next", 0, top, true)
		button("dlg-prev", "Find Prev", 1, top, false)
		button("dlg-count", "Count", 2, top, false)
		if a.dialog == "replace" {
			button("dlg-replace", "Replace", 3, top, false)
			top += bh + 10
			button("dlg-all", "Replace All", 3, top, false)
		}
		label(h-u-12, a.message)
	case "goto":
		label(bh+12, fmt.Sprintf("Line number (1 - %d):", len(a.doc().lines)))
		input("field", a.field, bh+u+20, 14, w-30)
		button("dlg-ok", "Go", 2, h-bh-12, true)
		button("dlg-cancel", "Cancel", 3, h-bh-12, false)
	case "wsname":
		label(bh+12, "Name:")
		input("field", a.field, bh+u+20, 14, w-30)
		label(bh*2+u+26, clip(a.message, 48))
		button("dlg-ok", "OK", 2, h-bh-12, true)
		button("dlg-cancel", "Cancel", 3, h-bh-12, false)
	case "wsdelete":
		label(bh+16, "Delete \""+clip(path.Base(a.ws.ask.target), 30)+"\"?")
		label(bh+u+24, "Restore it from the panel's right-click menu.")
		button("dlg-ok", "Delete", 2, h-bh-12, false)
		button("dlg-cancel", "Cancel", 3, h-bh-12, true)
	case "overwrite":
		label(bh+16, clip(filepath.Base(a.field), 30)+" already exists. Replace it?")
		button("dlg-ok", "Yes", 2, h-bh-12, true)
		button("dlg-cancel", "No", 3, h-bh-12, false)
	case "close":
		label(bh+16, "Save file \""+clip(a.doc().name, 30)+"\"?")
		button("dlg-ok", "Yes", 1, h-bh-12, true)
		button("dlg-discard", "No", 2, h-bh-12, false)
		button("dlg-cancel", "Cancel", 3, h-bh-12, false)
	case "reload", "clobber":
		label(bh+14, "\""+clip(a.doc().name, 30)+"\" was changed by another program.")
		note := "Reload it? Undo brings your text back."
		if a.dialog == "clobber" {
			note = "Saving will replace that change."
		}
		label(bh+u+22, note)
		if a.dialog == "clobber" {
			button("dlg-overwrite", "Overwrite", 1, h-bh-12, false)
			button("dlg-reload", "Reload", 2, h-bh-12, true)
			button("dlg-cancel", "Cancel", 3, h-bh-12, false)
		} else {
			button("dlg-reload", "Reload", 2, h-bh-12, true)
			button("dlg-keep", "Keep mine", 3, h-bh-12, false)
		}
	case "error":
		label(bh+16, a.message)
		button("dlg-ok", "OK", 3, h-bh-12, true)
	case "keys":
		for i, line := range []string{"Ctrl+N, O, S, W  new, open, save, close", "Ctrl+F, H, F3    find, replace, find next", "Ctrl+G           go to line", "Ctrl+D, L        duplicate, delete line", "Ctrl+Shift+Up    move line (and Down)", "Ctrl+Q           toggle comment", "Tab, Shift+Tab   indent, outdent", "Ctrl+Tab         next tab", "Ctrl +, -, 0     zoom", "Unsaved text is kept when you close.", "OwnNotes, built with OwnFrame."} {
			fmt.Fprintf(b, `<div class="mono" style="left:14px;top:%dpx">%s</div>`, bh+12+i*(u+9), line)
		}
		button("dlg-ok", "OK", 3, h-bh-12, true)
	}
	b.WriteString(`</div>`)
}
