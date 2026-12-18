//go:build !js

package main

import (
	"math"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/chinmay-sawant/ownframe"
)

// fire runs a control by id, for rows that sit below the fold of a scroll box.
func fire(t *testing.T, s *studio, id string) {
	t.Helper()
	must(t, s.click(t.Context(), ownframe.Box{ID: id}))
}

// stripEffects removes the starter poster's built-in effects so a test starts
// from layers with no animation.
func stripEffects(s *studio) {
	for i := range s.Layers {
		l := &s.Layers[i]
		l.Anim, l.Ease, l.Speed, l.Delay, l.Repeat, l.Alt = "", "", 0, 0, 0, false
	}
	s.Playing, s.Paused = false, false
	s.refresh()
}

func openDesktop(t *testing.T) *studio {
	t.Helper()
	s := setup(t)
	dir := t.TempDir()
	must(t, s.openProject(dir, ""))
	must(t, s.page.Redraw(t.Context()))
	return s
}

func TestLibrarySearchAndInsert(t *testing.T) {
	s := openDesktop(t)
	click(t, s, "library")
	if !s.Library || s.FilesOpen {
		t.Fatal("library should replace the explorer")
	}
	s.LibQuery = "toggle"
	s.refresh()
	must(t, s.page.Redraw(t.Context()))
	if rows := s.LibraryRows(); len(rows) != 1 || rows[0].ID != "lib-Toggle" {
		t.Fatalf("search rows %+v", rows)
	}
	before := len(s.Layers)
	dragTo(t, s, "lib-Toggle", box(t, s, "board").X+120, box(t, s, "board").Y+120)
	if len(s.Layers) != before+3 || !s.Active().Group || s.Layers[len(s.Layers)-1].Depth != 1 {
		t.Fatalf("toggle did not insert a group: %d layers", len(s.Layers))
	}
	click(t, s, "files")
	if s.Library || !s.FilesOpen {
		t.Fatal("explorer should replace the library")
	}
}

func TestEveryComponentInserts(t *testing.T) {
	s := openDesktop(t)
	for _, c := range catalog {
		n := len(s.Layers)
		s.insert(c.Kind, 10, 10)
		if len(s.Layers) <= n {
			t.Fatal("no layer for", c.Kind)
		}
	}
	data := s.document()
	if _, err := parseDocument(data); err != nil {
		t.Fatal(err)
	}
}

func TestAnimationRoundTrip(t *testing.T) {
	s := openDesktop(t)
	stripEffects(s)
	click(t, s, "tab-motion")
	fire(t, s, "anim-bounce")
	fire(t, s, "anim-fade")
	fire(t, s, "speed-inc")
	fire(t, s, "delay-inc")
	fire(t, s, "delay-inc")
	fire(t, s, "repeat-next")
	fire(t, s, "alt")
	fire(t, s, "ease-in-out")
	click(t, s, "tab-style")
	click(t, s, "fx-soft")
	l := s.Active()
	if l.Anim != "bounce,fade" || l.speed() != defaultSpeed+speedStep || l.DelayMS() != 200 || l.Repeat != 1 || !l.Alt || l.Ease != "in-out" || !strings.Contains(l.Extra, "box-shadow") {
		t.Fatalf("effects not applied: %+v", l)
	}
	data := string(s.document())
	for _, want := range []string{"@keyframes own-bounce", "@keyframes own-fade", `data-anim="bounce,fade"`, `data-repeat="1"`, `data-alt="true"`} {
		if !strings.Contains(data, want) {
			t.Fatal("export is missing", want)
		}
	}
	sheets, err := parseDocument([]byte(data))
	if err != nil {
		t.Fatal(err)
	}
	got := sheets[0].Layers[s.Selected]
	if got.Anim != l.Anim || got.speed() != l.speed() || got.DelayMS() != 200 || got.Repeat != 1 || !got.Alt || got.Ease != "in-out" {
		t.Fatalf("reload lost the animation: %+v", got)
	}
	fire(t, s, "anim-bounce")
	if s.Active().Anim != "fade" {
		t.Fatal("clicking an active effect should switch it off:", s.Active().Anim)
	}
	fire(t, s, "anim-none")
	if s.Active().Anim != "" {
		t.Fatal("animation not removed")
	}
}

func TestEffectsPlayAndStack(t *testing.T) {
	s := openDesktop(t)
	stripEffects(s)
	click(t, s, "tab-motion")
	if s.Playing {
		t.Fatal("should not play before an effect is chosen")
	}
	fire(t, s, "anim-bounce")
	fire(t, s, "anim-fade")
	if !s.Playing || s.Paused {
		t.Fatal("choosing an effect should start the preview")
	}
	if got := s.Active().ActiveNames(); got != "Bounce  +  Fade in" {
		t.Fatalf("active list %q", got)
	}
	s.refresh()
	must(t, s.page.Redraw(t.Context()))
	anims := box(t, s, "art-"+s.Active().Name).Animations
	if len(anims) != 2 || anims[0].Name != "own-bounce" || anims[1].Name != "own-fade" || anims[0].PlayState != "running" {
		t.Fatalf("engine should run both effects: %+v", anims)
	}
	click(t, s, "fx-play")
	if !s.Paused {
		t.Fatal("play button should pause")
	}
	click(t, s, "fx-stop")
	if s.Playing {
		t.Fatal("stop did not stop")
	}
	s.Reduced = true
	fire(t, s, "anim-pulse")
	if s.Playing {
		t.Fatal("reduced motion must keep the preview off")
	}
}

func TestContextMenuIsAppSpecific(t *testing.T) {
	s := openDesktop(t)
	labels := func(id string) string {
		var out []string
		for _, r := range s.page.ContextMenuFor(id) {
			out = append(out, r.Label)
		}
		return strings.Join(out, "|")
	}
	if m := labels("art-" + s.Active().Name); !strings.Contains(m, "Duplicate layer") || strings.Contains(m, "Select All") {
		t.Fatal("layer menu:", m)
	}
	if m := labels("board"); !strings.Contains(m, "Add component") || !strings.Contains(m, "Save HTML") {
		t.Fatal("canvas menu:", m)
	}
	if m := labels("css"); !strings.Contains(m, "Paste") {
		t.Fatal("text fields keep the edit menu:", m)
	}
	name := s.Active().Name
	n := len(s.Layers)
	s.page.ContextMenuFor("art-" + name)
	must(t, s.page.MenuAction(t.Context(), "ctx-remove"))
	if len(s.Layers) != n-1 {
		t.Fatal("menu action did not delete the layer")
	}
}

func TestRecentComponents(t *testing.T) {
	s := openDesktop(t)
	click(t, s, "library")
	for _, k := range []string{"Card", "Star", "Card", "Alert", "Badge", "Link", "Input"} {
		s.insert(k, 10, 10)
	}
	rows := s.RecentRows()
	if len(rows) != recentMax || rows[0].ID != "rec-Input" || rows[len(rows)-1].ID == "rec-Star" {
		t.Fatalf("recent rows %+v", rows)
	}
	s.refresh()
	must(t, s.page.Redraw(t.Context()))
	before := len(s.Layers)
	click(t, s, "rec-Alert")
	if len(s.Layers) != before+1 || s.recent[0] != "Alert" {
		t.Fatal("recent row did not insert and move to the top")
	}
	s.LibQuery = "star"
	if s.RecentRows() != nil {
		t.Fatal("search should hide recents")
	}
}

func TestEveryPresetExportsAndStyles(t *testing.T) {
	page, err := os.ReadFile("studio.html")
	must(t, err)
	s := openDesktop(t)
	for _, p := range presets {
		if !strings.Contains(string(page), "@keyframes own-"+p.ID+"{") {
			t.Fatal("studio.html is missing keyframes for", p.ID)
		}
		fire(t, s, "anim-none")
		fire(t, s, "anim-"+p.ID)
		if s.Active().Anim != p.ID {
			t.Fatal("preset not applied", p.ID)
		}
		if _, err := parseDocument(s.document()); err != nil {
			t.Fatal(p.ID, err)
		}
	}
}

func TestPresetListScrolls(t *testing.T) {
	s := openDesktop(t)
	click(t, s, "tab-motion")
	if len(s.Presets()) != animRows || s.Presets()[0].ID != "anim-none" {
		t.Fatal("first window wrong")
	}
	list := box(t, s, "anims")
	for range 3 {
		if ok, err := s.wheel(t.Context(), list.X+10, list.Y+10, 0, -1); err != nil || !ok {
			t.Fatal("wheel over the list should be consumed", err)
		}
	}
	if s.AnimOffset != 3 || s.Presets()[0].ID != "anim-slide" {
		t.Fatalf("offset %d first %s", s.AnimOffset, s.Presets()[0].ID)
	}
	if ok, _ := s.wheel(t.Context(), 5, 5, 0, 1); ok {
		t.Fatal("wheel outside the list must pass through")
	}
	must(t, s.page.Redraw(t.Context()))
	for range 5 {
		click(t, s, "anims-down")
	}
	if last := len(presets) + 1 - animRows; s.AnimOffset != last {
		t.Fatalf("offset %d want %d", s.AnimOffset, last)
	}
	click(t, s, "anims-up")
	if s.AnimOffset >= len(presets)+1-animRows {
		t.Fatal("up did not scroll back")
	}
	click(t, s, s.Presets()[2].ID)
	if s.Active().Anim == "" {
		t.Fatal("visible preset row should apply")
	}
}

func TestPlayWithoutEffectsDoesNotFlicker(t *testing.T) {
	s := openDesktop(t)
	stripEffects(s)
	click(t, s, "tab-motion")
	click(t, s, "fx-play")
	must(t, s.page.Redraw(t.Context()))
	for _, l := range s.Layers {
		if a := box(t, s, "art-"+l.Name).Animations; len(a) != 0 {
			t.Fatalf("%s runs %d animation(s) though no effect was chosen", l.Name, len(a))
		}
	}
	if s.Playing {
		t.Fatal("play with no effects should not start")
	}
	// Only the layer that has an effect animates; the others stay still.
	fire(t, s, "anim-fade")
	s.refresh()
	must(t, s.page.Redraw(t.Context()))
	for i, l := range s.Layers {
		want := 0
		if i == s.Selected {
			want = 1
		}
		if a := box(t, s, "art-"+l.Name).Animations; len(a) != want {
			t.Fatalf("%s runs %d animation(s), want %d", l.Name, len(a), want)
		}
	}
}

func TestClearAllAndClearAllExcept(t *testing.T) {
	s := openDesktop(t)
	stripEffects(s)
	click(t, s, "tab-motion")
	fire(t, s, "anim-bounce")
	fire(t, s, "anim-fade")
	fire(t, s, "anim-spin")
	s.refresh()
	must(t, s.page.Redraw(t.Context()))
	click(t, s, "fx-keep")
	if !s.KeepOnly {
		t.Fatal("keep-only should arm")
	}
	fire(t, s, "anim-fade")
	if s.Active().Anim != "fade" || s.KeepOnly {
		t.Fatalf("expected only fade, got %q (armed %v)", s.Active().Anim, s.KeepOnly)
	}
	// Disarms when another control is used first.
	fire(t, s, "anim-bounce")
	click(t, s, "fx-keep")
	fire(t, s, "speed-inc")
	if s.KeepOnly {
		t.Fatal("using another control should disarm keep-only")
	}
	fire(t, s, "anim-spin")
	if s.Active().Anim != "fade,bounce,spin" {
		t.Fatalf("disarmed click should stack, got %q", s.Active().Anim)
	}
	s.refresh()
	must(t, s.page.Redraw(t.Context()))
	click(t, s, "fx-clear")
	if s.Active().Anim != "" || s.Playing {
		t.Fatalf("clear all left %q (playing %v)", s.Active().Anim, s.Playing)
	}
	// Undo brings the stack back.
	must(t, s.page.Edit().Undo(t.Context()))
	if s.Active().Anim != "fade,bounce,spin" {
		t.Fatalf("undo restored %q", s.Active().Anim)
	}
}

func TestStarterPosterAnimatesByDefault(t *testing.T) {
	s := openDesktop(t)
	if !s.Playing {
		t.Fatal("the starter should be playing without any click")
	}
	want := map[string]string{"Sun": "breathe", "Moon": "orbitfront", "MoonBack": "orbitback", "Title": "fadeup", "Heading": "slide", "Date": "fadeup"}
	moving := 0
	for _, l := range s.Layers {
		if w, ok := want[l.Name]; ok && l.Anim != w {
			t.Fatalf("%s has %q, want %q", l.Name, l.Anim, w)
		}
		if l.Name == "Orbit" && l.Anim != "" {
			t.Fatal("the rotated orbit bar must not animate its transform")
		}
		if l.Name == "Track" {
			t.Fatal("the starter must not draw a separate orbit ring")
		}
	}
	must(t, s.page.Redraw(t.Context()))
	for _, l := range s.Layers {
		if len(box(t, s, "art-"+l.Name).Animations) > 0 {
			moving++
		}
	}
	if moving != len(want)+5 { // the five title letters wave on their own
		t.Fatalf("%d layers run animations, want %d", moving, len(want)+5)
	}
	moon := box(t, s, "art-Moon").Animations[0]
	if moon.Name != "own-orbitfront" || moon.DurationMS != 12000 || !moon.IterationInfinite {
		t.Fatalf("moon should orbit forever: %+v", moon)
	}
	if _, err := parseDocument(s.document()); err != nil {
		t.Fatal("starter with effects must round-trip:", err)
	}
	// Reduce motion still wins.
	fire(t, s, "reduced")
	if s.Playing {
		t.Fatal("reduce motion must stop the starter animations")
	}
}

func TestOrbitKeyframesMatchPage(t *testing.T) {
	page, err := os.ReadFile("studio.html")
	must(t, err)
	for _, p := range hiddenPresets {
		if want := "@keyframes own-" + p.ID + "{" + p.Frames + "}"; !strings.Contains(string(page), want) {
			t.Fatalf("studio.html keyframes for %s drifted from orbitFrames", p.ID)
		}
		for _, listed := range presets {
			if listed.ID == p.ID {
				t.Fatal("internal preset leaked into the list", p.ID)
			}
		}
		if _, ok := findPreset(p.ID); !ok {
			t.Fatal("saved files must be able to use", p.ID)
		}
	}
	// Neighbouring stops must differ, or the engine skips the visibility track.
	for _, front := range []bool{true, false} {
		ops := regexp.MustCompile(`opacity:([0-9.]+)\}`).FindAllStringSubmatch(orbitFrames(front), -1)
		for i := 1; i < len(ops); i++ {
			if ops[i][1] == ops[i-1][1] {
				t.Fatalf("stops %d and %d share opacity %s; the engine would skip the track", i-1, i, ops[i][1])
			}
		}
	}
}

// The engine builds an animation from matrices, so a spin needs quarter-turn
// stops; a bare 0 to 360 degree spin is the identity and never moves.
func TestSpinActuallyRotates(t *testing.T) {
	s := openDesktop(t)
	stripEffects(s)
	i := s.find("art-Moon")
	s.Layers[i].Anim, s.Layers[i].Speed, s.Layers[i].Ease = "spin", 1200, "linear"
	s.Playing = true
	s.refresh()
	must(t, s.page.Redraw(t.Context()))
	must(t, s.page.Testing().Tick(t.Context()))
	time.Sleep(450 * time.Millisecond)
	must(t, s.page.Testing().Tick(t.Context()))
	must(t, s.page.Testing().Tick(t.Context())) // the first may repaint the playhead
	b := box(t, s, "art-Moon")
	d := s.page.Probe().Display()
	for k := range d.Ops {
		op := &d.Ops[k]
		if op.G > 0.8 && slices.Contains(b.OperationIDs, op.ID) {
			if m := op.Transform(); math.Abs(m.B) < 0.2 {
				t.Fatalf("spin did not rotate: %+v", m)
			}
			return
		}
	}
	t.Fatal("no moon fill operation")
}

// Form controls are drawn on a solid white tile so a coloured canvas does not
// show through the gaps around a checkbox, toggle, bar or slider.
func TestFormControlsHaveSolidBacking(t *testing.T) {
	for _, kind := range []string{"Checkbox", "Radio", "Toggle", "Progress", "Slider", "Rating"} {
		s := openDesktop(t)
		s.Layers = nil
		s.insert(kind, 20, 20)
		if len(s.Layers) == 0 {
			t.Fatal(kind, "did not insert")
		}
		back := s.Layers[0]
		if !back.Group || back.Color != "#ffffff" || back.Radius == 0 || len(s.Layers) < 2 {
			t.Fatalf("%s backing %+v", kind, back)
		}
		for _, part := range s.Layers[1:] {
			if part.X < 0 || part.Y < 0 || part.X+part.W > back.W || part.Y+part.H > back.H {
				t.Fatalf("%s part %s (%d,%d %dx%d) sticks out of its %dx%d tile", kind, part.Name, part.X, part.Y, part.W, part.H, back.W, back.H)
			}
		}
	}
}
