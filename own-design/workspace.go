//go:build !js

package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
)

const (
	projectPage = 4
	folderPage  = 5
)

type workspace struct {
	sessions                               []*projectSession
	firstProject                           int
	Folded                                 bool
	Menu, Dialog, DialogTitle, DialogError string
	Directory                              string
	folders                                []string
	folderOffset                           int
	Library, Motion, Style, KeepOnly       bool
	LibQuery, ctxTarget                    string
	LibPage, AnimOffset                    int
	recent                                 []string
	lastHeight, lastWidth                  int
	layerClip                              []layer
	clipText                               string
	Seeked, At                             int
	TLOpen                                 bool
	altDown                                bool
	guides                                 []guide
	TLBase                                 int
	TLOffset                               int
	clock, tlNext                          time.Time
}

type projectRow struct {
	ID, Name, Class string
	Active          bool
}

func (s *studio) projectRows() []projectRow {
	rows := make([]projectRow, 0, projectPage)
	for i := s.firstProject; i < min(s.firstProject+projectPage, len(s.sessions)); i++ {
		session := s.sessions[i]
		active := session == s.projectSession
		name := session.RootName()
		for _, other := range s.sessions {
			if session != other && name == other.RootName() {
				name = filepath.Join(filepath.Base(filepath.Dir(session.Root)), name)
				break
			}
		}
		class := "project-row"
		if active && !s.Folded {
			class += " current"
			name = "▾  " + name
		} else {
			name = "▸  " + name
		}
		if session.Dirty {
			name += "  •"
		}
		rows = append(rows, projectRow{fmt.Sprintf("project-%d", i), name, class, active && !s.Folded})
	}
	return rows
}
func (s *studio) ManyProjects() bool { return len(s.sessions) > projectPage }
func (s *studio) Creating() bool     { return s.Dialog == "create-project" }
func (s *studio) Multiple() bool     { return len(s.sessions) > 1 }
func (s *studio) Paginated() bool    { return len(s.entries) > projectRows }
func (s *studio) Browsing() bool     { return s.Dialog == "open-folder" || s.Dialog == "create-project" }
func (s *studio) ManyFolders() bool  { return len(s.folders) > folderPage }
func (s *studio) Overlay() bool      { return s.Menu != "" || s.Dialog != "" }
func (s *studio) activate(i int) error {
	if i < 0 || i >= len(s.sessions) {
		return errors.New("project unavailable")
	}
	s.Folded = false
	s.projectSession = s.sessions[i]
	s.FilesOpen = true
	s.firstProject = i / projectPage * projectPage
	s.page.Form().SetFormValue("search", s.Query)
	s.next = time.Time{}
	s.page.WantFrameIn(0)
	s.refresh()
	return s.scan()
}

func (s *studio) closeProject() error {
	if s.Dirty {
		return errors.New("save changes before closing")
	}
	if !s.Multiple() {
		return errors.New("open another project first")
	}
	i := slices.Index(s.sessions, s.projectSession)
	s.sessions = slices.Delete(s.sessions, i, i+1)
	return s.activate(min(i, len(s.sessions)-1))
}

func (s *studio) menuRows() []choice {
	switch s.Menu {
	case "file":
		rows := []choice{
			{"ask-open-folder", "Open project…", "command"},
			{"ask-create-project", "New project…", "command"},
			{"ask-new-design", "New design…", "command split"},
			{"ask-new-folder", "New folder…", "command"},
			{"menu-save", "Save HTML", "command split"},
			{"ask-save-copy", "Save a copy…", "command"},
			{"reload", "Reload from disk", "command"},
		}
		if s.Multiple() {
			rows = append(rows, choice{"close-project", "Close project", "command split"})
		}
		return rows
	case "edit":
		return []choice{{"menu-undo", "Undo", "command"}, {"menu-redo", "Redo", "command"}, {"duplicate", "Duplicate sheet", "command split"}, {"remove", "Delete selection", "command"}}
	case "view":
		return []choice{{"toggle-files", "Toggle explorer", "command"}, {"show-design", "Design inspector", "command"}, {"show-layers", "Layers and sheets", "command"}, {"menu-center", "Reset canvas view", "command split"}, {"reduced", "Toggle reduced motion", "command"}}
	}
	return nil
}

func (s *studio) browse(path string) error {
	dir, err := projectPath(path)
	if err != nil {
		return err
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	s.DialogError = ""
	s.Directory = dir
	s.folders = nil
	s.folderOffset = 0
	for _, item := range entries {
		if item.IsDir() && !strings.HasPrefix(item.Name(), ".") {
			s.folders = append(s.folders, item.Name())
		}
	}
	s.page.Form().SetFormValue("project-path", dir)
	return nil
}
func (s *studio) folderRows() []choice {
	var rows []choice
	for i := s.folderOffset; i < min(len(s.folders), s.folderOffset+folderPage); i++ {
		rows = append(rows, choice{fmt.Sprintf("browse-%d", i), "›  " + s.folders[i], "folder-row"})
	}
	return rows
}
func (s *studio) dismiss() {
	s.Menu = ""
	s.Dialog = ""
	s.DialogError = ""
	s.folders = nil
}
func (s *studio) ask(action string) {
	s.dismiss()
	s.Dialog = action
	s.DialogTitle = map[string]string{"open-folder": "Open project", "create-project": "New project", "new-folder": "New folder", "new-design": "New design", "save-copy": "Save a copy"}[action]
	if s.Browsing() {
		if err := s.browse(filepath.Dir(s.Root)); err != nil {
			s.DialogError = err.Error()
		}
	}
	if !s.Browsing() || s.Creating() {
		s.page.Form().SetFormValue("new-name", "")
		s.page.Form().RequestFocus("new-name")
	}
}

func (s *studio) confirm() {
	if err := s.projectClick(s.Dialog); err != nil {
		s.projectError(err)
		s.DialogError = s.Status
		return
	}
	s.FilesOpen = true
	s.Folded = false
	s.refresh()
	s.dismiss()
}

func (s *studio) workspaceAction(id string) (bool, error) {
	switch {
	case id == "file" || id == "edit" || id == "view":
		if s.Menu == id {
			s.dismiss()
		} else {
			s.Menu = id
		}
	case id == "dismiss" || id == "cancel":
		s.dismiss()
	case id == "quick-open":
		s.ask("open-folder")
	case id == "quick-design":
		s.ask("new-design")
	case id == "quick-folder":
		s.ask("new-folder")
	case strings.HasPrefix(id, "ask-"):
		s.ask(strings.TrimPrefix(id, "ask-"))
	case s.Dialog != "" && id == s.Dialog:
		s.confirm()
	case id == "browse-up":
		return true, s.browse(filepath.Dir(s.Directory))
	case id == "browse-go":
		return true, s.browse(s.page.Form().FormValue("project-path"))
	case id == "browse-prev":
		s.folderOffset = max(0, s.folderOffset-folderPage)
	case id == "browse-next":
		if s.folderOffset+folderPage < len(s.folders) {
			s.folderOffset += folderPage
		}
	case strings.HasPrefix(id, "browse-"):
		i, err := strconv.Atoi(strings.TrimPrefix(id, "browse-"))
		if err == nil && i >= 0 && i < len(s.folders) {
			return true, s.browse(filepath.Join(s.Directory, s.folders[i]))
		}
	case id == "projects-prev":
		s.firstProject = max(0, s.firstProject-projectPage)
	case id == "projects-next":
		if s.firstProject+projectPage < len(s.sessions) {
			s.firstProject += projectPage
		}
	case strings.HasPrefix(id, "project-") && id != "project-path":
		i, err := strconv.Atoi(strings.TrimPrefix(id, "project-"))
		if err == nil {
			if i >= 0 && i < len(s.sessions) && s.sessions[i] == s.projectSession {
				s.Folded = !s.Folded
				return true, nil
			}
			return true, s.activate(i)
		}
	case id == "close-project":
		s.dismiss()
		return true, s.closeProject()
	case id == "show-design" || id == "show-layers" || id == "tab-design" || id == "tab-layers" || id == "tab-motion" || id == "tab-style":
		s.Drawer = id == "show-layers" || id == "tab-layers"
		s.Motion = id == "tab-motion"
		s.Style = id == "tab-style"
		s.dismiss()
	default:
		return false, nil
	}
	return true, nil
}
func (s *studio) LayerPanel() bool  { return s.Desktop && s.Drawer }
func (s *studio) MotionPanel() bool { return s.Desktop && s.Motion && !s.Drawer }
func (s *studio) StylePanel() bool  { return s.Desktop && s.Style && !s.Drawer }
func (s *studio) DesignTab() bool   { return !s.Drawer && !s.Motion && !s.Style }
