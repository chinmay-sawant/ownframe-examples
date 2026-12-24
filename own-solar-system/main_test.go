//go:build !js

package main

import (
	"bytes"
	"image"
	"image/png"
	"math"
	"testing"
	"time"
)

func TestOrbitsKeepRealPeriods(t *testing.T) {
	for i := 1; i < len(bodies); i++ {
		if d := math.Abs(turn(i, 100+bodies[i].PeriodDays) - turn(i, 100)); d > 1e-9 && d < 1-1e-9 {
			t.Errorf("%s does not repeat after one period: %v", bodies[i].Name, d)
		}
	}
}

func TestPickPauseFollow(t *testing.T) {
	a, err := newApp(false, false)
	if err != nil {
		t.Fatal(err)
	}
	clock := time.Now()
	a.now = func() time.Time { return clock }
	a.page.SetSize(1920, 1080)
	settle := func() {
		for range 3 {
			a.refresh()
			if err := a.page.Redraw(t.Context()); err != nil {
				t.Fatal(err)
			}
			if err := a.page.Testing().Tick(t.Context()); err != nil {
				t.Fatal(err)
			}
		}
		if m := a.page.Probe().Motion(); m.LastError != "" || len(m.Gaps) > 0 {
			t.Fatalf("motion: %q %v", m.LastError, m.Gaps)
		}
	}
	settle()
	stage, ok := a.page.BoxByID("stage")
	if !ok || stage.W < 1000 {
		t.Fatalf("stage %v", stage)
	}

	// A click on a moving planet selects it.
	clock = clock.Add(3 * time.Second)
	p := a.position(5, a.days())
	if _, err := a.press(t.Context(), stage, stage.X+p.x, stage.Y+p.y); err != nil {
		t.Fatal(err)
	}
	if a.selected != 5 {
		t.Fatalf("selected %d, want Jupiter", a.selected)
	}

	a.act("play")
	days := a.days()
	clock = clock.Add(time.Minute)
	if a.days() != days {
		t.Fatal("time moved while paused")
	}
	settle()
	if n := a.page.Probe().Motion().Bound; n != 0 {
		t.Fatalf("paused page has %d animations", n)
	}

	a.act("play")
	a.act("follow")
	if got := a.position(5, a.days()+40); got != (point{a.stageW / 2, a.stageH / 2}) {
		t.Fatalf("followed planet left the centre: %v", got)
	}
	settle()

	// Pressing and dragging the speed slider changes the rate.
	track, _ := a.page.BoxByID("speed")
	x, y := track.X+track.W*.25, track.Y+track.H/2
	if _, err := a.page.Testing().BeginDrag(t.Context(), x, y); err != nil {
		t.Fatal(err)
	}
	if err := a.page.Testing().MoveDrag(t.Context(), track.X+track.W*.75, y); err != nil {
		t.Fatal(err)
	}
	if err := a.page.Testing().EndDrag(t.Context()); err != nil {
		t.Fatal(err)
	}
	if math.Abs(a.speed-.75) > .02 {
		t.Fatalf("speed slider at %v, want 0.75", a.speed)
	}

	a.act("reduced")
	if a.moving() {
		t.Fatal("reduced motion still moving")
	}
}

// The zoomed rings are wider than the stage. They must still be drawn at full
// size, or the Sun leaves the centre of its orbits.
func TestFollowRingsStayCentredOnSun(t *testing.T) {
	for n := range 6 {
		i, paused := n%3+1, n >= 3
		a, err := newApp(false, false)
		if err != nil {
			t.Fatal(err)
		}
		clock := time.Now()
		a.now = func() time.Time { return clock }
		a.page.SetSize(1920, 1080)
		a.selected = i
		if paused {
			a.act("play")
		}
		a.act("follow")
		for range 3 {
			a.refresh()
			if err := a.page.Redraw(t.Context()); err != nil {
				t.Fatal(err)
			}
			if err := a.page.Testing().Tick(t.Context()); err != nil {
				t.Fatal(err)
			}
		}
		img, err := png.Decode(bytes.NewReader(a.page.Probe().PNG()))
		if err != nil {
			t.Fatal(err)
		}
		stage, _ := a.page.BoxByID("stage")
		sun := a.position(0, a.days())
		rx, ry := a.radii()
		rx, ry = rx*a.zoom()*orbitShare[i], ry*a.zoom()*orbitShare[i]
		checked := 0
		// The highlighted (amber) ring passes through these points around the Sun.
		for k := range 24 {
			sin, cos := math.Sincos(2 * math.Pi * float64(k) / 24)
			p := point{sun.x + rx*cos, sun.y + ry*sin}
			// Skip points off the stage, under its caption or behind the planet.
			if p.x < 10 || p.y < 150 || p.x > stage.W-10 || p.y > stage.H-10 ||
				math.Hypot(p.x-stage.W/2, p.y-stage.H/2) < 90 {
				continue
			}
			checked++
			if !amberNear(img, int(stage.X+p.x), int(stage.Y+p.y)) {
				t.Errorf("%s: no orbit ring at %v around the Sun", bodies[i].Name, p)
			}
		}
		if checked == 0 {
			t.Fatalf("%s: no ring point on screen", bodies[i].Name)
		}
	}
}

func amberNear(img image.Image, x, y int) bool {
	for dy := -3; dy <= 3; dy++ {
		for dx := -3; dx <= 3; dx++ {
			r, _, b, _ := img.At(x+dx, y+dy).RGBA()
			if r > 0x5000 && r > b+0x1800 {
				return true
			}
		}
	}
	return false
}

// A paused page has no animation to repaint it, so a key press must.
func TestSpaceRepaintsPause(t *testing.T) {
	a, err := newApp(false, false)
	if err != nil {
		t.Fatal(err)
	}
	a.page.SetSize(1920, 1080)
	frame := func() []byte {
		for range 3 {
			if err := a.page.Testing().Tick(t.Context()); err != nil {
				t.Fatal(err)
			}
		}
		return a.page.Probe().PNG()
	}
	a.refresh()
	frame()
	if err := a.key(t.Context(), "space"); err != nil {
		t.Fatal(err)
	}
	paused := frame()
	if err := a.page.Redraw(t.Context()); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(paused, a.page.Probe().PNG()) {
		t.Fatal("pause was not drawn")
	}
}
