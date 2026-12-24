//nolint:mnd // drawing, CSS and toy-model values read best inline
package main

import (
	"context"
	"fmt"
	"io"
	"math"
	"math/rand/v2"
	"strings"

	"github.com/chinmay-sawant/ownframe"
)

const (
	windowWidth, windowHeight = 1280, 820
	minWidth, minHeight       = 1000, 680
	roomyHeight               = 1100 // from here the side panel grows

	beamSlow, beamFast = 0.9, 6.0 // radians per second at min and max energy
	settleAge          = 6.0      // seconds until an event's trails stop changing
	batchSize          = 100

	// The histogram takes the height the other panels leave.
	histMin, histMax          = 120, 520
	histFixed, histFixedRoomy = 560, 780
)

type app struct {
	page *ownframe.Page
	rng  *rand.Rand

	energy, field float64
	injected      bool
	detector      bool // collision view instead of the ring

	phase float64 // beam position, radians
	clock float64
	age   float64 // seconds since the shown collision

	ev     event
	events int
	hist   [histBins]int

	dragging string // slider id being dragged
	dragX    float64
	pageH    int

	gpu      bool // the window paints the stage; no CPU picture needed
	dirty    bool // the stage picture is out of date
	imgCount int
}

func newApp(seed uint64, gpu bool) (*app, error) {
	a := &app{
		rng:    rand.New(rand.NewPCG(seed, seed)), //nolint:gosec // picture and toy events, not security
		energy: 140, field: 2, gpu: gpu, dirty: true,
	}
	p, err := ownframe.New(ownframe.Config{
		Title:     "OwnCollider",
		Render:    a.render,
		Width:     windowWidth,
		Height:    windowHeight,
		MinWidth:  minWidth,
		MinHeight: minHeight,
	})
	if err != nil {
		return nil, err
	}
	a.page = p
	p.Handle(ownframe.Handlers{Click: a.click, Press: a.press, DragStart: a.dragStart, DragMove: a.dragMove, DragEnd: a.dragEnd, KeyDown: a.key})
	p.SetData(a)
	return a, nil
}

// animating reports whether the stage changes from one frame to the next.
func (a *app) animating() bool {
	if a.detector {
		return a.age < settleAge
	}
	return a.injected
}

func (a *app) step(dt float64) {
	if !a.animating() {
		return
	}
	a.clock += dt
	if a.detector {
		a.age = math.Min(a.age+dt, settleAge)
	} else {
		frac := (a.energy - minEnergy) / (maxEnergy - minEnergy)
		a.phase = math.Mod(a.phase+dt*(beamSlow+frac*(beamFast-beamSlow)), 2*math.Pi)
	}
	a.dirty = true
}

func (a *app) record() event {
	ev := generate(a.rng, a.energy)
	a.events++
	a.hist[histBin(ev.mass)]++
	return ev
}

func (a *app) collide(n int) {
	if !a.injected {
		return
	}
	for range n {
		a.ev = a.record()
	}
	a.detector, a.age = true, 0
}

func (a *app) click(ctx context.Context, b ownframe.Box) error {
	switch b.ID {
	case "inject":
		a.injected, a.detector = true, false
	case "collide":
		a.collide(1)
	case "batch":
		a.collide(batchSize)
	case "ring":
		a.detector = false
	case "reset":
		a.hist, a.events = [histBins]int{}, 0
	default:
		return nil
	}
	a.dirty = true
	return a.refresh(ctx)
}

func (a *app) key(ctx context.Context, key string) error {
	id := map[string]string{"i": "inject", " ": "collide", "space": "collide", "r": "ring"}[strings.ToLower(key)]
	if id == "" {
		return nil
	}
	return a.click(ctx, ownframe.Box{ID: id})
}

func (a *app) refresh(ctx context.Context) error {
	a.page.SetData(a)
	if err := a.page.Redraw(ctx); err != nil {
		return err
	}
	return a.pushFallback(ctx)
}

// slide sets the dragged slider from the pointer's x.
func (a *app) slide(ctx context.Context, id string, x float64) error {
	rail, ok := a.page.BoxByID(id)
	if !ok || rail.W <= 0 {
		return nil
	}
	frac := math.Max(0, math.Min(1, (x-rail.X)/rail.W))
	if id == "energy" {
		a.energy = math.Round(minEnergy + frac*(maxEnergy-minEnergy))
	} else {
		a.field = math.Round(frac*maxField*10) / 10
		// Show the whole bent event again, without replaying the burst.
		if a.detector {
			a.age = math.Min(a.age, 1)
		}
	}
	a.dirty = true
	return a.refresh(ctx)
}

func sliderID(id string) string {
	name, _, _ := strings.Cut(id, "-")
	if name == "energy" || name == "field" {
		return name
	}
	return ""
}

func (a *app) press(ctx context.Context, b ownframe.Box, x, _ float64) (bool, error) {
	a.dragX = x
	if id := sliderID(b.ID); id != "" {
		return false, a.slide(ctx, id, x)
	}
	return false, nil
}

func (a *app) dragStart(_ context.Context, b ownframe.Box) (bool, error) {
	a.dragging = sliderID(b.ID)
	return a.dragging != "", nil
}

func (a *app) dragMove(ctx context.Context, dx, _ float64) error {
	if a.dragging == "" {
		return nil
	}
	a.dragX += dx
	return a.slide(ctx, a.dragging, a.dragX)
}

func (a *app) dragEnd(context.Context) error {
	a.dragging = ""
	return nil
}

const baseCSS = `
*{box-sizing:border-box}
body{margin:0;font:13px sans-serif;color:#e6edf7;background:#05080f;user-select:none;-webkit-user-select:none}
.app{display:flex;flex-direction:column;height:100vh;padding:14px 16px;gap:12px;overflow:hidden}
header{display:flex;align-items:baseline;gap:16px;flex:none}
h1{margin:0;font-size:26px;color:#7dd3fc}
header p{margin:0;color:#8ea2bd}
.body{display:flex;flex:1;min-height:0;gap:14px}
.left{flex:1;min-width:0;display:flex;flex-direction:column;gap:8px}
.caption{display:flex;justify-content:space-between;gap:12px;flex:none;font-weight:bold;color:#cbd5e1}
.stage{position:relative;flex:1;min-height:0;overflow:hidden;border-radius:14px;background:#070b16}
.stage img{position:absolute;left:0;top:0;width:100%;height:100%}
.side{width:360px;flex:none;display:flex;flex-direction:column;gap:10px;min-height:0}
.panel{background:#0d1526;border:1px solid #1d2b47;border-radius:12px;padding:12px 14px;display:flex;flex-direction:column;gap:8px;flex:none}
.row{display:flex;gap:8px;justify-content:space-between;align-items:center}
h3{margin:0;font-size:13px;color:#cbd5e1}
button{flex:1;height:34px;border-radius:999px;border:1px solid #2c4168;background:#132039;color:#e6edf7;font:bold 13px sans-serif;cursor:pointer;display:inline-flex;align-items:center;justify-content:center}
button:hover{background:#1d3159}
button.primary{background:#0ea5e9;border-color:#7dd3fc;color:#04121f}
button.primary:hover{background:#38bdf8}
button.off{color:#5b6b85}
.val{color:#7dd3fc;font-weight:bold}
.slider{position:relative;height:18px;cursor:pointer}
.rail{position:absolute;left:0;right:0;top:6px;height:6px;border-radius:999px;background:#1d2b47}
.fill{position:absolute;left:0;top:6px;height:6px;border-radius:999px;background:#38bdf8}
.thumb{position:absolute;top:1px;width:16px;height:16px;margin-left:-8px;border-radius:50%;background:#fff;border:2px solid #38bdf8}
.hist{position:relative;display:flex;align-items:flex-end;gap:1px;border-bottom:1px solid #47618f}
.hist .bin{flex:1;min-width:0;background:#4b6a9b}
.hist .bin.z{background:#34d399}
.hist .bin.h{background:#fbbf24}
.axis{position:relative;height:16px;font-size:11px;color:#8ea2bd}
.axis span{position:absolute;top:0}
.legend{display:flex;flex-wrap:wrap;gap:4px 12px;font-size:12px}
.note{font-size:11px;color:#8ea2bd;line-height:1.4}
`

const roomyCSS = `
body{font-size:18px}
h1{font-size:36px}
.side{width:540px;gap:16px}
.panel{padding:20px 22px;gap:14px}
h3{font-size:19px}
button{height:52px;font-size:18px}
.legend{font-size:16px}
.axis{height:22px;font-size:15px}
.note{font-size:15px}
`

func (a *app) render(out io.Writer, _ any) error {
	var b strings.Builder
	css := baseCSS
	if a.pageH >= roomyHeight {
		css += roomyCSS
	}
	title, info := "Accelerator ring", "Press Inject to fill the ring"
	if a.injected {
		info = fmt.Sprintf("Two counter-rotating beams at %.0f GeV each", a.energy/2)
	}
	if a.detector {
		title = fmt.Sprintf("Detector view · event #%d", a.events)
		info = fmt.Sprintf("%s · invariant mass %.1f GeV", a.ev.label, a.ev.mass)
	}
	fmt.Fprintf(&b, `<!doctype html><html><head><meta charset="utf-8"><style>%s</style></head><body><section class="app">`, css)
	b.WriteString(`<header><h1>OwnCollider</h1><p>Illustrative model, not a physics simulation.</p></header><div class="body"><div class="left">`)
	fmt.Fprintf(&b, `<div class="caption"><span>%s</span><span>%s</span></div><div id="stage" class="stage">`, title, info)
	if !a.gpu && a.imgCount > 0 {
		fmt.Fprintf(&b, `<img src="%s">`, a.imageName())
	}
	b.WriteString(`</div></div><div class="side">`)

	cls := ""
	if !a.injected {
		cls = "off"
	}
	fmt.Fprintf(&b, `<div class="panel"><div class="row"><button id="inject" class="primary">Inject</button><button id="collide" class="%s">Collide</button></div>`, cls)
	fmt.Fprintf(&b, `<div class="row"><button id="batch" class="%s">Collide ×%d</button><button id="ring">Ring view</button></div></div>`, cls, batchSize)

	slider := func(id, label, value string, frac float64) {
		pct := frac * 100
		fmt.Fprintf(&b, `<div class="row"><h3>%s</h3><span class="val">%s</span></div><div id="%s" class="slider"><div id="%s-rail" class="rail"></div><div id="%s-fill" class="fill" style="width:%.1f%%"></div><div id="%s-thumb" class="thumb" style="left:%.1f%%"></div></div>`,
			label, value, id, id, id, pct, id, pct)
	}
	b.WriteString(`<div class="panel">`)
	slider("energy", "Collision energy", fmt.Sprintf("%.0f GeV", a.energy), (a.energy-minEnergy)/(maxEnergy-minEnergy))
	slider("field", "Magnetic field", fmt.Sprintf("%.1f T", a.field), a.field/maxField)
	b.WriteString(`</div>`)

	a.histogramHTML(&b)

	b.WriteString(`<div class="panel"><div class="legend"><span style="color:#4ade80">● muon</span><span style="color:#38bdf8">● electron</span><span style="color:#fb923c">● charged hadron</span><span style="color:#fde047">┄ photon</span><span style="color:#c4b5fd">┄ neutral hadron</span></div>`)
	b.WriteString(`<div class="note">Neutral particles fly straight; a stronger field bends charged tracks more tightly. Z and Higgs rates are hugely exaggerated so the peaks appear. Z needs 91 GeV, Higgs 125 GeV.</div></div>`)
	b.WriteString(`</div></div></section></body></html>`)
	_, err := io.WriteString(out, b.String())
	return err
}

func (a *app) histogramHTML(b *strings.Builder) {
	fixed := histFixed
	if a.pageH >= roomyHeight {
		fixed = histFixedRoomy
	}
	height := max(histMin, min(histMax, a.pageH-fixed))
	top := 1
	for _, n := range a.hist {
		top = max(top, n)
	}
	fmt.Fprintf(b, `<div class="panel"><div class="row"><h3>Invariant mass · %d events</h3><button id="reset" style="flex:none;width:80px">Reset</button></div><div class="hist" style="height:%dpx">`, a.events, height)
	for i, n := range a.hist {
		cls := "bin"
		switch i {
		case histBin(zMass - histWidth/2), histBin(zMass + histWidth/2):
			cls = "bin z"
		case histBin(hMass), histBin(hMass - histWidth/2):
			cls = "bin h"
		}
		h := 0
		if n > 0 {
			h = max(2, n*height/top)
		}
		fmt.Fprintf(b, `<div class="%s" style="height:%dpx"></div>`, cls, h)
	}
	fmt.Fprintf(b, `</div><div class="axis"><span style="left:0">0</span><span style="left:%.0f%%;color:#34d399">Z 91</span><span style="left:%.0f%%;color:#fbbf24">H 125</span><span style="right:0">200 GeV</span></div></div>`,
		(zMass-12)/maxEnergy*100, (hMass-3)/maxEnergy*100)
}
