//go:build !js

// OwnSolarSystem is an animated model of the Sun and its eight planets.
//
//nolint:mnd // reason: UI timings, hit radius and slider steps; naming each would hide it.
package main

import (
	"context"
	"flag"
	"log"
	"math"
	"strings"
	"time"

	"github.com/chinmay-sawant/ownframe"
)

const (
	// Speed slider range in simulated days per second (logarithmic).
	minRate, maxRate = 0.5, 200.0
	// scrubDays is half the span of the time slider.
	scrubDays = 3652.5
	// readoutEvery is how often the date is redrawn while time runs. Planet
	// motion itself is composited and needs no redraw.
	readoutEvery = 500 * time.Millisecond
	roomyHeight  = 1200
)

type app struct {
	page *ownframe.Page
	now  func() time.Time

	// The simulation clock: epochDays at epochAt, advancing at rate() while
	// moving. gen names the animations of the current epoch.
	epochDays float64
	epochAt   time.Time
	gen       int
	drawnAt   time.Time

	today    float64
	speed    float64 // slider position 0..1
	playing  bool
	reduced  bool
	follow   bool
	selected int
	// stale is set by a change that the next tick still has to draw.
	stale bool

	stageW, stageH float64
	viewH          int
	drag           string // id of the slider being dragged
	dragX          float64
}

func newApp(devtools, perf bool) (*app, error) {
	a := &app{now: time.Now, speed: .5, playing: true, selected: 3, stageW: 900, stageH: 640}
	a.epochAt = a.now()
	a.today = daysSinceJ2000(a.epochAt)
	a.epochDays = a.today
	p, err := ownframe.New(ownframe.Config{
		Title: "OwnSolarSystem", Render: render,
		Width: 1280, Height: 820, MinWidth: 1000, MinHeight: 720,
		DevTools: devtools, Perf: perf,
	})
	if err != nil {
		return nil, err
	}
	a.page = p
	p.Handle(ownframe.Handlers{Click: a.click, Press: a.press, DragStart: a.dragStart, DragMove: a.dragMove, DragEnd: a.dragEnd, KeyDown: a.key})
	p.SetTick(a.tick)
	p.SetData(a)
	return a, nil
}

func (a *app) rate() float64 { return minRate * math.Pow(maxRate/minRate, a.speed) }

func (a *app) moving() bool { return a.playing && !a.reduced }

func (a *app) roomy() bool { return a.viewH >= roomyHeight }

func (a *app) days() float64 {
	if !a.moving() {
		return a.epochDays
	}
	return a.epochDays + a.now().Sub(a.epochAt).Seconds()*a.rate()
}

// rebase applies a change that alters the motion: it freezes the simulated
// time under the old settings and starts a new animation epoch.
func (a *app) rebase(change func()) {
	days, now := a.days(), a.now()
	a.epochDays, a.epochAt = days, now
	a.gen++
	change()
}

func (a *app) refresh() {
	a.drawnAt = a.now()
	a.stale = true
	a.page.SetData(a)
	// Always ask for a frame: tick measures the new layout's stage.
	a.page.WantFrameIn(6 * time.Millisecond)
}

func (a *app) choose(i int) {
	i = (i + len(bodies)) % len(bodies)
	if a.follow {
		a.rebase(func() { a.selected = i })
		return
	}
	a.selected = i
}

func (a *app) act(id string) bool {
	switch {
	case id == "play":
		if !a.reduced {
			a.rebase(func() { a.playing = !a.playing })
		}
	case id == "reduced":
		a.rebase(func() { a.reduced = !a.reduced })
	case id == "follow":
		a.rebase(func() {
			a.follow = !a.following()
			if a.follow && a.selected == 0 {
				a.selected = 3
			}
		})
	case id == "today":
		a.rebase(func() { a.epochDays = a.today })
	case strings.HasPrefix(id, "pick-"):
		i := indexOf(strings.TrimPrefix(id, "pick-"))
		if i < 0 {
			return false
		}
		a.choose(i)
	default:
		return false
	}
	return true
}

func (a *app) click(_ context.Context, b ownframe.Box) error {
	if a.act(b.ID) {
		a.refresh()
	}
	return nil
}

// bodyAt returns the body drawn at a window point, or -1. Hit testing is done
// from the simulation because composited motion does not move layout boxes.
func (a *app) bodyAt(x, y float64) int {
	stage, ok := a.page.BoxByID("stage")
	if !ok || x < stage.X || y < stage.Y || x > stage.X+stage.W || y > stage.Y+stage.H {
		return -1
	}
	best, dist := -1, math.Inf(1)
	days := a.days()
	for i := range bodies {
		p := a.position(i, days)
		d := math.Hypot(x-stage.X-p.x, y-stage.Y-p.y)
		// Small planets still get a 24px target.
		if d <= math.Max(24, a.size(i)/2+8) && d < dist {
			best, dist = i, d
		}
	}
	return best
}

func (a *app) press(ctx context.Context, b ownframe.Box, x, y float64) (bool, error) {
	for _, id := range []string{"speed", "time"} {
		t, ok := a.page.BoxByID(id)
		if ok && x >= t.X && x <= t.X+t.W && y >= t.Y && y <= t.Y+t.H {
			a.dragX = x
			a.seek(id, x)
			return false, a.page.Redraw(ctx)
		}
	}
	if i := a.bodyAt(x, y); i >= 0 {
		a.choose(i)
		a.refresh()
		return false, a.page.Redraw(ctx)
	}
	return false, nil
}

// seek moves a slider to a window x position.
func (a *app) seek(id string, x float64) {
	t, ok := a.page.BoxByID(id)
	if !ok || t.W <= 0 {
		return
	}
	f := math.Max(0, math.Min(1, (x-t.X)/t.W))
	if id == "speed" {
		a.rebase(func() { a.speed = f })
	} else {
		a.rebase(func() { a.epochDays = a.today + (f-.5)*2*scrubDays })
	}
	a.refresh()
}

func (a *app) dragStart(_ context.Context, b ownframe.Box) (bool, error) {
	if b.ID != "speed" && b.ID != "time" {
		return false, nil
	}
	a.drag = b.ID
	return true, nil
}

func (a *app) dragMove(ctx context.Context, dx, _ float64) error {
	if a.drag == "" {
		return nil
	}
	a.dragX += dx
	a.seek(a.drag, a.dragX)
	return a.page.Redraw(ctx)
}

func (a *app) dragEnd(context.Context) error {
	a.drag = ""
	return nil
}

func (a *app) key(_ context.Context, key string) error {
	step := func(d float64) { a.rebase(func() { a.speed = math.Max(0, math.Min(1, a.speed+d)) }) }
	switch strings.ToLower(key) {
	case " ", "space":
		a.act("play")
	case "r":
		a.act("reduced")
	case "f":
		a.act("follow")
	case "right":
		a.choose(a.selected + 1)
	case "left":
		a.choose(a.selected - 1)
	case "up":
		step(.05)
	case "down":
		step(-.05)
	case "escape":
		if !a.following() {
			return nil
		}
		a.act("follow")
	default:
		return nil
	}
	a.refresh()
	return nil
}

// measure records the laid-out stage and window size; the drawing follows them.
func (a *app) measure() bool {
	b, ok := a.page.BoxByID("stage")
	if !ok || b.W < 1 || b.H < 1 {
		return false
	}
	_, h := a.page.Size()
	w, sh := math.Round(b.W), math.Round(b.H)
	if w == a.stageW && sh == a.stageH && h == a.viewH {
		return false
	}
	a.rebase(func() { a.stageW, a.stageH, a.viewH = w, sh, h })
	return true
}

func (a *app) tick(ctx context.Context) error {
	now := a.now()
	// A follow window is finite: rebuild it before it runs out.
	expired := a.moving() && a.following() && now.Sub(a.epochAt).Seconds() > .9*a.window()
	if expired {
		a.rebase(func() {})
	}
	// A paused page draws nothing on its own, so a key press is drawn here.
	if a.measure() || a.stale || expired || (a.moving() && now.Sub(a.drawnAt) >= readoutEvery) {
		a.refresh()
		a.stale = false
		return a.page.Redraw(ctx)
	}
	if a.moving() {
		a.page.WantFrameIn(16 * time.Millisecond)
	}
	return nil
}

func main() {
	web := flag.Bool("web", false, "serve in a browser")
	addr := flag.String("addr", "127.0.0.1:8198", "web address")
	devtools := flag.Bool("dev", false, "developer tools dock (F12 toggles)")
	perf := flag.Bool("perf", false, "record pipeline and frame timings")
	flag.Parse()
	a, err := newApp(*devtools, *perf)
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	if *web {
		if err := ownframe.ServeWithOptions(ctx, a.page, *addr, ownframe.ServeOptions{InsecureAllowPprof: *perf}); err != nil {
			log.Fatal(err)
		}
		return
	}
	if err := ownframe.RunWithOptions(ctx, a.page, ownframe.WindowOptions{NoAudio: true}); err != nil {
		log.Fatal(err)
	}
}
