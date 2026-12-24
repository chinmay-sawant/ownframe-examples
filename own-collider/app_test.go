package main

import (
	"math"
	"math/rand/v2"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

func TestPeaks(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 1)) //nolint:gosec // fixed test seed
	for _, c := range []struct {
		energy   float64
		z, higgs bool
	}{{60, false, false}, {110, true, false}, {180, true, true}} {
		var hist [histBins]int
		for range 5000 {
			ev := generate(r, c.energy)
			hist[histBin(ev.mass)]++
			if len(ev.tracks) > maxTracks {
				t.Fatal("too many tracks", len(ev.tracks))
			}
		}
		peak := func(m float64) bool { return hist[histBin(m)] > 3*hist[histBin(m+4*histWidth)]+20 }
		if peak(zMass) != c.z || peak(hMass) != c.higgs {
			t.Errorf("at %v GeV: Z peak %v, H peak %v", c.energy, peak(zMass), peak(hMass))
		}
	}
}

func TestArc(t *testing.T) {
	charged := track{pt: 5, charge: 1, kind: kindHadron}
	weak, _ := charged.arc(1)
	strong, _ := charged.arc(3)
	if weak <= 0 || strong <= weak {
		t.Errorf("curvature %v then %v, want tighter with a stronger field", weak, strong)
	}
	if k, l := (track{pt: 5, kind: kindPhoton}).arc(4); k != 0 || l != kindReach[kindPhoton] {
		t.Errorf("neutral track bent: %v %v", k, l)
	}
	if k, l := (track{pt: 1, charge: -1, kind: kindHadron}).arc(4); math.Abs(k*l) > maxSweep+1e-9 {
		t.Errorf("loop sweeps %v", k*l)
	}
}

func box(t *testing.T, a *app, id string) (x, y, w float64) {
	t.Helper()
	b, ok := a.page.BoxByID(id)
	if !ok {
		t.Fatal("missing box", id)
	}
	return b.X + b.W/2, b.Y + b.H/2, b.W
}

func click(t *testing.T, a *app, id string) {
	t.Helper()
	x, y, _ := box(t, a, id)
	if err := a.page.Click(t.Context(), x, y); err != nil {
		t.Fatal(err)
	}
}

// The whole flow with no GPU window.
func TestFlow(t *testing.T) {
	a, err := newApp(1, false)
	if err != nil {
		t.Fatal(err)
	}
	ctx := t.Context()
	if err := a.refresh(ctx); err != nil {
		t.Fatal(err)
	}
	if a.animating() {
		t.Error("an empty ring should be idle")
	}
	click(t, a, "collide")
	if a.events != 0 {
		t.Error("collided with no beam")
	}
	click(t, a, "inject")
	a.step(0.1)
	if a.phase <= 0 {
		t.Error("beam did not move")
	}
	click(t, a, "collide")
	if a.events != 1 || !a.detector {
		t.Fatal("collide did not open the detector view")
	}
	for range 200 {
		a.step(0.05)
	}
	if a.animating() {
		t.Error("trails should settle and idle")
	}
	click(t, a, "batch")
	if a.events != 1+batchSize {
		t.Error("events =", a.events)
	}

	// Drag the energy slider to both ends.
	x, y, w := box(t, a, "energy")
	tt := a.page.Testing()
	if ok, err := tt.BeginDrag(ctx, x, y); err != nil || !ok {
		t.Fatal("slider not draggable", ok, err)
	}
	for _, c := range []struct{ at, want float64 }{{x + w, maxEnergy}, {x - w, minEnergy}} {
		if err := tt.MoveDrag(ctx, c.at, y); err != nil {
			t.Fatal(err)
		}
		if a.energy != c.want {
			t.Errorf("energy = %v, want %v", a.energy, c.want)
		}
	}
	if err := tt.EndDrag(ctx); err != nil {
		t.Fatal(err)
	}
}

// Compiling needs no window, so a broken shader fails the tests.
func TestShader(t *testing.T) {
	if _, err := ebiten.NewShader(sceneSource); err != nil {
		t.Fatal(err)
	}
}
