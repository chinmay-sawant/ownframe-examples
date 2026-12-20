//go:build !js

package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/xml"
	"errors"
	"fmt"
	"html"
	"io"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/chinmay-sawant/ownframe"
)

func validSize(w, h int) bool { return w >= 40 && h >= 40 && w <= 4096 && h <= 4096 }
func safeValue(v string) bool {
	lower := strings.ToLower(v)
	return v != "" && !strings.ContainsAny(v, "{}<>\\@") && !strings.Contains(lower, "url") && !strings.Contains(lower, "/*")
}

func parseCSS(l *layer, css string) error {
	extra := strings.Builder{}
	for _, decl := range strings.Split(css, ";") {
		if strings.TrimSpace(decl) == "" {
			continue
		}
		name, v, ok := strings.Cut(decl, ":")
		name = strings.ToLower(strings.TrimSpace(name))
		v = strings.TrimSpace(v)
		if !ok || !safeValue(v) {
			return errors.New("check the CSS declaration")
		}
		if name == "border-radius" && strings.ContainsAny(v, "/%") {
			// Elliptical radii (50%, 160px / 70px) cannot be one integer, so they
			// ride along as free CSS and override the plain radius.
			fmt.Fprintf(&extra, "%s:%s;", name, v)
			continue
		}
		fields := map[string]*int{"left": &l.X, "top": &l.Y, "width": &l.W, "height": &l.H, "border-radius": &l.Radius, "font-size": &l.Size, "letter-spacing": &l.Spacing}
		if field := fields[name]; field != nil {
			n, err := strconv.Atoi(strings.TrimSuffix(v, "px"))
			if err != nil || n < -8192 || n > 8192 {
				return fmt.Errorf("use integer px for %s", name)
			}
			*field = n
			continue
		}
		switch name {
		case "transform":
			n, err := strconv.Atoi(strings.TrimSuffix(strings.TrimPrefix(v, "rotate("), "deg)"))
			if err != nil || n < -36000 || n > 36000 {
				return errors.New("use rotate(30deg)")
			}
			l.Angle = n
		case "opacity":
			n, err := strconv.ParseFloat(v, 64)
			if err != nil || math.IsNaN(n) || n < 0 || n > 1 {
				return errors.New("opacity must be 0 to 1")
			}
			l.Opacity = int(math.Round(n * fullScale))
		case "background", "background-color":
			l.Color = v
		case "color":
			l.Ink = v
		case "font-family":
			l.Family = v
		case "font-weight":
			l.Weight = v
		case "transform-origin":
			l.Origin = v
		case "display":
			l.Hidden = v == "none"
		case "position", "box-sizing", "line-height", "white-space", "animation":
		case "mask-image", "mask-size", "mask-position", "object-fit", "object-position", "box-shadow", "text-shadow", "border", "border-top", "padding-top", "text-align", "filter", "clip-path", "mix-blend-mode", "backdrop-filter", "text-decoration", "overflow":
			fmt.Fprintf(&extra, "%s:%s;", name, v)
		default:
			return fmt.Errorf("unsupported CSS: %.24s", name)
		}
	}
	if l.W < 1 || l.H < 1 || l.W > 4096 || l.H > 4096 || l.Size < 1 || l.Size > 512 || l.Radius < 0 {
		return errors.New("check size and radius")
	}
	l.Extra = extra.String()
	return nil
}

type fileState struct {
	digest      [32]byte
	saved       []sheet
	watch       *ownframe.Page
	watchedFile os.FileInfo
	next        time.Time
	conflict    bool
}

func (s *studio) markSaved() { s.saved = s.snapshot().Sheets }
func (s *studio) matchesSaved() bool {
	if len(s.saved) != len(s.Sheets) {
		return false
	}
	for i, a := range s.Sheets {
		b := s.saved[i]
		if a.Parent != b.Parent || a.Title != b.Title || a.Width != b.Width || a.Height != b.Height || a.Paper != b.Paper || !slices.Equal(a.Layers, b.Layers) {
			return false
		}
	}
	return true
}

func (l layer) writeHTML(b *bytes.Buffer) {
	attrs := fmt.Sprintf(`data-layer="%s" data-locked="%t" style="%s"`, html.EscapeString(l.Name), l.Locked, html.EscapeString(l.CSS()+l.animationCSS()))
	if l.animationCSS() != "" {
		attrs += fmt.Sprintf(` data-anim="%s" data-speed="%d" data-delay="%d" data-ease="%s" data-repeat="%d" data-alt="%t"`, strings.Join(l.animIDs(), ","), l.speed(), l.DelayMS(), l.Ease, max(0, l.Repeat), l.Alt)
	}
	switch {
	case l.Group:
		if l.Mock {
			attrs += ` role="button" aria-disabled="true" data-action="not-implemented"`
		}
		fmt.Fprintf(b, "<div %s data-group=\"true\">%s", attrs, html.EscapeString(l.Text))
	case l.Image != "":
		fmt.Fprintf(b, "<img %s src=\"%s\" alt=\"%s\"/>", attrs, l.Image, html.EscapeString(l.Text))
	case l.Mock:
		fmt.Fprintf(b, "<div %s role=\"button\" aria-disabled=\"true\" data-action=\"not-implemented\">%s</div>", attrs, html.EscapeString(l.Text))
	default:
		fmt.Fprintf(b, "<div %s>%s</div>", attrs, html.EscapeString(l.Text))
	}
}

func writeLayers(b *bytes.Buffer, layers []layer, preview bool) {
	if len(layers) == 0 {
		return
	}
	for i, l := range layers {
		if preview && l.Image != "" {
			l.Image = "embedded-image"
		}
		if l.Depth == layers[0].Depth {
			b.WriteString("  ")
		}
		l.writeHTML(b)
		depth := l.Depth
		if l.Group {
			depth++
		}
		next := layers[0].Depth
		if i+1 < len(layers) {
			next = layers[i+1].Depth
		}
		for ; depth > next; depth-- {
			b.WriteString("</div>")
		}
		if next == layers[0].Depth {
			b.WriteByte('\n')
		}
	}
}

func (s *studio) Markup() string {
	var b bytes.Buffer
	if len(s.Layers) > 0 {
		writeLayers(&b, s.Layers[s.Selected:s.endOf(s.Selected)], true)
	}
	return b.String()
}

func (s *studio) document() []byte {
	var b bytes.Buffer
	used := map[string]bool{}
	for _, a := range s.Sheets {
		for _, l := range a.Layers {
			for _, id := range l.animIDs() {
				used[id] = true
			}
		}
	}
	b.WriteString("<!doctype html>\n<html><head><meta charset=\"utf-8\"/><title>OwnDesign</title>")
	if sheet := animationSheet(used); sheet != "" {
		b.WriteString("<style>\n" + sheet + "</style>")
	}
	b.WriteString("</head><body>\n")
	for _, a := range s.Sheets {
		fmt.Fprintf(&b, "<article data-sheet=\"%s\" data-parent=\"%d\" style=\"position:relative;overflow:hidden;width:%dpx;height:%dpx;background:%s;\">\n", html.EscapeString(a.Title), a.Parent, a.Width, a.Height, html.EscapeString(a.Paper))
		writeLayers(&b, a.Layers, false)
		b.WriteString("</article>\n")
	}
	b.WriteString("</body></html>\n")
	return b.Bytes()
}

type layerNode struct {
	Group   bool `xml:"data-group,attr"`
	XMLName xml.Name
	Source  string      `xml:"src,attr"`
	Alt     string      `xml:"alt,attr"`
	Action  string      `xml:"data-action,attr"`
	Name    string      `xml:"data-layer,attr"`
	Locked  bool        `xml:"data-locked,attr"`
	Anim    string      `xml:"data-anim,attr"`
	Speed   int         `xml:"data-speed,attr"`
	Once    bool        `xml:"data-once,attr"`
	Delay   int         `xml:"data-delay,attr"`
	Ease    string      `xml:"data-ease,attr"`
	Repeat  int         `xml:"data-repeat,attr"`
	Reverse bool        `xml:"data-alt,attr"`
	Style   string      `xml:"style,attr"`
	Text    string      `xml:",chardata"`
	Nested  []layerNode `xml:",any"`
}

type htmlDocument struct {
	Body struct {
		Boards []struct {
			Name   string      `xml:"data-sheet,attr"`
			Style  string      `xml:"style,attr"`
			Parent int         `xml:"data-parent,attr"`
			Layers []layerNode `xml:",any"`
		} `xml:"article"`
		Other []struct{} `xml:",any"`
	} `xml:"body"`
}

func parseDocument(data []byte) ([]sheet, error) {
	var doc htmlDocument
	if err := xml.Unmarshal(data, &doc); err != nil || len(doc.Body.Other) > 0 || len(doc.Body.Boards) == 0 {
		return nil, errors.New("invalid OwnDesign HTML")
	}
	var out []sheet
	for _, a := range doc.Body.Boards {
		if a.Name == "" || a.Parent < 0 || a.Parent > len(out) {
			return nil, errors.New("check article markup")
		}
		board := shape("", 0, 0, 0, 0, "white")
		if err := parseCSS(&board, a.Style); err != nil || !validSize(board.W, board.H) {
			return nil, errors.New("invalid artboard dimensions")
		}
		sh := sheet{Parent: a.Parent, Title: a.Name, Width: board.W, Height: board.H, Paper: board.Color}
		names := map[string]bool{}
		var appendChildren func([]layerNode, int) error
		appendChildren = func(nodes []layerNode, depth int) error {
			for _, entry := range nodes {
				if entry.Name == "" || names[entry.Name] || depth > maxDepth {
					return errors.New("check layer names and markup")
				}
				names[entry.Name] = true
				l := shape(entry.Name, 0, 0, defaultWidth, defaultHeight, "transparent")
				l.Locked = entry.Locked
				l.Depth = depth
				l.Group = entry.Group || len(entry.Nested) > 0
				l.Text = entry.Text
				if l.Group && strings.TrimSpace(l.Text) == "" {
					l.Text = ""
				}
				switch entry.XMLName.Local {
				case "img":
					if l.Group {
						return errors.New("images cannot contain layers")
					}
					if err := validateSource(entry.Source); err != nil {
						return err
					}
					l.Image = entry.Source
					l.Asset = photoID(l.Image)
					l.Text = entry.Alt
				case "div":
					l.Mock = entry.Action == "not-implemented"
				default:
					return errors.New("expected div or img")
				}
				if err := parseCSS(&l, entry.Style); err != nil {
					return err
				}
				l.Anim = entry.Anim
				if ids := l.animIDs(); len(ids) > 0 {
					l.Anim = strings.Join(ids, ",")
					if entry.Speed >= minSpeed && entry.Speed <= maxSpeed {
						l.Speed = entry.Speed
					}
					l.Delay = max(0, min(maxDelay, entry.Delay))
					l.Repeat = max(0, min(maxRepeat, entry.Repeat))
					l.Alt = entry.Reverse
					if validEase(entry.Ease) {
						l.Ease = entry.Ease
					}
					if entry.Once && entry.Repeat == 0 {
						l.Repeat = 1
					}
				} else {
					l.Anim = ""
				}
				sh.Layers = append(sh.Layers, l)
				if err := appendChildren(entry.Nested, depth+1); err != nil {
					return err
				}
			}
			return nil
		}
		if err := appendChildren(a.Layers, 0); err != nil {
			return nil, err
		}
		// Start on the first layer that can be edited, not a locked backdrop.
		for i, l := range sh.Layers {
			if !l.Locked {
				sh.Selected = i
				break
			}
		}
		out = append(out, sh)
	}
	return out, nil
}

func readDocument(path string) ([]byte, error) {
	f, err := os.Open(path) // #nosec G304 -- Only the local CLI chooses the document path.
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	const limit = maxHTMLBytes
	data, err := io.ReadAll(io.LimitReader(f, limit+1))
	if len(data) > limit {
		return nil, errors.New("HTML exceeds 8 MiB")
	}
	return data, err
}

func (s *studio) load(data []byte, force bool) {
	digest := sha256.Sum256(data)
	if !force && s.digest == digest {
		return
	}
	if !force && s.Dirty {
		s.conflict = true
		s.Status = "File changed · Reload or keep editing"
		return
	}
	sheets, err := parseDocument(data)
	if err != nil {
		s.Status = err.Error()
		s.conflict = true
		return
	}
	if s.Dirty || s.digest != ([32]byte{}) {
		s.record()
	}
	s.install(sheets, digest)
}
func (s *studio) install(sheets []sheet, digest [32]byte) {
	for _, a := range sheets {
		for _, l := range a.Layers {
			if l.Image != "" {
				s.registerPhoto(l.Image)
			}
		}
	}
	s.Sheets = sheets
	s.Index = min(s.Index, len(sheets)-1)
	s.switchTo(s.Index)
	s.digest = digest
	s.markSaved()
	s.Dirty = false
	s.conflict = false
	s.Status = "Loaded HTML"
	s.refresh()
}
func (s *studio) open(force bool) {
	s.watch = nil
	data, err := readDocument(s.Path)
	if err == nil {
		s.load(data, force)
	} else if force || !errors.Is(err, os.ErrNotExist) {
		s.Status = "Cannot open HTML"
	}
	s.page.WantFrameIn(pollInterval)
}

func (s *studio) save() {
	data, err := readDocument(s.Path)
	if (err == nil && sha256.Sum256(data) != s.digest) || (err != nil && !errors.Is(err, os.ErrNotExist)) || s.conflict {
		s.Status = "External edit · Reload first"
		return
	}
	output := s.document()
	if len(output) > maxHTMLBytes {
		s.Status = "HTML exceeds 8 MiB"
		return
	}
	if err = writeFile(s.Path, output); err != nil {
		s.Status = "Could not export HTML"
		return
	}
	s.watch = nil
	s.digest = sha256.Sum256(output)
	s.markSaved()
	s.Dirty = false
	s.Status = "Exported · watching HTML"
}
func writeFile(path string, data []byte) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".owndesign-*.tmp")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(f.Name()) }()
	_, err = f.Write(data)
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(f.Name(), path)
}

const pollInterval = 250 * time.Millisecond

// A generated editor cannot also use Config.File. Watch the user document
// separately in static mode so braces in layer text stay literal.
func (s *studio) poll(ctx context.Context) (string, bool, error) {
	if s.watch == nil {
		p, err := ownframe.New(ownframe.Config{File: s.Path, StaticHTML: true, Width: posterWidth, Height: posterHeight})
		if err != nil {
			return "", false, err
		}
		s.watch = p
		return p.HTML(), true, nil
	}
	changed, err := s.watch.Window().PollReload(ctx)
	if err != nil || !changed {
		return "", false, err
	}
	return s.watch.HTML(), true, nil
}

func (s *studio) tick(ctx context.Context) error {
	// The component list sizes itself to the window, so repaint after a resize.
	if w, h := s.page.Size(); h != s.lastHeight || w != s.lastWidth {
		resized := w != s.lastWidth
		s.lastHeight, s.lastWidth = h, w
		if s.Library || resized && s.TimelineOn() {
			s.page.SetData(s)
		}
	}
	if time.Now().Before(s.next) {
		return nil
	}
	s.next = time.Now().Add(pollInterval)
	s.page.WantFrameAt(s.next)
	if s.drag.id != "" {
		return nil
	}
	// Editors often save by renaming a file with the same size and timestamp.
	// OwnFrame tracks size and timestamp, so reopen on an identity change.
	info, statErr := os.Stat(s.Path)
	if statErr != nil {
		return nil
	}
	if s.watchedFile == nil || !os.SameFile(s.watchedFile, info) {
		s.watch = nil
	}
	s.watchedFile = info
	text, changed, err := s.poll(ctx)
	previous := s.Status
	switch {
	case err != nil:
		s.Status = "Cannot reload · keeping current design"
	case !changed:
		return nil
	case sha256.Sum256([]byte(text)) == s.digest:
		if !s.conflict {
			return nil
		}
		s.conflict = false
		s.Status = "External file restored"
	default:
		s.load([]byte(text), false)
	}
	if s.Status != previous || s.Status == "Loaded HTML" {
		s.page.SetData(s)
		return s.page.Redraw(ctx)
	}
	return nil
}
