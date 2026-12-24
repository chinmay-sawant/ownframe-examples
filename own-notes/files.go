//go:build !js

package main

import (
	"bytes"
	"cmp"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

const maxFile = 2 << 20

const sessionName = ".ownnotes-session.json"

// doc is one open tab.
// Workspace files are private to the user.
const (
	dirPerm  = 0o700
	filePerm = 0o600
)

type doc struct {
	*buffer
	name, path  string // path is empty until the text has a file
	crlf        bool
	top, offset int // first visible line and column
	disk        stamp
	// conflict is set when another program changed the file and the user has
	// not yet chosen between the two texts. later stops asking about it
	// unprompted; saving still asks.
	conflict, later bool
}

// stamp is the file as the tab last saw it. The time and size spare reading it
// each second; the sum says whether the content really changed.
type stamp struct {
	mod  time.Time
	size int64
	sum  [sha256.Size]byte
}

// see records that the tab knows the file holds data.
func (d *doc) see(data []byte) {
	d.disk = stamp{sum: sha256.Sum256(data), size: int64(len(data))}
	if info, err := os.Stat(d.path); err == nil {
		d.disk.mod = info.ModTime()
	}
}

// changedOnDisk reports whether the file holds something the tab has not seen.
// A missing file is not a change: the tab keeps its text as unsaved work.
// thorough reads the file even when its time and size are as last seen, which
// a program can arrange; saving must not rely on them.
func (d *doc) changedOnDisk(thorough bool) bool {
	if d.path == "" {
		return false
	}
	info, err := os.Stat(d.path)
	if err != nil {
		return false
	}
	if !info.Mode().IsRegular() {
		return true
	}
	same := info.ModTime().Equal(d.disk.mod) && info.Size() == d.disk.size
	if same && (!thorough || info.Size() > maxFile) {
		return false
	}
	if info.Size() > maxFile {
		return true
	}
	data, err := os.ReadFile(d.path)
	if err != nil {
		return !same // replacing a file needs no right to read it, so ask
	}
	if sha256.Sum256(data) != d.disk.sum {
		return true
	}
	d.disk.mod, d.disk.size = info.ModTime(), info.Size() // only touched
	return false
}

// reload takes the file's text. It is an ordinary edit, so Undo brings the old
// text back.
func (d *doc) reload() error {
	o, err := openFile(d.path)
	if err != nil {
		return err
	}
	line, top := d.caret.line, d.top
	// Not insert, which would turn a lone CR into a new line.
	d.snapshot()
	d.replace(pos{}, pos{len(d.lines) - 1, len(d.lines[len(d.lines)-1])}, o.text())
	d.move(pos{line, 0}, false)
	d.top, d.crlf, d.disk, d.conflict = top, o.crlf, o.disk, false
	d.saved, d.typing = d.rev, false
	return nil
}

// keepMine accepts that the file differs: the tab is unsaved work again, and
// saving it replaces the file.
func (d *doc) keepMine() {
	if info, err := os.Stat(d.path); err == nil {
		d.disk = stamp{mod: info.ModTime(), size: info.Size()}
		if info.Mode().IsRegular() && info.Size() <= maxFile {
			if data, err := os.ReadFile(d.path); err == nil {
				d.disk.sum = sha256.Sum256(data)
			}
		}
	}
	d.conflict, d.saved, d.typing = false, -1, false
}

func (d *doc) eol() string {
	if d.crlf {
		return "Windows (CR LF)"
	}
	return "Unix (LF)"
}

// openFile reads a text file. Binary and very large files are refused.
func openFile(path string) (*doc, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Size() > maxFile {
		return nil, errors.New("only text files up to 2 MB can be opened")
	}
	data, err := os.ReadFile(path) //nolint:gosec // the user chooses which file to open.
	if err != nil {
		return nil, err
	}
	if !utf8.Valid(data) || bytes.IndexByte(data, 0) >= 0 {
		return nil, errors.New("this is not a UTF-8 text file")
	}
	text := string(data)
	crlf := strings.Contains(text, "\r\n")
	d := &doc{buffer: newBuffer(strings.ReplaceAll(text, "\r\n", "\n")), name: filepath.Base(path), path: path, crlf: crlf}
	d.see(data)
	return d, nil
}

// writeAtomic replaces path through a temporary file, so a failure leaves the
// old text in place. An existing file keeps its permissions.
func writeAtomic(path string, data []byte) (err error) {
	// Write through a link, so a linked dotfile stays a link.
	if target, lerr := filepath.EvalSymlinks(path); lerr == nil {
		path = target
	}
	mode := fs.FileMode(filePerm)
	if info, serr := os.Stat(path); serr == nil {
		mode = info.Mode().Perm()
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".ownnotes-*")
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			_ = os.Remove(f.Name())
		}
	}()
	_, err = f.Write(data)
	if err = errors.Join(err, f.Chmod(mode), f.Close()); err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}

func (d *doc) save() error {
	text := d.text()
	if d.crlf {
		text = strings.ReplaceAll(text, "\n", "\r\n")
	}
	if err := writeAtomic(d.path, []byte(text)); err != nil {
		return err
	}
	d.see([]byte(text))
	d.saved, d.typing, d.conflict = d.rev, false, false
	return nil
}

// entry is one visible file or folder of the workspace.
type entry struct {
	name string
	dir  bool
}

// listDir names the folders, then the plain files, of one folder under root.
// Hidden names, links and special files are left out. At most limit entries
// are read; more reports that the folder holds more.
func listDir(root *os.Root, rel string, limit int) (out []entry, more bool, err error) {
	f, err := root.Open(cmp.Or(rel, "."))
	if err != nil {
		return nil, false, err
	}
	defer func() { _ = f.Close() }()
	all, err := f.ReadDir(limit + 1)
	if err != nil && !errors.Is(err, io.EOF) {
		return nil, false, err
	}
	if more = len(all) > limit; more {
		all = all[:limit]
	}
	for _, e := range all {
		if !strings.HasPrefix(e.Name(), ".") && (e.IsDir() || e.Type().IsRegular()) {
			out = append(out, entry{e.Name(), e.IsDir()})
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
	return out, more, nil
}

// tabState is one tab in the session file. Text is kept only for unsaved work,
// so closing the window never loses it.
type tabState struct {
	Name, Path string
	Text       *string
	CRLF       bool
	Sum        []byte // the file the unsaved text was based on
}

type session struct {
	Active int
	Tabs   []tabState
}

func saveSession(dir string, docs []*doc, active int) error {
	s := session{Active: active}
	for _, d := range docs {
		t := tabState{Name: d.name, Path: d.path, CRLF: d.crlf}
		if d.dirty() || d.path == "" || d.conflict {
			text := d.text()
			t.Text, t.Sum = &text, d.disk.sum[:]
		}
		s.Tabs = append(s.Tabs, t)
	}
	data, err := json.Marshal(s)
	if err != nil {
		return err
	}
	return writeAtomic(filepath.Join(dir, sessionName), data)
}

// loadSession restores the tabs. A damaged session is an error, so the
// unsaved text in it is not overwritten.
func loadSession(dir string) ([]*doc, int, error) {
	data, err := os.ReadFile(filepath.Join(dir, sessionName)) //nolint:gosec // our own file.
	if errors.Is(err, fs.ErrNotExist) {
		return nil, 0, nil
	}
	if err != nil {
		return nil, 0, err
	}
	var s session
	if err := json.Unmarshal(data, &s); err != nil {
		return nil, 0, errors.New("damaged session file " + filepath.Join(dir, sessionName) + ": " + err.Error())
	}
	var docs []*doc
	for _, t := range s.Tabs {
		d, err := openFile(t.Path)
		if t.Text != nil {
			if err != nil {
				d = &doc{name: t.Name, path: t.Path, crlf: t.CRLF}
				d.buffer = newBuffer("")
			}
			if d.text() != *t.Text || d.crlf != t.CRLF || t.Path == "" {
				d.buffer = newBuffer(*t.Text)
				d.saved, d.crlf = -1, t.CRLF
				// Keep the old sum, so a change made while closed is noticed.
				// Without one the file is unknown, and saving asks.
				d.disk = stamp{}
				if len(t.Sum) == sha256.Size {
					d.disk.sum = [sha256.Size]byte(t.Sum)
				}
			}
		} else if err != nil {
			continue // a saved file that has since gone
		}
		docs = append(docs, d)
	}
	return docs, max(0, min(s.Active, len(docs)-1)), nil
}

// seed creates the workspace with sample files the first time.
func seed(dir string) error {
	if _, err := os.Stat(dir); err == nil {
		return nil
	}
	if err := os.MkdirAll(dir, dirPerm); err != nil {
		return err
	}
	for name, text := range samples {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), filePerm); err != nil {
			return err
		}
	}
	return nil
}
