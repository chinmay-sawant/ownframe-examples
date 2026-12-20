//go:build !js

package main

import (
	"bytes"
	"context"
	"image/color"
	"image/png"
	"os"
	"testing"
)

func BenchmarkStudioInteraction(b *testing.B) {
	s, err := newStudio()
	if err != nil {
		b.Fatal(err)
	}
	ctx := context.Background()
	if err := s.page.Redraw(ctx); err != nil {
		b.Fatal(err)
	}
	left, ok := s.page.BoxByID("left")
	if !ok {
		b.Fatal("left button box missing")
	}
	right, ok := s.page.BoxByID("right")
	if !ok {
		b.Fatal("right button box missing")
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		box := left
		if i%2 != 0 {
			box = right
		}
		if err := s.page.Click(ctx, box.X+box.W/2, box.Y+box.H/2); err != nil {
			b.Fatal(err)
		}
	}
}

func TestPoster(t *testing.T) {
	s, err := newStudio()
	if err != nil {
		t.Fatal(err)
	}
	p := s.page
	if err = p.Redraw(t.Context()); err != nil {
		t.Fatal(err)
	}
	assertReplayable := func(stage string) {
		t.Helper()
		if d := p.Probe().Display(); d == nil || len(d.Ops) == 0 {
			t.Fatalf("%s display has no retained draw operations", stage)
		}
	}
	assertReplayable("startup")
	if b, ok := p.BoxByID("pick-Sun"); ok {
		if err := p.Edit().Hover(t.Context(), b.X+b.W/2, b.Y+b.H/2); err != nil {
			t.Fatal(err)
		}
		assertReplayable("hover")
	} else {
		t.Fatal("pick-Sun box missing")
	}
	pngBytes := func() []byte { return p.Probe().PNG() }
	if path := os.Getenv("OWN_DESIGN_PREVIEW"); path != "" {
		// The caller explicitly supplies this test artifact path.
		// #nosec G703
		if err = os.WriteFile(path, pngBytes(), 0600); err != nil {
			t.Fatal(err)
		}
	}
	pixel := func(data []byte, x, y int) color.Color {
		t.Helper()
		img, err := png.Decode(bytes.NewReader(data))
		if err != nil {
			t.Fatal(err)
		}
		return img.At(x, y)
	}
	click := func(id string) {
		t.Helper()
		for _, b := range p.Boxes() {
			if b.ID == id {
				if err := p.Click(t.Context(), b.X+b.W/2, b.Y+b.H/2); err != nil {
					t.Fatal(err)
				}
				return
			}
		}
		t.Fatal(id)
	}
	initial := pngBytes()
	// The orbit crosses the sun; clicking that overlap selects the orbit.
	click("art-Sun")
	assertReplayable("layer selection")
	if s.Active().Name != "Orbit" {
		t.Fatal("expected orbit above sun", s.Active())
	}
	click("pick-Moon")
	before := pngBytes()
	moon, ok := p.BoxByID("art-Moon")
	if !ok {
		t.Fatal("missing Moon")
	}
	x, y := int(moon.X+moon.W/2), int(moon.Y+moon.H/2)
	moonBefore := pixel(before, x, y)
	click("right")
	assertReplayable("position edit")
	click("cw")
	assertReplayable("rotation")
	click("fade")
	assertReplayable("opacity edit")
	click("iris")
	assertReplayable("color edit")
	if l := s.Active(); l.Name != "Moon" || l.X != 339 || l.Angle != 5 || l.Opacity != 90 || l.Color != "#8972fa" {
		t.Fatal(l)
	}
	after := pngBytes()
	if bytes.Equal(before, after) {
		t.Fatal("editing controls did not change rendered pixels")
	}
	if got := pixel(after, x, y); got == moonBefore {
		t.Fatalf("moon pixel did not change after moving and recoloring: before %v after %v", moonBefore, got)
	}
	click("pick-Sun")
	click("art-Moon")
	if s.Active().X != 339 {
		t.Fatal(s.Active())
	}
	click("reset")
	var moonLayer layer
	for _, l := range poster() {
		if l.Name == "Moon" {
			moonLayer = l
		}
	}
	if s.Active() != moonLayer {
		t.Fatal("reset did not restore original Moon layer", s.Active())
	}
	click("pick-Sun")
	if !bytes.Equal(initial, pngBytes()) {
		t.Fatal("reset did not restore original rendered poster")
	}
}

func TestDevToolsOption(t *testing.T) {
	on, err := newStudioOpts(true)
	must(t, err)
	if !on.page.Window().DevTools() {
		t.Fatal("devtools should be enabled when requested")
	}
	off, err := newStudio()
	must(t, err)
	if off.page.Window().DevTools() {
		t.Fatal("devtools should stay off by default for the library constructor")
	}
}
