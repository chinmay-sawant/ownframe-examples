//go:build !js

package main

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/chinmay-sawant/ownframe"
)

func setup(t *testing.T) *studio {
	t.Helper()
	s, err := newStudio()
	must(t, err)
	s.Path = filepath.Join(t.TempDir(), "poster.html")
	must(t, s.page.Redraw(t.Context()))
	return s
}
func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
func box(t *testing.T, s *studio, id string) ownframe.Box {
	t.Helper()
	b, ok := s.page.BoxByID(id)
	if !ok {
		t.Fatal("missing", id)
	}
	return b
}
func click(t *testing.T, s *studio, id string) {
	t.Helper()
	b := box(t, s, id)
	must(t, s.page.Click(t.Context(), b.X+b.W/2, b.Y+b.H/2))
}
func dragTo(t *testing.T, s *studio, id string, x, y float64) {
	t.Helper()
	b := box(t, s, id)
	ctx := t.Context()
	d := s.page.Testing()
	ok, err := d.BeginDrag(ctx, b.X+b.W/2, b.Y+b.H/2)
	must(t, err)
	if !ok {
		t.Fatal("not draggable", id)
	}
	must(t, d.MoveDrag(ctx, x, y))
	must(t, d.EndDrag(ctx))
	if s.page.Probe().Display() == nil {
		t.Fatal("bitmap after", id)
	}
}
func TestDragAndSheets(t *testing.T) {
	s := setup(t)
	click(t, s, "new")
	if len(s.Layers) != 0 || s.Index != 1 {
		t.Fatal("expected blank sheet")
	}
	b := box(t, s, "board")
	dragTo(t, s, "add-Box", b.X+43, b.Y+51)
	if l := s.Active(); l.X != 43 || l.Y != 51 || l.Name != "Box1" {
		t.Fatal(l, s.Status)
	}
	dragTo(t, s, "art-Box1", b.X+123, b.Y+107)
	if s.Active().X != 63 || s.Active().Y != 71 {
		t.Fatal(s.Active())
	}
	click(t, s, "right")
	click(t, s, "undo")
	if s.Active().X != 63 {
		t.Fatal(s.Active())
	}
	click(t, s, "undo")
	if s.Active().X != 43 {
		t.Fatal(s.Active())
	}
	click(t, s, "redo")
	click(t, s, "redo")
	if s.Active().X != 68 {
		t.Fatal(s.Active())
	}
	dragTo(t, s, "resize", b.X+210, b.Y+160)
	if s.Active().W != 142 || s.Active().H != 89 {
		t.Fatal(s.Active())
	}
	dragTo(t, s, "rotate", b.X+200, b.Y+116)
	if s.Active().Angle < 85 || s.Active().Angle > 95 {
		t.Fatal(s.Active())
	}
	dragTo(t, s, "coral", b.X+130, b.Y+100)
	if s.Active().Color != "#ff5736" {
		t.Fatal(s.Active())
	}
	click(t, s, "sheet-0")
	if len(s.Layers) != len(poster()) {
		t.Fatal(s.sheet)
	}
	click(t, s, "sheet-1")
	if s.Active().X != 68 {
		t.Fatal(s.sheet)
	}
	click(t, s, "duplicate")
	click(t, s, "right")
	click(t, s, "sheet-1")
	if s.Active().X != 68 {
		t.Fatal("shared layers")
	}
}

func TestDocument(t *testing.T) {
	s := setup(t)
	click(t, s, "pick-Title")
	f := s.page.Form()
	f.SetFormValue("content", "SOUND <&>")
	f.SetFormValue("css", "left:10px;width:300px;font-size:55px;color:#112233;")
	click(t, s, "apply")
	if s.Active().Text != "SOUND <&>" || s.Active().X != 10 || s.Active().Size != 55 {
		t.Fatal(s.Active(), s.Status)
	}
	click(t, s, "duplicate")
	click(t, s, "export")
	data, err := os.ReadFile(s.Path)
	must(t, err)
	if !bytes.Contains(data, []byte("SOUND &lt;&amp;&gt;")) || bytes.Contains(data, []byte("Reset layer")) {
		t.Fatal(string(data))
	}
	sheets, err := parseDocument(data)
	must(t, err)
	if len(sheets) != 2 || sheets[0].Layers[s.Selected] != s.Active() {
		t.Fatal(sheets)
	}
	update := func(html string) {
		must(t, writeFile(s.Path, []byte(html)))
		s.next = time.Time{}
		must(t, s.page.Testing().Tick(t.Context()))
	}
	update(strings.ReplaceAll(string(data), "SOUND", "LIVE"))
	if s.Active().Name != "Sun" || s.Layers[s.find("art-Title")].Text != "LIVE <&>" {
		t.Fatal(s.Status, s.Layers)
	}
	click(t, s, "right")
	update(string(data))
	if !s.conflict || s.Active().X != 75 {
		t.Fatal("lost local change")
	}
	click(t, s, "export")
	got, err := os.ReadFile(s.Path)
	must(t, err)
	if !bytes.Equal(got, data) {
		t.Fatal("overwrote external changes")
	}
	click(t, s, "reload")
	if s.Active().X != 70 {
		t.Fatal("reload failed")
	}
	update("<html>")
	if s.Active().X != 70 {
		t.Fatal("invalid edit replaced sheet")
	}
}
func TestTyping(t *testing.T) {
	s := setup(t)
	click(t, s, "pick-Title")
	for _, field := range []struct{ id, value string }{{"content", "HELLO"}, {"css", "left:33px; font-size:48px;"}} {
		click(t, s, field.id)
		must(t, s.page.Edit().SelectAll(t.Context()))
		must(t, s.page.Edit().Paste(t.Context(), field.value))
	}
	if s.Active().Text != "HELLO" || s.Active().X != 33 {
		t.Fatalf("live layer=%+v text=%s css=%s", s.Active(), s.page.Form().FormValue("content"), s.page.Form().FormValue("css"))
	}
}

func TestMediaAndMock(t *testing.T) {
	s := setup(t)
	click(t, s, "new")
	click(t, s, "add-Button")
	if !s.Active().Mock || !bytes.Contains(s.document(), []byte(`data-action="not-implemented"`)) {
		t.Fatal("missing action stub")
	}
	var buf bytes.Buffer
	img := image.NewRGBA(image.Rect(0, 0, 16, 8))
	for y := 0; y < 8; y++ {
		for x := 0; x < 16; x++ {
			c := color.RGBA{R: 255, A: 255}
			if x >= 8 {
				c = color.RGBA{B: 255, A: 255}
			}
			img.SetRGBA(x, y, c)
		}
	}
	must(t, png.Encode(&buf, img))
	must(t, s.page.Edit().Drop(t.Context(), []ownframe.Drop{{Name: "sample.png", Read: func() ([]byte, error) { return buf.Bytes(), nil }}}))
	l := s.Active()
	if l.Image == "" || !strings.Contains(l.Extra, "object-fit:cover") {
		t.Fatal(s.Status)
	}
	b := box(t, s, "art-"+l.Name)
	if b.W != 180 || b.H != 180 || s.page.Probe().Display() == nil {
		t.Fatal(b.W, b.H, "replay", s.page.Probe().Display() != nil)
	}
	sample := func(position string) color.Color {
		s.page.Form().SetFormValue("css", "object-fit:cover;object-position:"+position+";")
		click(t, s, "apply")
		picture, err := png.Decode(bytes.NewReader(s.page.Probe().PNG()))
		must(t, err)
		return picture.At(int(b.X+70), int(b.Y+70))
	}
	if sample("left center") != (color.RGBA{R: 255, A: 255}) || sample("right center") != (color.RGBA{B: 255, A: 255}) {
		t.Fatal("object position did not change cropped pixels")
	}
	l = s.Active()
	sheets, err := parseDocument(s.document())
	must(t, err)
	if sheets[1].Layers[1] != l || !sheets[1].Layers[0].Mock {
		t.Fatal("image or button lost on reload")
	}
	click(t, s, "export")
	other := setup(t)
	other.Path = s.Path
	other.open(true)
	must(t, other.page.Redraw(t.Context()))
	click(t, other, "sheet-1")
	rendered, err := png.Decode(bytes.NewReader(other.page.Probe().PNG()))
	must(t, err)
	if rendered.At(int(b.X+70), int(b.Y+70)) != (color.RGBA{B: 255, A: 255}) {
		t.Fatal("missing reloaded photo")
	}

}

func TestPanZoomAndInspector(t *testing.T) {
	s := setup(t)
	click(t, s, "new")
	click(t, s, "minus")
	b := box(t, s, "board")
	dragTo(t, s, "board", b.X+b.W/2+40, b.Y+b.H/2-10)
	next := box(t, s, "board")
	if next.X != b.X+40 || next.Y != b.Y-10 {
		t.Fatal("pan", b.X, b.Y, next.X, next.Y)
	}
	dragTo(t, s, "add-Text", next.X+90, next.Y+45)
	if l := s.Active(); l.X != 100 || l.Y != 50 {
		t.Fatal(l)
	}
	click(t, s, "lock")
	click(t, s, "right")
	if s.Active().X != 100 {
		t.Fatal("locked object moved")
	}
	click(t, s, "lock")
	click(t, s, "hide")
	if !s.Active().Hidden {
		t.Fatal("expected hidden")
	}
	click(t, s, "hide")
	click(t, s, "add-Box")
	click(t, s, "lower")
	if s.Layers[0].Name != "Box2" {
		t.Fatal(s.Layers)
	}
	click(t, s, "snap")
	b = box(t, s, "art-Box2")
	dragTo(t, s, "art-Box2", b.X+b.W/2+12, b.Y+b.H/2+14)
	if s.Active().X != s.Width/3+10 || s.Active().Y != s.Height/3+20 {
		t.Fatal("snap", s.Active())
	}
	click(t, s, "center")
	if s.Zoom != 100 || s.PanX != 0 {
		t.Fatal("reset view")
	}
}

func TestPreview(t *testing.T) {
	s := setup(t)
	stripEffects(s)
	click(t, s, "preview")
	if s.Playing || s.Active().Anim != "" {
		t.Fatal("preview must not play, or invent an animation, when no layer has an effect")
	}
	s.Layers[s.Selected].Anim = "pulse"
	s.refresh()
	start := s.document()
	click(t, s, "preview")
	if !s.Playing || s.Paused {
		t.Fatal("preview did not start")
	}
	if s.page.Probe().Display() == nil {
		t.Fatal("preview caused bitmap fallback")
	}
	click(t, s, "preview")
	if !s.Paused {
		t.Fatal("pause failed")
	}
	click(t, s, "reduced")
	if s.Playing || !s.Reduced {
		t.Fatal("reduce motion did not stop preview")
	}
	if !bytes.Equal(start, s.document()) {
		t.Fatal("preview modified document")
	}
	s.Reduced, s.Playing = false, true
	s.Layers[s.Selected].Anim = ""
	s.refresh()
	if s.Playing {
		t.Fatal("removing the last effect should stop the preview")
	}
}

func TestPanelLayout(t *testing.T) {
	s := setup(t)
	for _, size := range [][2]int{{1000, 780}, {1600, 900}} {
		s.page.SetSize(size[0], size[1])
		must(t, s.page.Redraw(t.Context()))
		dim, paper, canvas := box(t, s, "dimensions"), box(t, s, "paper"), box(t, s, "canvas")
		if dim.X+dim.W > paper.X || paper.X+paper.W > canvas.X || dim.Y != paper.Y {
			t.Fatal("background inputs overlap")
		}
		for _, id := range []string{"left", "up", "ccw", "fade"} {
			if box(t, s, id).X != box(t, s, "left").X {
				t.Fatal("misaligned", id)
			}
		}
		if b := box(t, s, "apply"); b.Y+b.H > box(t, s, "new").Y {
			t.Fatal("footer collision")
		}
	}
	click(t, s, "source")
	if !strings.Contains(s.page.Form().FormValue("markup"), "Sun") {
		t.Fatal("missing HTML")
	}
	click(t, s, "source")
	click(t, s, "pick-Sun")
	must(t, s.page.Edit().KeyDown(t.Context(), "right"))
	if s.Active().X != 75 {
		t.Fatal("keyboard nudge failed", s.Active().X)
	}
	click(t, s, "align")
	if s.Active().X != 70 || s.Active().Y != 120 {
		t.Fatal("center failed")
	}
	click(t, s, "aspect")
	r := box(t, s, "resize")
	dragTo(t, s, "resize", r.X+27, r.Y+7)
	if s.Active().W != 280 || s.Active().W != s.Active().H {
		t.Fatal("aspect lock failed")
	}
}

func TestCSSEffects(t *testing.T) {
	s := setup(t)
	click(t, s, "pick-Title")
	css := "width:315px;height:95px;font-size:30px;letter-spacing:3px;font-family:serif;font-weight:normal;transform-origin:left top;border-radius:6px;background:linear-gradient(90deg, #ff0000 10%, #0000ff 90%);box-shadow:2px 2px 4px black;filter:brightness(0.9);mix-blend-mode:multiply;clip-path:inset(2px);mask-image:linear-gradient(black,transparent);backdrop-filter:blur(2px);"
	s.page.Form().SetFormValue("css", css)
	click(t, s, "apply")
	l := s.Active()
	if l.W != 315 || l.H != 95 || l.Size != 30 || l.Spacing != 3 || l.Family != "serif" || l.Weight != "normal" || l.Origin != "left top" || l.Radius != 6 {
		t.Fatal(l)
	}
	doc, err := parseDocument(s.document())
	must(t, err)
	if doc[0].Layers[s.Selected] != l || !strings.Contains(l.Extra, "mask-image") {
		t.Fatal("lost CSS on import")
	}
}

func TestReopenPoster(t *testing.T) {
	s := setup(t)
	click(t, s, "lower")
	before := bytes.Clone(s.page.Probe().PNG())
	click(t, s, "export")
	reopened := setup(t)
	reopened.Path = s.Path
	reopened.open(true)
	must(t, reopened.page.Redraw(t.Context()))
	a, err := png.Decode(bytes.NewReader(before))
	must(t, err)
	b, err := png.Decode(bytes.NewReader(reopened.page.Probe().PNG()))
	must(t, err)
	board := box(t, s, "board")
	for y := int(board.Y); y < int(board.Y+board.H); y++ {
		for x := int(board.X); x < int(board.X+board.W); x++ {
			if a.At(x, y) != b.At(x, y) {
				t.Fatalf("reopened pixel at %d,%d differs", x, y)
			}
		}
	}
}

func BenchmarkLargeSheet(b *testing.B) {
	s, err := newStudio()
	if err != nil {
		b.Fatal(err)
	}
	for i := 0; i < 100; i++ {
		s.insert("Box", i%10*35, i/10*42)
	}
	s.refresh()
	if err = s.page.Redraw(b.Context()); err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	for b.Loop() {
		s.Layers[s.Selected].X ^= 1
		s.page.SetData(s)
		if err := s.page.Redraw(b.Context()); err != nil {
			b.Fatal(err)
		}
	}
}

func TestEffectRendering(t *testing.T) {
	for _, css := range []string{
		"background:linear-gradient(90deg,#ff0000 10%,#0000ff 90%);",
		"box-shadow:9px 5px 3px #123456;",
		"mask-image:linear-gradient(black,transparent);",
		"clip-path:inset(20px);",
		"filter:blur(5px);",
		"mix-blend-mode:multiply;",
		"background:rgba(255,255,255,0.2);backdrop-filter:blur(6px);",
	} {
		t.Run(strings.Split(css, ":")[0], func(t *testing.T) {
			s := setup(t)
			click(t, s, "add-Box")
			decode := func() image.Image {
				im, err := png.Decode(bytes.NewReader(s.page.Probe().PNG()))
				must(t, err)
				return im
			}
			if strings.Contains(css, "backdrop") {
				// Put the glass over the Sun's edge so there is detail to blur.
				s.Layers[s.Selected].X, s.Layers[s.Selected].Y = 40, 120
				css = "width:220px;height:220px;" + css
				s.page.Form().SetFormValue("css", "width:220px;height:220px;background:rgba(255,255,255,0.2);")
				click(t, s, "apply")
			}
			before := decode()
			s.page.Form().SetFormValue("css", css)
			click(t, s, "apply")
			after := decode()
			// The native compositor consumes filter groups after the PNG probe.
			if css == "filter:blur(5px);" {
				d := s.page.Probe().Display()
				if d == nil {
					t.Fatal("no filter replay")
				}
				for i := range d.Ops {
					if g := d.Ops[i].Group(); g != nil && g.Filter == "blur(5px)" {
						return
					}
				}
				t.Fatal("filter missing from native display")
			}
			b := box(t, s, "board")
			for y := int(b.Y); y < int(b.Y+b.H); y += 2 {
				for x := int(b.X); x < int(b.X+b.W); x += 2 {
					if before.At(x, y) != after.At(x, y) {
						return
					}
				}
			}
			t.Fatal("artboard unchanged", css)
		})
	}
}

func TestTreeAndReload(t *testing.T) {
	s := setup(t)
	click(t, s, "drawer")
	click(t, s, "child")
	click(t, s, "child")
	if s.Parent != 2 || s.Sheets[1].Parent != 1 {
		t.Fatal("child sheets")
	}
	click(t, s, "sheetpick-0")
	click(t, s, "pick-Sun")
	click(t, s, "wrap")
	group := s.Active().Name
	if !s.Active().Group || s.Layers[3].Depth != 1 {
		t.Fatal(s.Layers)
	}
	click(t, s, "pick-Orbit")
	click(t, s, "lock") // the starter locks the orbit line
	click(t, s, "indent")
	if s.Active().Depth != 1 {
		t.Fatal("indent failed")
	}
	click(t, s, "pick-"+group)
	sun := box(t, s, "art-Sun")
	click(t, s, "right")
	if box(t, s, "art-Sun").X != sun.X+5 {
		t.Fatal("moving the group should move its children")
	}
	click(t, s, "pick-Sun")
	click(t, s, "wrap")
	if s.Layers[4].Depth != 2 {
		t.Fatal("nested group")
	}
	click(t, s, "export")
	data, err := os.ReadFile(s.Path)
	must(t, err)
	parsed, err := parseDocument(data)
	must(t, err)
	if !slices.Equal(s.Layers, parsed[0].Layers) || parsed[2].Parent != 2 {
		t.Fatal("tree lost on reload", parsed[0].Layers)
	}
	s.next = time.Time{}
	must(t, s.page.Testing().Tick(t.Context()))
	if s.watch == nil || !s.watch.Window().Watching() {
		t.Fatal("expected OwnFrame file watcher")
	}
	edited := strings.Replace(string(data), "#ff5736", "#804010", 1)
	must(t, writeFile(s.Path, []byte(edited)))
	s.next = time.Time{}
	must(t, s.page.Testing().Tick(t.Context()))
	if s.Layers[4].Color != "#804010" || s.Layers[4].Depth != 2 {
		t.Fatal("external group edit", s.Status)
	}
	click(t, s, "pick-Sun")
	click(t, s, "outdent")
	if s.Active().Depth != 1 || s.Active().Name != "Sun" {
		t.Fatal("lift", s.Active())
	}
	click(t, s, "pick-"+group)
	click(t, s, "remove")
	if s.find("art-Sun") >= 0 || s.find("art-Moon") < 0 {
		t.Fatal("subtree deletion")
	}
	click(t, s, "undo")
	if s.find("art-Sun") < 0 {
		t.Fatal("subtree undo")
	}
}

func TestDragPaintsBeforeRelease(t *testing.T) {
	for _, reduced := range []bool{false, true} {
		s := setup(t)
		s.altDown = true // measure the pointer's own path, without snapping
		if reduced {
			click(t, s, "reduced")
		}
		ctx := t.Context()
		sun := box(t, s, "art-Sun")
		x, y := sun.X+130, sun.Y+20 // above the locked orbit line, which covers the Sun's middle
		pointer := s.page.Testing()
		ok, err := pointer.BeginDrag(ctx, x, y)
		must(t, err)
		if !ok {
			t.Fatal("Sun drag was not claimed")
		}
		for _, dx := range []float64{8, 31, 64, 23} {
			must(t, pointer.MoveDrag(ctx, x+dx, y))
			if got := box(t, s, "art-Sun").X; got != sun.X+dx {
				t.Fatalf("held drag (reduced=%t): got X %v, want %v", reduced, got, sun.X+dx)
			}
			if s.page.Probe().Display() == nil {
				t.Fatal("drag lost retained display")
			}
		}
		must(t, pointer.EndDrag(ctx))
		click(t, s, "undo")
		if got := box(t, s, "art-Sun").X; got != sun.X {
			t.Fatal("one undo did not restore the entire drag", got)
		}
	}
}
