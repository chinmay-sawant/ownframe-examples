//go:build !js

// Command own-atom-builder builds atoms from protons, neutrons and electrons.
//
//nolint:mnd // particle counts in the preset table.
package main

import (
	"context"
	"flag"
	"log"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/chinmay-sawant/ownframe"
)

const (
	windowWidth   = 1600
	windowHeight  = 900
	minimumWidth  = 1100
	minimumHeight = 700

	// The CSS is written for this viewport and scaled to the real one.
	designW = 1920.0
	designH = 1080.0
)

type app struct {
	page    *ownframe.Page
	Z, N, E int
	Cloud   bool
	Reduced bool

	viewW, viewH int
	stage        [2]float64

	drag      byte // 'p', 'n', 'e' while a slider is held
	dragX     float64
	dragTrack ownframe.Box
}

type preset struct {
	name    string
	z, n, e int
}

//nolint:gochecknoglobals // read-only table.
var presets = []preset{
	{"Hydrogen", 1, 0, 1},
	{"Deuterium", 1, 1, 1},
	{"Tritium", 1, 2, 1},
	{"Helium-4", 2, 2, 2},
	{"Carbon-12", 6, 6, 6},
	{"Carbon-14", 6, 8, 6},
	{"Oxygen-16", 8, 8, 8},
	{"Sodium ion", 11, 12, 10},
	{"Chloride ion", 17, 18, 18},
	{"Argon-40", 18, 22, 18},
	{"Potassium-40", 19, 21, 19},
	{"Calcium ion", 20, 20, 18},
}

func newApp() (*app, error) {
	p, err := ownframe.New(ownframe.Config{
		Title:     "OwnAtomBuilder",
		Render:    render,
		Width:     windowWidth,
		Height:    windowHeight,
		MinWidth:  minimumWidth,
		MinHeight: minimumHeight,
	})
	if err != nil {
		return nil, err
	}
	a := &app{page: p, Z: 6, N: 6, E: 6}
	p.Handle(ownframe.Handlers{Click: a.click, Press: a.press, DragStart: a.dragStart, DragMove: a.dragMove, DragEnd: a.dragEnd, KeyDown: a.key})
	p.SetTick(a.tick)
	p.SetData(a)
	return a, nil
}

// scale is how far the viewport is from the design size.
func (a *app) scale() float64 {
	w, h := a.viewW, a.viewH
	if w == 0 || h == 0 {
		w, h = windowWidth, windowHeight
	}
	return math.Max(0.6, math.Min(2.2, math.Min(float64(w)/designW, float64(h)/designH)))
}

// measure records the viewport and stage sizes and reports whether either
// changed, in which case the page is rendered again.
func (a *app) measure() bool {
	changed := false
	if w, h := a.page.Size(); w != a.viewW || h != a.viewH {
		a.viewW, a.viewH, changed = w, h, true
	}
	if b, ok := a.page.BoxByID("stage"); ok && b.W >= 1 && b.H >= 1 {
		if size := [2]float64{math.Round(b.W), math.Round(b.H)}; size != a.stage {
			a.stage, changed = size, true
		}
	}
	return changed
}

func (a *app) tick(ctx context.Context) error {
	if !a.measure() {
		return nil
	}
	a.page.SetData(a)
	a.page.WantFrameIn(6 * time.Millisecond)
	return a.page.Redraw(ctx)
}

func (a *app) set(z, n, e int) {
	a.Z = min(max(z, 1), maxZ)
	a.N = min(max(n, 0), maxN)
	a.E = min(max(e, 0), maxE)
}

// element switches to the common neutral atom of atomic number z.
func (a *app) element(z int) {
	z = min(max(z, 1), maxZ)
	a.set(z, commonNeutrons(z), z)
}

func (a *app) step(kind byte, delta int) {
	switch kind {
	case 'p':
		a.set(a.Z+delta, a.N, a.E)
	case 'n':
		a.set(a.Z, a.N+delta, a.E)
	case 'e':
		a.set(a.Z, a.N, a.E+delta)
	}
}

func (a *app) act(id string) {
	number := func(prefix string) (int, bool) {
		rest, ok := strings.CutPrefix(id, prefix)
		if !ok {
			return 0, false
		}
		n, err := strconv.Atoi(rest)
		return n, err == nil
	}
	switch id {
	case "inc-p", "inc-n", "inc-e":
		a.step(id[4], 1)
	case "dec-p", "dec-n", "dec-e":
		a.step(id[4], -1)
	case "view-orbit":
		a.Cloud = false
	case "view-cloud":
		a.Cloud = true
	case "reduced":
		a.Reduced = !a.Reduced
	case "neutral":
		a.set(a.Z, a.N, a.Z)
	case "decay":
		if z, n, e, ok := decay(a.Z, a.N, a.E); ok {
			a.set(z, n, e)
		}
	}
	if i, ok := number("preset-"); ok && i >= 0 && i < len(presets) {
		p := presets[i]
		a.set(p.z, p.n, p.e)
	}
	if z, ok := number("el-"); ok {
		a.element(z)
	}
	if mass, ok := number("iso-"); ok {
		a.set(a.Z, mass-a.Z, a.E)
	}
}

func (a *app) refresh() {
	a.page.SetData(a)
	a.page.WantFrameIn(6 * time.Millisecond)
}

func (a *app) click(_ context.Context, b ownframe.Box) error {
	a.act(b.ID)
	a.refresh()
	return nil
}

// sliderAt returns the slider whose track or thumb is under the pointer.
func (a *app) sliderAt(id string, x, y float64) (byte, ownframe.Box, bool) {
	for _, k := range []byte("pne") {
		t, ok := a.page.BoxByID("slider-" + string(k))
		if !ok || t.W <= 0 {
			continue
		}
		inside := x >= t.X && x <= t.X+t.W && y >= t.Y && y <= t.Y+t.H
		if id == "slider-"+string(k) || id == "thumb-"+string(k) || inside {
			return k, t, true
		}
	}
	return 0, ownframe.Box{}, false
}

func sliderRange(kind byte) (lo, hi int) {
	switch kind {
	case 'p':
		return 1, maxZ
	case 'n':
		return 0, maxN
	}
	return 0, maxE
}

func (a *app) seek(ctx context.Context, kind byte, track ownframe.Box, x float64) error {
	lo, hi := sliderRange(kind)
	frac := math.Max(0, math.Min(1, (x-track.X)/track.W))
	v := lo + int(math.Round(frac*float64(hi-lo)))
	current := map[byte]int{'p': a.Z, 'n': a.N, 'e': a.E}[kind]
	if v == current {
		return nil
	}
	a.step(kind, v-current)
	a.refresh()
	return a.page.Redraw(ctx)
}

func (a *app) press(ctx context.Context, b ownframe.Box, x, y float64) (bool, error) {
	k, t, ok := a.sliderAt(b.ID, x, y)
	if !ok {
		return false, nil
	}
	a.dragX, a.dragTrack = x, t
	return false, a.seek(ctx, k, t, x)
}

func (a *app) dragStart(_ context.Context, b ownframe.Box) (bool, error) {
	kind, ok := strings.CutPrefix(b.ID, "slider-")
	if !ok {
		kind, ok = strings.CutPrefix(b.ID, "thumb-")
	}
	if !ok {
		return false, nil
	}
	t, found := a.page.BoxByID("slider-" + kind)
	if !found || t.W <= 0 {
		return false, nil
	}
	if a.dragX < t.X || a.dragX > t.X+t.W {
		a.dragX = b.X + b.W/2
	}
	a.drag, a.dragTrack = kind[0], t
	return true, nil
}

func (a *app) dragMove(ctx context.Context, dx, _ float64) error {
	if a.drag == 0 {
		return nil
	}
	a.dragX += dx
	return a.seek(ctx, a.drag, a.dragTrack, a.dragX)
}

func (a *app) dragEnd(context.Context) error {
	a.drag = 0
	return nil
}

func (a *app) key(_ context.Context, key string) error {
	switch strings.ToLower(key) {
	case "left":
		a.element(a.Z - 1)
	case "right":
		a.element(a.Z + 1)
	case "up":
		a.step('n', 1)
	case "down":
		a.step('n', -1)
	case "+", "=":
		a.step('e', 1)
	case "-":
		a.step('e', -1)
	case "o":
		a.Cloud = !a.Cloud
	case "r":
		a.Reduced = !a.Reduced
	default:
		return nil
	}
	a.refresh()
	return nil
}

func main() {
	web := flag.Bool("web", false, "serve in a browser")
	addr := flag.String("addr", "127.0.0.1:8198", "web address")
	flag.Parse()
	a, err := newApp()
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	if *web {
		err = ownframe.Serve(ctx, a.page, *addr)
	} else {
		err = ownframe.RunWithOptions(ctx, a.page, ownframe.WindowOptions{NoAudio: true, MaxFPS: 120})
	}
	if err != nil {
		log.Fatal(err)
	}
}
