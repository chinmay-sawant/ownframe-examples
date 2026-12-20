//go:build !js

package main

import (
	"context"
	"fmt"
	"math"
	"slices"
	"strings"
)

const (
	defaultSpeed = 1200
	speedStep    = 200
	minSpeed     = 200
	maxSpeed     = 30000
	slowAbove    = 2000 // above this the Speed buttons move in whole seconds
	slowStep     = 1000
	delayStep    = 100
	maxDelay     = 5000
	maxRepeat    = 99
	cornerStep   = 4
	animRows     = 7
)

// repeatSteps is the cycle the Repeat button walks. Zero means forever.
var repeatSteps = []int{0, 1, 2, 3, 5, 10}

// easings are the timing functions the Easing buttons offer. An empty value
// keeps each preset's own curve.
var easings = []motionRow{{"ease-auto", "Auto", ""}, {"ease-linear", "Linear", ""}, {"ease-ease", "Ease", ""}, {"ease-in", "In", ""}, {"ease-out", "Out", ""}, {"ease-in-out", "In-out", ""}}

// preset is one ready-made animation, listed roughly most-used first
// (entrances, then attention seekers, then exits). The keyframes live in
// studio.html for the live preview and in animationSheet for the export.
type preset struct{ ID, Label, Frames, Ease string }

var presets = []preset{
	{"fade", "Fade in", "0%{opacity:0}100%{opacity:1}", "ease-out"},
	{"fadeup", "Fade up", "0%{opacity:0;transform:translateY(24px)}100%{opacity:1;transform:translateY(0px)}", "ease-out"},
	{"slide", "Slide in left", "0%{transform:translateX(-40px);opacity:0}100%{transform:translateX(0px);opacity:1}", "ease-out"},
	{"slideright", "Slide in right", "0%{transform:translateX(40px);opacity:0}100%{transform:translateX(0px);opacity:1}", "ease-out"},
	{"slideup", "Slide up", "0%{transform:translateY(40px);opacity:0}100%{transform:translateY(0px);opacity:1}", "ease-out"},
	{"slidedown", "Slide down", "0%{transform:translateY(-40px);opacity:0}100%{transform:translateY(0px);opacity:1}", "ease-out"},
	{"zoomin", "Zoom in", "0%{transform:scale(0.2);opacity:0}100%{transform:scale(1);opacity:1}", "ease-out"},
	{"pop", "Pop", "0%{transform:scale(0.6)}70%{transform:scale(1.1)}100%{transform:scale(1)}", "ease-out"},
	{"pulse", "Pulse", "0%{opacity:1}50%{opacity:0.35}100%{opacity:1}", "ease-in-out"},
	{"breathe", "Breathe", "0%{transform:scale(1)}50%{transform:scale(1.05)}100%{transform:scale(1)}", "ease-in-out"},
	{"wave", "Wave", "0%{transform:translateY(0px)}30%{transform:translateY(-18px)}60%{transform:translateY(0px)}100%{transform:translateY(0px)}", "ease-in-out"},
	{"bounce", "Bounce", "0%{transform:translateY(0px)}40%{transform:translateY(-24px)}70%{transform:translateY(0px)}85%{transform:translateY(-6px)}100%{transform:translateY(0px)}", "ease-out"},
	{"float", "Float", "0%{transform:translateY(0px)}50%{transform:translateY(-12px)}100%{transform:translateY(0px)}", "ease-in-out"},
	{"spin", "Spin", "0%{transform:rotate(0deg)}25%{transform:rotate(90deg)}50%{transform:rotate(180deg)}75%{transform:rotate(270deg)}100%{transform:rotate(360deg)}", "linear"},
	{"shake", "Shake", "0%{transform:translateX(0px)}25%{transform:translateX(-8px)}75%{transform:translateX(8px)}100%{transform:translateX(0px)}", "ease-in-out"},
	{"heartbeat", "Heartbeat", "0%{transform:scale(1)}14%{transform:scale(1.2)}28%{transform:scale(1)}42%{transform:scale(1.2)}70%{transform:scale(1)}100%{transform:scale(1)}", "ease-in-out"},
	{"blink", "Blink", "0%{opacity:1}49%{opacity:1}50%{opacity:0}100%{opacity:0}", "linear"},
	{"flash", "Flash", "0%{opacity:1}25%{opacity:0}50%{opacity:1}75%{opacity:0}100%{opacity:1}", "linear"},
	{"wobble", "Wobble", "0%{transform:translateX(0px) rotate(0deg)}15%{transform:translateX(-20px) rotate(-5deg)}30%{transform:translateX(14px) rotate(3deg)}45%{transform:translateX(-10px) rotate(-3deg)}60%{transform:translateX(6px) rotate(2deg)}75%{transform:translateX(-3px) rotate(-1deg)}100%{transform:translateX(0px) rotate(0deg)}", "ease-in-out"},
	{"swing", "Swing", "0%{transform:rotate(0deg)}20%{transform:rotate(15deg)}40%{transform:rotate(-10deg)}60%{transform:rotate(5deg)}80%{transform:rotate(-5deg)}100%{transform:rotate(0deg)}", "ease-in-out"},
	{"tada", "Tada", "0%{transform:scale(1) rotate(0deg)}10%{transform:scale(0.9) rotate(-3deg)}30%{transform:scale(1.1) rotate(3deg)}50%{transform:scale(1.1) rotate(-3deg)}70%{transform:scale(1.1) rotate(3deg)}100%{transform:scale(1) rotate(0deg)}", "ease-in-out"},
	{"rubber", "Rubber band", "0%{transform:scale(1)}30%{transform:scale(1.25)}40%{transform:scale(0.75)}60%{transform:scale(1.15)}80%{transform:scale(0.95)}100%{transform:scale(1)}", "ease-out"},
	{"zoomout", "Zoom out", "0%{transform:scale(1);opacity:1}100%{transform:scale(0.2);opacity:0}", "ease-in"},
	{"fadeout", "Fade out", "0%{opacity:1}100%{opacity:0}", "ease-in"},
}

// Orbit geometry: a wide ellipse around the Sun, seen from slightly above.
// The moon starts at its right-hand end and travels clockwise, so the lower
// half of the lap passes in front of the Sun and the upper half behind it.
const (
	orbitA = 165.0
	orbitB = 70.0
)

// orbitStops lists the keyframe percentages of the orbit: every 5% for the
// path, plus 1% steps around the two ends of the ellipse where the moons swap.
var orbitStops = []int{0, 1, 2, 5, 10, 15, 20, 25, 30, 35, 40, 45, 48, 49, 50, 51, 52, 55, 60, 65, 70, 75, 80, 85, 90, 95, 97, 98, 99, 100}

// orbitShown says whether the front or back moon is visible at a stop. The
// front moon owns the lower half of the lap and the back moon the upper half.
// A moon arrives (49% / 98%) one stop before the other leaves (52% / 2%), so
// the swap at the clear left and right ends is never half-transparent.
func orbitShown(front bool, pct int) bool {
	if front {
		return pct <= 51 || pct >= 98
	}
	return pct >= 49 || pct <= 1
}

// orbitFrames builds keyframes for one moon of the front/back pair. The
// engine cannot change layer order mid-animation, so two moons share the same
// path: one above the Sun and one below it. Stops use whole percentages; the
// engine ignores fractional ones.
func orbitFrames(front bool) string {
	var b strings.Builder
	for i, pct := range orbitStops {
		// Opacity alternates by 1% between stops: the engine ignores a track
		// whose neighbouring stops are equal, so a flat hold would never flip.
		op := "0"
		switch show := orbitShown(front, pct); {
		case show && i%2 == 0:
			op = "1"
		case show:
			op = "0.99"
		case i%2 == 1:
			op = "0.01"
		}
		th := 2 * math.Pi * float64(pct) / fullScale
		fmt.Fprintf(&b, "%d%%{transform:translate(%.1fpx,%.1fpx);opacity:%s}", pct, orbitA*(math.Cos(th)-1), orbitB*math.Sin(th), op)
	}
	return b.String()
}

// hiddenPresets power the starter poster. They are valid in saved files but
// not offered in the Effects list.
var hiddenPresets = []preset{
	{"orbitfront", "Orbit front", orbitFrames(true), "linear"},
	{"orbitback", "Orbit back", orbitFrames(false), "linear"},
}

func findPreset(id string) (preset, bool) {
	for _, p := range slices.Concat(presets, hiddenPresets) {
		if p.ID == id {
			return p, true
		}
	}
	return preset{}, false
}

// animIDs lists a layer's effects in the order they were added.
func (l layer) animIDs() []string {
	var out []string
	for _, id := range strings.Split(l.Anim, ",") {
		if _, ok := findPreset(id); ok && !slices.Contains(out, id) {
			out = append(out, id)
		}
	}
	return out
}

func (l layer) hasAnim(id string) bool { return slices.Contains(l.animIDs(), id) }

// toggleAnim adds an effect or removes it when it is already on the layer.
func (l *layer) toggleAnim(id string) {
	ids := l.animIDs()
	if i := slices.Index(ids, id); i >= 0 {
		ids = slices.Delete(ids, i, i+1)
	} else {
		ids = append(ids, id)
	}
	l.Anim = strings.Join(ids, ",")
}

// ActiveNames is the readable list shown at the top of the Effects tab.
func (l layer) ActiveNames() string {
	var names []string
	for _, id := range l.animIDs() {
		p, _ := findPreset(id)
		names = append(names, p.Label)
	}
	if len(names) == 0 {
		return "No effects yet. Pick one below."
	}
	return strings.Join(names, "  +  ")
}

func (l layer) speed() int {
	if l.Speed < minSpeed || l.Speed > maxSpeed {
		return defaultSpeed
	}
	return l.Speed
}
func (l layer) SpeedMS() int { return l.speed() }
func (l layer) DelayMS() int { return max(0, min(maxDelay, l.Delay)) }
func (l layer) RepeatText() string {
	if l.Repeat <= 0 {
		return "Forever"
	}
	return fmt.Sprintf("%d×", l.Repeat)
}
func (l layer) DirectionText() string {
	if l.Alt {
		return "Back and forth"
	}
	return "Forward only"
}
func validEase(e string) bool {
	return slices.ContainsFunc(easings, func(r motionRow) bool { return r.ID == "ease-"+e || (e == "" && r.ID == "ease-auto") })
}

// animationCSS is the animation declaration for a layer, one entry per effect
// so several can play together, or "" when it has none.
func (l layer) animationCSS() string {
	var parts []string
	for _, id := range l.animIDs() {
		p, _ := findPreset(id)
		ease := p.Ease
		if l.Ease != "" {
			ease = l.Ease
		}
		count := "infinite"
		if l.Repeat > 0 {
			count = fmt.Sprint(l.Repeat)
		}
		dir := "normal"
		if l.Alt {
			dir = "alternate"
		}
		parts = append(parts, fmt.Sprintf("own-%s %dms %s %dms %s %s both", p.ID, l.speed(), ease, l.DelayMS(), count, dir))
	}
	if len(parts) == 0 {
		return ""
	}
	return "animation:" + strings.Join(parts, ",") + ";"
}

// animationSheet writes the keyframes the exported document needs.
func animationSheet(used map[string]bool) string {
	var b strings.Builder
	for _, p := range slices.Concat(presets, hiddenPresets) {
		if used[p.ID] {
			fmt.Fprintf(&b, "@keyframes own-%s{%s}\n", p.ID, p.Frames)
		}
	}
	return b.String()
}

type motionRow struct{ ID, Label, Class string }

func (s *studio) allPresets() []motionRow {
	rows := []motionRow{{"anim-none", "None", ""}}
	a := s.Active()
	if a.Anim == "" {
		rows[0].Class = "on"
	}
	for _, p := range presets {
		row := motionRow{"anim-" + p.ID, p.Label, ""}
		if a.hasAnim(p.ID) {
			row.Label, row.Class = "✓  "+p.Label, "on"
		}
		rows = append(rows, row)
	}
	return rows
}

// Presets returns the visible window of the preset list.
func (s *studio) Presets() []motionRow {
	all := s.allPresets()
	s.AnimOffset = max(0, min(s.AnimOffset, len(all)-animRows))
	return all[s.AnimOffset : s.AnimOffset+animRows]
}
func (s *studio) AnimInfo() string {
	n := len(presets) + 1
	return fmt.Sprintf("%d–%d of %d · scroll", s.AnimOffset+1, min(n, s.AnimOffset+animRows), n)
}

// Easings splits the easing buttons into two rows of three, marking the one in use.
func (s *studio) Easings() (first, second []motionRow) {
	cur := "ease-auto"
	if e := s.Active().Ease; e != "" {
		cur = "ease-" + e
	}
	rows := slices.Clone(easings)
	for i := range rows {
		if rows[i].ID == cur {
			rows[i].Class = "on"
		}
	}
	return rows[:3], rows[3:]
}

// PlayText is the label of the in-tab play button.
func (s *studio) PlayText() string {
	switch {
	case s.Playing && s.Paused:
		return "▶  Resume"
	case s.Playing:
		return "❚❚  Pause"
	}
	return "▶  Play"
}

// scrollAnims moves the preset window by rows, clamped to the list.
func (s *studio) scrollAnims(rows int) {
	s.AnimOffset = max(0, min(s.AnimOffset+rows, len(presets)+1-animRows))
}

// wheel scrolls the preset list when the pointer is over it.
func (s *studio) wheel(ctx context.Context, x, y, _, dy float64) (bool, error) {
	if ok, err := s.wheelTL(ctx, x, y, dy); ok || err != nil {
		return ok, err
	}
	if !s.MotionPanel() || dy == 0 {
		return false, nil
	}
	b, ok := s.page.BoxByID("anims")
	if !ok || x < b.X || x > b.X+b.W || y < b.Y || y > b.Y+b.H {
		return false, nil
	}
	// The window passes the raw wheel offset: scrolling down is negative.
	step := -1
	if dy < 0 {
		step = 1
	}
	s.scrollAnims(step)
	s.page.SetData(s)
	return true, s.page.Redraw(ctx)
}

// setExtra replaces one declaration in the free-form extra CSS.
func (l *layer) setExtra(name, value string) {
	var keep []string
	for _, d := range strings.Split(l.Extra, ";") {
		if k, _, _ := strings.Cut(d, ":"); strings.TrimSpace(d) != "" && strings.ToLower(strings.TrimSpace(k)) != name {
			keep = append(keep, strings.TrimSpace(d))
		}
	}
	if value != "" {
		keep = append(keep, name+":"+value)
	}
	l.Extra = ""
	if len(keep) > 0 {
		l.Extra = strings.Join(keep, ";") + ";"
	}
}

// effect applies an Effects or Style tab button to a layer. It reports false
// for an id it does not own.
func (l *layer) effect(id string) bool {
	switch id {
	case "anim-none", "fx-clear":
		l.Anim = ""
	case "speed-dec":
		l.Speed = max(minSpeed, l.speed()-speedStepFor(l.speed()-1))
	case "speed-inc":
		l.Speed = min(maxSpeed, l.speed()+speedStepFor(l.speed()))
	case "delay-dec":
		l.Delay = max(0, l.DelayMS()-delayStep)
	case "delay-inc":
		l.Delay = min(maxDelay, l.DelayMS()+delayStep)
	case "repeat-next":
		i := slices.Index(repeatSteps, l.Repeat)
		l.Repeat = repeatSteps[(i+1)%len(repeatSteps)]
	case "alt":
		l.Alt = !l.Alt
	case "radius-dec":
		l.Radius = max(0, l.Radius-cornerStep)
	case "radius-inc":
		l.Radius = min(min(l.W, l.H)/half, l.Radius+cornerStep)
	case "radius-pill":
		l.Radius = min(l.W, l.H) / half
	case "radius-square":
		l.Radius = 0
	case "fx-none":
		l.setExtra("box-shadow", "")
	case "fx-soft":
		l.setExtra("box-shadow", "0 4px 14px #00000033")
	case "fx-lift":
		l.setExtra("box-shadow", "0 12px 28px #00000055")
	case "fx-hard":
		l.setExtra("box-shadow", "5px 6px 0 #191b36")
	default:
		if e, ok := strings.CutPrefix(id, "ease-"); ok {
			if e == "auto" {
				e = ""
			}
			if !validEase(e) {
				return false
			}
			l.Ease = e
			return true
		}
		name, ok := strings.CutPrefix(id, "anim-")
		if _, found := findPreset(name); !ok || !found {
			return false
		}
		l.toggleAnim(name)
	}
	return true
}

// speedStepFor is fine-grained for quick effects and coarse for slow ones, so
// a 14 second orbit is a few clicks away instead of dozens.
func speedStepFor(ms int) int {
	if ms >= slowAbove {
		return slowStep
	}
	return speedStep
}
