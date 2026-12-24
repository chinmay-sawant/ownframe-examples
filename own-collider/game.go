package main

import (
	"context"
	_ "embed"
	"math"
	"time"

	"github.com/chinmay-sawant/ownframe"
	"github.com/hajimehoshi/ebiten/v2"
)

//go:embed scene.kage
var sceneSource []byte

const (
	// The stage is shaded at no more than this width and scaled up.
	maxRenderWidth = 1280
	maxStep        = 0.05 // seconds; a stall does not jump the animation
	idleWait       = 30 * time.Millisecond
)

// game is the ownframe window loop with the stage shaded offscreen and laid
// over the page's #stage box. Unlike the SetImage route in ../blackhole it
// needs no GPU readback or JPEG round trip, so it runs at the display rate.
type game struct {
	ebiten.Game
	ctx    context.Context
	app    *app
	shader *ebiten.Shader
	scene  *ebiten.Image
	stage  ownframe.Box
	last   time.Time
	tracks [maxTracks * 4]float32
}

func (g *game) Update() error {
	now := time.Now()
	if !g.last.IsZero() {
		g.app.step(math.Min(now.Sub(g.last).Seconds(), maxStep))
	}
	g.last = now
	if !g.app.animating() {
		time.Sleep(idleWait) // nothing moves: poll input slowly
	}
	if err := g.Game.Update(); err != nil {
		return err
	}
	// The side panel grows with the window.
	if _, h := g.app.page.Size(); h != g.app.pageH {
		g.app.pageH = h
		if err := g.app.refresh(g.ctx); err != nil {
			return err
		}
	}
	if b, ok := g.app.page.BoxByID("stage"); ok && (b.X != g.stage.X || b.Y != g.stage.Y || b.W != g.stage.W || b.H != g.stage.H) {
		g.stage, g.app.dirty = b, true
	}
	return nil
}

func (g *game) Draw(screen *ebiten.Image) {
	g.Game.Draw(screen)
	if g.stage.W < 1 || g.stage.H < 1 {
		return
	}
	scale := math.Min(1, maxRenderWidth/g.stage.W)
	w, h := max(1, int(g.stage.W*scale)), max(1, int(g.stage.H*scale))
	if g.scene == nil || g.scene.Bounds().Dx() != w || g.scene.Bounds().Dy() != h {
		if g.scene != nil {
			g.scene.Deallocate()
		}
		g.scene, g.app.dirty = ebiten.NewImage(w, h), true
	}
	if g.app.dirty {
		g.shade(w, h)
		g.app.dirty = false
	}
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	op.GeoM.Scale(g.stage.W/float64(w), g.stage.H/float64(h))
	op.GeoM.Translate(g.stage.X, g.stage.Y)
	screen.DrawImage(g.scene, op)
}

// uniforms is the scene state the shader reads.
func (g *game) uniforms() map[string]any {
	a := g.app
	count := 0
	mode, beam := 0, 0
	if a.detector {
		mode, count = 1, len(a.ev.tracks)
		for i, t := range a.ev.tracks {
			kappa, length := t.arc(a.field)
			copy(g.tracks[i*4:], []float32{float32(t.theta), float32(kappa), float32(length), float32(t.kind)})
		}
	}
	if a.injected {
		beam = 1
	}
	return map[string]any{
		"Mode": float32(mode), "Time": float32(a.clock), "Phase": float32(a.phase), "Beam": float32(beam),
		"Energy": float32((a.energy - minEnergy) / (maxEnergy - minEnergy)),
		"Age":    float32(a.age), "Count": float32(count), "Tracks": g.tracks[:],
	}
}

func (g *game) shade(w, h int) {
	g.scene.DrawRectShader(w, h, g.shader, &ebiten.DrawRectShaderOptions{Uniforms: g.uniforms()})
}

func runWindow(ctx context.Context, a *app) error {
	shader, err := ebiten.NewShader(sceneSource)
	if err != nil {
		return err
	}
	if err := a.page.Redraw(ctx); err != nil {
		return err
	}
	g := &game{Game: ownframe.NewGame(ctx, a.page), ctx: ctx, app: a, shader: shader}
	ebiten.SetVsyncEnabled(true) // NewGame turns it off for its own pacer
	ebiten.SetWindowTitle(a.page.Title())
	ebiten.SetWindowSize(windowWidth, windowHeight)
	ebiten.SetWindowSizeLimits(minWidth, minHeight, -1, -1)
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	return ebiten.RunGame(g)
}
