//go:build !js

package main

import (
	"math"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

// moonAngle reads the Moon's drawn rotation after a seek.
func moonMatrix(t *testing.T, s *studio) (a, b float64) {
	t.Helper()
	must(t, s.page.Testing().Tick(t.Context()))
	must(t, s.page.Testing().Tick(t.Context())) // the first may repaint the playhead
	box := box(t, s, "art-Moon")
	d := s.page.Probe().Display()
	for k := range d.Ops {
		op := &d.Ops[k]
		for _, id := range box.OperationIDs {
			if op.ID == id && op.G > 0.8 {
				m := op.Transform()
				if m.A == 0 && m.B == 0 && m.C == 0 && m.D == 0 { // an identity pose carries no matrix
					return 1, 0
				}
				return m.A, m.B
			}
		}
	}
	t.Fatal("no moon fill operation")
	return 0, 0
}

// spinOnly leaves one slow linear spin on the Moon so a frame can be read back.
func spinOnly(t *testing.T) *studio {
	s := openDesktop(t)
	stripEffects(s)
	i := s.find("art-Moon")
	s.Layers[i].Anim, s.Layers[i].Speed, s.Layers[i].Ease = "spin", 4000, "linear"
	s.Playing = false
	s.refresh()
	must(t, s.page.Redraw(t.Context()))
	return s
}

func TestTimelineSeeksAnyFrameRepeatedly(t *testing.T) {
	s := spinOnly(t)
	// Out of order and repeated: the engine keeps animation clocks across
	// repaints, so this fails if a seek is not forced to restart them.
	for _, c := range []struct {
		ms   int
		a, b float64
	}{{0, 1, 0}, {1000, 0, 1}, {2000, -1, 0}, {3000, 0, -1}, {1000, 0, 1}, {500, math.Sqrt2 / 2, math.Sqrt2 / 2}} {
		must(t, s.seek(t.Context(), c.ms))
		a, b := moonMatrix(t, s)
		if math.Abs(a-c.a) > 0.05 || math.Abs(b-c.b) > 0.05 {
			t.Fatalf("seek %dms: got (%.2f, %.2f), want (%.2f, %.2f)", c.ms, a, b, c.a, c.b)
		}
		if s.playhead() != c.ms || !s.Paused {
			t.Fatalf("seek %dms left playhead %d paused=%t", c.ms, s.playhead(), s.Paused)
		}
	}
}

func TestTimelineDragScrubs(t *testing.T) {
	s := spinOnly(t)
	track := box(t, s, "tl-track")
	before := slices.Clone(s.Layers)
	ctx := t.Context()
	pointer := s.page.Testing()
	y := track.Y + track.H/2
	ok, err := pointer.BeginDrag(ctx, track.X+track.W*0.25, y)
	must(t, err)
	if !ok {
		t.Fatal("the track did not claim the drag")
	}
	if got := s.playhead(); math.Abs(float64(got)-1000) > 50 { // 25% of 4.2s is 1050
		t.Fatalf("press jumped to %dms", got)
	}
	for _, f := range []float64{0.5, 0.9, 0.1, 2.0, -1.0} {
		must(t, pointer.MoveDrag(ctx, track.X+track.W*f, y))
		want := int(math.Max(0, math.Min(1, f)) * float64(s.Length()))
		if got := s.playhead(); math.Abs(float64(got-want)) > 50 {
			t.Fatalf("drag to %.0f%%: playhead %dms, want about %dms", f*100, got, want)
		}
	}
	must(t, pointer.EndDrag(ctx))
	if !s.Paused {
		t.Fatal("scrubbing leaves the preview parked")
	}
	if !slices.Equal(before, s.Layers) {
		t.Fatal("scrubbing the timeline edited a layer")
	}
}

func TestTimelinePlayPauseResume(t *testing.T) {
	s := spinOnly(t)
	fire(t, s, "tl-play") // starts from the top
	if !s.Playing || s.Paused {
		t.Fatal("play did not start")
	}
	time.Sleep(300 * time.Millisecond)
	first := s.playhead()
	if first < 200 || first > 600 {
		t.Fatalf("playhead after 300ms is %d", first)
	}
	fire(t, s, "tl-play") // pause
	frozen := s.playhead()
	time.Sleep(250 * time.Millisecond)
	if s.playhead() != frozen || !s.Paused {
		t.Fatalf("paused playhead moved: %d -> %d", frozen, s.playhead())
	}
	fire(t, s, "tl-play") // resume
	time.Sleep(250 * time.Millisecond)
	if got := s.playhead(); got < frozen+150 || got > frozen+500 {
		t.Fatalf("resumed from %d but playhead is %d", frozen, got)
	}
	fire(t, s, "tl-start")
	if s.playhead() != 0 || !s.Paused {
		t.Fatal("go to start")
	}
}

func TestTimelineVisibility(t *testing.T) {
	s := openDesktop(t)
	if !s.TimelineOn() {
		t.Fatal("the animated starter should show the timeline")
	}
	if s.Length() != 12000 {
		t.Fatalf("starter timeline is %dms, want the 12s orbit", s.Length())
	}
	stripEffects(s)
	s.refresh()
	if s.TimelineOn() {
		t.Fatal("nothing animates, so there is nothing to scrub")
	}
	s.Reduced = true
	if s.TimelineOn() {
		t.Fatal("reduced motion hides the timeline")
	}
}

// Seeking must not touch the exported file: it carries the original delays.
func TestSeekDoesNotChangeExport(t *testing.T) {
	s := openDesktop(t)
	moon := s.Layers[s.find("art-Moon")]
	before := moon.animationCSS()
	must(t, s.seek(t.Context(), 5000))
	if s.Layers[s.find("art-Moon")].animationCSS() != before {
		t.Fatal("seeking changed the layer's saved animation")
	}
	if css := moon.animationAt(5000); css == before || !strings.Contains(css, " -5000ms ") {
		t.Fatalf("resume css not shifted: %s", css)
	}
	if moon.poseCSS(5000) == "" {
		t.Fatal("a parked frame needs a pose")
	}
}

func TestPoseMatchesAnimation(t *testing.T) {
	spin := layer{Anim: "spin", Speed: 4000, Ease: "linear"}
	for ms, want := range map[int]string{0: "rotate(0deg)", 500: "rotate(45deg)", 2000: "rotate(180deg)", 5000: "rotate(90deg)"} {
		if got := spin.poseCSS(ms); got != "transform:"+want+";" {
			t.Fatalf("spin at %dms: %s, want %s", ms, got, want)
		}
	}
	// Delay holds the first frame; a finite repeat holds the last one.
	late := layer{Anim: "fade", Speed: 1000, Ease: "linear", Delay: 500, Repeat: 1}
	for ms, want := range map[int]string{0: "0", 500: "0", 1000: "0.5", 1500: "1", 9000: "1"} {
		if got := late.poseCSS(ms); got != "opacity:"+want+";" {
			t.Fatalf("fade at %dms: %s, want opacity %s", ms, got, want)
		}
	}
	// Alternate direction runs back on the second pass.
	alt := layer{Anim: "fade", Speed: 1000, Ease: "linear", Alt: true}
	if got := alt.poseCSS(1250); got != "opacity:0.75;" {
		t.Fatalf("alternate at 1250ms: %s", got)
	}
	// Eased motion is not linear: ease-out is ahead at the halfway mark.
	out := layer{Anim: "slideup", Speed: 1000, Ease: "ease-out"}
	if got := out.poseCSS(500); got == "" || strings.Contains(got, "translateY(20px)") {
		t.Fatalf("ease-out looked linear: %s", got)
	}
	// Every preset must produce a pose at any time without panicking.
	for _, p := range slices.Concat(presets, hiddenPresets) {
		l := layer{Anim: p.ID, Speed: 1200}
		for _, ms := range []int{0, 1, 599, 1200, 1201, 99999} {
			if l.poseCSS(ms) == "" {
				t.Fatalf("%s has no pose at %dms", p.ID, ms)
			}
		}
	}
}

// Repainting the page resets every animated layer to its first frame, so a
// running preview must never be repainted just to move the playhead. A snap
// back to the start pose shows as flicker.
func TestRunningPreviewDoesNotSnapBack(t *testing.T) {
	s := spinOnly(t)
	s.Layers[s.find("art-Moon")].Speed = 4000
	s.play()
	s.refresh()
	must(t, s.page.Redraw(t.Context()))
	last, snaps := -1.0, 0
	for n := 0; n < 25; n++ {
		time.Sleep(60 * time.Millisecond)
		must(t, s.page.Testing().Tick(t.Context()))
		a, b := moonMatrix(t, s)
		angle := math.Atan2(b, a)
		if last > 0.3 && angle < last-0.05 && angle > -0.1 && angle < 0.1 {
			snaps++
		}
		last = math.Abs(angle)
		if a == 1 && b == 0 && n > 2 {
			snaps++
		}
	}
	if snaps > 0 {
		t.Fatalf("the moon snapped back to its start pose %d times while running", snaps)
	}
}

func TestPlayheadIsEngineAnimated(t *testing.T) {
	s := openDesktop(t)
	if css := s.HeadCSS(); css == "" || s.FillCSS() == "" {
		t.Fatal("the running playhead needs an animation")
	}
	head := box(t, s, "tl-head")
	if len(head.Animations) == 0 {
		t.Fatal("engine is not animating the playhead")
	}
}

func TestTimelineExpandsToLayerRows(t *testing.T) {
	s := openDesktop(t)
	if s.TLOpen || len(s.TLRows()) == 0 {
		t.Fatal("starts collapsed")
	}
	fire(t, s, "tl-expand")
	must(t, s.page.Redraw(t.Context()))
	if !s.TLOpen {
		t.Fatal("expand did not open the panel")
	}
	rows := s.TLRows()
	if len(rows) != tlRows {
		t.Fatalf("%d rows, want %d", len(rows), tlRows)
	}
	for _, r := range rows {
		if _, ok := s.page.BoxByID("tl-r" + strconv.Itoa(r.N)); !ok {
			t.Fatalf("row %d has no track", r.N)
		}
	}
	// Orbit's bar runs the whole timeline; a delayed layer's bar starts late.
	moon := s.Layers[s.find("art-Moon")]
	if left, width, ok := s.bar(moon); !ok || left != 0 || math.Abs(width-float64(s.TrackW())) > 1 {
		t.Fatalf("moon bar %.1f+%.1f", left, width)
	}
	late := layer{Anim: "fade", Speed: 3000, Delay: 3000, Repeat: 1}
	if left, width, ok := s.bar(late); !ok || math.Abs(left-float64(s.TrackW())/4) > 1 || math.Abs(width-float64(s.TrackW())/4) > 1 {
		t.Fatalf("delayed bar %.1f+%.1f of %d ms", left, width, s.Length())
	}
	if _, _, ok := s.bar(layer{}); ok {
		t.Fatal("a layer without effects has no bar")
	}
	fire(t, s, "tl-expand")
	if s.TLOpen {
		t.Fatal("expand toggles")
	}
}

func TestTimelineRowScrubsAndSelects(t *testing.T) {
	s := openDesktop(t)
	fire(t, s, "tl-expand")
	must(t, s.page.Redraw(t.Context()))
	row := box(t, s, "tl-r2")
	ctx := t.Context()
	pointer := s.page.Testing()
	ok, err := pointer.BeginDrag(ctx, row.X+row.W*0.5, row.Y+row.H/2)
	must(t, err)
	if !ok {
		t.Fatal("a layer row did not claim the drag")
	}
	must(t, pointer.MoveDrag(ctx, row.X+row.W*0.75, row.Y+row.H/2))
	must(t, pointer.EndDrag(ctx))
	if got := s.playhead(); math.Abs(float64(got)-0.75*float64(s.Length())) > 100 || !s.Paused {
		t.Fatalf("row scrub left playhead at %dms paused=%t", got, s.Paused)
	}
	before := slices.Clone(s.Layers)
	fire(t, s, "tl-pick-"+s.Layers[4].Name)
	if s.Selected != 4 {
		t.Fatalf("clicking a row label selected layer %d", s.Selected)
	}
	if !slices.Equal(before, s.Layers) {
		t.Fatal("scrubbing and selecting edited a layer")
	}
}

func TestTimelineRowsScroll(t *testing.T) {
	s := openDesktop(t)
	fire(t, s, "tl-expand")
	must(t, s.page.Redraw(t.Context()))
	fire(t, s, "tl-down")
	if s.TLOffset != tlRows {
		t.Fatalf("offset %d after page down", s.TLOffset)
	}
	for range 10 {
		fire(t, s, "tl-down")
	}
	if s.TLOffset != len(s.Layers)-tlRows {
		t.Fatalf("offset %d should stop at the end", s.TLOffset)
	}
	fire(t, s, "tl-up")
	fire(t, s, "tl-up")
	fire(t, s, "tl-up")
	if s.TLOffset != 0 {
		t.Fatalf("offset %d should stop at the top", s.TLOffset)
	}
	must(t, s.page.Redraw(t.Context()))
	panel := box(t, s, "tl-panel")
	// Raw wheel offsets: scrolling down is negative.
	if ok, _ := s.wheel(t.Context(), panel.X+20, panel.Y+20, 0, -1); !ok || s.TLOffset != 1 {
		t.Fatalf("wheel down gave offset %d", s.TLOffset)
	}
	if ok, _ := s.wheel(t.Context(), panel.X+20, panel.Y+20, 0, 1); !ok || s.TLOffset != 0 {
		t.Fatalf("wheel up gave offset %d", s.TLOffset)
	}
	if ok, _ := s.wheel(t.Context(), 5, 5, 0, -1); ok {
		t.Fatal("a wheel outside the panel must pass through")
	}
}

// The engine adds a changed delay to the clock a running animation carries, so
// the delay of a running playhead must not change from one render to the next.
func TestPlayheadDelayStaysFixedWhileRunning(t *testing.T) {
	s := openDesktop(t)
	fire(t, s, "tl-expand")
	a, b, c := s.HeadCSS(), s.FillCSS(), s.OverCSS()
	time.Sleep(120 * time.Millisecond)
	if s.HeadCSS() != a || s.FillCSS() != b || s.OverCSS() != c {
		t.Fatal("a running playhead's animation changed between renders")
	}
}
