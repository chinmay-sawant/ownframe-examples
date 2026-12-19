//go:build !js

package main

import (
	"fmt"
	"html"
	"math"
	"slices"
	"strings"
)

const (
	stageWidth   = 960
	stageHeight  = 540
	fullScale    = 100
	maxHistory   = 60
	windowWidth  = 1280
	windowHeight = 820
	minWinWidth  = 1000
	minWinHeight = 780
	defaultFPS   = 24
	snapStep     = 10
)

// ElementKind identifies the visual type of a slide element.
type ElementKind string

const (
	KindText    ElementKind = "text"
	KindBox     ElementKind = "box"
	KindCircle  ElementKind = "circle"
	KindImage   ElementKind = "image"
	KindLogo    ElementKind = "logo"
	KindChart   ElementKind = "chart"
	KindDonut   ElementKind = "donut"
	KindTable   ElementKind = "table"
	KindBadge   ElementKind = "badge"
	KindDivider ElementKind = "divider"
)

// ChartBar is a single datum for a CSS bar chart element.
type ChartBar struct {
	Label string `json:"label"`
	Value int    `json:"value"` // 0..100 percentage or normalized magnitude
	Color string `json:"color"`
}

// Element represents a single editable object on a slide.
// Geometry fields (X, Y, W, H, Angle, Opacity, Radius, Size, Spacing, Origin)
// mirror OwnDesign's layer model so coordinates behave identically across tools.
type Element struct {
	ID      string      `json:"id"`
	Name    string      `json:"name"`
	Kind    ElementKind `json:"kind"`
	Text    string      `json:"text,omitempty"`
	Color   string      `json:"color"`
	Ink     string      `json:"ink"`
	Family  string      `json:"family"`
	Weight  string      `json:"weight"`
	Origin  string      `json:"origin"`
	Extra   string      `json:"extra,omitempty"`
	Image   string      `json:"image,omitempty"`   // data:image/png;base64,...
	Fit     string      `json:"fit,omitempty"`     // cover, contain, fill
	ObjPos  string      `json:"obj_pos,omitempty"` // center, left top, etc.
	X       int         `json:"x"`
	Y       int         `json:"y"`
	W       int         `json:"w"`
	H       int         `json:"h"`
	Angle   int         `json:"angle"`
	Opacity int         `json:"opacity"` // 0..100
	Radius  int         `json:"radius"`
	Size    int         `json:"size"`
	Spacing int         `json:"spacing"`
	Locked  bool        `json:"locked,omitempty"`
	Hidden  bool        `json:"hidden,omitempty"`

	// Override tracks local user edits so applying a master layout preserves them.
	OverrideStyle bool `json:"override_style,omitempty"`
	OverridePos   bool `json:"override_pos,omitempty"`
	OverrideText  bool `json:"override_text,omitempty"`
	FromMaster    bool `json:"from_master,omitempty"`

	// Chart and table payloads.
	ChartBars []ChartBar `json:"chart_bars,omitempty"`
	TableRows [][]string `json:"table_rows,omitempty"`

	// Animation timeline properties.
	AnimPreset      string `json:"anim_preset,omitempty"`
	AnimDelay       int    `json:"anim_delay,omitempty"`       // ms
	AnimDuration    int    `json:"anim_duration,omitempty"`    // ms
	AnimEasing      string `json:"anim_easing,omitempty"`      // ease-out, steps(4, end), linear, ...
	AnimDirection   string `json:"anim_direction,omitempty"`   // normal, reverse, alternate, alternate-reverse
	AnimFill        string `json:"anim_fill,omitempty"`        // both, forwards, backwards, none
	AnimComposition string `json:"anim_composition,omitempty"` // replace, add, accumulate
	AnimRepeat      int    `json:"anim_repeat,omitempty"`      // 1 = once, 0 = infinite
}

// StyleAtScale builds inline CSS matching OwnDesign's geometry conventions,
// scaled by zoom percentage z (100 = 1:1 stage pixels).
func (e Element) StyleAtScale(z int) string {
	px := func(v int) float64 { return float64(v*z) / fullScale }
	op := float64(e.Opacity) / fullScale
	if op < 0 {
		op = 0
	} else if op > 1 {
		op = 1
	}
	origin := e.Origin
	if origin == "" {
		origin = "center"
	}
	family := e.Family
	if family == "" {
		family = "sans-serif"
	}
	weight := e.Weight
	if weight == "" {
		weight = "400"
	}
	bg := e.Color
	if bg == "" {
		bg = "transparent"
	}
	ink := e.Ink
	if ink == "" {
		ink = "#f8fafc"
	}
	var b strings.Builder
	fmt.Fprintf(&b,
		"position:absolute;box-sizing:border-box;left:%gpx;top:%gpx;width:%gpx;height:%gpx;border-radius:%gpx;transform:rotate(%ddeg);transform-origin:%s;opacity:%.2f;background:%s;color:%s;font-size:%gpx;font-family:%s;font-weight:%s;letter-spacing:%gpx;line-height:1.18;white-space:pre-wrap;",
		px(e.X), px(e.Y), px(e.W), px(e.H), px(e.Radius),
		e.Angle, origin, op, bg, ink,
		px(e.Size), family, weight, px(e.Spacing),
	)
	if e.Extra != "" {
		extra := strings.TrimSpace(e.Extra)
		b.WriteString(extra)
		if !strings.HasSuffix(extra, ";") {
			b.WriteByte(';')
		}
	}
	if e.Hidden {
		b.WriteString("display:none;")
	}
	return b.String()
}

// CSS returns the 1:1 CSS style string for this element.
func (e Element) CSS() string { return e.StyleAtScale(fullScale) }

// SafeText returns HTML-escaped element text.
func (e Element) SafeText() string { return html.EscapeString(e.Text) }

// MasterLayout defines reusable styling applied to slides while keeping local overrides.
type MasterLayout struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Background string `json:"background"`
	Accent     string `json:"accent"`
	Accent2    string `json:"accent2"`
	Ink        string `json:"ink"`
	Muted      string `json:"muted"`
	CardBg     string `json:"card_bg"`
	CardBorder string `json:"card_border"`
	FooterText string `json:"footer_text"`
	FontFamily string `json:"font_family"`
}

// Slide is a single presentation slide with a stable ID and private speaker notes.
type Slide struct {
	ID         string    `json:"id"`
	Title      string    `json:"title"`
	MasterID   string    `json:"master_id"`
	Notes      string    `json:"notes"` // PRIVATE — never exported to standalone HTML
	Background string    `json:"background"`
	Transition string    `json:"transition"` // flip, slide3d, fade, zoom, motion
	DurationMs int       `json:"duration_ms"`
	Elements   []Element `json:"elements"`

	// OverrideBg preserves a custom slide background when applying master changes.
	OverrideBg bool `json:"override_bg,omitempty"`
}

// Deck is the complete OwnSlides presentation document.
type Deck struct {
	Title    string         `json:"title"`
	ThemeID  string         `json:"theme_id"`
	Width    int            `json:"width"`
	Height   int            `json:"height"`
	LogoData string         `json:"logo_data,omitempty"` // optional shared PNG data URI
	LogoName string         `json:"logo_name,omitempty"`
	Masters  []MasterLayout `json:"masters"`
	Slides   []Slide        `json:"slides"`
	NextID   int            `json:"next_id"`
}

// FindMaster returns the master layout by ID, falling back to the first master.
func (d *Deck) FindMaster(id string) MasterLayout {
	for _, m := range d.Masters {
		if m.ID == id {
			return m
		}
	}
	if len(d.Masters) > 0 {
		return d.Masters[0]
	}
	return defaultMasters()[0]
}

// NewSlideID returns a globally unique, stable slide identifier within the deck.
func (d *Deck) NewSlideID() string {
	d.NextID++
	return fmt.Sprintf("slide-%03d", d.NextID)
}

// NewElementID returns a unique element identifier inside a slide.
func (s *Slide) NewElementID(prefix string) string {
	n := len(s.Elements) + 1
	for {
		id := fmt.Sprintf("%s-%d", prefix, n)
		taken := false
		for _, el := range s.Elements {
			if el.ID == id {
				taken = true
				break
			}
		}
		if !taken {
			return id
		}
		n++
	}
}

// Clone deep-copies a Slide.
func (s Slide) Clone() Slide {
	cp := s
	cp.Elements = make([]Element, len(s.Elements))
	for i, el := range s.Elements {
		elCp := el
		if el.ChartBars != nil {
			elCp.ChartBars = slices.Clone(el.ChartBars)
		}
		if el.TableRows != nil {
			elCp.TableRows = make([][]string, len(el.TableRows))
			for r, row := range el.TableRows {
				elCp.TableRows[r] = slices.Clone(row)
			}
		}
		cp.Elements[i] = elCp
	}
	return cp
}

// Clone deep-copies a Deck.
func (d Deck) Clone() Deck {
	cp := d
	cp.Masters = slices.Clone(d.Masters)
	cp.Slides = make([]Slide, len(d.Slides))
	for i, s := range d.Slides {
		cp.Slides[i] = s.Clone()
	}
	return cp
}

// DuplicateSlide duplicates the slide at index with a fresh stable ID and inserts it right after.
func (d *Deck) DuplicateSlide(index int) int {
	if index < 0 || index >= len(d.Slides) {
		return -1
	}
	cp := d.Slides[index].Clone()
	cp.ID = d.NewSlideID()
	cp.Title = cp.Title + " (Copy)"
	d.Slides = slices.Insert(d.Slides, index+1, cp)
	return index + 1
}

// DeleteSlide removes the slide at index (always keeping at least 1 slide).
func (d *Deck) DeleteSlide(index int) int {
	if len(d.Slides) <= 1 || index < 0 || index >= len(d.Slides) {
		return index
	}
	d.Slides = slices.Delete(d.Slides, index, index+1)
	if index >= len(d.Slides) {
		return len(d.Slides) - 1
	}
	return index
}

// MoveSlide swaps/moves a slide from index `from` to `to`.
func (d *Deck) MoveSlide(from, to int) int {
	if from < 0 || from >= len(d.Slides) || to < 0 || to >= len(d.Slides) || from == to {
		return from
	}
	s := d.Slides[from]
	d.Slides = slices.Delete(d.Slides, from, from+1)
	d.Slides = slices.Insert(d.Slides, to, s)
	return to
}

// ApplyMasterToSlide updates a slide's master layout while preserving local overrides
// (custom slide backgrounds, overridden element positions, styles, or text).
func (d *Deck) ApplyMasterToSlide(slideIdx int, masterID string) {
	if slideIdx < 0 || slideIdx >= len(d.Slides) {
		return
	}
	m := d.FindMaster(masterID)
	s := &d.Slides[slideIdx]
	s.MasterID = m.ID
	if !s.OverrideBg {
		s.Background = m.Background
	}
	for i := range s.Elements {
		el := &s.Elements[i]
		if !el.FromMaster {
			continue
		}
		if !el.OverrideStyle {
			switch el.Kind {
			case KindBadge:
				el.Color = m.Accent
			case KindDivider:
				el.Color = m.Accent
			case KindText:
				if el.ID == "footer" || el.Name == "Footer" {
					el.Ink = m.Muted
				} else {
					el.Ink = m.Ink
				}
				if m.FontFamily != "" {
					el.Family = m.FontFamily
				}
			}
		}
		if !el.OverrideText && (el.ID == "footer" || el.Name == "Footer") && m.FooterText != "" {
			el.Text = m.FooterText
		}
	}
}

// ApplyMasterToAll applies master layout changes to all slides using that master
// without overwriting local overrides.
func (d *Deck) ApplyMasterToAll(m MasterLayout) {
	updated := false
	for i := range d.Masters {
		if d.Masters[i].ID == m.ID {
			d.Masters[i] = m
			updated = true
			break
		}
	}
	if !updated {
		d.Masters = append(d.Masters, m)
	}
	for i := range d.Slides {
		if d.Slides[i].MasterID == m.ID {
			d.ApplyMasterToSlide(i, m.ID)
		}
	}
}

// Snap rounds a coordinate to the nearest snapStep when enabled.
func Snap(v int, enabled bool) int {
	if !enabled {
		return v
	}
	return int(math.Round(float64(v)/float64(snapStep))) * snapStep
}

// ScreenToStage converts pointer coordinates relative to the stage box into
// unscaled stage coordinates (0..stageWidth, 0..stageHeight) for any zoom level.
func ScreenToStage(px, py, stageX, stageY float64, zoom int) (int, int) {
	if zoom <= 0 {
		zoom = fullScale
	}
	scale := float64(zoom) / fullScale
	sx := int(math.Round((px - stageX) / scale))
	sy := int(math.Round((py - stageY) / scale))
	return sx, sy
}

// StageToScreen converts stage coordinates into screen coordinates at the given zoom.
func StageToScreen(sx, sy int, stageX, stageY float64, zoom int) (float64, float64) {
	scale := float64(zoom) / fullScale
	return stageX + float64(sx)*scale, stageY + float64(sy)*scale
}

// MoveElements shifts multiple selected elements by (dx, dy) and marks them overridden.
func (s *Slide) MoveElements(indices []int, dx, dy int) {
	for _, idx := range indices {
		if idx < 0 || idx >= len(s.Elements) {
			continue
		}
		el := &s.Elements[idx]
		if el.Locked {
			continue
		}
		el.X += dx
		el.Y += dy
		el.OverridePos = true
	}
}

// AlignElement aligns an element relative to the fixed 16:9 stage.
func AlignElement(el *Element, mode string) {
	if el == nil || el.Locked {
		return
	}
	switch mode {
	case "left":
		el.X = 48
	case "center":
		el.X = (stageWidth - el.W) / 2
	case "right":
		el.X = stageWidth - el.W - 48
	case "top":
		el.Y = 48
	case "middle":
		el.Y = (stageHeight - el.H) / 2
	case "bottom":
		el.Y = stageHeight - el.H - 48
	}
	el.OverridePos = true
}
