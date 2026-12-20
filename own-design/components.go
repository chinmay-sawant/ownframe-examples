//go:build !js

package main

import (
	"fmt"
	"slices"
	"strings"
)

// component is one entry in the searchable library panel. Kind is the name
// passed to insert, so a library row drags exactly like a toolbar tool.
type component struct{ Kind, Label, Glyph, Group, Keys string }

const (
	rowPitch    = 27  // library row height plus gap
	panelChrome = 112 // menu bar, option bar and status bar around the panels
	panelTop    = 104 // panel header, search box and hint
	panelPager  = 36
	minRows     = 5
	maxRows     = 30

	fallbackLibraryRows = 9  // rows shown when the window height is unknown
	recentBlockCount    = 2  // the Recent heading and its first row block
	recentBlockPx       = 26 // height the Recent block takes from the library
)

// libraryPage is how many components fit under the Recent block for the
// current window height, so a taller window shows more rows.
func (s *studio) libraryPage() int {
	_, h := s.page.Size()
	if h <= 0 {
		return fallbackLibraryRows
	}
	free := h - panelChrome - panelTop - panelPager
	if strings.TrimSpace(s.LibQuery) == "" {
		free -= recentBlockCount*recentBlockPx + max(len(s.recent), recentBlockCount)*rowPitch
	}
	return max(minRows, min(maxRows, free/rowPitch))
}

var catalog = []component{
	{"Box", "Box", "□", "Shapes", "rectangle square div container"},
	{"Circle", "Circle", "○", "Shapes", "ellipse round dot"},
	{"Triangle", "Triangle", "△", "Shapes", "polygon arrow"},
	{"Diamond", "Diamond", "◇", "Shapes", "rhombus polygon"},
	{"Star", "Star", "☆", "Shapes", "rating favorite polygon"},
	{"Divider", "Divider", "―", "Shapes", "line rule hr separator"},
	{"Ring", "Ring", "◎", "Shapes", "circle outline border donut"},
	{"Hexagon", "Hexagon", "⬡", "Shapes", "polygon badge"},
	{"Arrow", "Arrow", "➜", "Shapes", "pointer right direction"},
	{"Heading", "Heading", "H", "Text", "title h1 h2 headline"},
	{"Text", "Text", "T", "Text", "label span"},
	{"Paragraph", "Paragraph", "¶", "Text", "body copy p lorem"},
	{"Link", "Link", "↗", "Text", "anchor a href"},
	{"Quote", "Quote", "❝", "Text", "blockquote testimonial citation"},
	{"Code", "Code block", "⟨⟩", "Text", "monospace snippet pre developer"},
	{"Caption", "Caption", "ᴀ", "Text", "small helper muted label"},
	{"Badge", "Badge", "◖", "Text", "chip pill tag label new"},
	{"Button", "Button", "▭", "Forms", "cta action submit"},
	{"Input", "Text input", "▯", "Forms", "field textbox form placeholder"},
	{"Checkbox", "Checkbox", "☑", "Forms", "check tick form"},
	{"Toggle", "Toggle switch", "◐", "Forms", "switch on off form"},
	{"Progress", "Progress bar", "▰", "Forms", "meter loading bar"},
	{"Radio", "Radio button", "◉", "Forms", "option choice form"},
	{"Slider", "Slider", "⊸", "Forms", "range volume form track"},
	{"Select", "Dropdown", "▾", "Forms", "select menu form options"},
	{"Search", "Search bar", "⌕", "Forms", "find query input form"},
	{"Rating", "Star rating", "★", "Forms", "stars review score"},
	{"Card", "Card", "▣", "Layout", "panel tile container group"},
	{"Navbar", "Navigation bar", "☰", "Layout", "header menu nav top"},
	{"Alert", "Alert", "⚠", "Layout", "banner notice warning message"},
	{"Avatar", "Avatar", "◍", "Layout", "profile user picture initials"},
	{"Tabs", "Tabs", "⊟", "Layout", "tabbed segmented control navigation"},
	{"Hero", "Hero banner", "▀", "Layout", "header banner landing cover"},
	{"Stat", "Stat card", "№", "Layout", "metric number kpi dashboard"},
	{"Toast", "Toast", "✓", "Layout", "snackbar notification message"},
	{"Tooltip", "Tooltip", "◌", "Layout", "hint popover label"},
	{"Footer", "Footer", "▁", "Layout", "bottom links copyright"},
	{"Breadcrumb", "Breadcrumb", "›", "Layout", "path trail navigation"},
	{"Image", "Image placeholder", "▨", "Layout", "photo picture img"},
}

// filtered returns the catalog rows matching the search box, one page at a time.
func (s *studio) filtered() []component {
	q := strings.ToLower(strings.TrimSpace(s.LibQuery))
	var out []component
	for _, c := range catalog {
		if q == "" || strings.Contains(strings.ToLower(c.Label+" "+c.Group+" "+c.Kind+" "+c.Keys), q) {
			out = append(out, c)
		}
	}
	return out
}

type libRow struct{ ID, Label, Class string }

func (s *studio) LibraryRows() []libRow {
	all := s.filtered()
	s.LibPage = max(0, min(s.LibPage, (max(len(all), 1)-1)/s.libraryPage()))
	var rows []libRow
	size := s.libraryPage()
	for i := s.LibPage * size; i < min(len(all), (s.LibPage+1)*size); i++ {
		c := all[i]
		rows = append(rows, libRow{"lib-" + c.Kind, c.Glyph + "   " + c.Label + "   ·   " + c.Group, "pick comp"})
	}
	return rows
}
func (s *studio) LibraryPaged() bool { return len(s.filtered()) > s.libraryPage() }
func (s *studio) LibraryEmpty() bool { return len(s.filtered()) == 0 }
func (s *studio) LibraryInfo() string {
	n := len(s.filtered())
	pages := (max(n, 1)-1)/s.libraryPage() + 1
	return fmt.Sprintf("%d of %d  ·  page %d/%d", n, len(catalog), s.LibPage+1, pages)
}

// addKind reads a toolbar or library id. Both drag onto the artboard.
func addKind(id string) (string, bool) {
	if k, ok := strings.CutPrefix(id, "add-"); ok {
		return k, true
	}
	k, ok := strings.CutPrefix(id, "lib-")
	if !ok {
		k, ok = strings.CutPrefix(id, "rec-")
	}
	for _, c := range catalog {
		if ok && c.Kind == k {
			return k, true
		}
	}
	return "", false
}

// part appends one child layer inside the group created last.
func (s *studio) part(name string, x, y, w, h int, fill string) *layer {
	l := shape(s.nextName(name), x, y, w, h, fill)
	l.Depth = 1
	s.Layers = append(s.Layers, l)
	return &s.Layers[len(s.Layers)-1]
}

//nolint:mnd // These part coordinates define the starter component templates.
func (s *studio) insertComponent(kind string, l layer) bool {
	centered := "text-align:center;"
	switch kind {
	case "Triangle":
		l.W, l.H, l.Color = 100, 90, "#ffe374"
		l.Extra = "clip-path:polygon(50% 0%, 100% 100%, 0% 100%);"
	case "Diamond":
		l.W, l.H, l.Color = 90, 90, "#8972fa"
		l.Extra = "clip-path:polygon(50% 0%, 100% 50%, 50% 100%, 0% 50%);"
	case "Star":
		l.W, l.H, l.Color = 96, 92, "#ffe374"
		l.Extra = "clip-path:polygon(50% 0%, 61% 35%, 98% 35%, 68% 57%, 79% 91%, 50% 70%, 21% 91%, 32% 57%, 2% 35%, 39% 35%);"
	case "Divider":
		l.W, l.H, l.Color = 240, 2, "#191b36"
	case "Heading":
		l.W, l.H, l.Size, l.Color, l.Text = 300, 48, 36, "transparent", "Heading"
	case "Paragraph":
		l.W, l.H, l.Size, l.Color, l.Weight = 260, 80, 14, "transparent", "normal"
		l.Ink, l.Text = "#4a4d6a", "A short paragraph of body copy. Double-click to edit the text."
	case "Link":
		l.W, l.H, l.Size, l.Color, l.Weight, l.Ink = 120, 24, 15, "transparent", "normal", "#2d6cdf"
		l.Text, l.Extra = "Link text", "text-decoration:underline;"
	case "Badge":
		l.W, l.H, l.Radius, l.Size, l.Color, l.Ink = 64, 24, 12, 11, "#e7e2fc", "#5137bc"
		l.Text, l.Extra = "NEW", centered+"padding-top:6px;"
	case "Input":
		l.W, l.H, l.Radius, l.Size, l.Color, l.Ink, l.Weight = 220, 36, 6, 14, "#ffffff", "#8a8da8", "normal"
		l.Text, l.Extra = "  Placeholder", "border:1px solid #c9cbe0;padding-top:10px;"
	case "Checkbox":
		l.W, l.H, l.Radius, l.Color, l.Group, l.Extra = 40, 40, 10, "#ffffff", true, backing
		s.Layers = append(s.Layers, l)
		b := s.part("Box", 9, 9, 22, 22, "#ffffff")
		b.Radius, b.Size, b.Ink, b.Text, b.Extra = 5, 15, "#6046db", "✓", centered+"border:2px solid #6046db;"
		s.selectLayer(len(s.Layers) - 2)
		return true
	case "Navbar":
		l.W, l.H, l.Radius, l.Size, l.Color, l.Ink, l.Weight = 360, 48, 0, 13, "#191b36", "#ffffff", "normal"
		l.Text, l.Extra = "  OwnDesign        Home      About      Contact", "padding-top:17px;"
	case "Alert":
		l.W, l.H, l.Radius, l.Size, l.Color, l.Ink, l.Weight = 300, 52, 8, 13, "#fff4d6", "#7a5600", "normal"
		l.Text, l.Extra = "  ⚠  Heads up: check this before you publish.", "border:1px solid #f0d58a;padding-top:19px;"
	case "Avatar":
		l.W, l.H, l.Radius, l.Size, l.Color, l.Ink = 56, 56, 28, 20, "#8972fa", "#ffffff"
		l.Text, l.Extra = "AB", centered+"padding-top:17px;"
	case "Image":
		l.W, l.H, l.Radius, l.Size, l.Color, l.Ink = 160, 110, 6, 12, "#dcdcec", "#8a8da8"
		l.Text, l.Extra = "IMAGE", centered+"padding-top:46px;"
	case "Ring":
		l.W, l.H, l.Radius, l.Color = 90, 90, 45, "transparent"
		l.Extra = "border:8px solid #6046db;"
	case "Hexagon":
		l.W, l.H, l.Color = 100, 90, "#ff5736"
		l.Extra = "clip-path:polygon(25% 5%, 75% 5%, 100% 50%, 75% 95%, 25% 95%, 0% 50%);"
	case "Arrow":
		l.W, l.H, l.Color = 110, 60, "#191b36"
		l.Extra = "clip-path:polygon(0% 35%, 60% 35%, 60% 10%, 100% 50%, 60% 90%, 60% 65%, 0% 65%);"
	case "Quote":
		l.W, l.H, l.Size, l.Color, l.Weight, l.Ink = 300, 80, 20, "transparent", "normal", "#4a4d6a"
		l.Text = "“A short pull quote goes right here.”"
	case "Code":
		l.W, l.H, l.Radius, l.Size, l.Color, l.Ink, l.Weight, l.Family = 260, 60, 6, 13, "#161616", "#9ad1ff", "normal", "monospace"
		l.Text, l.Extra = "  const answer = 42;", "padding-top:22px;"
	case "Caption":
		l.W, l.H, l.Size, l.Color, l.Weight, l.Ink, l.Text = 200, 18, 11, "transparent", "normal", "#8a8da8", "Caption text"
	case "Select":
		l.W, l.H, l.Radius, l.Size, l.Color, l.Ink, l.Weight = 200, 36, 6, 13, "#ffffff", "#4a4d6a", "normal"
		l.Text, l.Extra = "  Choose an option                   ▾", "border:1px solid #c9cbe0;padding-top:11px;"
	case "Search":
		l.W, l.H, l.Radius, l.Size, l.Color, l.Ink, l.Weight = 240, 36, 18, 13, "#f0f0f6", "#8a8da8", "normal"
		l.Text, l.Extra = "   ⌕  Search…", "padding-top:11px;"
	case "Rating":
		l.W, l.H, l.Radius, l.Color, l.Group, l.Extra = 160, 38, 10, "#ffffff", true, backing
		s.Layers = append(s.Layers, l)
		r := s.part("Stars", 10, 5, 140, 26, "transparent")
		r.Size, r.Ink, r.Weight, r.Spacing, r.Text = 22, "#f5a623", "normal", 2, "★★★★☆"
		s.selectLayer(len(s.Layers) - 2)
		return true
	case "Hero":
		l.W, l.H, l.Radius, l.Size, l.Color, l.Ink = 360, 150, 12, 26, "#191b36", "#ffffff"
		l.Text, l.Extra = "  Make something\n  worth sharing", "padding-top:40px;"
	case "Toast":
		l.W, l.H, l.Radius, l.Size, l.Color, l.Ink, l.Weight = 260, 44, 8, 13, "#191b36", "#ffffff", "normal"
		l.Text, l.Extra = "  ✓  Changes saved", "padding-top:15px;"
	case "Tooltip":
		l.W, l.H, l.Radius, l.Size, l.Color, l.Ink, l.Weight = 120, 32, 6, 12, "#191b36", "#ffffff", "normal"
		l.Text, l.Extra = "Tooltip", centered+"padding-top:10px;"
	case "Footer":
		l.W, l.H, l.Radius, l.Size, l.Color, l.Ink, l.Weight = 360, 44, 0, 12, "#ececf4", "#6a6d8a", "normal"
		l.Text, l.Extra = "  © 2026 OwnDesign  ·  Privacy  ·  Terms", "padding-top:16px;"
	case "Breadcrumb":
		l.W, l.H, l.Size, l.Color, l.Ink, l.Weight = 260, 20, 13, "transparent", "#6a6d8a", "normal"
		l.Text = "Home  ›  Projects  ›  Poster"
	case "Radio":
		l.W, l.H, l.Radius, l.Color, l.Group, l.Extra = 40, 40, 10, "#ffffff", true, backing
		s.Layers = append(s.Layers, l)
		ring := s.part("Ring", 9, 9, 22, 22, "#ffffff")
		ring.Radius, ring.Extra = 11, "border:2px solid #6046db;"
		s.part("Dot", 13, 13, 14, 14, "#6046db").Radius = 7
		s.selectLayer(len(s.Layers) - 3)
		return true
	case "Slider":
		l.W, l.H, l.Radius, l.Color, l.Group, l.Extra = 244, 34, 10, "#ffffff", true, backing
		s.Layers = append(s.Layers, l)
		s.part("Track", 12, 14, 220, 6, "#e4e4ee").Radius = 3
		s.part("Fill", 12, 14, 110, 6, "#6046db").Radius = 3
		k := s.part("Knob", 103, 8, 18, 18, "#ffffff")
		k.Radius, k.Extra = 9, "border:2px solid #6046db;"
		s.selectLayer(len(s.Layers) - 4)
		return true
	case "Tabs":
		l.W, l.H, l.Radius, l.Color, l.Group = 270, 36, 6, "#ececf4", true
		s.Layers = append(s.Layers, l)
		for i, label := range []string{"Overview", "Details", "Reviews"} {
			t := s.part("Tab", 3+i*89, 3, 86, 30, "transparent")
			t.Text, t.Size, t.Weight, t.Radius, t.Ink = label, 12, "normal", 5, "#6a6d8a"
			t.Extra = centered + "padding-top:8px;"
			if i == 0 {
				t.Color, t.Ink = "#ffffff", "#191b36"
			}
		}
		s.selectLayer(len(s.Layers) - 4)
		return true
	case "Stat":
		l.W, l.H, l.Radius, l.Color, l.Group = 150, 90, 10, "#ffffff", true
		l.Extra = "box-shadow:0 6px 18px #00000030;"
		s.Layers = append(s.Layers, l)
		v := s.part("StatValue", 16, 12, 120, 40, "transparent")
		v.Text, v.Size = "2,480", 32
		d := s.part("StatLabel", 16, 58, 120, 18, "transparent")
		d.Text, d.Size, d.Weight, d.Ink = "Total views", 12, "normal", "#8a8da8"
		s.selectLayer(len(s.Layers) - 3)
		return true
	case "Toggle":
		l.W, l.H, l.Radius, l.Color, l.Group, l.Extra = 72, 42, 10, "#ffffff", true, backing
		s.Layers = append(s.Layers, l)
		s.part("Track", 12, 8, 48, 26, "#6046db").Radius = 13
		s.part("Knob", 37, 11, 20, 20, "#ffffff").Radius = 10
		s.selectLayer(len(s.Layers) - 3)
		return true
	case "Progress":
		l.W, l.H, l.Radius, l.Color, l.Group, l.Extra = 224, 34, 10, "#ffffff", true, backing
		s.Layers = append(s.Layers, l)
		s.part("Track", 12, 12, 200, 10, "#e4e4ee").Radius = 5
		s.part("Fill", 12, 12, 120, 10, "#6046db").Radius = 5
		s.selectLayer(len(s.Layers) - 3)
		return true
	case "Card":
		l.W, l.H, l.Radius, l.Color, l.Group = 240, 160, 12, "#ffffff", true
		l.Extra = "box-shadow:0 6px 18px #00000030;"
		s.Layers = append(s.Layers, l)
		t := s.part("CardTitle", 16, 16, 208, 28, "transparent")
		t.Text, t.Size = "Card title", 20
		b := s.part("CardBody", 16, 52, 208, 48, "transparent")
		b.Text, b.Size, b.Weight, b.Ink = "Supporting text for this card.", 13, "normal", "#4a4d6a"
		a := s.part("CardAction", 16, 112, 96, 32, "#6046db")
		a.Text, a.Size, a.Ink, a.Radius, a.Mock, a.Extra = "Action", 13, "white", 6, true, centered+"padding-top:8px;"
		s.selectLayer(len(s.Layers) - 4)
		return true
	default:
		return false
	}
	s.Layers = append(s.Layers, l)
	s.selectLayer(len(s.Layers) - 1)
	return true
}

// backing is the solid white tile behind a form control, so it reads the same on
// any canvas colour instead of showing the canvas through its gaps.
const backing = "border:1px solid #e2e3ee;"

const recentMax = 4

// remember keeps the most recently inserted catalog kinds, newest first.
func (s *studio) remember(kind string) {
	if !slices.ContainsFunc(catalog, func(c component) bool { return c.Kind == kind }) {
		return
	}
	s.recent = append([]string{kind}, slices.DeleteFunc(slices.Clone(s.recent), func(k string) bool { return k == kind })...)
	s.recent = s.recent[:min(len(s.recent), recentMax)]
}

// RecentRows lists recent items above the full list. A search hides them so
// results are not duplicated.
func (s *studio) RecentRows() []libRow {
	if strings.TrimSpace(s.LibQuery) != "" {
		return nil
	}
	var rows []libRow
	for _, k := range s.recent {
		for _, c := range catalog {
			if c.Kind == k {
				rows = append(rows, libRow{"rec-" + k, c.Glyph + "   " + c.Label, "pick comp recent"})
			}
		}
	}
	return rows
}
func (s *studio) NoRecents() bool { return len(s.recent) == 0 && strings.TrimSpace(s.LibQuery) == "" }
