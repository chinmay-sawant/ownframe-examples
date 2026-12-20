//go:build !js

package main

import (
	"context"
	"flag"
	"io"
	"log"
	"time"

	"github.com/chinmay-sawant/ownframe"
)

//go:generate go run github.com/chinmay-sawant/ownframe/cmd/ownframegen -in studio.html -out studio_gen.go -pkg main -bind studioView -func RenderStudio

const (
	windowWidth   = 1280
	windowHeight  = 820
	minimumWidth  = 1000
	minimumHeight = 780
	posterWidth   = 400
	posterHeight  = 500
	sunLayerIndex = 2 // in the starter sheet: the Sun, under the orbit halves
)

func starterSheet() sheet {
	// The Sun starts selected; the back half of the orbit line and the back moon sit below it.
	return sheet{Title: "Orbit", Layers: poster(), Paper: "#fff5dc", Width: posterWidth, Height: posterHeight, Selected: sunLayerIndex}
}

func newStudio() (*studio, error) { return newStudioOpts(false) }

// newStudioOpts builds the editor. devtools makes the developer tools dock
// available: F12 or Ctrl+Shift+I toggles it, and it starts open.
func newStudioOpts(devtools bool) (*studio, error) {
	p, err := ownframe.New(ownframe.Config{Title: "OwnDesign", Render: renderView, Width: windowWidth, Height: windowHeight, MinWidth: minimumWidth, MinHeight: minimumHeight, DevTools: devtools})
	if err != nil {
		return nil, err
	}
	first := starterSheet()
	s := &studio{projectSession: &projectSession{sheet: first, Sheets: []sheet{first}, Zoom: fullScale, Path: "own-design.html", Playing: true}, page: p}
	s.clock = time.Now() // the starter plays from the moment it opens
	s.markSaved()
	s.refresh()
	p.Handle(ownframe.Handlers{Click: s.click, Press: s.press, DragStart: s.start, DragMove: s.move, DragEnd: s.end, KeyDown: s.key, KeyUp: s.keyUp, Change: s.change, Drop: s.drop, Undo: s.shortcutUndo, Redo: s.shortcutRedo, Copy: s.shortcutCopy, Cut: s.shortcutCut, Paste: s.shortcutPaste, Wheel: s.wheel, ContextMenuFor: s.contextRows, MenuAction: s.menuAction})
	p.SetTick(s.tick)
	return s, nil
}

func main() {
	web := flag.Bool("web", false, "serve in a browser")
	addr := flag.String("addr", "127.0.0.1:8196", "web address")
	root := flag.String("project", "", "project folder, defaults to ~/OwnDesign/Starter")
	file := flag.String("file", "", "open and watch an OwnDesign HTML document, or export to this path")
	devtools := flag.Bool("dev", true, "developer tools dock at startup (F12 toggles); -dev=false turns them off")
	flag.Parse()
	s, err := newStudioOpts(*devtools)
	if err != nil {
		log.Fatal(err)
	}
	if *web {
		if *file != "" {
			s.Path = *file
		}
		s.open(false)
	} else {
		if *root == "" && flag.NArg() > 0 {
			*root = flag.Arg(0)
		}
		if err = s.startProject(*root, *file); err != nil {
			log.Fatal(err)
		}
	}
	ctx := context.Background()
	if *web {
		err = ownframe.Serve(ctx, s.page, *addr)
	} else {
		err = ownframe.RunWithOptions(ctx, s.page, ownframe.WindowOptions{NoAudio: true})
	}
	if err != nil {
		log.Fatal(err)
	}
}

// ownframegen indexes each range expression again for every item.
// Materialize the lists once so rendering scales linearly with layer count.
type studioView struct {
	*studio
	Objects                                       []item
	Choices, Tabs, Tree, Files, MenuRows, Folders []choice
	Projects                                      []projectRow
	Components, Recents                           []libRow
	EasesA, EasesB                                []motionRow
	Anims                                         []motionRow
}

func renderView(w io.Writer, data any) error {
	s, ok := data.(*studio)
	if !ok || s == nil {
		return nil
	}
	v := studioView{studio: s, Objects: s.Objects(), Choices: s.Choices(), Tabs: s.Tabs()}
	if s.FilesOpen {
		v.Files = s.fileRows()
		v.Projects = s.projectRows()
	}
	if s.Library {
		v.Components = s.LibraryRows()
		v.Recents = s.RecentRows()
	}
	if s.MotionPanel() && len(s.Layers) > 0 {
		v.Anims = s.Presets()
		v.EasesA, v.EasesB = s.Easings()
	}
	if s.Menu != "" {
		v.MenuRows = s.menuRows()
	}
	if s.Browsing() {
		v.Folders = s.folderRows()
	}
	if s.Drawer {
		v.Tree = s.sheetList()
	}
	return RenderStudio(w, &v)
}
