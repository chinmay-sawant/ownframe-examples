//go:build !js

package main

import (
	"context"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/chinmay-sawant/ownframe"
)

const (
	halfTurn        = 180
	duplicateOffset = 10
	insertDivision  = 3
	minZoom         = 20
	maxZoom         = 200
	zoomStep        = 10
	opacityStep     = 10
	half            = 2
	dragThreshold   = 4
	minDimension    = 8
	maxDimension    = 4096
)

func swatch(id string) string {
	switch id {
	case "coral":
		return "#ff5736"
	case "ink":
		return "#191b36"
	case "lemon":
		return "#ffe374"
	case "iris":
		return "#8972fa"
	}
	return ""
}
func (s *studio) find(id string) int {
	return slices.IndexFunc(s.Layers, func(l layer) bool { return id == "pick-"+l.Name || id == "art-"+l.Name })
}

func (s *studio) click(ctx context.Context, b ownframe.Box) error {
	id := b.ID
	if s.Desktop {
		if handled, err := s.workspaceAction(id); handled {
			if err != nil {
				s.projectError(err)
				if s.Dialog != "" {
					s.DialogError = s.Status
				}
			}
			s.page.SetData(s)
			return nil
		}
		if s.Dialog != "" {
			return nil
		}
		if s.Menu != "" {
			s.dismiss()
			switch id {
			case "menu-save":
				id = "export"
			case "menu-undo":
				id = "undo"
			case "menu-redo":
				id = "redo"
			case "menu-center":
				id = "center"
			case "toggle-files":
				id = "files"
			}
			s.page.SetData(s)
		}
	}
	if id != "fx-keep" && !strings.HasPrefix(id, "anim") {
		s.KeepOnly = false
	}
	switch {
	case id == "drawer":
		s.Drawer = !s.Drawer
	case id == "library":
		s.Library = !s.Library
		s.FilesOpen = s.FilesOpen && !s.Library
	case id == "anims-up" || id == "anims-down":
		s.scrollAnims(map[bool]int{true: -animRows + 1, false: animRows - 1}[id == "anims-up"])
	case id == "paste-clip":
		s.pasteLayers()
	case id == "lib-prev":
		s.LibPage = max(0, s.LibPage-1)
	case id == "lib-next":
		s.LibPage++
	case id == "lib-find" || id == "lib-clear":
		s.LibQuery, s.LibPage = "", 0
		if id == "lib-find" {
			s.LibQuery = strings.TrimSpace(s.page.Form().FormValue("lib-search"))
		} else {
			s.page.Form().SetFormValue("lib-search", "")
		}
	case s.Desktop && (id == "files" || strings.HasPrefix(id, "entry-") || slices.Contains([]string{"file-prev", "file-next", "folder-root", "refresh-files", "search-files"}, id)):
		if err := s.projectClick(id); err != nil {
			s.projectError(err)
		}

	case id == "sheet-more":
		s.SheetOffset = max(0, min(len(s.Sheets)-sheetRows, s.SheetOffset+sheetRows))
	case id == "sheet-less":
		s.SheetOffset = max(0, s.SheetOffset-sheetRows)
	case strings.HasPrefix(id, "sheetpick-"):
		i, err := strconv.Atoi(strings.TrimPrefix(id, "sheetpick-"))
		if err == nil && i >= 0 && i < len(s.Sheets) {
			s.switchTo(i)
		}
	case id == "root" && s.Parent != 0:
		s.record()
		s.Parent = 0
	case s.find(id) >= 0:
		s.selectLayer(s.find(id))
	case strings.HasPrefix(id, "sheet-"):
		i, err := strconv.Atoi(strings.TrimPrefix(id, "sheet-"))
		if err == nil && i >= 0 && i < len(s.Sheets) {
			s.switchTo(i)
		}
	case isAdd(id):
		kind, _ := addKind(id)
		s.record()
		s.insert(kind, s.Width/insertDivision, s.Height/insertDivision)
	case id == "source":
		s.Source = !s.Source
	case id == "preview" || id == "fx-play":
		if !s.anyAnimated() {
			s.Status = "Add an effect first: Effects tab, then pick one"
			break
		}
		if len(s.Layers) == 0 || s.Reduced {
			s.Status = "Select a layer and enable motion"
			break
		}
		s.togglePlay()
	case id == "tl-expand":
		s.TLOpen = !s.TLOpen
		if s.TLOpen && s.Playing && !s.Paused {
			s.TLBase = s.playhead() // the new playhead line starts where the preview is
		}
	case id == "tl-up" || id == "tl-down":
		if id == "tl-up" {
			s.scrollTL(-tlRows)
		} else {
			s.scrollTL(tlRows)
		}
	case strings.HasPrefix(id, "tl-pick-"):
		if i := s.find("pick-" + strings.TrimPrefix(id, "tl-pick-")); i >= 0 {
			s.selectLayer(i)
		}
	case id == "tl-play":
		s.togglePlay()
	case id == "tl-start":
		if err := s.seek(ctx, 0); err != nil {
			return err
		}
	case id == "stop" || id == "fx-stop":
		s.Playing = false
		s.Paused = false
	case id == "reduced":
		s.Reduced = !s.Reduced
		if s.Reduced {
			s.Playing = false
			s.Paused = false
		}
	case id == "undo":
		s.history(&s.past, &s.future)
	case id == "redo":
		s.history(&s.future, &s.past)
	case id == "new" || id == "child" || id == "duplicate":
		s.record()
		next := s.sheet
		next.Title = fmt.Sprintf("Sheet %d", len(s.Sheets)+1)
		next.PanX = 0
		next.PanY = 0
		next.Layers = slices.Clone(next.Layers)
		if id != "duplicate" {
			next.Parent = 0
			if id == "child" {
				next.Parent = s.Index + 1
			}
			next.Layers = nil
			next.Selected = 0
			next.Paper = "#ffffff"
			next.Grid = true
		}
		s.Sheets = append(s.Sheets, next)
		s.switchTo(len(s.Sheets) - 1)
	case id == "prev":
		s.switchTo(max(0, s.Index-1))
	case id == "next":
		s.switchTo(min(len(s.Sheets)-1, s.Index+1))
	case id == "more":
		s.Offset += visibleLayers
	case id == "less":
		s.Offset = max(0, s.Offset-visibleLayers)
	case id == "center":
		s.PanX = 0
		s.PanY = 0
		s.Zoom = 100
	case id == "plus":
		s.Zoom = min(maxZoom, s.Zoom+zoomStep)
	case id == "minus":
		s.Zoom = max(minZoom, s.Zoom-zoomStep)
	case id == "grid":
		s.record()
		s.Grid = !s.Grid
	case id == "snap":
		s.Snap = !s.Snap
	case id == "aspect":
		s.Aspect = !s.Aspect
	case id == "export":
		if s.page.Form().FocusID() == "css" && !s.apply() {
			s.page.SetData(s)
			return nil
		}
		s.save()
		if s.Desktop && !s.Dirty {
			if err := s.scan(); err != nil {
				s.projectError(err)
			}
		}
	case id == "reload":
		s.open(true)
	case id == "apply":
		if !s.apply() {
			s.page.SetData(s)
			return nil
		}
	case id == "board-apply":
		s.applyBoard()
	case id == "markup" || id == "content" || id == "css" || id == "lib-search" || id == "anims" || id == "paper" || id == "dimensions":
		return nil
	case id == "fx-letters":
		if !s.splitSelected() {
			s.Status = "Select an unlocked, single-line text layer to split into letters"
		}
	case id == "fx-keep":
		s.KeepOnly = !s.KeepOnly
		s.Status = ""
		if s.KeepOnly {
			s.Status = "Pick the effect to keep. All others are cleared."
		}
	default:
		if s.keepOnly(id) {
			break
		}
		if !s.edit(id) {
			return nil
		}
		s.autoplay(id)
	}
	s.refresh()
	return nil
}

func (s *studio) edit(id string) bool {
	if len(s.Layers) == 0 {
		return false
	}
	i := s.Selected
	l := s.Active()
	if s.blocked(i) || l.Locked && id != "lock" && id != "hide" {
		return false
	}
	switch id {
	case "lock":
		l.Locked = !l.Locked
	case "hide":
		l.Hidden = !l.Hidden
	case "left":
		l.X -= 5
	case "right":
		l.X += 5
	case "up":
		l.Y -= 5
	case "down":
		l.Y += 5
	case "ccw":
		l.Angle -= 5
	case "cw":
		l.Angle += 5
	case "fade":
		l.Opacity = max(0, l.Opacity-opacityStep)
	case "bright":
		l.Opacity = min(fullScale, l.Opacity+opacityStep)
	case "copy-layer":
		s.copyTree()
		return true
	case "wrap", "indent", "outdent":
		s.nest(id)
		return true
	case "align":
		w, h := s.Width, s.Height
		if j := s.parent(s.Selected); j >= 0 {
			w = s.Layers[j].W
			h = s.Layers[j].H
		}
		l.X = (w - l.W) / half
		l.Y = (h - l.H) / half
	case "reset":
		originals := poster()
		for _, original := range originals {
			if original.Name == l.Name {
				original.Depth = l.Depth
				original.Group = l.Group
				l = original
			}
		}
	case "raise", "lower":
		s.reorder(id == "raise")
		return true
	case "remove":
		s.record()
		s.Layers = slices.Delete(s.Layers, i, s.endOf(i))
		s.selectLayer(max(0, min(i, len(s.Layers)-1)))
		return true
	default:
		if fill := swatch(id); fill != "" {
			l.Color = fill
		} else if !l.effect(id) {
			return false
		}
	}
	if l != s.Active() {
		s.record()
		s.Layers[i] = l
	}
	return true
}
func (s *studio) key(_ context.Context, key string) error {
	if strings.HasPrefix(key, "alt") { // Alt held: drag without snapping
		s.altDown = true
	}
	if s.Overlay() {
		if key == "escape" || key == "esc" {
			s.dismiss()
		} else if key == "enter" && s.Dialog != "" {
			s.confirm()
		}
		s.page.SetData(s)
		return nil
	}
	if s.page.Edit().FocusedField() != "" {
		return nil
	}
	switch key {
	case "left", "right", "up", "down":
		if s.edit(key) {
			s.refresh()
		}
	case "delete", "backspace":
		if s.edit("remove") {
			s.refresh()
		}
	}
	return nil
}

func (s *studio) applyBoard() {
	f := s.page.Form()
	var w, h int
	if _, err := fmt.Sscanf(f.FormValue("dimensions"), "%d x %d", &w, &h); err != nil || !validSize(w, h) {
		s.Status = "Use 40 x 40 to 4096 x 4096"
		return
	}
	paper := strings.TrimSpace(f.FormValue("paper"))
	if !safeValue(paper) || strings.Contains(paper, ";") {
		s.Status = "Invalid background"
		return
	}
	s.record()
	s.Width = w
	s.Height = h
	s.Paper = paper
}
func (s *studio) apply() bool {
	if len(s.Layers) == 0 || s.Active().Locked || s.blocked(s.Selected) {
		return false
	}
	l := s.Active()
	f := s.page.Form()
	if !s.Source {
		if err := parseCSS(&l, f.FormValue("css")); err != nil {
			s.Status = err.Error()
			return false
		}
	}
	l.Text = f.FormValue("content")
	if l != s.Active() {
		s.record()
		s.Layers[s.Selected] = l
	}
	return true
}

// isTimeline reports a box that scrubs the timeline when dragged.
func isTimeline(id string) bool {
	if strings.HasPrefix(id, "tl-r") && rowTrack(id) != "tl-track" {
		return true
	}
	return id == "tl-track" || id == "tl-bar" || id == "tl-fill" || id == "tl-head" || id == "tl-over"
}
func isAdd(id string) bool { _, ok := addKind(id); return ok }
func (s *studio) change(_ context.Context, b ownframe.Box) error {
	if b.ID == "lib-search" {
		s.LibQuery, s.LibPage = strings.TrimSpace(s.page.Form().FormValue("lib-search")), 0
		s.page.SetData(s)
		return nil
	}
	if b.ID == "content" || b.ID == "css" {
		s.apply()
		if s.Source {
			s.page.Form().SetFormValue("markup", s.Markup())
		}
		s.page.SetData(s)
	}
	return nil
}

type gesture struct {
	id                           string
	x, y, dx, dy, boardX, boardY float64
	panX, panY                   int
	before                       layer
	moved                        bool
}

func (s *studio) press(ctx context.Context, _ ownframe.Box, x, y float64) (bool, error) {
	s.drag.x = x
	s.drag.y = y
	if isTimeline(s.drag.id) {
		return false, s.seekAt(ctx, x) // a press on the track jumps there
	}
	return false, nil
}
func (s *studio) start(_ context.Context, b ownframe.Box) (bool, error) {
	if s.Overlay() {
		return false, nil
	}
	id := b.ID
	switch {
	case strings.HasPrefix(id, "art-"):
		i := s.find(id)
		if i < 0 || s.Layers[i].Locked || s.blocked(i) {
			return false, nil
		}
		s.selectLayer(i)
	case id == "resize" || id == "rotate":
		if len(s.Layers) == 0 || s.Active().Locked || s.blocked(s.Selected) {
			return false, nil
		}
	case isTimeline(id):
		if !s.TimelineOn() {
			return false, nil
		}
	case id == "canvas" || id == "mat" || id == "board" || isAdd(id) || swatch(id) != "":
	default:
		return false, nil
	}
	board, ok := s.page.BoxByID("board")
	if !ok {
		return false, nil
	}
	s.drag = gesture{id: id, before: s.Active(), panX: s.PanX, panY: s.PanY, boardX: board.X, boardY: board.Y, x: b.X + b.W/2, y: b.Y + b.H/2}
	return true, nil
}
func (s *studio) units(v float64) int {
	step := 1
	if s.Snap {
		step = 10
	}
	return step * int(math.Round(v*100/float64(s.Zoom*step)))
}
func (s *studio) move(ctx context.Context, dx, dy float64) error {
	g := &s.drag
	g.dx += dx
	g.dy += dy
	if !g.moved {
		if math.Hypot(g.dx, g.dy) < dragThreshold {
			return nil
		}
		if strings.HasPrefix(g.id, "art-") || g.id == "resize" || g.id == "rotate" {
			s.record()
		}
		g.moved = true
	}
	l := g.before
	x, y := s.units(g.dx), s.units(g.dy)
	switch {
	case g.id == "canvas" || g.id == "mat" || g.id == "board":
		s.PanX = g.panX + int(g.dx)
		s.PanY = g.panY + int(g.dy)
	case isAdd(g.id) || swatch(g.id) != "":
		s.Status = "Drop on the artboard"
	case isTimeline(g.id):
		return s.seekAt(ctx, g.x+g.dx)
	default:
		switch g.id {
		case "resize":
			l.W = max(minDimension, min(maxDimension, l.W+x))
			l.H = max(minDimension, min(maxDimension, l.H+y))
			if s.Aspect {
				l.H = max(minDimension, min(maxDimension, l.W*g.before.H/g.before.W))
			}
			l.Radius = min(l.Radius, min(l.W, l.H)/half)
		case "rotate":
			ax, ay := s.ancestorOffset(s.Selected)
			cx := g.boardX + float64(((ax+l.X)*half+l.W)*s.Zoom)/(half*fullScale)
			cy := g.boardY + float64(((ay+l.Y)*half+l.H)*s.Zoom)/(half*fullScale)
			delta := math.Atan2(g.y+g.dy-cy, g.x+g.dx-cx) - math.Atan2(g.y-cy, g.x-cx)
			l.Angle += int(math.Round(delta * halfTurn / math.Pi))
		default:
			l.X += x
			l.Y += y
			if strings.HasPrefix(g.id, "art-") {
				s.snap(&l)
			}
		}
		s.Layers[s.Selected] = l
	}
	// OwnFrame marks a drag dirty without painting the intermediate position.
	s.page.SetData(s)
	return s.page.Redraw(ctx)
}

func (s *studio) end(ctx context.Context) error {
	g := s.drag
	s.drag = gesture{}
	s.guides = nil
	if !g.moved {
		return nil
	}
	if isAdd(g.id) || swatch(g.id) != "" {
		x, y := s.units(g.x+g.dx-g.boardX), s.units(g.y+g.dy-g.boardY)
		s.Status = "Drop cancelled"
		if x >= 0 && y >= 0 && x < s.Width && y < s.Height {
			if kind, ok := addKind(g.id); ok {
				s.record()
				s.insert(kind, x, y)
			} else {
				for i := len(s.Layers) - 1; i >= 0; i-- {
					l := s.Layers[i]
					ax, ay := s.ancestorOffset(i)
					if !l.Hidden && !l.Locked && !s.blocked(i) && l.contains(x-ax, y-ay) {
						s.selectLayer(i)
						s.edit(g.id)
						break
					}
				}
			}
		}
	}
	s.refresh()
	return s.page.Redraw(ctx)
}

func (l layer) contains(x, y int) bool {
	rx, ry := float64(l.W)/half, float64(l.H)/half
	dx, dy := float64(x-l.X)-rx, float64(y-l.Y)-ry
	sin, cos := math.Sincos(float64(l.Angle) * math.Pi / halfTurn)
	radius := min(float64(l.Radius), rx, ry)
	u := max(0, math.Abs(dx*cos+dy*sin)-rx+radius)
	v := max(0, math.Abs(dy*cos-dx*sin)-ry+radius)
	return u*u+v*v <= radius*radius
}

// autoplay starts the preview as soon as an effect is switched on, so the
// result is visible without hunting for the Preview button.
func (s *studio) autoplay(id string) {
	if name, ok := strings.CutPrefix(id, "anim-"); !ok || name == "none" || !s.Active().hasAnim(name) {
		return
	}
	if s.Reduced {
		s.Status = "Reduce motion is on, turn it off in View to play"
		return
	}
	s.play()
	s.Status = "Playing: " + s.Active().ActiveNames()
}

// keepOnly finishes "Clear all except…": the effect picked next becomes the
// layer's only effect, whether or not it was on before.
func (s *studio) keepOnly(id string) bool {
	name, ok := strings.CutPrefix(id, "anim-")
	if _, found := findPreset(name); !s.KeepOnly || !ok || !found || len(s.Layers) == 0 || s.Active().Locked || s.blocked(s.Selected) {
		return false
	}
	s.KeepOnly = false
	s.record()
	s.Layers[s.Selected].Anim = name
	s.autoplay(id)
	return true
}
