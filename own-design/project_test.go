//go:build !js

package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/chinmay-sawant/ownframe"
)

func projectStudio(t *testing.T, root string) *studio {
	t.Helper()
	s := setup(t)
	must(t, s.openProject(root, ""))
	must(t, s.page.Redraw(t.Context()))
	return s
}

func createInProject(t *testing.T, s *studio, name, action string) {
	t.Helper()
	click(t, s, "file")
	click(t, s, "ask-"+action)
	s.page.Form().SetFormValue("new-name", name)
	click(t, s, action)
	if s.Dialog != "" {
		click(t, s, "cancel")
	}
}

func TestProjectFolders(t *testing.T) {
	root := t.TempDir()
	s := projectStudio(t, root)
	createInProject(t, s, "Brand", "new-folder")
	createInProject(t, s, "Icons", "new-folder")
	dir := filepath.Join("Brand", "Icons")
	if s.Folder != dir {
		t.Fatal(s.Folder, s.Status)
	}
	createInProject(t, s, "card", "save-copy")
	file := filepath.Join(root, dir, "card.html")
	if s.Path != file || s.Dirty {
		t.Fatal(s.Path, s.Status)
	}
	initial, err := readDocument(file)
	must(t, err)
	createInProject(t, s, "card", "new-design")
	if !strings.Contains(s.Status, "exists") {
		t.Fatal("duplicate allowed", s.Status)
	}
	click(t, s, "folder-root")
	createInProject(t, s, "card", "new-design")
	if s.Path != filepath.Join(root, "card.html") || len(s.Layers) != 0 {
		t.Fatal("expected blank design", s.Path, s.Status)
	}
	s.record()
	s.insert("Text", 10, 10)
	s.refresh()
	if !s.FilesOpen {
		t.Fatal("insert hid explorer")
	}
	pick := func() {
		idx := slices.IndexFunc(s.entries, func(e projectEntry) bool { return e.rel == filepath.Join(dir, "card.html") })
		click(t, s, fmt.Sprintf("entry-%d", idx))
	}
	pick()
	if !s.Dirty || s.Active().Name != "Text1" || s.Path == file {
		t.Fatal("unsaved edits lost")
	}
	click(t, s, "export")
	pick()
	if s.Path != file || s.Active().Name != "Sun" || len(s.past) != 0 {
		t.Fatal(s.Path, s.Status)
	}
	must(t, s.page.Testing().Tick(t.Context()))
	must(t, writeFile(file, bytes.Replace(initial, []byte("#ff5736"), []byte("#210011"), 1)))
	s.next = time.Time{}
	must(t, s.page.Testing().Tick(t.Context()))
	if s.Active().Color != "#210011" {
		t.Fatal("watch did not follow selected file", s.Status)
	}
	click(t, s, "files")
	click(t, s, "right")
	click(t, s, "files")
	createInProject(t, s, "variant", "save-copy")
	if s.Dirty || s.Active().X != 75 || filepath.Base(s.Path) != "variant.html" {
		t.Fatal("save copy", s.Status)
	}
	original, err := readDocument(file)
	must(t, err)
	if !bytes.Contains(original, []byte("left:70px")) {
		t.Fatal("modified original")
	}
}

func TestProjectSearch(t *testing.T) {
	root := t.TempDir()
	s := projectStudio(t, root)
	doc := s.document()
	for i := 0; i < 700; i++ {
		folder := filepath.Join(root, fmt.Sprintf("Set-%02d", i/50), "Cards")
		must(t, os.MkdirAll(folder, projectMode))
		must(t, os.WriteFile(filepath.Join(folder, fmt.Sprintf("Item-%03d.HTML", i)), doc, designMode))
	}
	click(t, s, "refresh-files")
	if len(s.entries) != 14 {
		t.Fatal("collapsed folders should be lazy", len(s.entries))
	}
	s.page.Form().SetFormValue("search", "item-")
	click(t, s, "search-files")
	if len(s.entries) != 700 || len(s.fileRows()) != projectRows {
		t.Fatal(s.Listing())
	}
	click(t, s, "file-next")
	if s.offset != projectRows {
		t.Fatal(s.offset)
	}
	s.page.Form().SetFormValue("search", "item-699")
	click(t, s, "search-files")
	click(t, s, "entry-0")
	if filepath.Base(s.Path) != "Item-699.HTML" || s.Folder != filepath.Join("Set-13", "Cards") {
		t.Fatal(s.Path, s.Status)
	}
	for _, size := range [][2]int{{1000, 780}, {1280, 820}} {
		s.page.SetSize(size[0], size[1])
		must(t, s.page.Redraw(t.Context()))
		click(t, s, "refresh-files")
		b := box(t, s, "export")
		if b.X+b.W > float64(size[0]) {
			t.Fatal("header overflow", size, b.X, b.W)
		}
		click(t, s, "file")
		save := box(t, s, "ask-save-copy")
		click(t, s, "file")
		if save.Y+save.H > box(t, s, "new").Y {
			t.Fatal("files overlap tabs", save.Y)
		}
		if s.page.Probe().Display() == nil {
			t.Fatal("bitmap fallback")
		}
	}
}

func TestProjectChange(t *testing.T) {
	s := projectStudio(t, t.TempDir())
	target := filepath.Join(t.TempDir(), "Demo")
	click(t, s, "file")
	click(t, s, "ask-create-project")
	s.page.Form().SetFormValue("project-path", filepath.Dir(target))
	s.page.Form().SetFormValue("new-name", "Demo")
	click(t, s, "create-project")
	if s.Root != target {
		t.Fatal(s.Root, s.Status)
	}
	createInProject(t, s, "../escape", "new-design")
	if !strings.Contains(s.Status, "one file") {
		t.Fatal("path traversal", s.Status)
	}
	other := t.TempDir()
	must(t, s.page.Edit().Drop(t.Context(), []ownframe.Drop{{IsDir: true, Path: other}}))
	if s.Root != other {
		t.Fatal("folder drop failed")
	}
	must(t, writeFile(filepath.Join(other, "plain.html"), []byte("<h1>Something else</h1>")))
	click(t, s, "refresh-files")
	click(t, s, "entry-0")
	if s.Active().Name != "Sun" || filepath.Base(s.Path) == "plain.html" {
		t.Fatal("invalid HTML replaced active document")
	}
}

func TestDefaultProject(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	s := setup(t)
	must(t, s.startProject("", ""))
	expected := filepath.Join(home, "OwnDesign", "Starter", "Orbit.html")
	if s.Path != expected || !s.FilesOpen || len(s.entries) != 1 {
		t.Fatal(s.Path, s.Status)
	}
	must(t, s.page.Redraw(t.Context()))
	click(t, s, "files")
	click(t, s, "right")
	click(t, s, "export")
	reopened := setup(t)
	must(t, reopened.startProject("", ""))
	if reopened.Active().X != 75 {
		t.Fatal("starter overwritten on reopen")
	}
}

func TestProjectSessions(t *testing.T) {
	parent := t.TempDir()
	a, b := filepath.Join(parent, "Alpha"), filepath.Join(parent, "Beta")
	must(t, os.Mkdir(a, projectMode))
	must(t, os.Mkdir(b, projectMode))
	s := projectStudio(t, a)
	click(t, s, "export")
	click(t, s, "right")
	click(t, s, "plus")
	click(t, s, "file")
	click(t, s, "ask-open-folder")
	click(t, s, "browse-1")
	click(t, s, "open-folder")
	if s.Root != b || len(s.sessions) != 2 || s.Dirty || s.Zoom != 100 {
		t.Fatal(s.Root, s.Status, s.DialogError)
	}
	click(t, s, "new")
	s.record()
	s.insert("Text", 10, 10)
	s.refresh()
	click(t, s, "tab-layers")
	if !s.FilesOpen || !s.Drawer {
		t.Fatal("explorer should remain visible beside layers")
	}
	click(t, s, "project-0")
	if s.Root != a || s.Zoom != 110 || s.Active().X != 75 || !s.Dirty || s.Drawer {
		t.Fatal("lost first document", s.Root, s.Active())
	}
	click(t, s, "undo")
	if s.Active().X != 70 || s.Dirty {
		t.Fatal("undo crossed projects")
	}
	click(t, s, "project-1")
	if s.Index != 1 || s.Active().Name != "Text1" || !s.Drawer {
		t.Fatal("lost second project state")
	}
	click(t, s, "file")
	click(t, s, "close-project")
	if len(s.sessions) != 2 || !s.Dirty {
		t.Fatal("discarded unsaved project")
	}
	click(t, s, "export")
	click(t, s, "file")
	click(t, s, "close-project")
	if len(s.sessions) != 1 || s.Root != a {
		t.Fatal("wrong project after close", s.Root)
	}
	click(t, s, "quick-open")
	click(t, s, "browse-0")
	click(t, s, "open-folder")
	if len(s.sessions) != 1 {
		t.Fatal("duplicate project")
	}
	click(t, s, "project-0")
	if _, ok := s.page.BoxByID("entry-0"); ok {
		t.Fatal("project did not collapse")
	}
	click(t, s, "project-0")
	box(t, s, "entry-0")
}

func TestProjectOverlay(t *testing.T) {
	s := projectStudio(t, t.TempDir())
	click(t, s, "file")
	click(t, s, "ask-new-design")
	if s.Dialog != "new-design" {
		t.Fatal("dialog not open")
	}
	must(t, s.page.Edit().KeyDown(t.Context(), "escape"))
	if s.Overlay() {
		t.Fatal("escape did not dismiss")
	}
	click(t, s, "view")
	click(t, s, "toggle-files")
	if s.FilesOpen {
		t.Fatal("drawer did not close")
	}
	click(t, s, "files")
	click(t, s, "quick-folder")
	s.page.Form().SetFormValue("new-name", "Cards")
	click(t, s, "new-folder")
	if s.Folder != "Cards" {
		t.Fatal(s.Folder, s.DialogError)
	}
}

func TestProjectWatchOnReturn(t *testing.T) {
	parent := t.TempDir()
	for _, name := range []string{"Alpha", "Beta"} {
		must(t, os.Mkdir(filepath.Join(parent, name), projectMode))
	}
	s := projectStudio(t, filepath.Join(parent, "Alpha"))
	click(t, s, "export")
	file := s.Path
	data, err := readDocument(file)
	must(t, err)
	click(t, s, "quick-open")
	click(t, s, "browse-1")
	click(t, s, "open-folder")
	changeWhileAway := func(color string) {
		t.Helper()
		must(t, writeFile(file, bytes.Replace(data, []byte("#ff5736"), []byte(color), 1)))
		click(t, s, "project-0")
		must(t, s.page.Testing().Tick(t.Context()))
	}
	changeWhileAway("#210011")
	if s.Active().Color != "#210011" {
		t.Fatal(s.Status)
	}
	click(t, s, "right")
	click(t, s, "project-1")
	changeWhileAway("#220011")
	if !s.conflict || !s.Dirty || s.Active().Color != "#210011" || s.Active().X != 75 {
		t.Fatal("local edit lost or conflict missed", s.Status)
	}
}
