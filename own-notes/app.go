//go:build !js

//nolint:mnd // reason: layout pixels sit next to what they place.
package main

import (
	"context"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/chinmay-sawant/ownframe"
)

const (
	sessionDelay = 500 * time.Millisecond
	repeatDelay  = 400 * time.Millisecond
	repeatEvery  = 35 * time.Millisecond
	doubleClick  = 400 * time.Millisecond
)

type app struct {
	page   *ownframe.Page
	dir    string // the folder the workspace panel shows
	home   string // where the tabs and recent files are kept
	recent []string
	pick   picker
	host   host
	docs   []*doc
	active int
	ws     workspace

	menu, dialog, message string
	ctx                   *contextMenu
	ctxID                 string // element of the last right-click
	find                  query
	with, field           string
	closing               int // tab the unsaved-changes dialog is about
	closeAfter            bool
	savingAll             bool   // Save All goes on after the question
	queue                 []*doc // tabs still to close
	keep                  *doc   // tab to show when the queue is done

	// The tab bar: the first tab shown, what was active and how many fit when
	// it last followed the active tab, and the last click on its empty part.
	tabFirst, tabRoom int
	tabSeen           *doc
	tabsClicked       time.Time

	ctrl, shift bool
	clipboard   string
	// down reads the real keyboard. The window drops the release of a very
	// quick tap, so KeyUp alone cannot say a key is up. Nil in tests.
	down func(name string) bool
	// browser is set when served headless: the browser repeats held keys
	// itself.
	browser bool

	dragging     bool
	mouseX       float64
	mouseY       float64
	lastClick    time.Time
	lastClickPos pos
	// pressX and pressY are where the drag gesture began. tap is set when it
	// ends unmoved: the engine then presses there again, as part of the click.
	pressX, pressY float64
	tap            bool

	held        string
	repeatAt    time.Time
	saveAt      time.Time
	width, high int
	zoom        int // extra font pixels
}

func newApp(dir string) (*app, error) {
	if err := seed(dir); err != nil {
		return nil, err
	}
	docs, active, err := loadSession(dir)
	if err != nil {
		return nil, err
	}
	a := &app{dir: dir, home: dir, host: thisHost(), docs: docs, active: active, closing: -1}
	s := loadState(dir)
	a.recent = s.Recent
	if s.Folder != "" && isDir(s.Folder) {
		a.dir = s.Folder
	}
	if len(a.docs) == 0 {
		for _, name := range []string{"readme.md", "server.go"} {
			if d, err := openFile(filepath.Join(dir, name)); err == nil {
				a.docs = append(a.docs, d)
			}
		}
	}
	if len(a.docs) == 0 {
		a.newDoc()
		a.active = 0
	}
	page, err := ownframe.New(ownframe.Config{
		Title: "OwnNotes", HTML: pageHTML, Width: 1280, Height: 820, MinWidth: 720, MinHeight: 480,
		// The app zooms its own text. A scaled page would misplace the menus.
		DisableKeyZoom: true, DisableWheelZoom: true,
	})
	if err != nil {
		return nil, err
	}
	a.page = page
	a.wsRefresh()
	page.Handle(ownframe.Handlers{
		Click: a.click, Press: a.press, DragStart: a.dragStart, DragMove: a.dragMove, DragEnd: a.dragEnd,
		KeyDown: a.keyDown, KeyUp: a.keyUp, Type: a.typed, Backspace: a.backspace, DeleteWord: a.deleteWord,
		Submit: a.submit, Change: a.change, Wheel: a.wheel,
		Copy: a.copyText, Cut: a.cutText, Paste: a.paste, SelectAll: a.selectAll,
		Undo: a.edit((*buffer).undoStep), Redo: a.edit((*buffer).redoStep),
		ContextMenuFor: a.contextTarget, PresentMenu: a.presentMenu, Hover: a.hover,
	})
	page.SetTick(a.tick)
	page.SetData(a.view())
	return a, nil
}

func (a *app) doc() *doc { return a.docs[a.active] }

// redraw paints the current state. Handlers call it: an idle page does not
// repaint on its own.
func (a *app) redraw(ctx context.Context) error {
	if w, h := a.page.Size(); w != a.width || h != a.high {
		// A menu would be left where the old window had it.
		a.menu, a.ctx, a.width, a.high = "", nil, w, h
	}
	a.page.SetData(a.view())
	return a.page.Redraw(ctx)
}

// changed queues the session backup.
func (a *app) changed() {
	a.saveAt = time.Now().Add(sessionDelay)
	a.page.WantFrameAt(a.saveAt)
}

func (a *app) flush() error {
	a.saveAt = time.Time{}
	return errors.Join(saveSession(a.home, a.docs, a.active), a.saveState())
}

// typing reports whether input belongs to the editor rather than a dialog field.
func (a *app) typing() bool {
	return a.page.Form().FocusID() == "" && !a.modal()
}

// modal reports that a dialog is waiting for an answer, so nothing else runs.
func (a *app) modal() bool {
	return a.dialog != "" && a.dialog != "find" && a.dialog != "replace"
}

// closeMenus shuts the right-click and drop-down menus, and reports whether
// one was open.
func (a *app) closeMenus() bool {
	open := a.ctx != nil || a.menu != ""
	a.ctx, a.menu = nil, ""
	return open
}

// hover moves an open drop-down to the menu name under the pointer.
func (a *app) hover(ctx context.Context, _, next ownframe.Box) (bool, error) {
	name, ok := strings.CutPrefix(next.ID, "menu-")
	if !ok || a.menu == "" || a.menu == name {
		return false, nil
	}
	a.menu = name
	return true, a.redraw(ctx)
}

// reveal scrolls so the caret is on screen.
func (a *app) reveal() {
	d, g := a.doc(), a.geometry()
	if d.caret.line < d.top {
		d.top = d.caret.line
	}
	if d.caret.line >= d.top+g.rows {
		d.top = d.caret.line - g.rows + 1
	}
	col := visual(d.lines[d.caret.line], d.caret.col)
	if col < d.offset {
		d.offset = max(0, col-8)
	}
	if col >= d.offset+g.cols {
		d.offset = col - g.cols + 8
	}
}

// edited follows every change of text or caret.
func (a *app) edited(ctx context.Context) error {
	a.menu, a.ctx = "", nil
	a.reveal()
	a.changed()
	return a.redraw(ctx)
}

func (a *app) edit(f func(*buffer)) func(context.Context) error {
	return func(ctx context.Context) error {
		if !a.typing() {
			return nil
		}
		f(a.doc().buffer)
		return a.edited(ctx)
	}
}

func (a *app) typed(ctx context.Context, text string) error {
	// Text only arrives without Ctrl, so a release lost to Alt+Tab ends here.
	a.ctrl = false
	return a.edit(func(b *buffer) { b.insert(text) })(ctx)
}

func (a *app) backspace(ctx context.Context) error { return a.edit((*buffer).backspace)(ctx) }

func (a *app) deleteWord(ctx context.Context) error {
	return a.edit(func(b *buffer) {
		if b.caret == b.anchor {
			b.delete(b.wordLeft(b.caret), b.caret)
		} else {
			b.backspace()
		}
	})(ctx)
}

// copyText takes the selection, or the whole line when there is none.
func (a *app) copyText(context.Context) (string, bool, error) {
	if !a.typing() {
		return "", false, nil
	}
	b := a.doc().buffer
	a.clipboard = b.selected()
	if a.clipboard == "" {
		a.clipboard = string(b.lines[b.caret.line]) + "\n"
	}
	return a.clipboard, true, nil
}

func (a *app) cutText(ctx context.Context) (string, bool, error) {
	text, ok, err := a.copyText(ctx)
	if !ok || err != nil {
		return text, ok, err
	}
	return text, true, a.edit(func(b *buffer) {
		if b.caret == b.anchor {
			b.deleteLines()
		} else {
			b.backspace()
		}
	})(ctx)
}

func (a *app) paste(ctx context.Context, text string) error {
	if !utf8.ValidString(text) {
		return nil
	}
	return a.edit(func(b *buffer) { b.typing = false; b.insert(text) })(ctx)
}

func (a *app) selectAll(ctx context.Context) error {
	return a.edit(func(b *buffer) {
		b.move(pos{}, false)
		b.move(pos{len(b.lines) - 1, len(b.lines[len(b.lines)-1])}, true)
	})(ctx)
}

func (a *app) keyDown(ctx context.Context, key string) error {
	if a.down != nil {
		a.ctrl, a.shift = a.down("control"), a.down("shift")
	}
	switch {
	case strings.HasPrefix(key, "control"), strings.HasPrefix(key, "meta"):
		a.ctrl = true
		return nil
	case strings.HasPrefix(key, "shift") && !strings.Contains(key, "+"):
		a.shift = true
		return nil
	case a.closeMenus(): // any other key closes an open menu first
		if err := a.redraw(ctx); err != nil || key == "escape" {
			return err
		}
		return a.keyDown(ctx, key)
	case key == "escape" && a.dialog == "reload":
		a.doc().keepMine()
		a.changed()
		return a.dismiss(ctx)
	case key == "escape":
		return a.dismiss(ctx)
	case a.modal():
		return nil
	case a.ctrl && zoomKeys[key] != "":
		return a.run(ctx, zoomKeys[key])
	case a.ctrl && (strings.HasSuffix(key, "tab") || strings.HasSuffix(key, "pagedown") || strings.HasSuffix(key, "pageup")):
		step := 1
		if strings.HasSuffix(key, "pageup") || a.shift {
			step = -1
		}
		return a.cycleTab(ctx, step)
	case key == "f3":
		return a.findNext(ctx, a.shift)
	case a.ctrl && len(key) == 1:
		return a.shortcut(ctx, key)
	}
	if !a.typing() {
		return nil
	}
	if a.navigate(key) {
		if !a.browser {
			a.held, a.repeatAt = key, time.Now().Add(repeatDelay)
			a.page.WantFrameAt(a.repeatAt)
		}
		return a.edited(ctx)
	}
	return nil
}

func (a *app) keyUp(_ context.Context, key string) error {
	switch {
	case strings.HasPrefix(key, "control"), strings.HasPrefix(key, "meta"):
		a.ctrl = false
	case strings.HasPrefix(key, "shift") && !strings.Contains(key, "+"):
		a.shift = false
	case a.held != "" && strings.HasSuffix(a.held, key[strings.LastIndex(key, "+")+1:]):
		a.held = ""
	}
	return nil
}

//nolint:gochecknoglobals // reason: a read-only key table.
var zoomKeys = map[string]string{
	"equal": "zoomin", "=": "zoomin", "+": "zoomin", "numpadadd": "zoomin",
	"minus": "zoomout", "-": "zoomout", "numpadsubtract": "zoomout",
	"0": "zoomreset", "numpad0": "zoomreset",
}

// navigate handles the keys that move or edit without typing a character.
func (a *app) navigate(key string) bool {
	b := a.doc().buffer
	name := key[strings.LastIndex(key, "+")+1:]
	ctrl := a.ctrl || strings.Contains(key, "ctrl+")
	shift := a.shift || strings.Contains(key, "shift+")
	p, rows := b.caret, a.geometry().rows
	vertical := func(n int) pos {
		line := max(0, min(p.line+n, len(b.lines)-1))
		return pos{line, runeAt(b.lines[line], visual(b.lines[p.line], p.col))}
	}
	switch name {
	case "arrowleft":
		if ctrl {
			p = b.wordLeft(p)
		} else {
			p = b.left(p)
		}
	case "arrowright":
		if ctrl {
			p = b.wordRight(p)
		} else {
			p = b.right(p)
		}
	case "arrowup", "arrowdown":
		step := 1
		if name == "arrowup" {
			step = -1
		}
		if ctrl && shift {
			b.moveLines(step)
			return true
		}
		p = vertical(step)
	case "pageup":
		p = vertical(-rows)
	case "pagedown":
		p = vertical(rows)
	case "home":
		if ctrl {
			p = pos{}
		} else {
			first := len(b.lines[p.line]) - len([]rune(strings.TrimLeft(string(b.lines[p.line]), " \t")))
			if p.col == first {
				first = 0
			}
			p.col = first
		}
	case "end":
		if ctrl {
			p.line = len(b.lines) - 1
		}
		p.col = len(b.lines[p.line])
	case "delete":
		b.forwardDelete()
		return true
	case "enter", "numpadenter":
		b.newline()
		return true
	case "tab":
		from, to := b.selection()
		switch {
		case from.line != to.line || shift:
			b.indent(shift)
		default:
			b.insert("\t")
		}
		return true
	default:
		return false
	}
	b.move(p, shift)
	return true
}

func (a *app) shortcut(ctx context.Context, key string) error {
	cmds := map[string]string{"n": "new", "o": "open", "s": "save", "w": "close", "f": "find", "h": "replace", "g": "goto",
		"d": "duplicate", "l": "delline", "q": "comment", "u": "lower"}
	if a.shift {
		cmds["s"], cmds["u"] = "saveas", "upper"
	}
	if cmd := cmds[key]; cmd != "" {
		return a.run(ctx, cmd)
	}
	return nil // The window sends Ctrl+C, X, V, A, Z and Y to their own handlers.
}

func (a *app) newDoc() {
	n := 1
	for slices.ContainsFunc(a.docs, func(d *doc) bool { return d.name == fmt.Sprintf("new %d", n) }) {
		n++
	}
	a.docs = append(a.docs, &doc{buffer: newBuffer(""), name: fmt.Sprintf("new %d", n)})
	a.active = len(a.docs) - 1
}

func (a *app) open(path string) error {
	if !filepath.IsAbs(path) {
		path = filepath.Join(a.dir, path)
	}
	path = filepath.Clean(path)
	if i := a.tabOf(path); i >= 0 {
		a.active = i
		a.remember(a.docs[i].path)
		return nil
	}
	d, err := openFile(path)
	if err != nil {
		return err
	}
	a.docs = append(a.docs, d)
	a.active = len(a.docs) - 1
	a.remember(path)
	return nil
}

// tabOf is the tab holding the file at path, or -1. A link to an open file is
// that file.
func (a *app) tabOf(path string) int {
	info, err := os.Stat(path)
	return slices.IndexFunc(a.docs, func(d *doc) bool {
		if d.path == path {
			return true
		}
		if d.path == "" || err != nil {
			return false
		}
		other, oerr := os.Stat(d.path)
		return oerr == nil && os.SameFile(info, other)
	})
}

// show opens a dialog; focus is the field that takes the keyboard.
func (a *app) show(ctx context.Context, dialog, field, focus string) error {
	a.dialog, a.field, a.menu, a.message, a.ctx = dialog, field, "", "", nil
	for id, value := range map[string]string{"find": a.find.text, "with": a.with, "field": field} {
		a.page.Form().SetFormValue(id, value)
	}
	if focus != "" {
		a.page.Form().RequestFocus(focus)
	}
	return a.redraw(ctx)
}

func (a *app) dismiss(ctx context.Context) error {
	if a.dialog == "clobber" {
		a.doc().later = true // Cancel: do not ask again at once
	}
	a.savingAll = false
	a.dialog, a.menu, a.message, a.closeAfter = "", "", "", false
	a.queue, a.ctx = nil, nil // Cancel stops a Close All as a whole
	if err := a.page.Form().Focus(ctx, ""); err != nil {
		return err
	}
	return a.redraw(ctx)
}

func (a *app) fail(ctx context.Context, err error) error {
	a.dialog, a.menu, a.message, a.ctx = "error", "", err.Error(), nil
	a.queue, a.closeAfter, a.savingAll = nil, false, false
	return a.redraw(ctx)
}

// save writes the active tab, asking for a name first when it has none.
func (a *app) save(ctx context.Context) error {
	d := a.doc()
	if d.path == "" {
		return a.browse(ctx, "saveas", d.name+".txt")
	}
	if d.changedOnDisk(true) {
		d.conflict = true
		return a.show(ctx, "clobber", "", "")
	}
	if err := d.save(); err != nil {
		return a.fail(ctx, err)
	}
	a.wsRefresh()
	a.changed()
	if a.closeAfter {
		return a.closeAsked(ctx)
	}
	return a.redraw(ctx)
}

// saveAll writes every changed file, then asks about the first that another
// program changed. The answer brings it back here for the next one.
func (a *app) saveAll(ctx context.Context) error {
	ask := -1
	for i, d := range a.docs {
		switch {
		case !d.dirty() || d.path == "":
		case d.changedOnDisk(true):
			d.conflict = true
			if ask < 0 {
				ask = i
			}
		default:
			if err := d.save(); err != nil {
				return a.fail(ctx, err)
			}
		}
	}
	a.wsRefresh()
	a.changed()
	if ask >= 0 {
		a.active, a.savingAll = ask, true
		return a.show(ctx, "clobber", "", "")
	}
	return a.edited(ctx)
}

// takeFile is the Reload answer.
func (a *app) takeFile(ctx context.Context) error {
	d, all := a.doc(), a.savingAll
	if err := d.reload(); err != nil {
		d.later = true // the file cannot be read: asking again would not help
		return a.fail(ctx, err)
	}
	a.changed()
	a.dialog = ""
	if err := a.dismiss(ctx); err != nil || !all {
		return err
	}
	return a.saveAll(ctx)
}

func (a *app) saveAs(ctx context.Context, name string, overwrite bool) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil
	}
	path := name
	if !filepath.IsAbs(path) {
		path = filepath.Join(a.dir, path)
	}
	path = filepath.Clean(path)
	d := a.doc()
	if path == d.path {
		if err := a.dismiss(ctx); err != nil {
			return err
		}
		return a.save(ctx)
	}
	if _, err := os.Stat(path); err == nil && !overwrite {
		return a.show(ctx, "overwrite", name, "")
	}
	if i := a.tabOf(path); i >= 0 && a.docs[i] != d {
		return a.fail(ctx, errors.New("that file is open in another tab"))
	}
	old := *d
	d.path, d.name = path, filepath.Base(path)
	if err := d.save(); err != nil {
		d.path, d.name = old.path, old.name
		return a.fail(ctx, err)
	}
	a.remember(path)
	a.showInTree(path)
	after, queue := a.closeAfter, a.queue // dismiss clears them
	if err := a.dismiss(ctx); err != nil {
		return err
	}
	a.closeAfter, a.queue = after, queue
	return a.save(ctx)
}

func (a *app) remove(i int) {
	a.docs = slices.Delete(a.docs, i, i+1)
	if a.active > i || a.active >= len(a.docs) {
		a.active = max(0, a.active-1)
	}
	if len(a.docs) == 0 {
		a.newDoc()
	}
	a.closeAfter = false
	a.changed()
}

func (a *app) closeTab(ctx context.Context, i int) error {
	return a.closeDocs(ctx, []*doc{a.docs[i]}, a.doc())
}

// closeAsked closes the tab the unsaved-changes dialog was about, then goes on
// with the rest of the queue.
func (a *app) closeAsked(ctx context.Context) error {
	queue := a.queue
	if len(queue) > 0 {
		queue = queue[1:]
	}
	a.remove(a.closing)
	if err := a.dismiss(ctx); err != nil {
		return err
	}
	a.queue = queue
	return a.nextClose(ctx)
}

func (a *app) findNext(ctx context.Context, back bool) error {
	if a.find.text == "" {
		return a.show(ctx, "find", "", "find")
	}
	if !a.doc().find(a.find, back) {
		a.message = "Can't find the text \"" + a.find.text + "\""
		return a.redraw(ctx)
	}
	a.message = ""
	a.reveal()
	return a.redraw(ctx)
}

// ok is the default button of the open dialog.
func (a *app) ok(ctx context.Context) error {
	switch a.dialog {
	case "find", "replace":
		return a.findNext(ctx, a.shift)
	case "goto":
		n, err := strconv.Atoi(strings.TrimSpace(a.field))
		if err != nil {
			return nil
		}
		a.doc().move(pos{n - 1, 0}, false)
		if err := a.dismiss(ctx); err != nil {
			return err
		}
		return a.edited(ctx)
	case "open", "saveas", "folder":
		return a.pickOK(ctx)
	case "overwrite":
		return a.saveAs(ctx, a.field, true)
	case "close":
		a.dialog = ""
		a.closeAfter = true
		return a.save(ctx)
	case "wsname", "wsdelete":
		return a.wsOK(ctx)
	case "reload", "clobber": // Enter takes the file's text, which Undo reverts
		return a.takeFile(ctx)
	default:
		return a.dismiss(ctx)
	}
}

func (a *app) submit(ctx context.Context) error {
	if a.dialog == "" || (a.dialog == "find" || a.dialog == "replace") && a.page.Form().FocusID() == "" {
		return nil
	}
	if a.picking() && a.page.Form().FocusID() == "path" {
		return a.pickAddress(ctx)
	}
	return a.ok(ctx)
}

func (a *app) change(ctx context.Context, box ownframe.Box) error {
	value := a.page.Form().FormValue(box.ID)
	a.closeMenus()
	switch box.ID {
	case "find":
		a.find.text, a.message = value, ""
	case "with":
		a.with = value
	case "field":
		a.field = value
	case "path":
		a.pick.path = value
	}
	return a.redraw(ctx)
}

// run performs a menu or shortcut command.
func (a *app) run(ctx context.Context, cmd string) error {
	a.menu = ""
	d := a.doc()
	if a.modal() {
		return nil
	}
	if n, ok := strings.CutPrefix(cmd, "recent"); ok {
		i, err := strconv.Atoi(n)
		if err != nil {
			return a.redraw(ctx)
		}
		return a.openRecent(ctx, i)
	}
	switch cmd {
	case "folder":
		return a.browse(ctx, "folder", "")
	case "clearrecent":
		a.recent = nil
	case "new":
		a.newDoc()
	case "open":
		return a.browse(ctx, "open", "")
	case "save":
		return a.save(ctx)
	case "saveas":
		return a.browse(ctx, "saveas", d.name)
	case "saveall":
		return a.saveAll(ctx)
	case "close":
		return a.closeTab(ctx, a.active)
	case "closeall", "closeothers", "closeleft", "closeright", "closeunchanged":
		return a.closeMatching(ctx, cmd)
	case "cut":
		text, ok, err := a.cutText(ctx)
		if ok {
			a.setClipboard(text)
		}
		return err
	case "copy":
		text, ok, err := a.copyText(ctx)
		if ok {
			a.setClipboard(text)
		}
		return err
	case "paste":
		return a.paste(ctx, a.clipboardText())
	case "delete":
		d.backspace()
	case "selectall":
		return a.selectAll(ctx)
	case "find", "replace":
		if s := d.selected(); s != "" && !strings.Contains(s, "\n") {
			a.find.text = s
		}
		return a.show(ctx, cmd, "", "find")
	case "findnext":
		return a.findNext(ctx, false)
	case "findprev":
		return a.findNext(ctx, true)
	case "goto":
		return a.show(ctx, "goto", "", "field")
	case "undo":
		d.undoStep()
	case "redo":
		d.redoStep()
	case "duplicate":
		d.duplicate()
	case "delline":
		d.deleteLines()
	case "lineup":
		d.moveLines(-1)
	case "linedown":
		d.moveLines(1)
	case "comment":
		d.comment(languageFor(d.name).comment)
	case "upper", "lower":
		d.convertCase(cmd == "upper")
	case "eol":
		d.crlf = !d.crlf
		d.seq++
		d.rev = d.seq
	case "zoomin":
		a.zoom = min(a.zoom+2, zoomMax)
	case "zoomout":
		a.zoom = max(a.zoom-2, zoomMin)
	case "zoomreset":
		a.zoom = 0
	case "keys":
		return a.show(ctx, "keys", "", "")
	}
	return a.edited(ctx)
}

func (a *app) click(ctx context.Context, box ownframe.Box) error {
	id := box.ID
	kind, arg, _ := strings.Cut(id, "-")
	n, _ := strconv.Atoi(arg)
	if a.ctx != nil {
		switch {
		case kind == "ctx":
			return a.runContext(ctx, n)
		case id == "ctxmenu":
			return nil
		}
		a.ctx = nil // a click elsewhere only closes the menu
		return a.redraw(ctx)
	}
	switch {
	// Closing the question with × or Escape keeps the tab's text.
	case id == "dlg-cancel" && a.dialog == "reload", id == "dlg-keep":
		a.doc().keepMine()
		a.changed()
		return a.dismiss(ctx)
	case id == "dlg-reload":
		return a.takeFile(ctx)
	case id == "dlg-overwrite":
		all := a.savingAll
		a.doc().keepMine()
		a.dialog = ""
		if err := a.save(ctx); err != nil || !all || a.dialog != "" {
			return err
		}
		return a.saveAll(ctx)
	case id == "dlg-cancel":
		return a.dismiss(ctx)
	case id == "dlg-ok":
		return a.ok(ctx)
	case id == "dlg-discard" && a.dialog == "close":
		return a.closeAsked(ctx)
	case id == "dlg-prev":
		return a.findNext(ctx, true)
	case id == "dlg-replace":
		if s := a.doc().selected(); s != "" && (s == a.find.text || !a.find.match && strings.EqualFold(s, a.find.text)) {
			a.doc().typing = false
			a.doc().insert(a.with)
			a.changed()
		}
		return a.findNext(ctx, false)
	case id == "dlg-all":
		count := a.doc().replaceAll(a.find, a.with)
		a.changed()
		a.message = fmt.Sprintf("Replace All: %d occurrences were replaced.", count)
	case id == "dlg-count":
		a.message = fmt.Sprintf("Count: %d matches.", len(a.doc().matches(a.find)))
	case id == "opt-case":
		a.find.match = !a.find.match
	case id == "opt-word":
		a.find.word = !a.find.word
	case a.picking() && (kind == "row" || kind == "place" || kind == "fd"):
		return a.pickClick(ctx, kind, n, id)
	case a.modal():
		return nil
	case kind == "menu":
		if a.menu == arg {
			arg = ""
		}
		a.menu = arg
	case kind == "mi":
		return a.run(ctx, arg)
	case kind == "tab" && n < len(a.docs):
		a.active, a.menu = n, ""
		a.changed()
	case kind == "x" && n < len(a.docs):
		a.menu = ""
		return a.closeTab(ctx, n)
	case id == "tabprev":
		a.menu = ""
		return a.scrollTabs(ctx, -1)
	case id == "tabnext":
		a.menu = ""
		return a.scrollTabs(ctx, 1)
	case id == tabsName: // a double click on the empty tab bar opens a new tab
		a.menu = ""
		if time.Since(a.tabsClicked) < doubleClick {
			a.tabsClicked = time.Time{}
			return a.run(ctx, "new")
		}
		a.tabsClicked = time.Now()
	case kind == "file" || kind == "ws":
		return a.wsClick(ctx, id)
	case a.menu != "":
		a.menu = ""
	default:
		return nil
	}
	return a.redraw(ctx)
}

// posAt is the text position under a window point.
func (a *app) posAt(x, y float64) pos {
	d, g := a.doc(), a.geometry()
	line := d.top + int((y-float64(g.y))/float64(g.lh))
	if y < float64(g.y) {
		line = d.top - 1
	}
	line = max(0, min(line, len(d.lines)-1))
	v := d.offset + int((x-float64(g.x+g.gutter+textPad))/g.cw+.5)
	return pos{line, runeAt(d.lines[line], max(0, v))}
}

func (a *app) inEditor(x, y float64) bool {
	g := a.geometry()
	if box, ok := a.page.BoxByID("dialog"); ok && x >= box.X && x <= box.X+box.W && y >= box.Y && y <= box.Y+box.H {
		return false
	}
	return a.menu == "" && a.ctx == nil && !a.modal() &&
		x >= float64(g.x) && y >= float64(g.y) && x < float64(g.x+g.w) && y < float64(g.y+g.h)
}

func (a *app) press(ctx context.Context, _ ownframe.Box, x, y float64) (bool, error) {
	a.dragging = false
	if a.tap {
		a.tap = false
		if tapped(x, y, a.mouseX, a.mouseY) {
			return false, nil // the same click, not a second one
		}
	}
	if a.down != nil {
		a.shift = a.down("shift")
	}
	if !a.inEditor(x, y) {
		return false, nil
	}
	if err := a.page.Form().Focus(ctx, ""); err != nil {
		return false, err
	}
	b, p := a.doc().buffer, a.posAt(x, y)
	b.move(p, a.shift)
	if time.Since(a.lastClick) < doubleClick && p == a.lastClickPos {
		l := b.lines[p.line]
		from, to := p.col, p.col
		for from > 0 && wordRune(l[from-1]) {
			from--
		}
		for to < len(l) && wordRune(l[to]) {
			to++
		}
		b.move(pos{p.line, from}, false)
		b.move(pos{p.line, to}, true)
	}
	a.lastClick, a.lastClickPos = time.Now(), p
	a.dragging, a.mouseX, a.mouseY = true, x, y
	a.pressX, a.pressY = x, y
	return false, a.redraw(ctx)
}

func (a *app) dragStart(_ context.Context, box ownframe.Box) (bool, error) {
	// The window calls this on every press, so it must not close the menu the
	// press is aimed at.
	return box.ID == "editor" || box.ID == "gutter", nil
}

func (a *app) dragMove(ctx context.Context, dx, dy float64) error {
	if !a.dragging {
		return nil
	}
	a.mouseX, a.mouseY = a.mouseX+dx, a.mouseY+dy
	a.doc().move(a.posAt(a.mouseX, a.mouseY), true)
	a.reveal()
	return a.redraw(ctx)
}

// tapped reports two points close enough to be one click, as the window
// judges it.
func tapped(x, y, x2, y2 float64) bool { return math.Abs(x-x2) <= 8 && math.Abs(y-y2) <= 8 }

func (a *app) dragEnd(context.Context) error {
	a.tap = a.dragging && tapped(a.pressX, a.pressY, a.mouseX, a.mouseY)
	a.dragging = false
	return nil
}

func (a *app) wheel(ctx context.Context, x, y, dx, dy float64) (bool, error) {
	if a.closeMenus() {
		return true, a.redraw(ctx)
	}
	if a.picking() {
		return true, a.pickWheel(ctx, dy)
	}
	if g := a.geometry(); !a.modal() && x >= float64(g.x) && y >= float64(g.menu) && y < float64(g.y) {
		step := 1
		if dy > 0 || dx > 0 {
			step = -1
		}
		return true, a.scrollTabs(ctx, step)
	}
	if done, err := a.wsWheel(ctx, x, y, dy); done {
		return true, err
	}
	if !a.inEditor(x, y) {
		return false, nil
	}
	if a.down != nil && a.down("control") && dy != 0 {
		cmd := "zoomin"
		if dy < 0 {
			cmd = "zoomout"
		}
		return true, a.run(ctx, cmd)
	}
	d := a.doc()
	step := 3
	if dy > 0 {
		step = -3
	}
	if dy != 0 {
		d.top = max(0, min(d.top+step, len(d.lines)-1))
	}
	if dx != 0 {
		d.offset = max(0, d.offset-int(dx*4))
	}
	return true, a.redraw(ctx)
}

func (a *app) tick(ctx context.Context) error {
	// First, so a sooner frame asked for below wins.
	if err := a.wsTick(ctx); err != nil {
		return err
	}
	if w, h := a.page.Size(); w != a.width || h != a.high {
		return a.redraw(ctx)
	}
	now := time.Now()
	if !a.saveAt.IsZero() {
		if now.Before(a.saveAt) {
			a.page.WantFrameAt(a.saveAt)
		} else if err := a.flush(); err != nil {
			return a.fail(ctx, err)
		}
	}
	if a.held != "" && a.down != nil && !a.down(a.held[strings.LastIndex(a.held, "+")+1:]) {
		a.held = ""
	}
	if a.held == "" || !a.typing() {
		return nil
	}
	if !now.Before(a.repeatAt) {
		a.navigate(a.held)
		a.repeatAt = now.Add(repeatEvery)
		if err := a.edited(ctx); err != nil {
			return err
		}
	}
	a.page.WantFrameAt(a.repeatAt)
	return nil
}
