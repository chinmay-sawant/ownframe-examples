//go:build !js

package main

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/chinmay-sawant/ownframe"
)

func setupStudio(t *testing.T) *Studio {
	t.Helper()
	s, err := newStudio()
	if err != nil {
		t.Fatal(err)
	}
	if err := s.page.Redraw(t.Context()); err != nil {
		t.Fatal(err)
	}
	return s
}

func clickID(t *testing.T, s *Studio, id string) {
	t.Helper()
	if err := s.onClick(t.Context(), ownframe.Box{ID: id}); err != nil {
		t.Fatal(err)
	}
}

func TestDeckModelAndTemplates(t *testing.T) {
	// SLIDES-01: Stable slide IDs, speaker notes, master layouts, title/chart/closing templates.
	d := buildDeckFromTheme("pro-dark")
	if len(d.Slides) < 4 {
		t.Fatalf("expected at least 4 starter slides, got %d", len(d.Slides))
	}
	seenIDs := map[string]bool{}
	seenMasters := map[string]bool{}
	for _, sl := range d.Slides {
		if sl.ID == "" {
			t.Fatal("slide has empty stable ID")
		}
		if seenIDs[sl.ID] {
			t.Fatalf("duplicate slide ID %q", sl.ID)
		}
		seenIDs[sl.ID] = true
		seenMasters[sl.MasterID] = true
		if sl.Notes == "" {
			t.Fatalf("slide %s missing speaker notes", sl.ID)
		}
	}
	for _, req := range []string{"title", "chart", "table", "closing"} {
		if !seenMasters[req] {
			t.Fatalf("missing required template master %q", req)
		}
	}
	// Verify default embedded PNG logo and hero frame exist.
	if !strings.HasPrefix(d.LogoData, "data:image/png;base64,") {
		t.Fatal("expected default embedded PNG logo data URI")
	}
	// Verify all preset themes build cleanly (Professional & Casual).
	for _, th := range themePresets {
		td := buildDeckFromTheme(th.ID)
		if len(td.Slides) == 0 || td.ThemeID != th.ID {
			t.Fatalf("theme %s failed to build", th.ID)
		}
	}
}

func TestThumbnailsNotesAndReload(t *testing.T) {
	// SLIDES-02: Select, duplicate, delete, reorder thumbnails; notes stay with slide after reload.
	s := setupStudio(t)
	origID := s.Deck.Slides[0].ID
	origNotes := "Unique note attached to slide-001"
	s.Deck.Slides[0].Notes = origNotes

	clickID(t, s, "slide-dup")
	if len(s.Deck.Slides) != 6 {
		t.Fatalf("expected 6 slides after dup, got %d", len(s.Deck.Slides))
	}
	if s.Deck.Slides[1].ID == origID {
		t.Fatal("duplicated slide must get a fresh stable ID")
	}

	// Reorder slide 0 down so it moves to index 1.
	clickID(t, s, "slide-thumb-0")
	clickID(t, s, "slide-down")
	if s.Deck.Slides[1].ID != origID || s.Deck.Slides[1].Notes != origNotes {
		t.Fatalf("expected slide %s and its notes at index 1 after reorder", origID)
	}

	// Delete the duplicated slide (index 0).
	clickID(t, s, "slide-thumb-0")
	clickID(t, s, "slide-del")
	if len(s.Deck.Slides) != 5 {
		t.Fatalf("expected 5 slides after delete, got %d", len(s.Deck.Slides))
	}

	// Save and reload deck JSON; verify notes stay bound to their stable slide ID.
	path := filepath.Join(t.TempDir(), "deck.json")
	if err := SaveDeckJSON(path, s.Deck); err != nil {
		t.Fatal(err)
	}
	reloaded, err := LoadDeckJSON(path)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, sl := range reloaded.Slides {
		if sl.ID == origID {
			found = true
			if sl.Notes != origNotes {
				t.Fatalf("notes lost after reload: got %q, want %q", sl.Notes, origNotes)
			}
		}
	}
	if !found {
		t.Fatalf("slide %s missing after reload", origID)
	}
}

func TestEditingTablesChartsMastersAndOverrides(t *testing.T) {
	// SLIDES-03, SLIDES-04: Drag/resize geometry, insert tables/charts, apply master keeping overrides.
	s := setupStudio(t)
	clickID(t, s, "add-el-chart")
	if s.ActiveElement().Kind != KindChart {
		t.Fatalf("expected inserted chart, got %s", s.ActiveElement().Kind)
	}
	clickID(t, s, "add-el-table")
	if s.ActiveElement().Kind != KindTable {
		t.Fatalf("expected inserted table, got %s", s.ActiveElement().Kind)
	}

	// Customize slide background (local override) and apply a different master layout.
	customBg := "linear-gradient(90deg, #ff0066, #3300ff)"
	s.ActiveSlide().Background = customBg
	s.ActiveSlide().OverrideBg = true

	// Override text on footer element.
	for i := range s.ActiveSlide().Elements {
		if s.ActiveSlide().Elements[i].ID == "footer" {
			s.ActiveSlide().Elements[i].Text = "Local Footer Override"
			s.ActiveSlide().Elements[i].OverrideText = true
		}
	}
	clickID(t, s, "master-closing")
	if s.ActiveSlide().MasterID != "closing" {
		t.Fatalf("expected master closing, got %s", s.ActiveSlide().MasterID)
	}
	if s.ActiveSlide().Background != customBg {
		t.Fatalf("master change overwrote local background override: got %q", s.ActiveSlide().Background)
	}
	for _, el := range s.ActiveSlide().Elements {
		if el.ID == "footer" && el.Text != "Local Footer Override" {
			t.Fatalf("master change overwrote local text override: got %q", el.Text)
		}
	}
}

func TestZoomAlignmentAndMultiObjectUndo(t *testing.T) {
	// SLIDES-05: Alignment at two zoom levels and undo of a multi-object move.
	for _, z := range []int{62, 125} {
		sx, sy := ScreenToStage(100, 50, 0, 0, z)
		px, py := StageToScreen(sx, sy, 0, 0, z)
		if px < 97 || px > 103 || py < 47 || py > 53 {
			t.Fatalf("zoom %d roundtrip drift: (%d,%d) -> (%.1f,%.1f)", z, sx, sy, px, py)
		}
	}

	s := setupStudio(t)
	sl := s.ActiveSlide()
	origX0, origY0 := sl.Elements[0].X, sl.Elements[0].Y
	origX1, origY1 := sl.Elements[1].X, sl.Elements[1].Y

	s.Selected = []int{0, 1}
	s.pushUndo()
	sl.MoveElements(s.Selected, 30, 20)
	if s.ActiveSlide().Elements[0].X != origX0+30 || s.ActiveSlide().Elements[1].Y != origY1+20 {
		t.Fatal("multi-object move did not shift both elements")
	}

	s.Undo()
	if s.ActiveSlide().Elements[0].X != origX0 || s.ActiveSlide().Elements[0].Y != origY0 ||
		s.ActiveSlide().Elements[1].X != origX1 || s.ActiveSlide().Elements[1].Y != origY1 {
		t.Fatal("undo did not restore both elements after multi-object move")
	}
}

func TestAnimationTimeline3DAndReducedMotion(t *testing.T) {
	// SLIDES-06, SLIDES-07, SLIDES-08: entrance/exit, steps, direction, composition, fill, 3D flip, motion paths, scrub & reduced motion.
	el := Element{
		ID: "hero", Name: "Hero", Kind: KindText,
		Opacity: 100, AnimPreset: "flip3d", AnimDelay: 100, AnimDuration: 600,
		AnimEasing: "steps(4, end)", AnimDirection: "normal", AnimFill: "both", AnimComposition: "add", AnimRepeat: 1,
	}
	css := elementAnimationCSS(el, false)
	for _, want := range []string{"backface-visibility:hidden", "steps(4, end)", "100ms", "600ms", "both", "animation-composition:add"} {
		if !strings.Contains(css, want) {
			t.Fatalf("expected %q in animation CSS: %s", want, css)
		}
	}

	// Start, midpoint, end frame comparison.
	startCSS := ScrubTransformCSS(el, 0, false)
	midCSS := ScrubTransformCSS(el, 400, false)
	endCSS := ScrubTransformCSS(el, 900, false)
	if startCSS == midCSS || midCSS == endCSS {
		t.Fatalf("expected distinct start/mid/end frames:\nstart=%s\nmid=%s\nend=%s", startCSS, midCSS, endCSS)
	}
	if !strings.Contains(midCSS, "perspective(900px)") || !strings.Contains(midCSS, "rotateY(") {
		t.Fatalf("expected 3D perspective flip in midCSS: %s", midCSS)
	}

	// Motion path with offset-distance.
	mp := Element{ID: "badge", Opacity: 100, AnimPreset: "motionarc", AnimDuration: 1000, AnimFill: "both", AnimRepeat: 1}
	mpCSS := ScrubTransformCSS(mp, 500, false)
	if !strings.Contains(mpCSS, "offset-distance:") {
		t.Fatalf("expected offset-distance in motion path CSS: %s", mpCSS)
	}

	// Reduced motion omits animations.
	if rm := elementAnimationCSS(el, true); rm != "" {
		t.Fatalf("expected empty CSS under reduced motion, got %q", rm)
	}
	if rm := ScrubTransformCSS(el, 400, true); rm != "" {
		t.Fatalf("expected empty scrub CSS under reduced motion, got %q", rm)
	}

	// Timeline UI controls (start/mid/end/reduced).
	s := setupStudio(t)
	clickID(t, s, "tl-start")
	if s.ScrubMs != 0 {
		t.Fatalf("expected scrub 0, got %d", s.ScrubMs)
	}
	clickID(t, s, "tl-mid")
	if s.ScrubMs <= 0 {
		t.Fatalf("expected scrub > 0 at midpoint, got %d", s.ScrubMs)
	}
	clickID(t, s, "tl-end")
	if s.ScrubMs != SlideTotalDurationMs(*s.ActiveSlide()) {
		t.Fatalf("expected scrub at end duration")
	}
	clickID(t, s, "toggle-reduced")
	if !s.ReducedMotion {
		t.Fatal("expected reduced motion enabled")
	}
}

func TestCustomLogoPNGSupport(t *testing.T) {
	// Verify custom PNG logo encoding and drop import.
	img := image.NewNRGBA(image.Rect(0, 0, 32, 32))
	for y := 0; y < 32; y++ {
		for x := 0; x < 32; x++ {
			img.SetNRGBA(x, y, color.NRGBA{R: 255, G: 80, B: 40, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	pngPath := filepath.Join(t.TempDir(), "custom-logo.png")
	if err := os.WriteFile(pngPath, buf.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}

	s := setupStudio(t)
	beforeCount := len(s.ActiveSlide().Elements)
	if err := s.onDrop(t.Context(), []ownframe.Drop{{Name: "custom-logo.png", Path: pngPath}}); err != nil {
		t.Fatal(err)
	}
	if len(s.ActiveSlide().Elements) != beforeCount+1 {
		t.Fatal("expected dropped PNG logo to be added to active slide")
	}
	if !strings.HasPrefix(s.Deck.LogoData, "data:image/png;base64,") {
		t.Fatal("expected Deck.LogoData to hold embedded PNG URI")
	}
}

func TestPresenterExportHTMLAndFrameTiming(t *testing.T) {
	// SLIDES-09: Fullscreen presenter, keyboard navigation, separate notes surface, Escape to return.
	s := setupStudio(t)
	clickID(t, s, "present-start")
	if !s.Presenting {
		t.Fatal("expected Presenting true")
	}
	_ = s.onKeyDown(t.Context(), "ArrowRight")
	if s.SlideIdx != 1 {
		t.Fatalf("expected slide 1 after ArrowRight, got %d", s.SlideIdx)
	}
	_ = s.onKeyDown(t.Context(), "n")
	if !s.ShowNotes {
		t.Fatal("expected separate presenter notes toggled on")
	}
	_ = s.onKeyDown(t.Context(), "Escape")
	if s.Presenting || s.ShowNotes {
		t.Fatal("expected Escape to exit presenter mode")
	}

	// SLIDES-10: Standalone HTML/CSS export excludes private speaker notes and editor controls.
	secret := "TOP_SECRET_SPEAKER_NOTE_98765"
	s.Deck.Slides[0].Notes = secret
	s.Deck.Slides[0].Elements[2].Text = "Safe <Title> & Deck"
	exported := ExportHTML(s.Deck)
	if strings.Contains(exported, secret) {
		t.Fatal("private speaker note leaked into standalone HTML export!")
	}
	if strings.Contains(exported, "id=\"export-video\"") {
		t.Fatal("editor controls leaked into standalone HTML export!")
	}
	if !strings.Contains(exported, "Safe &lt;Title&gt; &amp; Deck") {
		t.Fatal("user text was not HTML-escaped in export")
	}
	if !strings.Contains(exported, "perspective:900px") || !strings.Contains(exported, "backface-visibility:hidden") {
		t.Fatal("expected 3D perspective CSS in exported HTML")
	}

	// SLIDES-11: Measure frame times during repeated transitions.
	s.FrameTimesMs = nil
	for i := 0; i < 6; i++ {
		clickID(t, s, "slide-thumb-0")
		clickID(t, s, "slide-thumb-1")
	}
	if len(s.FrameTimesMs) < 12 {
		t.Fatalf("expected recorded frame times, got %d", len(s.FrameTimesMs))
	}
	var sum float64
	for _, ms := range s.FrameTimesMs {
		sum += ms
	}
	t.Logf("Average redraw frame time over %d transitions: %.2f ms", len(s.FrameTimesMs), sum/float64(len(s.FrameTimesMs)))
}

func TestFFmpegVideoExport(t *testing.T) {
	ff, err := FindFFmpeg()
	if err != nil {
		t.Skipf("ffmpeg unavailable: %v", err)
	}
	t.Logf("Using FFmpeg: %s", ff)
	d := buildDeckFromTheme("pro-dark")
	out := filepath.Join(t.TempDir(), "test-slides.mp4")
	frames, err := ExportVideo(context.Background(), d, VideoExportOptions{
		OutputPath: out,
		FPS:        6,
		HoldMs:     200,
		MaxSlides:  1, // keep test fast while encoding real animated H.264 MP4 frames
	})
	if err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(out)
	if err != nil {
		t.Fatal(err)
	}
	if frames < 5 || info.Size() < 1024 {
		t.Fatalf("unexpected video output: frames=%d size=%d bytes", frames, info.Size())
	}
	t.Logf("Exported real MP4: %d frames, %d bytes -> %s", frames, info.Size(), out)
}

func TestStudioScreenshot(t *testing.T) {
	out := os.Getenv("OWN_SLIDES_SHOT")
	if out == "" {
		t.Skip("set OWN_SLIDES_SHOT=/path.png to capture UI screenshot")
	}
	s := setupStudio(t)
	if err := s.page.Redraw(t.Context()); err != nil {
		t.Fatal(err)
	}
	data := s.page.Probe().PNG()
	if len(data) == 0 {
		t.Fatal("empty PNG from OwnFrame Probe")
	}
	if err := os.WriteFile(out, data, 0o600); err != nil { //nolint:gosec // reason: dev-only screenshot dump to the path the developer names in OWN_SLIDES_SHOT.
		t.Fatal(err)
	}
	t.Logf("Saved UI screenshot: %d bytes -> %s", len(data), out)
}

func TestProfilePresent(t *testing.T) {
	s := setupStudio(t)
	// Measure normal editor redraw
	t0 := time.Now()
	if err := s.page.Redraw(t.Context()); err != nil {
		t.Fatal(err)
	}
	t.Logf("Editor redraw: %v, stats=%+v", time.Since(t0), s.page.Probe().Stats())

	// Click Present via real BoxByID + Click
	b, ok := s.page.BoxByID("present-start")
	if !ok {
		t.Fatal("missing present-start box")
	}
	t.Logf("present-start box: %+v", b)
	t1 := time.Now()
	if err := s.page.Click(t.Context(), b.X+b.W/2, b.Y+b.H/2); err != nil {
		t.Fatal(err)
	}
	t.Logf("Click(present-start) took: %v, Presenting=%v, stats=%+v", time.Since(t1), s.Presenting, s.page.Probe().Stats())

	if err := s.page.Redraw(t.Context()); err != nil {
		t.Fatal(err)
	}
	t.Logf("Presenter redraw after click: %v, motion=%+v", time.Since(t1), s.page.Probe().Motion())

	if out := os.Getenv("OWN_SLIDES_PRESENT_SHOT"); out != "" {
		if err := os.WriteFile(out, s.page.Probe().PNG(), 0o600); err != nil { //nolint:gosec // reason: dev-only screenshot dump to the path the developer names in OWN_SLIDES_PRESENT_SHOT.
			t.Fatal(err)
		}
		t.Logf("Saved presenter screenshot: %s", out)
	}
}

func TestPresenterArrowKeysAndPrevNext(t *testing.T) {
	s := setupStudio(t)
	clickID(t, s, "present-start")
	if !s.Presenting || s.SlideIdx != 0 {
		t.Fatalf("expected presenting slide 0, got presenting=%v idx=%d", s.Presenting, s.SlideIdx)
	}
	// Verify OwnFrame lowercase key names work
	if err := s.onKeyDown(t.Context(), "right"); err != nil {
		t.Fatal(err)
	}
	if s.SlideIdx != 1 {
		t.Fatalf("expected 'right' key to advance to slide 1, got %d", s.SlideIdx)
	}
	if err := s.onKeyDown(t.Context(), "left"); err != nil {
		t.Fatal(err)
	}
	if s.SlideIdx != 0 {
		t.Fatalf("expected 'left' key to return to slide 0, got %d", s.SlideIdx)
	}
	// Verify Prev / Next button clicks
	clickID(t, s, "present-next")
	if s.SlideIdx != 1 {
		t.Fatalf("expected present-next to advance to slide 1, got %d", s.SlideIdx)
	}
	clickID(t, s, "present-prev")
	if s.SlideIdx != 0 {
		t.Fatalf("expected present-prev to return to slide 0, got %d", s.SlideIdx)
	}
	// Verify lowercase 'esc' exits presenter mode
	if err := s.onKeyDown(t.Context(), "esc"); err != nil {
		t.Fatal(err)
	}
	if s.Presenting {
		t.Fatal("expected 'esc' key to exit presenter mode")
	}
}

func TestAllSlidesScreenshots(t *testing.T) {
	dir := os.Getenv("OWN_SLIDES_ALL_DIR")
	if dir == "" {
		t.Skip("set OWN_SLIDES_ALL_DIR=/tmp to capture all slides")
	}
	s := setupStudio(t)
	clickID(t, s, "present-start")
	for i := range s.Deck.Slides {
		s.SlideIdx = i
		s.page.SetData(s)
		if err := s.page.Redraw(t.Context()); err != nil {
			t.Fatal(err)
		}
		out := filepath.Join(dir, s.Deck.Slides[i].ID+".png")
		if err := os.WriteFile(out, s.page.Probe().PNG(), 0o600); err != nil { //nolint:gosec // reason: dev-only screenshot dump into the directory the developer names in OWN_SLIDES_ALL_DIR.
			t.Fatal(err)
		}
		t.Logf("Captured slide %d (%s) -> %s", i+1, s.Deck.Slides[i].Title, out)
	}
}

func TestSmoothDragResizeRotate(t *testing.T) {
	s := setupStudio(t)
	s.Selected = []int{2}
	orig := s.ActiveSlide().Elements[2]

	// 1px smooth move (no snap jump when SnapEnabled is false by default)
	ok, err := s.onDragStart(t.Context(), ownframe.Box{ID: "el-2"})
	if err != nil || !ok {
		t.Fatalf("expected el-2 draggable, ok=%v err=%v", ok, err)
	}
	if err := s.onDragMove(t.Context(), 12, 6); err != nil {
		t.Fatal(err)
	}
	if err := s.onDragEnd(t.Context()); err != nil {
		t.Fatal(err)
	}
	moved := s.ActiveSlide().Elements[2]
	if moved.X <= orig.X || moved.Y <= orig.Y {
		t.Fatalf("expected smooth move > (%d,%d), got (%d,%d)", orig.X, orig.Y, moved.X, moved.Y)
	}

	// Smooth resize
	ok, err = s.onDragStart(t.Context(), ownframe.Box{ID: "handle-resize"})
	if err != nil || !ok {
		t.Fatalf("expected handle-resize draggable, ok=%v err=%v", ok, err)
	}
	if err := s.onDragMove(t.Context(), 20, 15); err != nil {
		t.Fatal(err)
	}
	if err := s.onDragEnd(t.Context()); err != nil {
		t.Fatal(err)
	}
	resized := s.ActiveSlide().Elements[2]
	if resized.W <= orig.W || resized.H <= orig.H {
		t.Fatalf("expected smooth resize > (%d,%d), got (%d,%d)", orig.W, orig.H, resized.W, resized.H)
	}

	// Smooth rotation
	ok, err = s.onDragStart(t.Context(), ownframe.Box{ID: "handle-rotate"})
	if err != nil || !ok {
		t.Fatalf("expected handle-rotate draggable, ok=%v err=%v", ok, err)
	}
	if err := s.onDragMove(t.Context(), 15, 15); err != nil {
		t.Fatal(err)
	}
	if err := s.onDragEnd(t.Context()); err != nil {
		t.Fatal(err)
	}
	rotated := s.ActiveSlide().Elements[2]
	if rotated.Angle == orig.Angle {
		t.Fatalf("expected rotation change from %d, still %d", orig.Angle, rotated.Angle)
	}
}

func TestExportButtonsEndToEnd(t *testing.T) {
	s := setupStudio(t)
	tmp := t.TempDir()
	s.ExportDir = tmp
	s.DeckPath = filepath.Join(tmp, "deck.json")

	// 1. Click Save button via real hit-testing
	bSave, ok := s.page.BoxByID("save-deck")
	if !ok {
		t.Fatal("missing save-deck box")
	}
	if err := s.page.Click(t.Context(), bSave.X+bSave.W/2, bSave.Y+bSave.H/2); err != nil {
		t.Fatal(err)
	}
	t.Logf("After Save: status=%q exports=%d", s.Status, len(s.Exports))

	// 2. Click HTML export button via real hit-testing
	bHTML, ok := s.page.BoxByID("export-html")
	if !ok {
		t.Fatal("missing export-html box")
	}
	if err := s.page.Click(t.Context(), bHTML.X+bHTML.W/2, bHTML.Y+bHTML.H/2); err != nil {
		t.Fatal(err)
	}
	t.Logf("After Export HTML: status=%q tab=%q exports=%d", s.Status, s.InspectorTab, len(s.Exports))

	// 3. Click Export MP4 button via real hit-testing (all 5 slides!)
	bMP4, ok := s.page.BoxByID("export-video")
	if !ok {
		t.Fatal("missing export-video box")
	}
	if err := s.page.Click(t.Context(), bMP4.X+bMP4.W/2, bMP4.Y+bMP4.H/2); err != nil {
		t.Fatal(err)
	}
	t.Logf("After Export MP4: status=%q tab=%q exports=%d", s.Status, s.InspectorTab, len(s.Exports))
	if !strings.Contains(s.Status, "Exported MP4") {
		t.Fatalf("MP4 export failed: %s", s.Status)
	}
}

func TestPresetGalleryAtMinimumSize(t *testing.T) {
	s := setupStudio(t)
	s.page.SetSize(minWinWidth, minWinHeight)
	s.page.SetData(s)
	if err := s.page.Redraw(t.Context()); err != nil {
		t.Fatal(err)
	}
	press := func(id string) {
		t.Helper()
		b, ok := s.page.BoxByID(id)
		if !ok || b.X < 0 || b.Y < 0 || b.X+b.W > minWinWidth || b.Y+b.H > minWinHeight {
			t.Fatalf("%s missing or clipped: %+v", id, b)
		}
		if err := s.page.Click(t.Context(), b.X+b.W/2, b.Y+b.H/2); err != nil {
			t.Fatal(err)
		}
		if err := s.page.Redraw(t.Context()); err != nil {
			t.Fatal(err)
		}
	}
	if b, ok := s.page.BoxByID("stage"); !ok || b.X < 196 || b.X+b.W > minWinWidth-274 {
		t.Fatalf("stage clipped: %+v", b)
	}
	for _, id := range []string{"zoom-fit", "toggle-grid", "toggle-snap", "slide-del", "slide-down", "present-start", "tab-motion", "align-middle"} {
		b, ok := s.page.BoxByID(id)
		if !ok || b.W <= 0 || b.H <= 0 || b.X < 0 || b.X+b.W > minWinWidth || b.Y < 0 || b.Y+b.H > minWinHeight {
			t.Fatalf("control %s missing or clipped: %+v", id, b)
		}
	}
	s.Deck.Slides[0].Notes = "Retain this note"
	press("tab-presets")
	press("theme-casual-sky")
	if s.Deck.ThemeID != "casual-sky" {
		t.Fatal("preset was not applied")
	}
	press("undo")
	if s.Deck.ThemeID != "pro-dark" || s.Deck.Slides[0].Notes != "Retain this note" {
		t.Fatal("undo lost previous deck")
	}
}

func TestInspectorButtonsAndChartValues(t *testing.T) {
	s := setupStudio(t)
	press := func(id string) {
		t.Helper()
		b, ok := s.page.BoxByID(id)
		if !ok {
			t.Fatalf("missing %s", id)
		}
		if err := s.page.Click(t.Context(), b.X+b.W/2, b.Y+b.H/2); err != nil {
			t.Fatal(err)
		}
		if err := s.page.Redraw(t.Context()); err != nil {
			t.Fatal(err)
		}
	}
	press("el-lock")
	if !s.ActiveElement().Locked {
		t.Fatal("lock button did not lock the layer")
	}
	press("el-lock")
	press("el-hide")
	if !s.ActiveElement().Hidden {
		t.Fatal("hide button did not hide the layer")
	}
	press("el-hide")
	before := len(s.ActiveSlide().Elements)
	press("el-delete")
	if len(s.ActiveSlide().Elements) != before-1 {
		t.Fatal("delete button did not remove one layer")
	}
	press("undo")
	clickID(t, s, "slide-thumb-1")
	clickID(t, s, "el-2")
	if err := s.page.Redraw(t.Context()); err != nil {
		t.Fatal(err)
	}
	f := s.page.Form()
	if f.FormValue("el-text") != s.ActiveElement().Text || f.FormValue("el-w") != "500" {
		t.Fatal("chart inspector retained the previous layer")
	}
	f.SetFormValue("datum-0", "81")
	if err := s.onChange(t.Context(), ownframe.Box{ID: "datum-0"}); err != nil {
		t.Fatal(err)
	}
	if s.ActiveElement().ChartBars[0].Value != 81 {
		t.Fatal("chart value not updated")
	}
	clickID(t, s, "undo")
	if s.ActiveElement().ChartBars[0].Value != 42 {
		t.Fatal("undo lost the original chart value")
	}
	clickID(t, s, "toggle-reduced")
	clickID(t, s, "tl-replay")
	if s.Playing || !s.ReducedMotion {
		t.Fatal("replay overrode reduced motion")
	}
}

func TestDataVisualsAndMotion(t *testing.T) {
	chart := buildDeckFromTheme("pro-light").Slides[1]
	donut := chart.Elements[3]
	donut.ChartBars = []ChartBar{{Label: "A & B", Value: 3}, {Label: "C", Value: 1}}
	markup := renderElementHTML(donut, 100, -1, true)
	if !strings.Contains(markup, "75%") || !strings.Contains(markup, "25%") || !strings.Contains(markup, "A &amp; B") || strings.Contains(markup, "animation:") {
		t.Fatal(markup)
	}
	donut.ChartBars = nil
	if !strings.Contains(renderElementHTML(donut, 100, -1, false), "No data") {
		t.Fatal("missing empty state")
	}
	bar := chart.Elements[2]
	mid := renderElementHTML(bar, 100, 420, false)
	if !strings.Contains(mid, "scaleY(0.0000)") || strings.Count(mid, "scaleY(0.0000)") == len(bar.ChartBars) {
		t.Fatal("bars failed to stagger")
	}
	end := renderElementHTML(bar, 100, SlideTotalDurationMs(chart), false)
	if strings.Count(end, "scaleY(1.0000)") != len(bar.ChartBars) {
		t.Fatal("bars did not settle")
	}
}

func TestTimelineScrubber(t *testing.T) {
	s := setupStudio(t)
	b, ok := s.page.BoxByID("tl-scrub")
	if !ok {
		t.Fatal("missing scrubber")
	}
	if err := s.page.Click(t.Context(), b.X+b.W/4, b.Y+b.H/2); err != nil {
		t.Fatal(err)
	}
	if s.ScrubMs < 200 || s.ScrubMs > 400 {
		t.Fatalf("quarter click: %dms", s.ScrubMs)
	}

	if ok, err := s.onDragStart(t.Context(), ownframe.Box{ID: "seek-8"}); !ok || err != nil {
		t.Fatalf("drag start: %v, %v", ok, err)
	}
	if err := s.onDragMove(t.Context(), float64(b.W)/2, 0); err != nil {
		t.Fatal(err)
	}
	if s.ScrubMs != s.TotalAnimMs()*3/4 || len(s.undo) != 0 {
		t.Fatalf("seek: %dms, undo entries: %d", s.ScrubMs, len(s.undo))
	}
	if err := s.onDragEnd(t.Context()); err != nil {
		t.Fatal(err)
	}
	for i, slide := range s.Deck.Slides {
		s.SlideIdx = i
		s.Selected = nil
		for _, ms := range []int{0, 320, 650, SlideTotalDurationMs(slide)} {
			s.ScrubMs = ms
			s.page.SetData(s)
			if err := s.page.Redraw(t.Context()); err != nil {
				t.Fatalf("%s at %dms: %v", slide.Title, ms, err)
			}
		}
	}
}
