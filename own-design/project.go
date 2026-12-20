//go:build !js

package main

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

const projectRows = 9
const projectMode = 0750
const designMode = 0600

type projectEntry struct {
	rel string
	dir bool
}

type project struct {
	Root, Folder, Query string
	FilesOpen, Desktop  bool
	expanded            map[string]bool
	entries             []projectEntry
	offset              int
}

func designFile(name string) bool {
	ext := strings.ToLower(filepath.Ext(name))
	return ext == ".html" || ext == ".htm"
}

func (p *project) scan() error {
	var entries []projectEntry
	query := strings.ToLower(p.Query)
	err := filepath.WalkDir(p.Root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if path == p.Root {
			return nil
		}
		if d.Type()&os.ModeSymlink != 0 {
			return nil
		}
		rel, err := filepath.Rel(p.Root, path)
		if err != nil {
			return err
		}
		if d.IsDir() {
			if strings.HasPrefix(d.Name(), ".") || d.Name() == "node_modules" {
				return filepath.SkipDir
			}
			if query == "" {
				entries = append(entries, projectEntry{rel, true})
				if !p.expanded[rel] {
					return filepath.SkipDir
				}
			}
		} else if d.Type().IsRegular() && designFile(d.Name()) && strings.Contains(strings.ToLower(filepath.ToSlash(rel)), query) {
			entries = append(entries, projectEntry{rel, false})
		}
		return nil
	})
	if err != nil {
		return err
	}
	p.entries = entries
	p.offset = min(p.offset, p.lastPage())
	return nil
}

func (p *project) lastPage() int { return max(0, len(p.entries)-1) / projectRows * projectRows }
func (p *project) reveal(rel string) {
	for dir := filepath.Dir(rel); dir != "."; dir = filepath.Dir(dir) {
		p.expanded[dir] = true
	}
}
func (p *project) locate(rel string) {
	i := slices.IndexFunc(p.entries, func(e projectEntry) bool { return e.rel == rel })
	if i >= 0 {
		p.offset = i / projectRows * projectRows
	}
}
func (p *project) Listing() string {
	if len(p.entries) == 0 {
		return "No matching designs"
	}
	return fmt.Sprintf("%d–%d of %d", p.offset+1, min(p.offset+projectRows, len(p.entries)), len(p.entries))
}
func (p *project) RootName() string   { return filepath.Base(p.Root) }
func (s *studio) CurrentFile() string { return filepath.Base(s.Path) }
func (p *project) Target() string {
	if p.Folder == "." {
		return "Project root"
	}
	return filepath.ToSlash(p.Folder) + "   ↑ Root"
}
func (s *studio) fileRows() []choice {
	var rows []choice
	for i := s.offset; i < min(s.offset+projectRows, len(s.entries)); i++ {
		e := s.entries[i]
		label := filepath.Base(e.rel)
		depth := strings.Count(filepath.ToSlash(e.rel), "/")
		class := "pick file"
		if e.dir {
			marker := "▸  "
			if s.expanded[e.rel] {
				marker = "▾  "
			}
			label = marker + label
			class += " dir"
			if e.rel == s.Folder {
				class += " target"
			}
		} else {
			if filepath.Join(s.Root, e.rel) == s.Path {
				class += " on"
			}
			label = "▪  " + label
		}
		if s.Query != "" {
			label = filepath.ToSlash(e.rel)
		} else {
			label = strings.Repeat("　", min(depth, visibleTabs)) + label
		}
		rows = append(rows, choice{fmt.Sprintf("entry-%d", i), label, class})
	}
	return rows
}

func (s *studio) startProject(root, file string) error {
	if root == "" && file != "" {
		root = filepath.Dir(file)
		file = filepath.Base(file)
	}
	if root != "" {
		return s.openProject(root, file)
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	root = filepath.Join(home, "OwnDesign", "Starter")
	if err = os.MkdirAll(root, projectMode); err != nil {
		return err
	}
	if err = s.openProject(root, ""); err != nil {
		return err
	}
	if len(s.entries) == 0 {
		return s.createNamed("save-copy", "Orbit")
	}
	return nil
}

func projectPath(path string) (string, error) {
	if path == "~" || strings.HasPrefix(path, "~/") {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		path = filepath.Join(home, strings.TrimPrefix(path, "~"))
	}
	return filepath.Abs(path)
}

// A project is a directory. Only opening a document reads its contents.
func (s *studio) openProject(root, file string) error {
	abs, err := projectPath(root)
	if err != nil {
		return err
	}
	abs, err = filepath.EvalSymlinks(abs)
	if err != nil {
		return err
	}
	info, err := os.Stat(abs)
	if err != nil || !info.IsDir() {
		return errors.New("choose a project directory")
	}
	for i, session := range s.sessions {
		if session.Root == abs {
			return s.activate(i)
		}
	}
	p := project{Root: abs, Folder: ".", expanded: make(map[string]bool), FilesOpen: true, Desktop: true}
	if file != "" {
		file = filepath.Clean(file)
		if !filepath.IsLocal(file) || !designFile(file) {
			return errors.New("choose a local HTML design")
		}
		p.reveal(file)
		p.Folder = filepath.Dir(file)
	}
	if err = p.scan(); err != nil {
		return err
	}
	if file == "" {
		file = "own-design.html"
		for _, e := range p.entries {
			if !e.dir {
				file = e.rel
				break
			}
		}
	}
	p.locate(file)
	path := filepath.Join(abs, file)
	_, statErr := os.Stat(path)
	if statErr != nil && !errors.Is(statErr, os.ErrNotExist) {
		return statErr
	}
	s.projectSession = &projectSession{project: p, Reduced: s.Reduced}
	s.sessions = append(s.sessions, s.projectSession)
	s.Folded = false
	s.firstProject = max(0, len(s.sessions)-projectPage)
	s.page.Form().SetFormValue("project-path", abs)
	s.page.Form().SetFormValue("search", "")
	s.page.Form().SetFormValue("new-name", "")
	s.resetDocument(path)
	if statErr == nil {
		s.open(true)
	}
	s.refresh()
	return nil
}

func (s *studio) resetDocument(path string) {
	start := starterSheet()
	s.Path = path
	s.sheet = start
	s.Sheets = []sheet{start}
	s.Index = 0
	s.past = nil
	s.future = nil
	s.drag = gesture{}
	s.fileState = fileState{}
	s.Offset = 0
	s.TabOffset = 0
	s.SheetOffset = 0
	s.Zoom = fullScale
	s.Source = false
	s.play() // the starter poster animates as soon as it opens
	s.Dirty = false
	s.Status = "Starter · save to create the file"
	s.markSaved()
}

func (s *studio) openEntry(i int) error {
	if i < 0 || i >= len(s.entries) {
		return errors.New("refresh the folder")
	}
	e := s.entries[i]
	if e.dir {
		s.expanded[e.rel] = !s.expanded[e.rel]
		s.Folder = e.rel
		if !s.expanded[e.rel] {
			s.Folder = filepath.Dir(e.rel)
		}
		return s.scan()
	}
	path := filepath.Join(s.Root, e.rel)
	if path == s.Path && s.digest != ([32]byte{}) {
		s.Folder = filepath.Dir(e.rel)
		return nil
	}
	if s.Dirty {
		return errors.New("export current changes first")
	}
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() {
		return errors.New("refresh the folder")
	}
	data, err := readDocument(path)
	if err != nil {
		return err
	}
	sheets, err := parseDocument(data)
	if err != nil {
		return errors.New("not an OwnDesign document")
	}
	s.resetDocument(path)
	s.install(sheets, sha256.Sum256(data))
	s.Folder = filepath.Dir(e.rel)
	s.reveal(e.rel)
	s.page.WantFrameIn(pollInterval)
	return nil
}

func validEntryName(name string) bool {
	return filepath.IsLocal(name) && !strings.HasPrefix(name, ".") && !strings.ContainsAny(name, "/\\") && name != "node_modules"
}
func (s *studio) createNamed(action, name string) error {
	if !validEntryName(name) {
		return errors.New("enter one file or folder name")
	}
	folder := action == "new-folder"
	if !folder && !designFile(name) {
		name += ".html"
	}
	rel := filepath.Join(s.Folder, name)
	root, err := os.OpenRoot(s.Root)
	if err != nil {
		return err
	}
	defer func() { _ = root.Close() }()
	if folder {
		if err = root.Mkdir(rel, projectMode); err != nil {
			return err
		}
		s.Folder = rel
		s.expanded[rel] = true
	} else {
		if action == "new-design" && s.Dirty {
			return errors.New("export first or use Save copy")
		}
		data := s.document()
		if action == "new-design" {
			blank := &studio{projectSession: &projectSession{Sheets: []sheet{{Title: "Sheet 1", Width: posterWidth, Height: posterHeight, Paper: "#ffffff"}}}}
			data = blank.document()
		}
		if len(data) > maxHTMLBytes {
			return errors.New("document exceeds 8 MiB")
		}
		f, err := root.OpenFile(rel, os.O_CREATE|os.O_EXCL|os.O_WRONLY, designMode)
		if err != nil {
			return err
		}
		_, err = f.Write(data)
		closeErr := f.Close()
		if err != nil || closeErr != nil {
			_ = root.Remove(rel)
			return errors.New("could not write design")
		}
		if action == "save-copy" {
			s.Path = filepath.Join(s.Root, rel)
			s.fileState = fileState{digest: sha256.Sum256(data)}
			s.markSaved()
			s.Dirty = false
			s.Status = "Saved · watching HTML"
			s.page.WantFrameIn(pollInterval)
		}
	}
	s.Query = ""
	s.page.Form().SetFormValue("search", "")
	s.page.Form().SetFormValue("new-name", "")
	s.reveal(rel)
	if err = s.scan(); err != nil {
		return err
	}
	s.locate(rel)
	if action == "save-copy" {
		return nil
	}
	if !folder {
		i := slices.IndexFunc(s.entries, func(e projectEntry) bool { return e.rel == rel })
		return s.openEntry(i)
	}
	s.Status = "Folder created"
	return nil
}

func (s *studio) projectClick(id string) error {
	switch id {
	case "files":
		s.FilesOpen = !s.FilesOpen
		s.Library = s.Library && !s.FilesOpen
	case "open-folder", "create-project":
		path := strings.TrimSpace(s.page.Form().FormValue("project-path"))
		if path == "" {
			return errors.New("enter a folder path")
		}
		if id == "create-project" {
			abs, err := projectPath(path)
			if err != nil {
				return err
			}
			name := strings.TrimSpace(s.page.Form().FormValue("new-name"))
			if !validEntryName(name) {
				return errors.New("enter a project name")
			}
			path = filepath.Join(abs, name)
			if err := os.Mkdir(path, projectMode); err != nil {
				return err
			}
		}
		return s.openProject(path, "")
	case "new-folder", "new-design", "save-copy":
		return s.createNamed(id, strings.TrimSpace(s.page.Form().FormValue("new-name")))
	case "file-prev":
		s.offset = max(0, s.offset-projectRows)
	case "file-next":
		s.offset = min(s.lastPage(), s.offset+projectRows)
	case "folder-root":
		s.Folder = "."
		s.offset = 0
	case "refresh-files", "search-files":
		s.Query = strings.TrimSpace(s.page.Form().FormValue("search"))
		if id == "refresh-files" {
			s.Query = ""
			s.page.Form().SetFormValue("search", "")
		}
		s.offset = 0
		return s.scan()
	default:
		if idx, ok := strings.CutPrefix(id, "entry-"); ok {
			i, err := strconv.Atoi(idx)
			if err != nil {
				return err
			}
			return s.openEntry(i)
		}
	}
	return nil
}

func (s *studio) projectError(err error) {
	switch {
	case errors.Is(err, os.ErrExist):
		s.Status = "Name already exists"
	case errors.Is(err, os.ErrNotExist):
		s.Status = "Folder or file not found"
	case errors.Is(err, os.ErrPermission):
		s.Status = "Permission denied"
	default:
		s.Status = err.Error()
	}
}
