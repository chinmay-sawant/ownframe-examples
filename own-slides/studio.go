//go:build !js

package main

import (
	"context"
	"fmt"
	"html"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/chinmay-sawant/ownframe"
)

type undoEntry struct {
	Deck  Deck
	Slide int
	Sel   []int
}

type dragState struct {
	Mode       string // "", "move", "resize", "rotate"
	StartX     float64
	StartY     float64
	TrackWidth float64
	OrigElems  []Element
	SavedUndo  bool
}

// ExportRecord tracks a saved deck, exported HTML, or exported MP4 file.
type ExportRecord struct {
	Kind string
	Path string
	Size string
	Time string
}

// Studio is the interactive OwnSlides editor & presenter controller.
type Studio struct {
	page *ownframe.Page

	Deck          Deck
	SlideIdx      int
	Selected      []int // indices into active slide's Elements
	InspectorTab  string
	Zoom          int
	AutoFit       bool
	SnapEnabled   bool
	GridVisible   bool
	Presenting    bool
	ShowNotes     bool
	ReducedMotion bool
	Playing       bool
	ScrubMs       int
	Status        string
	DeckPath      string
	ExportDir     string
	Exports       []ExportRecord
	ToastMsg      string
	ToastPath     string
	FFmpegReady   bool
	FFmpegPath    string

	// Live telemetry for SLIDES-11.
	FrameTimesMs []float64
	LastFrameMs  float64

	// Internal drag / history / tick / asset cache state.
	drag         dragState
	undo         []undoEntry
	redo         []undoEntry
	clock        time.Time
	cachedImgs   map[string]bool
	wasMaximized bool
}

func newStudio() (*Studio, error) {
	return newStudioOpts(false)
}

func newStudioOpts(devtools bool) (*Studio, error) {
	s := &Studio{
		Deck:         buildDeckFromTheme("pro-dark"),
		SlideIdx:     0,
		Selected:     []int{2}, // select the hero Title by default
		InspectorTab: "design",
		Zoom:         fitZoom(windowWidth, windowHeight),
		AutoFit:      true,
		SnapEnabled:  false, // smooth 1px drag/resize/rotate by default; toggle Snap for 10px grid
		GridVisible:  false,
		Playing:      false,
		ScrubMs:      -1, // live settled / CSS preview
		DeckPath:     "own-slides-deck.json",
		ExportDir:    ".",
		Status:       "Ready — select a slide or element to edit",
	}
	if ff, err := FindFFmpeg(); err == nil {
		s.FFmpegReady = true
		s.FFmpegPath = ff
	}
	s.scanExistingExports()

	p, err := ownframe.New(ownframe.Config{
		Title:     "OwnSlides",
		Render:    renderView,
		Width:     windowWidth,
		Height:    windowHeight,
		MinWidth:  minWinWidth,
		MinHeight: minWinHeight,
		DevTools:  devtools,
	})
	if err != nil {
		return nil, err
	}
	s.page = p
	s.page.SetData(s)
	p.Handle(ownframe.Handlers{
		Click:     s.onClick,
		DragStart: s.onDragStart,
		DragMove:  s.onDragMove,
		DragEnd:   s.onDragEnd,
		KeyDown:   s.onKeyDown,
		Change:    s.onChange,
		Drop:      s.onDrop,
		Undo:      func(ctx context.Context) error { s.Undo(); return s.redraw(ctx) },
		Redo:      func(ctx context.Context) error { s.Redo(); return s.redraw(ctx) },
	})
	p.SetTick(s.onTick)
	return s, nil
}

// ActiveSlide returns a pointer to the current slide.
func (s *Studio) ActiveSlide() *Slide {
	if s.SlideIdx < 0 || s.SlideIdx >= len(s.Deck.Slides) {
		s.SlideIdx = 0
	}
	return &s.Deck.Slides[s.SlideIdx]
}

// ActiveElement returns a pointer to the primary selected element, or nil.
func (s *Studio) ActiveElement() *Element {
	sl := s.ActiveSlide()
	if len(s.Selected) == 0 {
		return nil
	}
	idx := s.Selected[0]
	if idx < 0 || idx >= len(sl.Elements) {
		return nil
	}
	return &sl.Elements[idx]
}

func (s *Studio) isSelected(idx int) bool {
	return slices.Contains(s.Selected, idx)
}

func (s *Studio) pushUndo() {
	s.undo = append(s.undo, undoEntry{
		Deck:  s.Deck.Clone(),
		Slide: s.SlideIdx,
		Sel:   slices.Clone(s.Selected),
	})
	if len(s.undo) > maxHistory {
		s.undo = s.undo[len(s.undo)-maxHistory:]
	}
	s.redo = nil
}

func (s *Studio) Undo() {
	if len(s.undo) == 0 {
		s.Status = "Nothing to undo"
		return
	}
	s.redo = append(s.redo, undoEntry{Deck: s.Deck.Clone(), Slide: s.SlideIdx, Sel: slices.Clone(s.Selected)})
	top := s.undo[len(s.undo)-1]
	s.undo = s.undo[:len(s.undo)-1]
	s.Deck = top.Deck
	s.SlideIdx = min(max(0, top.Slide), len(s.Deck.Slides)-1)
	s.Selected = top.Sel
	s.Status = "Undid last edit"
}

func (s *Studio) Redo() {
	if len(s.redo) == 0 {
		s.Status = "Nothing to redo"
		return
	}
	s.undo = append(s.undo, undoEntry{Deck: s.Deck.Clone(), Slide: s.SlideIdx, Sel: slices.Clone(s.Selected)})
	top := s.redo[len(s.redo)-1]
	s.redo = s.redo[:len(s.redo)-1]
	s.Deck = top.Deck
	s.SlideIdx = min(max(0, top.Slide), len(s.Deck.Slides)-1)
	s.Selected = top.Sel
	s.Status = "Redid edit"
}

func (s *Studio) redraw(ctx context.Context) error {
	start := time.Now()
	s.page.SetData(s)
	ms := float64(time.Since(start).Microseconds()) / 1000.0
	s.LastFrameMs = ms
	s.FrameTimesMs = append(s.FrameTimesMs, ms)
	if len(s.FrameTimesMs) > 120 {
		s.FrameTimesMs = s.FrameTimesMs[len(s.FrameTimesMs)-120:]
	}
	return nil
}

func (s *Studio) onTick(ctx context.Context) error {
	if !s.Playing || s.ReducedMotion {
		return nil
	}
	now := time.Now()
	if s.clock.IsZero() {
		s.clock = now
	}
	dt := int(now.Sub(s.clock).Milliseconds())
	s.clock = now
	if dt <= 0 {
		return nil
	}
	total := SlideTotalDurationMs(*s.ActiveSlide())
	if s.ScrubMs < 0 {
		s.ScrubMs = 0
	}
	s.ScrubMs += dt
	if s.ScrubMs >= total {
		s.ScrubMs = total
		s.Playing = false
		s.Status = "Timeline replay finished"
	}
	s.page.WantFrameIn(16 * time.Millisecond)
	return s.redraw(ctx)
}

const scrubIntervals = 32

func (s *Studio) seekPosition(id string) (int, bool) {
	suffix, ok := strings.CutPrefix(id, "seek-")
	if !ok {
		return 0, false
	}
	i, err := strconv.Atoi(suffix)
	return i * s.TotalAnimMs() / scrubIntervals, err == nil && i >= 0 && i <= scrubIntervals
}

func (s *Studio) onClick(ctx context.Context, b ownframe.Box) error {
	id := b.ID
	switch {
	case strings.HasPrefix(id, "slide-thumb-"):
		idx, err := strconv.Atoi(strings.TrimPrefix(id, "slide-thumb-"))
		if err == nil && idx >= 0 && idx < len(s.Deck.Slides) {
			s.SlideIdx = idx
			s.Selected = nil
			if len(s.ActiveSlide().Elements) > 0 {
				s.Selected = []int{0}
			}
			s.ScrubMs = -1
			s.Playing = false
			s.Status = fmt.Sprintf("Slide %d: %s", idx+1, s.ActiveSlide().Title)
		}

	case strings.HasPrefix(id, "tab-"):
		s.InspectorTab = strings.TrimPrefix(id, "tab-")

	case strings.HasPrefix(id, "theme-"):
		tid := strings.TrimPrefix(id, "theme-")
		s.pushUndo()
		s.Deck = buildDeckFromTheme(tid)
		s.SlideIdx = 0
		s.Selected = []int{2}
		s.ScrubMs = -1
		s.Playing = false
		s.Status = "Loaded preset: " + findTheme(tid).Name

	case strings.HasPrefix(id, "add-slide-"):
		tmpl := strings.TrimPrefix(id, "add-slide-")
		s.pushUndo()
		ns := NewTemplateSlide(&s.Deck, tmpl)
		s.Deck.Slides = slices.Insert(s.Deck.Slides, s.SlideIdx+1, ns)
		s.SlideIdx++
		s.Selected = []int{0}
		s.Status = "Added " + tmpl + " slide"

	case id == "slide-dup":
		s.pushUndo()
		s.SlideIdx = s.Deck.DuplicateSlide(s.SlideIdx)
		s.Status = "Duplicated slide"

	case id == "slide-del":
		if len(s.Deck.Slides) > 1 {
			s.pushUndo()
			s.SlideIdx = s.Deck.DeleteSlide(s.SlideIdx)
			s.Selected = nil
			s.Status = "Deleted slide"
		}

	case id == "slide-up":
		if s.SlideIdx > 0 {
			s.pushUndo()
			s.SlideIdx = s.Deck.MoveSlide(s.SlideIdx, s.SlideIdx-1)
			s.Status = "Moved slide up"
		}

	case id == "slide-down":
		if s.SlideIdx < len(s.Deck.Slides)-1 {
			s.pushUndo()
			s.SlideIdx = s.Deck.MoveSlide(s.SlideIdx, s.SlideIdx+1)
			s.Status = "Moved slide down"
		}

	case id == "undo":
		s.Undo()
	case id == "redo":
		s.Redo()

	case id == "zoom-out":
		s.AutoFit = false
		s.Zoom = max(35, s.Zoom-10)
		s.Status = fmt.Sprintf("Zoom %d%%", s.Zoom)
	case id == "zoom-in":
		s.AutoFit = false
		s.Zoom = min(150, s.Zoom+10)
		s.Status = fmt.Sprintf("Zoom %d%%", s.Zoom)
	case id == "zoom-fit":
		s.AutoFit = true
		s.Zoom = fitZoom(s.page.Size())
		s.Status = fmt.Sprintf("Zoom fit (%d%%)", s.Zoom)
	case id == "zoom-100":
		s.AutoFit = false
		s.Zoom = 100
		s.Status = "Zoom 100%"

	case id == "toggle-snap":
		s.SnapEnabled = !s.SnapEnabled
	case id == "toggle-grid":
		s.GridVisible = !s.GridVisible
	case id == "toggle-reduced":
		s.ReducedMotion = !s.ReducedMotion
		if s.ReducedMotion {
			s.Playing = false
			s.ScrubMs = -1
		}
		s.Status = fmt.Sprintf("Reduced motion: %v", s.ReducedMotion)

	case strings.HasPrefix(id, "seek-"):
		if ms, ok := s.seekPosition(id); ok {
			s.Playing = false
			s.ScrubMs = ms
		}
	case id == "tl-play":
		if s.ReducedMotion {
			s.Status = "Reduced motion is enabled — turn it off to animate"
			break
		}
		s.Playing = !s.Playing
		if s.Playing {
			if s.ScrubMs < 0 || s.ScrubMs >= SlideTotalDurationMs(*s.ActiveSlide()) {
				s.ScrubMs = 0
			}
			s.clock = time.Now()
			s.page.WantFrameIn(16 * time.Millisecond)
			s.Status = "Playing timeline"
		} else {
			s.Status = fmt.Sprintf("Paused at %dms", s.ScrubMs)
		}
	case id == "tl-replay":
		if s.ReducedMotion {
			s.Status = "Turn off reduced motion to replay"
			break
		}
		s.ScrubMs = 0
		s.Playing = true
		s.clock = time.Now()
		s.page.WantFrameIn(16 * time.Millisecond)
		s.Status = "Replaying timeline"
	case id == "tl-start":
		s.Playing = false
		s.ScrubMs = 0
		s.Status = "Frame: start (0ms)"
	case id == "tl-mid":
		s.Playing = false
		s.ScrubMs = SlideTotalDurationMs(*s.ActiveSlide()) / 2
		s.Status = fmt.Sprintf("Frame: midpoint (%dms)", s.ScrubMs)
	case id == "tl-end":
		s.Playing = false
		s.ScrubMs = SlideTotalDurationMs(*s.ActiveSlide())
		s.Status = fmt.Sprintf("Frame: end (%dms)", s.ScrubMs)

	case id == "present-start":
		s.Presenting = true
		s.Playing = false
		s.ScrubMs = -1
		if s.page != nil {
			s.wasMaximized = s.page.Window().Maximized()
			if !s.wasMaximized {
				s.page.Window().ToggleMaximize()
			}
		}
		s.Status = "Presenting — Arrow keys/Space navigate, N notes, Esc exit"
	case id == "present-exit":
		s.Presenting = false
		s.ShowNotes = false
		if s.page != nil && !s.wasMaximized && s.page.Window().Maximized() {
			s.page.Window().ToggleMaximize()
		}
		s.Status = "Returned to editor"
	case id == "present-prev":
		if s.SlideIdx > 0 {
			s.SlideIdx--
		}
	case id == "present-next":
		if s.SlideIdx < len(s.Deck.Slides)-1 {
			s.SlideIdx++
		}
	case id == "present-notes":
		s.ShowNotes = !s.ShowNotes

	case strings.HasPrefix(id, "add-el-"):
		s.addElement(strings.TrimPrefix(id, "add-el-"))

	case strings.HasPrefix(id, "align-"):
		s.pushUndo()
		mode := strings.TrimPrefix(id, "align-")
		for _, idx := range s.Selected {
			if idx >= 0 && idx < len(s.ActiveSlide().Elements) {
				AlignElement(&s.ActiveSlide().Elements[idx], mode)
			}
		}
		s.Status = "Aligned " + mode

	case id == "el-delete":
		if el := s.ActiveElement(); el != nil {
			s.pushUndo()
			idx := s.Selected[0]
			sl := s.ActiveSlide()
			sl.Elements = slices.Delete(sl.Elements, idx, idx+1)
			s.Selected = nil
			s.Status = "Removed element"
		}
	case id == "el-lock":
		if el := s.ActiveElement(); el != nil {
			s.pushUndo()
			el.Locked = !el.Locked
		}
	case id == "el-hide":
		if el := s.ActiveElement(); el != nil {
			s.pushUndo()
			el.Hidden = !el.Hidden
		}

	case strings.HasPrefix(id, "el-"):
		idx, err := strconv.Atoi(strings.TrimPrefix(id, "el-"))
		if err == nil && idx >= 0 && idx < len(s.ActiveSlide().Elements) {
			s.Selected = []int{idx}
			s.Status = "Selected: " + s.ActiveSlide().Elements[idx].Name
		}

	case strings.HasPrefix(id, "bg-preset-"):
		bid := strings.TrimPrefix(id, "bg-preset-")
		for _, bp := range backgroundPresets {
			if bp.ID == bid {
				s.pushUndo()
				sl := s.ActiveSlide()
				sl.Background = bp.CSS
				sl.OverrideBg = true
				s.Status = "Background: " + bp.Label
				break
			}
		}

	case strings.HasPrefix(id, "master-"):
		mid := strings.TrimPrefix(id, "master-")
		s.pushUndo()
		s.Deck.ApplyMasterToSlide(s.SlideIdx, mid)
		s.Status = "Applied master: " + mid + " (local overrides kept)"

	case strings.HasPrefix(id, "anim-"):
		aid := strings.TrimPrefix(id, "anim-")
		if el := s.ActiveElement(); el != nil {
			s.pushUndo()
			el.AnimPreset = aid
			if p, ok := findAnimPreset(aid); ok && el.AnimDuration == 0 {
				el.AnimDuration = p.DefaultMs
			}
			s.Status = "Animation: " + aid
		}

	case strings.HasPrefix(id, "trans-"):
		tr := strings.TrimPrefix(id, "trans-")
		s.pushUndo()
		s.ActiveSlide().Transition = tr
		s.Status = "Transition: " + tr

	case id == "apply-logo-all":
		if s.Deck.LogoData != "" {
			s.pushUndo()
			for i := range s.Deck.Slides {
				found := false
				for j := range s.Deck.Slides[i].Elements {
					if s.Deck.Slides[i].Elements[j].Kind == KindLogo {
						s.Deck.Slides[i].Elements[j].Image = s.Deck.LogoData
						found = true
					}
				}
				if !found {
					s.Deck.Slides[i].Elements = append(s.Deck.Slides[i].Elements, makeLogoElement(s.Deck.LogoData))
				}
			}
			s.Status = "Applied logo to all slides"
		}

	case id == "toast-close":
		s.ToastMsg = ""
		s.ToastPath = ""

	case id == "save-deck":
		name := fmt.Sprintf("own-slides-deck-%s.json", time.Now().Format("150405"))
		out := filepath.Join(s.ExportDir, name)
		absPath, _ := filepath.Abs(out)
		if err := SaveDeckJSON(absPath, s.Deck); err != nil {
			s.Status = "Save failed: " + err.Error()
			s.ToastMsg = "Save failed: " + err.Error()
			s.ToastPath = ""
		} else {
			s.DeckPath = absPath
			s.recordExport("JSON", absPath)
			s.InspectorTab = "data"
			s.Status = "Saved JSON: " + absPath
			s.ToastMsg = "Saved deck JSON"
			s.ToastPath = absPath
			fmt.Println("[OwnSlides] Saved JSON ->", absPath)
		}

	case id == "export-html":
		name := fmt.Sprintf("own-slides-%s.html", time.Now().Format("150405"))
		out := filepath.Join(s.ExportDir, name)
		absPath, _ := filepath.Abs(out)
		content := ExportHTML(s.Deck)
		if err := os.WriteFile(absPath, []byte(content), exportFilePerm); err != nil {
			s.Status = "Export HTML failed: " + err.Error()
			s.ToastMsg = "Export HTML failed: " + err.Error()
			s.ToastPath = ""
		} else {
			s.recordExport("HTML", absPath)
			s.InspectorTab = "data"
			s.Status = "Exported HTML: " + absPath
			s.ToastMsg = "Exported standalone HTML (no speaker notes)"
			s.ToastPath = absPath
			fmt.Println("[OwnSlides] Exported HTML ->", absPath)
		}

	case id == "export-video":
		name := fmt.Sprintf("own-slides-%s.mp4", time.Now().Format("150405"))
		out := filepath.Join(s.ExportDir, name)
		absPath, _ := filepath.Abs(out)
		s.Status = "Rendering video frames with FFmpeg..."
		frames, err := ExportVideo(ctx, s.Deck, VideoExportOptions{
			OutputPath:    absPath,
			FPS:           12,
			HoldMs:        600,
			ReducedMotion: s.ReducedMotion,
		})
		if err != nil {
			s.Status = "Video export: " + err.Error()
			s.ToastMsg = "MP4 export failed: " + err.Error()
			s.ToastPath = ""
		} else {
			s.recordExport("MP4", absPath)
			s.InspectorTab = "data"
			s.Status = fmt.Sprintf("Exported MP4 (%d frames): %s", frames, absPath)
			s.ToastMsg = fmt.Sprintf("Exported MP4 (%d frames)", frames)
			s.ToastPath = absPath
			fmt.Printf("[OwnSlides] Exported MP4 (%d frames) -> %s\n", frames, absPath)
		}
	}

	return s.redraw(ctx)
}

func (s *Studio) addElement(kind string) {
	s.pushUndo()
	sl := s.ActiveSlide()
	t := findTheme(s.Deck.ThemeID)
	var el Element
	switch kind {
	case "text":
		el = Element{
			ID: sl.NewElementID("text"), Name: "Text Box", Kind: KindText,
			Text: "New Heading", Color: "transparent", Ink: t.Ink,
			Family: t.FontFamily, Weight: "700", Origin: "left center",
			X: 120, Y: 180, W: 280, H: 54, Size: 28, Opacity: 100, OverridePos: true,
		}
	case "box":
		el = Element{
			ID: sl.NewElementID("box"), Name: "Card", Kind: KindBox,
			Text: "Card Note", Color: t.CardBg, Ink: t.Ink,
			Family: t.FontFamily, Weight: "600", Origin: "center",
			X: 140, Y: 200, W: 220, H: 110, Radius: 16, Size: 16, Opacity: 100,
			Extra:       fmt.Sprintf("border:1px solid %s;padding:16px;box-shadow:0 14px 30px rgba(0,0,0,0.2);", t.CardBorder),
			OverridePos: true,
		}
	case "circle":
		el = Element{
			ID: sl.NewElementID("circle"), Name: "Orb", Kind: KindCircle,
			Color: fmt.Sprintf("radial-gradient(circle, %s, %s)", t.Accent2, t.Accent),
			X:     380, Y: 180, W: 140, H: 140, Radius: 70, Opacity: 90, OverridePos: true,
		}
	case "chart":
		el = Element{
			ID: sl.NewElementID("chart"), Name: "Chart", Kind: KindChart,
			Text: "Metrics", Color: t.CardBg, Ink: t.Ink,
			Family: t.FontFamily, Weight: "600", Origin: "center",
			X: 220, Y: 160, W: 440, H: 240, Radius: 16, Size: 14, Opacity: 100,
			Extra: fmt.Sprintf("border:1px solid %s;padding:16px;", t.CardBorder),
			ChartBars: []ChartBar{
				{Label: "A", Value: 45, Color: t.Accent},
				{Label: "B", Value: 75, Color: t.Accent2},
				{Label: "C", Value: 60, Color: t.Accent},
				{Label: "D", Value: 92, Color: t.Accent2},
			},
			OverridePos: true,
		}
	case "table":
		el = Element{
			ID: sl.NewElementID("table"), Name: "Table", Kind: KindTable,
			Color: t.CardBg, Ink: t.Ink,
			Family: t.FontFamily, Weight: "500", Origin: "center",
			X: 160, Y: 180, W: 520, H: 190, Radius: 14, Size: 14, Opacity: 100,
			Extra: fmt.Sprintf("border:1px solid %s;padding:12px;", t.CardBorder),
			TableRows: [][]string{
				{"Item", "Owner", "Target"},
				{"Design", "Studio", "Q4"},
				{"Export", "FFmpeg", "Q4"},
			},
			OverridePos: true,
		}
	case "logo":
		logo := s.Deck.LogoData
		if logo == "" {
			logo = generateDefaultLogoPNG(t.Accent, t.Accent2)
		}
		el = makeLogoElement(logo)
		el.ID = sl.NewElementID("logo")
		el.X = 120
		el.Y = 120
		el.FromMaster = false
		el.OverridePos = true
	default:
		return
	}
	sl.Elements = append(sl.Elements, el)
	s.Selected = []int{len(sl.Elements) - 1}
	s.Status = "Added " + el.Name
}

func (s *Studio) onDragStart(_ context.Context, b ownframe.Box) (bool, error) {
	if s.Presenting {
		return false, nil
	}
	id := b.ID
	sl := s.ActiveSlide()
	switch {
	case strings.HasPrefix(id, "seek-"):
		ms, ok := s.seekPosition(id)
		track, found := s.page.BoxByID("tl-scrub")
		if !ok || !found || track.W <= 0 {
			return false, nil
		}
		s.Playing = false
		s.drag = dragState{Mode: "seek", StartX: float64(ms), TrackWidth: float64(track.W)}
		return true, nil
	case id == "handle-resize":
		if len(s.Selected) == 0 {
			return false, nil
		}
		s.drag = dragState{Mode: "resize", OrigElems: slices.Clone(sl.Elements)}
		return true, nil
	case id == "handle-rotate":
		if len(s.Selected) == 0 {
			return false, nil
		}
		s.drag = dragState{Mode: "rotate", OrigElems: slices.Clone(sl.Elements)}
		return true, nil
	case strings.HasPrefix(id, "el-"):
		idx, err := strconv.Atoi(strings.TrimPrefix(id, "el-"))
		if err != nil || idx < 0 || idx >= len(sl.Elements) || sl.Elements[idx].Locked {
			return false, nil
		}
		if !s.isSelected(idx) {
			s.Selected = []int{idx}
		}
		s.drag = dragState{Mode: "move", OrigElems: slices.Clone(sl.Elements)}
		return true, nil
	}
	return false, nil
}

func (s *Studio) onDragMove(ctx context.Context, dxPx, dyPx float64) error {
	if s.drag.Mode == "" {
		return nil
	}
	if s.drag.Mode == "seek" {
		total := s.TotalAnimMs()
		s.ScrubMs = min(total, max(0, int(s.drag.StartX+dxPx*float64(total)/s.drag.TrackWidth)))
		return s.redraw(ctx)
	}
	if !s.drag.SavedUndo {
		s.pushUndo()
		s.drag.SavedUndo = true
	}
	scale := float64(s.Zoom) / fullScale
	if scale <= 0 {
		scale = 1
	}
	dx := int(math.Round(dxPx / scale))
	dy := int(math.Round(dyPx / scale))
	sl := s.ActiveSlide()

	switch s.drag.Mode {
	case "move":
		for _, idx := range s.Selected {
			if idx < 0 || idx >= len(sl.Elements) || idx >= len(s.drag.OrigElems) || sl.Elements[idx].Locked {
				continue
			}
			orig := s.drag.OrigElems[idx]
			sl.Elements[idx].X = Snap(orig.X+dx, s.SnapEnabled)
			sl.Elements[idx].Y = Snap(orig.Y+dy, s.SnapEnabled)
			sl.Elements[idx].OverridePos = true
		}
	case "resize":
		idx := s.Selected[0]
		if idx >= 0 && idx < len(sl.Elements) && idx < len(s.drag.OrigElems) && !sl.Elements[idx].Locked {
			orig := s.drag.OrigElems[idx]
			sl.Elements[idx].W = max(24, Snap(orig.W+dx, s.SnapEnabled))
			sl.Elements[idx].H = max(20, Snap(orig.H+dy, s.SnapEnabled))
			sl.Elements[idx].OverridePos = true
		}
	case "rotate":
		idx := s.Selected[0]
		if idx >= 0 && idx < len(sl.Elements) && idx < len(s.drag.OrigElems) && !sl.Elements[idx].Locked {
			orig := s.drag.OrigElems[idx]
			// Smooth rotation driven from pointer arc relative to handle radius
			deg := int(math.Round(math.Atan2(dyPx, dxPx) * 180 / math.Pi))
			if dxPx == 0 && dyPx == 0 {
				deg = 0
			}
			sl.Elements[idx].Angle = (orig.Angle + deg) % 360
			sl.Elements[idx].OverridePos = true
		}
	}
	return s.redraw(ctx)
}

func (s *Studio) onDragEnd(ctx context.Context) error {
	s.drag = dragState{}
	return s.redraw(ctx)
}

func (s *Studio) onKeyDown(ctx context.Context, key string) error {
	k := strings.ToLower(strings.TrimSpace(key))
	if s.Presenting {
		switch k {
		case "escape", "esc", "q":
			s.Presenting = false
			s.ShowNotes = false
			if s.page != nil && !s.wasMaximized && s.page.Window().Maximized() {
				s.page.Window().ToggleMaximize()
			}
			s.Status = "Exited presentation"
		case "right", "arrowright", " ", "space", "pagedown", "pgdn", "enter", "j":
			if s.SlideIdx < len(s.Deck.Slides)-1 {
				s.SlideIdx++
				s.Status = fmt.Sprintf("Slide %d / %d", s.SlideIdx+1, len(s.Deck.Slides))
			}
		case "left", "arrowleft", "pageup", "pgup", "backspace", "k":
			if s.SlideIdx > 0 {
				s.SlideIdx--
				s.Status = fmt.Sprintf("Slide %d / %d", s.SlideIdx+1, len(s.Deck.Slides))
			}
		case "home":
			s.SlideIdx = 0
		case "end":
			s.SlideIdx = len(s.Deck.Slides) - 1
		case "n":
			s.ShowNotes = !s.ShowNotes
		}
		return s.redraw(ctx)
	}

	if s.page != nil && s.page.Edit().FocusedField() != "" {
		return nil
	}
	const step = 5
	switch k {
	case "left", "arrowleft":
		s.pushUndo()
		s.ActiveSlide().MoveElements(s.Selected, -step, 0)
		return s.redraw(ctx)
	case "right", "arrowright":
		s.pushUndo()
		s.ActiveSlide().MoveElements(s.Selected, step, 0)
		return s.redraw(ctx)
	case "up", "arrowup":
		s.pushUndo()
		s.ActiveSlide().MoveElements(s.Selected, 0, -step)
		return s.redraw(ctx)
	case "down", "arrowdown":
		s.pushUndo()
		s.ActiveSlide().MoveElements(s.Selected, 0, step)
		return s.redraw(ctx)
	}
	return nil
}

func (s *Studio) onChange(ctx context.Context, b ownframe.Box) error {
	id := b.ID
	value := s.page.Form().FormValue(id)
	switch id {
	case "notes-input":
		s.ActiveSlide().Notes = value
		return s.redraw(ctx)
	case "slide-title-input":
		s.pushUndo()
		s.ActiveSlide().Title = value
		return s.redraw(ctx)
	case "bg-css-input":
		s.pushUndo()
		s.ActiveSlide().Background = value
		s.ActiveSlide().OverrideBg = true
		return s.redraw(ctx)

	}

	el := s.ActiveElement()
	if el == nil {
		return nil
	}
	if index, ok := strings.CutPrefix(id, "datum-"); ok {
		i, err := strconv.Atoi(index)
		if err != nil || i < 0 || i >= len(el.ChartBars) {
			return nil
		}
		n, err := strconv.Atoi(value)
		if err != nil || n < 0 || (el.Kind == KindChart && n > 100) {
			s.Status = "Use a nonnegative whole number. Bar values range from 0 to 100."
			return s.redraw(ctx)
		}
		s.pushUndo()
		el.ChartBars[i].Value = n
		s.Status = "Updated " + el.ChartBars[i].Label
		return s.redraw(ctx)
	}
	s.pushUndo()
	switch id {
	case "el-text":
		el.Text = value
		el.OverrideText = true
	case "el-color":
		el.Color = value
		el.OverrideStyle = true
	case "el-ink":
		el.Ink = value
		el.OverrideStyle = true
	case "el-extra":
		el.Extra = value
		el.OverrideStyle = true
	case "el-fit":
		el.Fit = value
	case "el-objpos":
		el.ObjPos = value
	case "el-x":
		if v, err := strconv.Atoi(value); err == nil {
			el.X = v
			el.OverridePos = true
		}
	case "el-y":
		if v, err := strconv.Atoi(value); err == nil {
			el.Y = v
			el.OverridePos = true
		}
	case "el-w":
		if v, err := strconv.Atoi(value); err == nil && v >= 16 {
			el.W = v
			el.OverridePos = true
		}
	case "el-h":
		if v, err := strconv.Atoi(value); err == nil && v >= 16 {
			el.H = v
			el.OverridePos = true
		}
	case "el-angle":
		if v, err := strconv.Atoi(value); err == nil {
			el.Angle = v
			el.OverridePos = true
		}
	case "el-opacity":
		if v, err := strconv.Atoi(value); err == nil {
			el.Opacity = min(100, max(0, v))
			el.OverrideStyle = true
		}
	case "el-radius":
		if v, err := strconv.Atoi(value); err == nil && v >= 0 {
			el.Radius = v
			el.OverrideStyle = true
		}
	case "el-size":
		if v, err := strconv.Atoi(value); err == nil && v >= 8 {
			el.Size = v
			el.OverrideStyle = true
		}
	case "el-anim-delay":
		if v, err := strconv.Atoi(value); err == nil && v >= 0 {
			el.AnimDelay = v
		}
	case "el-anim-duration":
		if v, err := strconv.Atoi(value); err == nil && v >= 100 {
			el.AnimDuration = v
		}
	case "el-anim-easing":
		el.AnimEasing = value
	case "el-anim-dir":
		el.AnimDirection = value
	case "el-anim-fill":
		el.AnimFill = value
	case "el-anim-comp":
		el.AnimComposition = value
	}
	return s.redraw(ctx)
}

func (s *Studio) onDrop(ctx context.Context, files []ownframe.Drop) error {
	for _, f := range files {
		lower := strings.ToLower(f.Name)
		if strings.HasSuffix(lower, ".png") || strings.HasSuffix(lower, ".jpg") || strings.HasSuffix(lower, ".jpeg") {
			uri, w, h, err := loadImageFile(f.Path)
			if err != nil {
				s.Status = "Image drop error: " + err.Error()
				return s.redraw(ctx)
			}
			s.pushUndo()
			s.Deck.LogoData = uri
			s.Deck.LogoName = f.Name
			sl := s.ActiveSlide()
			// Fit within 240x180 while preserving aspect ratio.
			dw, dh := w, h
			if dw > 240 {
				dh = dh * 240 / dw
				dw = 240
			}
			if dh > 180 {
				dw = dw * 180 / dh
				dh = 180
			}
			el := Element{
				ID: sl.NewElementID("img"), Name: f.Name, Kind: KindLogo,
				Image: uri, Fit: "contain", ObjPos: "center",
				X: (stageWidth - dw) / 2, Y: (stageHeight - dh) / 2, W: max(40, dw), H: max(40, dh),
				Opacity: 100, Radius: 12, OverridePos: true,
			}
			sl.Elements = append(sl.Elements, el)
			s.Selected = []int{len(sl.Elements) - 1}
			s.Status = fmt.Sprintf("Imported %s (%dx%d)", f.Name, w, h)
			return s.redraw(ctx)
		}
		if strings.HasSuffix(lower, ".json") {
			loaded, err := LoadDeckJSON(f.Path)
			if err != nil {
				s.Status = "Load deck failed: " + err.Error()
				return s.redraw(ctx)
			}
			s.pushUndo()
			s.Deck = loaded
			s.DeckPath = f.Path
			s.SlideIdx = 0
			s.Selected = nil
			s.Status = "Opened deck: " + f.Name
			return s.redraw(ctx)
		}
	}
	return nil
}

func (s *Studio) recordExport(kind, path string) {
	size := ""
	ts := time.Now().Format("15:04:05")
	if info, err := os.Stat(path); err == nil {
		if info.Size() >= 1024 {
			size = fmt.Sprintf("%.1f KB", float64(info.Size())/1024.0)
		} else {
			size = fmt.Sprintf("%d B", info.Size())
		}
		ts = info.ModTime().Format("15:04:05")
	}
	rec := ExportRecord{Kind: kind, Path: path, Size: size, Time: ts}
	s.Exports = append([]ExportRecord{rec}, s.Exports...)
	if len(s.Exports) > 10 {
		s.Exports = s.Exports[:10]
	}
}

func (s *Studio) scanExistingExports() {
	entries, err := os.ReadDir(s.ExportDir)
	if err != nil {
		return
	}
	for _, ent := range entries {
		if ent.IsDir() {
			continue
		}
		name := ent.Name()
		if !strings.HasPrefix(name, "own-slides") {
			continue
		}
		var kind string
		switch {
		case strings.HasSuffix(name, ".mp4"):
			kind = "MP4"
		case strings.HasSuffix(name, ".html"):
			kind = "HTML"
		case strings.HasSuffix(name, ".json"):
			kind = "JSON"
		default:
			continue
		}
		if abs, err := filepath.Abs(filepath.Join(s.ExportDir, name)); err == nil {
			s.recordExport(kind, abs)
		}
	}
}

// Helper methods for studio.html template binding via ownframegen.
func fitZoom(w, h int) int {
	// Reserve the two rails, toolbar, canvas controls, notes, timeline and canvas padding.
	return max(35, min(150, (w-196-274-48)*fullScale/stageWidth, (h-52-44-72-46-48)*fullScale/stageHeight))
}

func (s *Studio) StageW() int      { return stageWidth * s.Zoom / fullScale }
func (s *Studio) StageH() int      { return stageHeight * s.Zoom / fullScale }
func (s *Studio) SlideCount() int  { return len(s.Deck.Slides) }
func (s *Studio) SlideNumber() int { return s.SlideIdx + 1 }
func (s *Studio) TotalAnimMs() int { return SlideTotalDurationMs(*s.ActiveSlide()) }
func (s *Studio) DisplayScrubMs() int {
	if s.ScrubMs < 0 {
		return s.TotalAnimMs()
	}
	return s.ScrubMs
}
func (s *Studio) Escape(v string) string {
	return html.EscapeString(v)
}
func (s *Studio) TabActive(tab string) string {
	if s.InspectorTab == tab {
		return "tab active"
	}
	return "tab"
}
func (s *Studio) FFmpegBadge() string {
	if s.FFmpegReady {
		return "FFmpeg Ready"
	}
	return "Install FFmpeg (WSL2)"
}
