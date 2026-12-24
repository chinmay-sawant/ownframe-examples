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
	"path"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/chinmay-sawant/ownframe"
)

// The "Folder as Workspace" panel. Every path in it is relative to the
// workspace and slash separated, and every change goes through os.Root, so no
// name or link can reach outside the folder.

const (
	wsMaxEntries = 1000 // of one folder
	wsMaxRows    = 2000 // of the whole tree
	wsPoll       = time.Second
)

// wsRow is one visible line of the tree.
type wsRow struct {
	path      string
	depth     int
	dir, open bool
	note      string // a line that only says something, such as "more"
}

// wsAsk is what the name or delete dialog is about.
type wsAsk struct {
	op     string // "newfile", "newfolder", "rename" or "delete"
	target string // the folder to create in, or the entry to change
	dir    bool
	title  string
}

type workspace struct {
	open map[string]bool // expanded folders
	rows []wsRow
	top  int // first row on screen
	next time.Time
	ask  wsAsk
	gone map[*doc]bool // tabs whose file vanished
}

func (a *app) full(rel string) string { return filepath.Join(a.dir, filepath.FromSlash(rel)) }

// within reports whether p is base or lies under it.
func within(p, base, sep string) bool { return p == base || strings.HasPrefix(p, base+sep) }

// wsScan builds the visible rows from the disk. Folders that have gone or
// cannot be read are collapsed.
func (a *app) wsScan() []wsRow {
	root, err := os.OpenRoot(a.dir)
	if err != nil {
		return []wsRow{{note: "(folder not available)"}}
	}
	defer func() { _ = root.Close() }()
	var rows []wsRow
	var walk func(rel string, depth int) error
	walk = func(rel string, depth int) error {
		list, more, err := listDir(root, rel, wsMaxEntries)
		if err != nil {
			return err
		}
		for _, e := range list {
			if len(rows) >= wsMaxRows {
				more = true
				break
			}
			p := path.Join(rel, e.name)
			rows = append(rows, wsRow{path: p, depth: depth, dir: e.dir, open: e.dir && a.ws.open[p]})
			if at := len(rows) - 1; rows[at].open && walk(p, depth+1) != nil {
				rows[at].open = false
				delete(a.ws.open, p)
			}
		}
		if more {
			rows = append(rows, wsRow{depth: depth, note: "… more not shown"})
		}
		return nil
	}
	if err := walk("", 0); err != nil {
		return []wsRow{{note: "(folder not available)"}}
	}
	return rows
}

// wsRefresh rereads the tree and the files of the open tabs. It reports
// whether anything on screen changed.
func (a *app) wsRefresh() bool {
	rows := a.wsScan()
	changed := !slices.Equal(rows, a.ws.rows)
	a.ws.rows = rows
	// A file deleted outside the app leaves its tab as unsaved text.
	for _, d := range a.docs {
		if d.path == "" {
			continue
		}
		_, err := os.Stat(d.path)
		switch {
		case errors.Is(err, fs.ErrNotExist):
			// Nothing is left to choose between.
			changed = changed || d.conflict || d.saved != -1
			d.conflict = false
			if d.saved != -1 {
				a.wsLost(d)
			}
		case err == nil && a.ws.gone[d]:
			// It came back: clean again if it holds what the tab holds.
			// A different text is a change like any other.
			delete(a.ws.gone, d)
			if o, err := openFile(d.path); err == nil && o.text() == d.text() && o.crlf == d.crlf {
				d.saved, d.disk = d.rev, o.disk
				a.changed()
				changed = true
			}
		}
	}
	for _, d := range a.docs {
		if !d.conflict && !a.ws.gone[d] && d.changedOnDisk(false) {
			d.conflict, d.later, changed = true, false, true
		}
	}
	return changed
}

// wsLost marks a tab whose file is no longer there.
func (a *app) wsLost(d *doc) {
	if a.ws.gone == nil {
		a.ws.gone = map[*doc]bool{}
	}
	a.ws.gone[d] = true
	d.saved, d.typing = -1, false
	a.changed()
}

// wsTick looks at the disk about once a second.
func (a *app) wsTick(ctx context.Context) error {
	now := time.Now()
	changed := false
	if !now.Before(a.ws.next) {
		a.ws.next = now.Add(wsPoll)
		changed = a.wsRefresh()
		// Ask about the tab in view once nothing else is open.
		if a.dialog == "reload" && !a.doc().conflict {
			a.dialog, changed = "", true
		}
		if d := a.doc(); a.dialog == "" && a.ctx == nil && a.menu == "" && d.conflict && !d.later {
			a.page.WantFrameAt(a.ws.next)
			return a.show(ctx, "reload", "", "")
		}
	}
	// An idle window draws no frames, and so no ticks, unless asked.
	a.page.WantFrameAt(a.ws.next)
	if changed {
		return a.redraw(ctx)
	}
	return nil
}

// rows and height of the tree on screen.
func (g geometry) wsRows() (row, fit int) {
	row = g.ui + 10
	return row, max(1, (g.H-g.menu-g.tool-g.status-g.tabs-4)/row)
}

// wsKind picks the CSS marker of a file from its name.
func wsKind(name string) string {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".go":
		return "go"
	case ".js", ".ts", ".jsx", ".tsx", ".mjs", ".json":
		return "js"
	case ".html", ".htm", ".xml", ".svg":
		return "web"
	case ".css", ".scss":
		return "css"
	case ".md", ".txt", ".log":
		return "txt"
	case ".sh", ".py", ".rb", ".ps1", ".bat":
		return "sh"
	}
	return "any"
}

func (a *app) workspaceHTML(b *strings.Builder, g geometry) {
	row, fit := g.wsRows()
	a.ws.top = max(0, min(a.ws.top, len(a.ws.rows)-fit))
	h := g.H - g.menu - g.tool - g.status
	fmt.Fprintf(b, `<div id="ws-panel" class="side" style="%s"><div id="ws-head" class="shead" style="%s;line-height:%dpx">Folder as Workspace</div>`, box(0, g.menu+g.tool, g.side, h), box(0, 0, g.side-1, g.tabs), g.tabs)
	active := a.doc().path
	if active != "" {
		active = filepath.Clean(active)
	}
	for i := a.ws.top; i < len(a.ws.rows) && i < a.ws.top+fit; i++ {
		r := a.ws.rows[i]
		y := g.tabs + 4 + (i-a.ws.top)*row
		x := 6 + min(r.depth, 8)*14
		if r.note != "" {
			fmt.Fprintf(b, `<div class="wsnote" style="left:%dpx;top:%dpx;line-height:%dpx">%s</div>`, x+14, y, row, r.note)
			continue
		}
		id := "file-" + strconv.Itoa(i)
		if r.dir {
			id = "ws-dir-" + strconv.Itoa(i)
		}
		cls := "wsrow"
		if !r.dir && active == a.full(r.path) || a.ctx != nil && a.ctxID == id {
			cls += " on"
		}
		name := path.Base(r.path)
		fmt.Fprintf(b, `<div id="%s" class="%s" style="%s"></div>`, id, cls, box(0, y, g.side-10, row))
		mid := y + row/2
		if r.dir {
			arrow := "▸"
			if r.open {
				arrow = "▾"
			}
			fmt.Fprintf(b, `<div class="wsi wsarrow" style="left:%dpx;top:%dpx;line-height:%dpx">%s</div>`, x, y, row, arrow)
			fmt.Fprintf(b, `<div class="wsi wstab" style="%s"></div><div class="wsi wsfolder" style="%s"></div>`, box(x+14, mid-7, 7, 3), box(x+14, mid-4, 15, 10))
		} else {
			fmt.Fprintf(b, `<div class="wsi wsfile %s" style="%s"><div class="wsi wsline" style="%s"></div><div class="wsi wsline" style="%s"></div></div>`, wsKind(name), box(x+15, mid-7, 12, 14), box(2, 4, 6, 1), box(2, 7, 6, 1))
		}
		at := x + 34
		fmt.Fprintf(b, `<div class="wsi wsname" style="left:%dpx;top:%dpx;width:%dpx;height:%dpx;line-height:%dpx">%s</div>`, at, y, g.side-at-12, row, row, html.EscapeString(clip(name, max(4, (g.side-at-12)*100/(g.ui*53)))))
	}
	if n := len(a.ws.rows); n > fit {
		track := fit * row
		size := max(24, track*fit/n)
		fmt.Fprintf(b, `<div class="thumb" style="%s"></div>`, box(g.side-9, g.tabs+4+(track-size)*a.ws.top/(n-fit), 6, size))
	}
	b.WriteString(`</div>`)
}

const wsCSS = `
.wsrow{cursor:default}
.wsrow:hover{background:#e5f1fb}
.wsrow.on{background:#cce4f7}
.wsi{pointer-events:none}
.wsarrow{color:#555}
.wsname{overflow:hidden}
.wsnote{color:#777}
.wstab{background:#d9a13b}
.wsfolder{background:#f2c55c;border:1px solid #c8922f}
.wsfile{background:#fff;border:1px solid #8a8a8a}
.wsline{background:#9a9a9a}
.wsfile.go{border:2px solid #00add8}
.wsfile.js{border:2px solid #d8b400}
.wsfile.web{border:2px solid #e0662b}
.wsfile.css{border:2px solid #2965f1}
.wsfile.sh{border:2px solid #3c9a46}
`

// wsWheel scrolls the tree when the pointer is over it.
func (a *app) wsWheel(ctx context.Context, x, y, dy float64) (bool, error) {
	g := a.geometry()
	if a.ctx != nil || a.menu != "" || a.dialog != "" && a.dialog != "find" && a.dialog != "replace" ||
		x < 0 || x >= float64(g.side) || y < float64(g.menu+g.tool) || y >= float64(g.H-g.status) {
		return false, nil
	}
	if box, ok := a.page.BoxByID("dialog"); ok && x >= box.X && x <= box.X+box.W && y >= box.Y && y <= box.Y+box.H {
		return false, nil
	}
	_, fit := g.wsRows()
	step := 3
	if dy > 0 {
		step = -3
	}
	if dy == 0 {
		return true, nil
	}
	a.ws.top = max(0, min(a.ws.top+step, len(a.ws.rows)-fit))
	return true, a.redraw(ctx)
}

// wsRowAt is the tree row an element id stands for.
func (a *app) wsRowAt(id string) (wsRow, bool) {
	s, ok := strings.CutPrefix(id, "ws-dir-")
	if !ok {
		s, ok = strings.CutPrefix(id, "file-")
	}
	n, err := strconv.Atoi(s)
	if !ok || err != nil || n < 0 || n >= len(a.ws.rows) || a.ws.rows[n].note != "" {
		return wsRow{}, false
	}
	return a.ws.rows[n], true
}

// wsClick opens a file or toggles a folder.
func (a *app) wsClick(ctx context.Context, id string) error {
	a.menu = ""
	if r, ok := a.wsRowAt(id); ok {
		var err error
		if r.dir {
			err = a.wsToggle(r.path)
		} else {
			err = a.wsOpen(r.path)
		}
		if err != nil {
			return a.fail(ctx, err)
		}
	}
	return a.redraw(ctx)
}

// wsDo runs f on the workspace root. Errors name the entry, not the whole
// path, so they fit the dialog.
func (a *app) wsDo(f func(*os.Root) error) error {
	root, err := os.OpenRoot(a.dir)
	if err == nil {
		err = f(root)
		_ = root.Close()
	}
	var pe *fs.PathError
	var le *os.LinkError
	switch {
	case errors.As(err, &pe):
		return fmt.Errorf("%s: %w", clip(path.Base(filepath.ToSlash(pe.Path)), 24), pe.Err)
	case errors.As(err, &le):
		return fmt.Errorf("%s: %w", clip(path.Base(filepath.ToSlash(le.Old)), 24), le.Err)
	}
	return err
}

func (a *app) wsOpen(rel string) error {
	err := a.wsDo(func(root *os.Root) error {
		info, err := root.Lstat(rel)
		if err == nil && !info.Mode().IsRegular() {
			err = errors.New("not a plain file")
		}
		return err
	})
	// A tab keeps the text of a file that has gone, so it can still be shown.
	if i := slices.IndexFunc(a.docs, func(d *doc) bool { return d.path == a.full(rel) }); i >= 0 {
		a.active = i
		err = nil
	} else if err == nil {
		err = a.open(a.full(rel))
	}
	a.wsRefresh()
	if err != nil {
		return err
	}
	a.changed()
	return nil
}

func (a *app) wsSetOpen(rel string, open bool) {
	if a.ws.open == nil {
		a.ws.open = map[string]bool{}
	}
	if open {
		a.ws.open[rel] = true
	} else {
		delete(a.ws.open, rel)
	}
}

// wsToggle expands or collapses a folder, saying why when it cannot be read.
func (a *app) wsToggle(rel string) error {
	if a.ws.open[rel] {
		a.wsSetOpen(rel, false)
		a.wsRefresh()
		return nil
	}
	err := a.wsDo(func(root *os.Root) error {
		_, _, err := listDir(root, rel, 1)
		return err
	})
	a.wsSetOpen(rel, err == nil)
	a.wsRefresh()
	return err
}

// wsExpandAll opens folders level by level until the tree is full.
func (a *app) wsExpandAll() error {
	return a.wsDo(func(root *os.Root) error {
		queue, count := []string{""}, 0
		for len(queue) > 0 && count < wsMaxRows {
			rel := queue[0]
			queue = queue[1:]
			list, _, err := listDir(root, rel, wsMaxEntries)
			if err != nil {
				continue // an unreadable folder stays closed
			}
			if rel != "" {
				a.wsSetOpen(rel, true)
			}
			count += len(list)
			for _, e := range list {
				if e.dir {
					queue = append(queue, path.Join(rel, e.name))
				}
			}
		}
		return nil
	})
}

// wsCopy puts text on the clipboard, and keeps it for pasting in the app.
func (a *app) wsCopy(text string) error {
	a.clipboard = text
	if err := ownframe.Write(text); err != nil {
		return errors.New("the system clipboard is not available")
	}
	return nil
}

// workspaceMenu is the right-click menu of the folder panel.
func (a *app) workspaceMenu(id string) []menuItem {
	// A menu item opens a dialog, or changes the tree.
	do := func(f func() error) func(context.Context) error {
		return func(context.Context) error { return f() }
	}
	ask := func(q wsAsk, value string) func(context.Context) error {
		return func(ctx context.Context) error {
			a.ws.ask = q
			dialog, focus := "wsname", "field"
			if q.op == "delete" {
				dialog, focus = "wsdelete", ""
			}
			return a.show(ctx, dialog, value, focus)
		}
	}
	newIn := func(dir string) []menuItem {
		return []menuItem{
			{label: "New File...", run: ask(wsAsk{op: "newfile", target: dir, title: "New File"}, "")},
			{label: "New Folder...", run: ask(wsAsk{op: "newfolder", target: dir, title: "New Folder"}, "")},
		}
	}
	r, ok := a.wsRowAt(id)
	if !ok {
		return append(newIn(""), menuItem{},
			menuItem{label: "Open Folder as Workspace...", run: func(ctx context.Context) error { return a.browse(ctx, "folder", "") }},
			menuItem{label: "Restore Last Deleted", off: a.wsNothingDeleted(), run: do(func() error { err := a.wsRestore(); a.wsRefresh(); return err })},
			menuItem{label: "Refresh", run: do(func() error { a.wsRefresh(); return nil })},
			menuItem{label: "Expand All", run: do(func() error { err := a.wsExpandAll(); a.wsRefresh(); return err })},
			menuItem{label: "Collapse All", run: do(func() error { a.ws.open = nil; a.ws.top = 0; a.wsRefresh(); return nil })})
	}
	name, parent := path.Base(r.path), path.Dir(r.path)
	if parent == "." {
		parent = ""
	}
	change := []menuItem{
		{},
		{label: "Rename...", run: ask(wsAsk{op: "rename", target: r.path, dir: r.dir, title: "Rename"}, name)},
		{label: "Delete", run: ask(wsAsk{op: "delete", target: r.path, dir: r.dir, title: "Delete"}, "")},
		{},
		{label: "Copy Full Path", run: do(func() error { return a.wsCopy(a.full(r.path)) })},
	}
	if !r.dir {
		items := []menuItem{{label: "Open", run: do(func() error { return a.wsOpen(r.path) })}}
		items = append(items, newIn(parent)[0])
		return append(append(items, change...), menuItem{label: "Copy File Name", run: do(func() error { return a.wsCopy(name) })})
	}
	label := "Expand"
	if r.open {
		label = "Collapse"
	}
	items := append([]menuItem{{label: label, run: do(func() error { return a.wsToggle(r.path) })}, {}}, newIn(r.path)...)
	return append(append(items, change...), menuItem{label: "Copy Folder Name", run: do(func() error { return a.wsCopy(name) })})
}

// wsName checks a name typed for a new or renamed entry. A name is one path
// element, and not a hidden one, which the panel would not show.
func wsName(name string) error {
	bad := `/\`
	if runtime.GOOS == "windows" {
		bad += `<>:"|?*`
	}
	switch {
	case name == "":
		return errors.New("type a name")
	case strings.HasPrefix(name, "."):
		return errors.New("a name cannot start with a dot")
	case strings.ContainsAny(name, bad) || strings.ContainsFunc(name, unicode.IsControl):
		return errors.New("a name cannot contain " + bad + " or control characters")
	case len(name) > 200:
		return errors.New("that name is too long")
	}
	return nil
}

// wsOK is the OK button of the name and delete dialogs. A refused name keeps
// the dialog open.
func (a *app) wsOK(ctx context.Context) error {
	q := a.ws.ask
	var err error
	if q.op == "delete" {
		err = a.wsDelete(q.target, q.dir)
	} else {
		name := strings.TrimSpace(a.field)
		if err = wsName(name); err == nil {
			switch q.op {
			case "rename":
				err = a.wsRename(q.target, name)
			default:
				err = a.wsCreate(path.Join(q.target, name), q.op == "newfolder")
			}
		}
		if err != nil {
			a.message = err.Error()
			return a.redraw(ctx)
		}
	}
	a.wsRefresh()
	if err != nil {
		return a.fail(ctx, err)
	}
	a.changed()
	return a.dismiss(ctx)
}

// wsTaken refuses a path that an open tab still holds, though no file is there.
func (a *app) wsTaken(full string) error {
	if slices.ContainsFunc(a.docs, func(d *doc) bool { return d.path != "" && within(d.path, full, string(filepath.Separator)) }) {
		return errors.New("that name is open in a tab")
	}
	return nil
}

func (a *app) wsCreate(rel string, folder bool) error {
	err := a.wsDo(func(root *os.Root) error {
		if _, err := root.Lstat(rel); err == nil {
			return errors.New("that name already exists")
		}
		if err := a.wsTaken(a.full(rel)); err != nil {
			return err
		}
		if folder {
			return root.Mkdir(rel, dirPerm)
		}
		f, err := root.OpenFile(rel, os.O_WRONLY|os.O_CREATE|os.O_EXCL, filePerm)
		if err != nil {
			return err
		}
		return f.Close()
	})
	if err != nil {
		return err
	}
	if parent := path.Dir(rel); parent != "." {
		a.wsSetOpen(parent, true)
	}
	if folder {
		return nil
	}
	return a.open(a.full(rel))
}

func (a *app) wsRename(old, name string) error {
	to := path.Join(path.Dir(old), name)
	if to == old {
		return nil
	}
	err := a.wsDo(func(root *os.Root) error {
		from, err := root.Lstat(old)
		if err != nil {
			return err
		}
		// Rename would replace what is there. The same file under another
		// case, on a disk that ignores case, is not "there".
		if info, err := root.Lstat(to); err == nil {
			if !os.SameFile(from, info) || !strings.EqualFold(old, to) {
				return errors.New("that name already exists")
			}
		} else if err := a.wsTaken(a.full(to)); err != nil {
			return err
		}
		return root.Rename(old, to)
	})
	if err != nil {
		return err
	}
	// Open tabs and expanded folders follow the new name.
	was, now, sep := a.full(old), a.full(to), string(filepath.Separator)
	for _, d := range a.docs {
		if d.path != "" && within(d.path, was, sep) {
			d.path = now + d.path[len(was):]
			d.name = filepath.Base(d.path)
		}
	}
	var moved []string
	for p := range a.ws.open {
		if within(p, old, "/") {
			moved = append(moved, p)
		}
	}
	for _, p := range moved {
		delete(a.ws.open, p)
		a.wsSetOpen(to+p[len(old):], true)
	}
	return nil
}

// wsDeleted is the newest thing in the trash: its folder there and its path.
func (a *app) wsDeleted() (slot, rel string) {
	// A link there could lead anywhere.
	if info, err := os.Lstat(filepath.Join(a.dir, wsTrash)); err != nil || !info.IsDir() {
		return "", ""
	}
	slots, err := os.ReadDir(filepath.Join(a.dir, wsTrash))
	if err != nil || len(slots) == 0 {
		return "", ""
	}
	slot = path.Join(wsTrash, slots[len(slots)-1].Name()) // names sort by time
	// Walk down the folders that only lead to the deleted item.
	for {
		list, err := os.ReadDir(filepath.Join(a.dir, slot, rel))
		if err != nil || len(list) != 1 {
			return slot, rel
		}
		rel = path.Join(rel, list[0].Name())
	}
}

func (a *app) wsNothingDeleted() bool {
	_, rel := a.wsDeleted()
	return rel == ""
}

// wsRestore puts the newest deleted item back where it was.
func (a *app) wsRestore() error {
	slot, rel := a.wsDeleted()
	if rel == "" {
		return nil
	}
	return a.wsDo(func(root *os.Root) error {
		if _, err := root.Lstat(rel); err == nil {
			return errors.New(rel + " exists again; rename it first")
		}
		if err := root.MkdirAll(path.Dir(rel), dirPerm); err != nil {
			return err
		}
		if err := root.Rename(path.Join(slot, rel), rel); err != nil {
			return err
		}
		return root.RemoveAll(slot) // only the empty folders that led to it
	})
}

// Deleted items move here, inside the workspace. The tree hides the name.
const wsTrash = ".ownnotes-trash"

// wsDelete moves a file, or a folder with nothing in it, to the trash. A tab of
// the file keeps its text as unsaved work.
func (a *app) wsDelete(rel string, folder bool) error {
	err := a.wsDo(func(root *os.Root) error {
		info, err := root.Lstat(rel)
		if err != nil {
			return err
		}
		if info.IsDir() != folder || !folder && !info.Mode().IsRegular() {
			return errors.New("it has changed on disk")
		}
		if folder {
			if list, err := fs.ReadDir(root.FS(), rel); err == nil && len(list) > 0 {
				return errors.New("only an empty folder can be deleted (hidden files count)")
			}
		}
		// One folder per deletion, keeping the path so it can be put back.
		if info, err := root.Lstat(wsTrash); err == nil && !info.IsDir() {
			return errors.New(wsTrash + " is not a folder")
		}
		slot := path.Join(wsTrash, fmt.Sprintf("%020d", time.Now().UnixNano()))
		to := path.Join(slot, rel)
		if err = root.MkdirAll(path.Dir(to), dirPerm); err == nil {
			err = root.Rename(rel, to)
		}
		if err != nil {
			_ = root.RemoveAll(slot) // nothing moved: it holds only empty folders
		}
		return err
	})
	if err != nil {
		return err
	}
	delete(a.ws.open, rel)
	for _, d := range a.docs {
		if d.path == a.full(rel) && d.saved != -1 {
			a.wsLost(d)
		}
	}
	return nil
}
