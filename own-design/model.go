//go:build !js

package main

import (
	"fmt"
	"slices"
	"strings"

	"github.com/chinmay-sawant/ownframe"
)

type layer struct {
	Depth                                                               int
	Group                                                               bool
	Name, Text, Color, Ink, Family, Weight, Origin, Extra, Image, Asset string
	X, Y, W, H, Angle, Opacity, Radius, Size, Spacing                   int
	Mock, Locked, Hidden, Alt                                           bool
	Anim, Ease                                                          string
	Speed, Delay, Repeat                                                int
}

const (
	fullScale       = 100
	maxHistory      = 60
	visibleTabs     = 3
	handleRadius    = 7
	defaultFontSize = 18
	defaultWidth    = 120
	defaultHeight   = 72
)

func shape(name string, x, y, w, h int, fill string) layer {
	return layer{Name: name, X: x, Y: y, W: w, H: h, Color: fill, Ink: "#191b36", Family: "sans-serif", Weight: "bold", Origin: "center", Size: defaultFontSize, Opacity: fullScale}
}

//nolint:mnd // These coordinates and type sizes define the starter artwork.
func poster() []layer {
	sun := shape("Sun", 70, 90, 260, 260, "#ff5736")
	sun.Radius = 130
	sun.Anim, sun.Speed = "breathe", 4200
	// The orbit line is the Moon's real path: an ellipse whose centre line
	// passes through the Moon's centre. It is drawn in two halves, the back
	// half below the Sun and the front half above it.
	const ring = 6
	orbit := shape("Orbit", 200-orbitA-ring/2, 220-orbitB-ring/2, 2*orbitA+ring, 2*orbitB+ring, "transparent")
	orbit.Extra = "border:6px solid #191b36;border-radius:50%;clip-path:inset(50% 0 0 0);"
	orbit.Locked = true // a box over the Sun would grab drags; unlock either half in Layers to edit
	orbitBack := orbit
	orbitBack.Name = "OrbitBack"
	orbitBack.Extra = "border:6px solid #191b36;border-radius:50%;clip-path:inset(0 0 50% 0);"
	// Two moons share one elliptical lap round the Sun. The front moon sits
	// above the Sun and shows on the lower half of the lap; the back moon sits
	// below it and shows on the upper half, so the moon goes behind the orange.
	moon := shape("Moon", 334, 189, 62, 62, "#ffe374")
	moon.Radius = 31
	moon.Extra = "box-shadow:4px 6px 0 #191b36;"
	moon.Anim, moon.Speed, moon.Ease = "orbitfront", 12000, "linear"
	moonBack := moon
	moonBack.Name = "MoonBack"
	moonBack.Anim = "orbitback"
	moonBack.Locked = true // a helper that mirrors the front moon; unlock it in Layers to edit
	title := shape("Title", 24, 333, 352, 106, "transparent")
	title.Text = "ORBIT"
	title.Size = 98
	title.Spacing = -5
	title.Anim, title.Speed, title.Repeat = "fadeup", 1100, 1
	top := shape("Heading", 26, 24, 348, 20, "transparent")
	top.Text = "01 / SOUND FESTIVAL"
	top.Size = 11
	top.Spacing = 2
	top.Anim, top.Speed, top.Delay, top.Repeat = "slide", 900, 200, 1
	date := shape("Date", 26, 447, 348, 36, "transparent")
	date.Text = "18 JUL 2026    /    PUNE"
	date.Anim, date.Speed, date.Delay, date.Repeat = "fadeup", 900, 500, 1
	date.Size = 11
	date.Spacing = 2
	date.Extra = "border-top:2px solid #191b36;padding-top:12px;"
	// The title is split so each letter rises and falls in turn, after the
	// whole word has faded up.
	letters := splitLetters(title, map[string]bool{"Title": true}, 1100)
	out := []layer{orbitBack, moonBack, sun, orbit, moon}
	out = append(out, letters...)
	return append(out, top, date)
}
func (l layer) CSS() string { return l.style(fullScale) }
func (l layer) style(z int) string {
	px := func(v int) float64 { return float64(v*z) / fullScale }
	css := fmt.Sprintf("position:absolute;box-sizing:border-box;left:%gpx;top:%gpx;width:%gpx;height:%gpx;border-radius:%gpx;transform:rotate(%ddeg);transform-origin:%s;opacity:%.2f;background:%s;color:%s;font-size:%gpx;font-family:%s;font-weight:%s;letter-spacing:%gpx;line-height:1.08;white-space:pre-wrap;", px(l.X), px(l.Y), px(l.W), px(l.H), px(l.Radius), l.Angle, l.Origin, float64(l.Opacity)/fullScale, l.Color, l.Ink, px(l.Size), l.Family, l.Weight, px(l.Spacing)) + l.Extra
	if l.Hidden {
		css += "display:none;"
	}
	return css
}

type sheet struct {
	Parent                              int // One-based parent sheet index. Zero is the document root.
	Title, Paper                        string
	Layers                              []layer
	Width, Height, Selected, PanX, PanY int
	Grid                                bool // Ruled-paper lines, editor only. New sheets start with it on.
}
type snapshot struct {
	Sheets []sheet
	Index  int
}
type studio struct {
	*projectSession
	page *ownframe.Page
	drag gesture
	workspace
}
type projectSession struct {
	project
	Drawer      bool
	SheetOffset int
	sheet
	Sheets                           []sheet
	Index, Zoom, Offset, TabOffset   int
	Path, Status                     string
	Source, Playing, Paused, Reduced bool
	Dirty, Snap, Aspect              bool
	past, future                     []snapshot
	fileState
}

func (s *studio) Active() layer {
	if len(s.Layers) == 0 {
		return layer{}
	}
	return s.Layers[s.Selected]
}
func (s *studio) FrameStyle() string {
	return fmt.Sprintf("position:relative;flex:none;width:%dpx;height:%dpx;", s.Width*s.Zoom/fullScale, s.Height*s.Zoom/fullScale)
}
func (s *studio) BoardStyle() string {
	style := fmt.Sprintf("width:%dpx;height:%dpx;left:%dpx;top:%dpx;background:%s;", s.Width*s.Zoom/fullScale, s.Height*s.Zoom/fullScale, s.PanX, s.PanY, s.Paper)
	if s.Spills() {
		style += "overflow:visible;"
	}
	return style
}

// Spills reports whether a visible top-level layer reaches past the artboard.
// The engine clips such a layer by shrinking its box while keeping the corner
// radius, which squeezes a circle into a pill. So the editor lets the layer
// draw whole and covers the overflow with Masks instead.
func (s *studio) Spills() bool {
	for _, l := range s.Layers {
		if l.Depth == 0 && !l.Hidden && (l.X < 0 || l.Y < 0 || l.X+l.W > s.Width || l.Y+l.H > s.Height) {
			return true
		}
	}
	return false
}

// Masks are four canvas-coloured slabs around the artboard, in the mat's
// coordinates, that stand in for the clip while a layer spills.
func (s *studio) Masks() []string {
	if !s.Spills() {
		return nil
	}
	const far = 4000
	bw, bh := s.Width*s.Zoom/fullScale, s.Height*s.Zoom/fullScale
	ink := "#e6e6ef"
	if s.Desktop {
		ink = "#383838"
	}
	slab := func(x, y, w, h int) string {
		return fmt.Sprintf("position:absolute;left:%dpx;top:%dpx;width:%dpx;height:%dpx;background:%s;", s.PanX+x, s.PanY+y, w, h, ink)
	}
	return []string{
		slab(-far, -far, bw+2*far, far),
		slab(-far, bh, bw+2*far, far),
		slab(-far, 0, far, bh),
		slab(bw, 0, far, bh),
	}
}

type item struct {
	layer
	Style, Class string
	Close        bool
}

func (s *studio) Objects() []item {
	out := make([]item, 0, len(s.Layers))
	for i, l := range s.Layers {
		c := "layer"
		if i == s.Selected {
			c += " active"
		}
		if l.Locked {
			c += " locked"
		}
		style := l.style(s.Zoom)
		if s.Playing && !s.Reduced && l.animationCSS() != "" {
			if s.Paused {
				style += l.poseCSS(s.At) // parked: a still frame, not an animation
			} else {
				style += l.animationAt(s.Seeked)
			}
		}
		out = append(out, item{layer: l, Style: style, Class: c})
		depth := l.Depth
		if l.Group {
			depth++
		}
		next := 0
		if i+1 < len(s.Layers) {
			next = s.Layers[i+1].Depth
		}
		for ; depth > next; depth-- {
			out = append(out, item{Close: true})
		}
	}
	return out
}

type choice struct{ ID, Label, Class string }

const visibleLayers = 8

func (s *studio) Choices() []choice {
	var list []choice
	for i := s.Offset; i < min(len(s.Layers), s.Offset+visibleLayers); i++ {
		l := s.Layers[i]
		c := "pick"
		if i == s.Selected {
			c += " on"
		}
		label := strings.Repeat("› ", l.Depth) + l.Name
		if l.Group {
			label += " /"
		}
		if l.Locked {
			label += " [lock]"
		}
		if l.Hidden {
			label += " [off]"
		}
		list = append(list, choice{"pick-" + l.Name, label, c})
	}
	return list
}
func (s *studio) Tabs() []choice {
	var list []choice
	for i := s.TabOffset; i < min(s.TabOffset+visibleTabs, len(s.Sheets)); i++ {
		c := "tab"
		if s.Index == i {
			c += " on"
		}
		list = append(list, choice{fmt.Sprintf("sheet-%d", i), s.Sheets[i].Title, c})
	}
	return list
}
func (s *studio) snapshot() snapshot {
	s.Sheets[s.Index] = s.sheet
	sheets := slices.Clone(s.Sheets)
	for i := range sheets {
		sheets[i].Layers = slices.Clone(sheets[i].Layers)
	}
	return snapshot{sheets, s.Index}
}
func (s *studio) record() {
	s.past = append(s.past, s.snapshot())
	if len(s.past) > maxHistory {
		s.past = slices.Clone(s.past[1:])
	}
	s.future = nil
	s.Dirty = true
	s.Status = "Unsaved changes"
}
func (s *studio) history(from, to *[]snapshot) {
	if len(*from) == 0 {
		return
	}
	*to = append(*to, s.snapshot())
	n := len(*from) - 1
	state := (*from)[n]
	*from = (*from)[:n]
	s.Sheets = state.Sheets
	s.switchTo(state.Index)
	s.Dirty = true
	s.Status = "Unsaved changes"
}
func (s *studio) switchTo(i int) {
	s.Index = i
	s.sheet = s.Sheets[i]
	s.TabOffset = max(0, i-visibleTabs+1)
	s.Offset = 0
}
func (s *studio) refresh() {
	if s.Playing && !s.anyAnimated() {
		s.Playing, s.Paused = false, false
	}
	s.Sheets[s.Index] = s.sheet
	if s.Dirty && s.matchesSaved() {
		s.Dirty = false
		s.Status = ""
	}
	s.Offset = max(0, min(s.Offset, len(s.Layers)-visibleLayers))
	f := s.page.Form()
	l := s.Active()
	f.SetFormValue("content", l.Text)
	f.SetFormValue("css", s.Editor())
	if s.Source {
		f.SetFormValue("markup", s.Markup())
	}
	f.SetFormValue("paper", s.Paper)
	f.SetFormValue("dimensions", fmt.Sprintf("%d x %d", s.Width, s.Height))
	s.page.SetData(s)
}
func (s *studio) selectLayer(i int) {
	s.Selected = i
	if i < s.Offset || i >= s.Offset+visibleLayers {
		s.Offset = max(0, i-visibleLayers+1)
	}
}
func (s *studio) nextName(kind string) string {
	n := len(s.Layers) + 1
	for slices.ContainsFunc(s.Layers, func(l layer) bool { return l.Name == fmt.Sprintf("%s%d", kind, n) }) {
		n++
	}
	return fmt.Sprintf("%s%d", kind, n)
}
func (s *studio) insert(kind string, x, y int) {
	s.remember(kind)
	l := shape(s.nextName(kind), x, y, defaultWidth, defaultHeight, "#8972fa")
	switch kind {
	case "Circle":
		l.W = 90
		l.H = 90
		l.Radius = 45
		l.Color = "#ff5736"
	case "Text":
		l.W = 170
		l.H = 42
		l.Size = 26
		l.Text = "New text"
		l.Color = "transparent"
	case "Button":
		l.Mock = true
		l.W = 144
		l.H = 40
		l.Color = "#6046db"
		l.Ink = "white"
		l.Text = "Button"
		l.Radius = 8
		l.Size = 15
		l.Extra = "text-align:center;padding-top:10px;"
	}
	if s.insertComponent(kind, l) {
		return
	}
	s.Layers = append(s.Layers, l)
	s.selectLayer(len(s.Layers) - 1)
}
func (l layer) Starter() bool {
	return slices.ContainsFunc(poster(), func(p layer) bool { return p.Name == l.Name })
}
func (s *studio) Paged() bool        { return len(s.Layers) > visibleLayers }
func (s *studio) Dimensions() string { return fmt.Sprintf("%d x %d", s.Width, s.Height) }
func (s *studio) Handles() bool {
	return len(s.Layers) > 0 && !s.Active().Locked && !s.Active().Hidden && !s.blocked(s.Selected)
}
func (s *studio) handle(x, y int) string {
	return fmt.Sprintf("left:%dpx;top:%dpx;", x*s.Zoom/fullScale-handleRadius, y*s.Zoom/fullScale-handleRadius)
}
func (s *studio) ResizeStyle() string {
	l := s.Active()
	x, y := s.ancestorOffset(s.Selected)
	return s.handle(x+l.X+l.W, y+l.Y+l.H)
}
func (s *studio) RotateStyle() string {
	l := s.Active()
	x, y := s.ancestorOffset(s.Selected)
	return s.handle(x+l.X+l.W/2, y+l.Y)
}
func (s *studio) Editor() string {
	l := s.Active()
	if l.Image != "" {
		return fmt.Sprintf("width:%dpx; height:%dpx;\nborder-radius:%dpx;\n%s", l.W, l.H, l.Radius, strings.ReplaceAll(l.Extra, ";", ";\n"))
	}
	return fmt.Sprintf("width:%dpx; height:%dpx;\nborder-radius:%dpx;\nbackground:%s;\ncolor:%s; font-size:%dpx;\nfont-weight:%s;\nfont-family:%s;\nletter-spacing:%dpx;\ntransform-origin:%s;\n%s", l.W, l.H, l.Radius, l.Color, l.Ink, l.Size, l.Weight, l.Family, l.Spacing, l.Origin, l.Extra)
}
func (s *studio) Ghost() string {
	g := s.drag
	if !g.moved {
		return ""
	}
	if kind, ok := strings.CutPrefix(g.id, "add-"); ok {
		return kind
	}
	if swatch(g.id) != "" {
		return "Fill"
	}
	return ""
}
func (s *studio) GhostStyle() string {
	g := s.drag
	fill := swatch(g.id)
	if fill == "" {
		fill = "#6046db"
	}
	return fmt.Sprintf("left:%gpx;top:%gpx;background:%s;", g.x+g.dx, g.y+g.dy, fill)
}

// anyAnimated reports whether any layer has an effect. Preview only plays
// real effects; it never invents a placeholder animation.
func (s *studio) anyAnimated() bool {
	return slices.ContainsFunc(s.Layers, func(l layer) bool { return l.animationCSS() != "" })
}
