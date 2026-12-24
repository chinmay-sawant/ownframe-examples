//go:build !js

//nolint:mnd // reason: layout pixels sit next to what they place.
package main

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// The Open, Save As and Open Folder dialog, the recent files, and the folder
// the workspace panel shows.

const (
	pickLimit   = 5000 // entries of one folder
	recentLimit = 15
	stateName   = ".ownnotes-state.json"
)

type picker struct {
	dir     string // empty lists the recent files
	entries []entry
	places  []place
	sel     int
	top     int
	hidden  bool
	path    string // the address field
	note    string
	clicked time.Time
}

// saved outlives the window. It is kept in the folder the app started with.
type saved struct {
	Folder string
	Recent []string
}

func loadState(home string) (s saved) {
	// A missing or damaged file costs only the recent list.
	if data, err := os.ReadFile(filepath.Join(home, stateName)); err == nil { //nolint:gosec // our own file.
		_ = json.Unmarshal(data, &s)
	}
	return s
}

func (a *app) saveState() error {
	data, err := json.Marshal(saved{Folder: a.dir, Recent: a.recent})
	if err != nil {
		return err
	}
	return writeAtomic(filepath.Join(a.home, stateName), data)
}

func isDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

func (a *app) remember(path string) {
	list := slices.DeleteFunc(a.recent, func(p string) bool { return p == path })
	a.recent = append([]string{path}, list[:min(len(list), recentLimit-1)]...)
	a.changed()
}

// setFolder changes what the workspace panel shows.
func (a *app) setFolder(dir string) {
	if dir == a.dir {
		return
	}
	a.dir, a.ws.open, a.ws.top = dir, nil, 0
	a.wsRefresh()
	a.changed()
}

// showInTree brings a file into the panel: its folders open when it is inside
// the workspace, and otherwise the panel moves to the file's folder.
func (a *app) showInTree(path string) {
	rel, err := filepath.Rel(a.dir, path)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		a.setFolder(filepath.Dir(path))
		rel = filepath.Base(path)
	}
	parts := strings.Split(filepath.ToSlash(rel), "/")
	for i := 1; i < len(parts); i++ {
		a.wsSetOpen(strings.Join(parts[:i], "/"), true)
	}
	a.wsRefresh()
	want := filepath.ToSlash(rel)
	if i := slices.IndexFunc(a.ws.rows, func(r wsRow) bool { return r.path == want }); i >= 0 {
		_, fit := a.geometry().wsRows()
		if i < a.ws.top || i >= a.ws.top+fit {
			a.ws.top = max(0, i-fit/2)
		}
	}
}

// openRecent opens the n-th recent file. One that has gone leaves the list.
func (a *app) openRecent(ctx context.Context, n int) error {
	if n < 0 || n >= len(a.recent) {
		return a.redraw(ctx)
	}
	path := a.recent[n]
	if err := a.open(path); err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			a.recent = slices.Delete(a.recent, n, n+1)
			a.changed()
		}
		return a.fail(ctx, err)
	}
	a.showInTree(path)
	return a.edited(ctx)
}

func (a *app) picking() bool {
	return a.dialog == "open" || a.dialog == "saveas" || a.dialog == "folder"
}

// browse opens the file dialog in the folder of the active file.
func (a *app) browse(ctx context.Context, mode, name string) error {
	dir := a.dir
	if d := a.doc(); mode != "folder" && d.path != "" && isDir(filepath.Dir(d.path)) {
		dir = filepath.Dir(d.path)
	}
	home, _ := os.UserHomeDir()
	a.pick = picker{places: a.host.places(a.dir, home), hidden: a.pick.hidden} //nolint:contextcheck // bounded by its own timeout
	a.goTo(dir)
	a.page.Form().SetFormValue("path", a.pick.path)
	focus := "field"
	if mode == "folder" {
		focus = ""
	}
	return a.show(ctx, mode, name, focus)
}

// pickList is the folders, then the files, of one folder. Unlike the panel it
// follows links, as a file dialog should.
func pickList(dir string, hidden bool) ([]entry, string, error) {
	f, err := os.Open(dir) //nolint:gosec // the user chooses the folder.
	if err != nil {
		return nil, "", err
	}
	defer func() { _ = f.Close() }()
	all, err := f.ReadDir(pickLimit + 1)
	if err != nil && !errors.Is(err, io.EOF) {
		return nil, "", err
	}
	note := ""
	if len(all) > pickLimit {
		all, note = all[:pickLimit], "Only part of this folder is shown. Type a name to open others."
	}
	var out []entry
	for _, e := range all {
		if !hidden && strings.HasPrefix(e.Name(), ".") {
			continue
		}
		mode := e.Type()
		if mode&fs.ModeSymlink != 0 {
			info, err := os.Stat(filepath.Join(dir, e.Name()))
			if err != nil {
				continue // a broken link
			}
			mode = info.Mode()
		}
		if mode.IsDir() || mode.IsRegular() {
			out = append(out, entry{e.Name(), mode.IsDir()})
		}
	}
	slices.SortFunc(out, func(a, b entry) int {
		if a.dir != b.dir {
			if a.dir {
				return -1
			}
			return 1
		}
		return cmp.Or(strings.Compare(strings.ToLower(a.name), strings.ToLower(b.name)), strings.Compare(a.name, b.name))
	})
	return out, note, nil
}

// goTo lists a folder, or the recent files for "". A folder that cannot be read
// leaves the list as it was and says why.
func (a *app) goTo(dir string) {
	p := &a.pick
	if dir == "" {
		p.entries, p.note = nil, ""
		for _, r := range a.recent {
			p.entries = append(p.entries, entry{name: r})
		}
		if len(p.entries) == 0 {
			p.note = "No files opened yet."
		}
	} else {
		list, note, err := pickList(dir, p.hidden)
		if err != nil {
			var pe *fs.PathError
			if errors.As(err, &pe) {
				err = pe.Err
			}
			p.note = "Cannot open " + clip(filepath.Base(dir), 30) + ": " + err.Error()
			return
		}
		p.entries, p.note = list, note
	}
	p.dir, p.path, p.sel, p.top = dir, dir, -1, 0
	a.page.Form().SetFormValue("path", dir)
}

// pickPath is an entry of the list as a full path.
func (a *app) pickPath(name string) string {
	if filepath.IsAbs(name) {
		return name // a recent file
	}
	return filepath.Join(a.pick.dir, name)
}

func (a *app) pickName(name string) {
	a.field = name
	a.page.Form().SetFormValue("field", name)
}

// pickAddress is Enter in the address field: a folder is listed, a file chosen.
func (a *app) pickAddress(ctx context.Context) error {
	home, _ := os.UserHomeDir()
	p, err := a.host.native(a.pick.path, cmp.Or(a.pick.dir, a.dir), home)
	switch {
	case strings.TrimSpace(a.pick.path) == "":
		return nil
	case err != nil:
		a.pick.note = err.Error()
	case isDir(p) || a.dialog == "folder":
		a.goTo(p)
	default:
		a.pickName(p)
		return a.pickOK(ctx)
	}
	return a.redraw(ctx)
}

// pickOK is the Open, Save or Select Folder button.
func (a *app) pickOK(ctx context.Context) error {
	name := strings.TrimSpace(a.field)
	cwd := cmp.Or(a.pick.dir, a.dir)
	if name == "" {
		if a.dialog != "folder" {
			return nil
		}
		name = cwd
	}
	home, _ := os.UserHomeDir()
	path, err := a.host.native(name, cwd, home)
	switch {
	case err != nil:
	case a.dialog == "folder":
		if isDir(path) {
			a.setFolder(path)
			return a.dismiss(ctx)
		}
		err = errors.New("that is not a folder")
	case isDir(path):
		a.goTo(path)
		a.pickName("")
		return a.redraw(ctx)
	case a.dialog == "saveas":
		return a.saveAs(ctx, path, false)
	default:
		if err = a.open(path); err == nil {
			a.showInTree(path)
			a.changed()
			return a.dismiss(ctx)
		}
	}
	var pe *fs.PathError
	switch {
	case errors.Is(err, fs.ErrNotExist):
		a.pick.note = "There is no " + clip(filepath.Base(path), 40) + " here."
	case errors.As(err, &pe):
		a.pick.note = clip(filepath.Base(path), 30) + ": " + pe.Err.Error()
	default:
		a.pick.note = err.Error()
	}
	return a.redraw(ctx)
}

// pickClick handles the dialog's list, places and extra buttons. A click enters
// a folder or selects a file; a second click on the file opens it.
func (a *app) pickClick(ctx context.Context, kind string, n int, id string) error {
	switch {
	case kind == "row" && n >= 0 && n < len(a.pick.entries):
		e := a.pick.entries[n]
		if e.dir {
			a.goTo(a.pickPath(e.name))
			break
		}
		if a.pick.sel == n && time.Since(a.pick.clicked) < doubleClick {
			return a.pickOK(ctx)
		}
		a.pick.sel, a.pick.clicked = n, time.Now()
		a.pickName(a.pickPath(e.name))
		if a.pick.dir != "" {
			a.pickName(e.name)
		}
	case kind == "place" && n >= 0 && n < len(a.pick.places):
		a.goTo(a.pick.places[n].path)
	case id == "fd-up" && a.pick.dir != "":
		a.goTo(filepath.Dir(a.pick.dir))
	case id == "fd-hidden":
		a.pick.hidden = !a.pick.hidden
		a.goTo(a.pick.dir)
	case id == "fd-here" && a.pick.dir != "":
		a.setFolder(a.pick.dir)
		if a.dialog == "folder" {
			return a.dismiss(ctx)
		}
		a.pick.note = "The workspace now shows this folder."
	}
	return a.redraw(ctx)
}

// pickSize is the dialog's box and how many rows its list holds.
func (g geometry) pickSize() (w, h, row, fit int) {
	u := g.ui
	w, h = min(g.W-40, u*56), min(g.H-40, u*40)
	row = u + 10
	bh := u*2 + 2
	return w, h, row, max(1, (h-(bh*2+20)-(bh*2+40))/row)
}

func (a *app) pickWheel(ctx context.Context, dy float64) error {
	_, _, _, fit := a.geometry().pickSize()
	step := 3
	if dy > 0 {
		step = -3
	}
	if dy != 0 {
		a.pick.top = max(0, min(a.pick.top+step, len(a.pick.entries)-fit))
	}
	return a.redraw(ctx)
}

func (a *app) pickerHTML(b *strings.Builder, g geometry) {
	u, p := g.ui, &a.pick
	w, h, row, fit := g.pickSize()
	bh := u*2 + 2
	esc := html.EscapeString
	fmt.Fprintf(b, `<div class="shade" style="%s"></div>`, box(0, 0, g.W, g.H))
	title := map[string]string{"open": "Open", "saveas": "Save As", "folder": "Open Folder as Workspace"}[a.dialog]
	fmt.Fprintf(b, `<div id="dialog" class="dialog" style="%s"><div class="dtitle" style="%s;line-height:%dpx">%s</div>`, box((g.W-w)/2, (g.H-h)/3, w, h), box(0, 0, w-2, bh), bh, title)
	fmt.Fprintf(b, `<div id="dlg-cancel" class="dclose" style="%s;line-height:%dpx">×</div>`, box(w-bh-2, 0, bh, bh), bh)
	input := func(id, value string, left, top, width int) {
		fmt.Fprintf(b, `<div style="%s"><input id="%s" class="field" type="text" style="width:%dpx;height:%dpx;padding:%dpx 6px" value="%s"></div>`, box(left, top, width, bh), id, width, bh, (bh-u*13/10)/2, esc(value))
	}
	button := func(id, text string, left, top, width int, primary bool) {
		cls := "btn"
		if primary {
			cls += " primary"
		}
		fmt.Fprintf(b, `<div id="%s" class="%s" style="%s;line-height:%dpx">%s</div>`, id, cls, box(left, top, width, bh), bh-2, text)
	}
	input("path", p.path, 14, bh+10, w-u*6-38)
	button("fd-up", "Up", w-u*6-14, bh+10, u*6, false)

	top, side := bh*2+20, u*11
	for i, pl := range p.places {
		cls := "wsrow"
		if pl.path == p.dir {
			cls += " on"
		}
		if i >= fit {
			break
		}
		fmt.Fprintf(b, `<div id="place-%d" class="%s" style="%s;line-height:%dpx"></div>`, i, cls, box(14, top+i*row, side, row), row)
		fmt.Fprintf(b, `<div class="wsi" style="left:20px;top:%dpx;line-height:%dpx">%s</div>`, top+i*row, row, esc(clip(pl.label, (side-10)*100/(u*53))))
	}
	left, width := side+24, w-side-38
	fmt.Fprintf(b, `<div class="plist" style="%s"></div>`, box(left, top, width, fit*row+2))
	p.top = max(0, min(p.top, len(p.entries)-fit))
	for i := p.top; i < len(p.entries) && i < p.top+fit; i++ {
		e := p.entries[i]
		y := top + 1 + (i-p.top)*row
		cls := "wsrow"
		if i == p.sel {
			cls += " on"
		}
		fmt.Fprintf(b, `<div id="row-%d" class="%s" style="%s"></div>`, i, cls, box(left+1, y, width-12, row))
		mid := y + row/2
		if e.dir {
			fmt.Fprintf(b, `<div class="wsi wstab" style="%s"></div><div class="wsi wsfolder" style="%s"></div>`, box(left+8, mid-7, 7, 3), box(left+8, mid-4, 15, 10))
		} else {
			fmt.Fprintf(b, `<div class="wsi wsfile %s" style="%s"></div>`, wsKind(e.name), box(left+9, mid-7, 12, 14))
		}
		name, room := e.name, max(8, (width-44)*100/(u*53))
		if p.dir == "" { // a recent file: its name, then where it is
			name = filepath.Base(e.name) + "    " + filepath.Dir(e.name)
		}
		fmt.Fprintf(b, `<div class="wsi wsname" style="%s;line-height:%dpx">%s</div>`, box(left+30, y, width-44, row), row, esc(clip(name, room)))
	}
	if n := len(p.entries); n > fit {
		track := fit * row
		size := max(24, track*fit/n)
		fmt.Fprintf(b, `<div class="thumb" style="%s"></div>`, box(left+width-9, top+(track-size)*p.top/(n-fit), 6, size))
	}
	foot := h - bh*2 - 24
	if a.dialog != "folder" {
		fmt.Fprintf(b, `<div class="dlabel" style="left:14px;top:%dpx">File name:</div>`, foot+6)
		input("field", a.field, left, foot, width)
	}
	fmt.Fprintf(b, `<div class="dlabel" style="left:%dpx;top:%dpx;width:%dpx;height:%dpx;overflow:hidden">%s</div>`, left, foot+bh+2, width, u+6, esc(clip(p.note, max(10, width*100/(u*53)))))
	last := h - bh - 10
	mark := ""
	if p.hidden {
		mark = "✓"
	}
	fmt.Fprintf(b, `<div class="check" style="%s;line-height:%dpx">%s</div><div class="dlabel" style="left:%dpx;top:%dpx">Hidden files</div><div id="fd-hidden" class="hit" style="%s"></div>`, box(14, last+6, u+4, u+4), u+2, mark, u+26, last+7, box(14, last+6, u*9, u+6))
	bw, verb := u*6, "Open"
	switch a.dialog {
	case "saveas":
		verb = "Save"
	case "folder":
		verb = "Select Folder"
		bw = u * 8
	}
	button("dlg-ok", verb, w-bw*2-24, last, bw, true)
	button("dlg-cancel", "Cancel", w-bw-14, last, bw, false)
	if a.dialog != "folder" {
		button("fd-here", "Set as Workspace", w-bw*2-u*11-34, last, u*11, false)
	}
	b.WriteString(`</div>`)
}
