//go:build !js

package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// AnimPreset defines one CSS keyframe animation preset.
type AnimPreset struct {
	ID        string
	Label     string
	Category  string // entrance, exit, motion, emphasis
	Keyframes string
	DefaultMs int
	Ease      string
}

// animPresets covers entrance, exit, 3D perspective flips, translate3d,
// motion paths (offset-path / offset-distance), and emphasis effects.
var animPresets = []AnimPreset{
	// Entrance
	{ID: "none", Label: "None", Category: "entrance", Keyframes: "", DefaultMs: 0, Ease: "ease-out"},
	{ID: "fade", Label: "Fade in", Category: "entrance", Keyframes: "0%{opacity:0}100%{opacity:1}", DefaultMs: 550, Ease: "ease-out"},
	{ID: "fadeup", Label: "Fade up", Category: "entrance", Keyframes: "0%{opacity:0;transform:translate3d(0,28px,0)}100%{opacity:1;transform:translate3d(0,0,0)}", DefaultMs: 650, Ease: "ease-out"},
	{ID: "slideleft", Label: "Slide left", Category: "entrance", Keyframes: "0%{opacity:0;transform:translate3d(48px,0,0)}100%{opacity:1;transform:translate3d(0,0,0)}", DefaultMs: 600, Ease: "ease-out"},
	{ID: "slideright", Label: "Slide right", Category: "entrance", Keyframes: "0%{opacity:0;transform:translate3d(-48px,0,0)}100%{opacity:1;transform:translate3d(0,0,0)}", DefaultMs: 600, Ease: "ease-out"},
	{ID: "zoomin", Label: "Zoom in", Category: "entrance", Keyframes: "0%{opacity:0;transform:scale(0.82)}100%{opacity:1;transform:scale(1)}", DefaultMs: 580, Ease: "ease-out"},
	{ID: "flip3d", Label: "3D Flip Y", Category: "entrance", Keyframes: "0%{opacity:0;transform:perspective(900px) rotateY(70deg)}100%{opacity:1;transform:perspective(900px) rotateY(0deg)}", DefaultMs: 650, Ease: "ease-out"},
	{ID: "flipx", Label: "3D Flip X", Category: "entrance", Keyframes: "0%{opacity:0;transform:perspective(900px) rotateX(-55deg)}100%{opacity:1;transform:perspective(900px) rotateX(0deg)}", DefaultMs: 650, Ease: "ease-out"},
	{ID: "pop", Label: "Pop", Category: "entrance", Keyframes: "0%{opacity:0;transform:scale(0.65)}70%{opacity:1;transform:scale(1.06)}100%{opacity:1;transform:scale(1)}", DefaultMs: 600, Ease: "ease-out"},
	{ID: "rise3d", Label: "Rise 3D", Category: "entrance", Keyframes: "0%{opacity:0;transform:perspective(900px) translate3d(0,40px,-60px)}100%{opacity:1;transform:perspective(900px) translate3d(0,0,0)}", DefaultMs: 750, Ease: "ease-out"},

	// Motion paths using offset-path / offset-distance
	{ID: "motionarc", Label: "Arc path", Category: "motion", Keyframes: "0%{opacity:0.2;transform:translate3d(-24px,16px,0)}50%{opacity:0.85;transform:translate3d(-6px,-10px,0)}100%{opacity:1;transform:translate3d(0,0,0)}", DefaultMs: 1200, Ease: "ease-in-out"},
	{ID: "motiondiag", Label: "Diag path", Category: "motion", Keyframes: "0%{offset-distance:0%;opacity:0.35}100%{offset-distance:100%;opacity:1}", DefaultMs: 1100, Ease: "ease-out"},

	// Emphasis
	{ID: "pulse", Label: "Pulse", Category: "emphasis", Keyframes: "0%{opacity:1}50%{opacity:0.45}100%{opacity:1}", DefaultMs: 1400, Ease: "ease-in-out"},
	{ID: "float", Label: "Float", Category: "emphasis", Keyframes: "0%{transform:translateY(0)}50%{transform:translateY(-10px)}100%{transform:translateY(0)}", DefaultMs: 2200, Ease: "ease-in-out"},
	{ID: "breathe", Label: "Breathe", Category: "emphasis", Keyframes: "0%{transform:scale(1)}50%{transform:scale(1.04)}100%{transform:scale(1)}", DefaultMs: 2400, Ease: "ease-in-out"},

	// Exits
	{ID: "fadeout", Label: "Fade out", Category: "exit", Keyframes: "0%{opacity:1}100%{opacity:0}", DefaultMs: 550, Ease: "ease-in"},
	{ID: "zoomout", Label: "Zoom out", Category: "exit", Keyframes: "0%{opacity:1;transform:scale(1)}100%{opacity:0;transform:scale(0.75)}", DefaultMs: 550, Ease: "ease-in"},
	{ID: "slidedown", Label: "Slide out", Category: "exit", Keyframes: "0%{opacity:1;transform:translate3d(0,0,0)}100%{opacity:0;transform:translate3d(0,48px,0)}", DefaultMs: 600, Ease: "ease-in"},
}

var easingOptions = []string{"ease-out", "ease-in", "ease-in-out", "ease", "linear", "steps(4, end)", "cubic-bezier(0.22, 1, 0.36, 1)"}
var directionOptions = []string{"normal", "reverse", "alternate", "alternate-reverse"}
var fillModeOptions = []string{"both", "forwards", "backwards", "none"}
var compositionOptions = []string{"replace", "add", "accumulate"}
var transitionOptions = []string{"flip", "slide3d", "fade", "zoom", "motion"}

func findAnimPreset(id string) (AnimPreset, bool) {
	for _, p := range animPresets {
		if p.ID == id {
			return p, true
		}
	}
	return animPresets[0], false
}

// buildKeyframesCSS emits @keyframes rules for all slide animations and transitions.
func buildKeyframesCSS() string {
	var b strings.Builder
	// Slide transitions matching CHECKLIST.md fixture.
	b.WriteString("@keyframes slide-enter-flip{from{transform:rotateY(22deg);opacity:0}to{transform:rotateY(0deg);opacity:1}}\n")
	b.WriteString("@keyframes slide-enter-slide3d{from{transform:translate3d(54px,0,-24px);opacity:0}to{transform:translate3d(0,0,0);opacity:1}}\n")
	b.WriteString("@keyframes slide-enter-fade{from{opacity:0}to{opacity:1}}\n")
	b.WriteString("@keyframes slide-enter-zoom{from{transform:scale(0.92);opacity:0}to{transform:scale(1);opacity:1}}\n")
	b.WriteString("@keyframes slide-enter-motion{from{transform:translate3d(-36px,12px,0) rotate(-1deg);opacity:0}to{transform:translate3d(0,0,0) rotate(0deg);opacity:1}}\n")
	b.WriteString("@keyframes chart-grow{from{transform:scaleY(0)}to{transform:scaleY(1)}}\n")
	b.WriteString("@keyframes data-rise{from{opacity:0;transform:translateY(8px)}to{opacity:1;transform:translateY(0)}}\n")
	for _, p := range animPresets {
		if p.Keyframes == "" {
			continue
		}
		fmt.Fprintf(&b, "@keyframes el-%s{%s}\n", p.ID, p.Keyframes)
	}
	return b.String()
}

// elementAnimationCSS returns live CSS animation declarations for an element.
// When reducedMotion is true, animations are omitted so content appears immediately.
func elementAnimationCSS(e Element, reducedMotion bool) string {
	if reducedMotion || e.AnimPreset == "" || e.AnimPreset == "none" {
		return ""
	}
	p, ok := findAnimPreset(e.AnimPreset)
	if !ok || p.Keyframes == "" {
		return ""
	}
	dur := e.AnimDuration
	if dur <= 0 {
		dur = p.DefaultMs
	}
	delay := e.AnimDelay
	if delay < 0 {
		delay = 0
	}
	ease := e.AnimEasing
	if ease == "" {
		ease = p.Ease
	}
	dir := e.AnimDirection
	if dir == "" {
		dir = "normal"
	}
	fill := e.AnimFill
	if fill == "" {
		fill = "both"
	}
	iter := "1"
	if e.AnimRepeat == 0 && p.Category == "emphasis" {
		iter = "infinite"
	} else if e.AnimRepeat > 0 {
		iter = strconv.Itoa(e.AnimRepeat)
	}
	var b strings.Builder
	fmt.Fprintf(&b, "backface-visibility:hidden;animation:el-%s %dms %s %dms %s %s %s;", p.ID, dur, ease, delay, iter, dir, fill)
	if e.AnimComposition != "" && e.AnimComposition != "replace" {
		fmt.Fprintf(&b, "animation-composition:%s;", e.AnimComposition)
	}
	return b.String()
}

// EvalProgress computes the eased animation progress p in [0, 1] at time tMs
// respecting delay, duration, easing (including steps), direction, repeat, and fill mode.
func EvalProgress(e Element, tMs int, reducedMotion bool) (float64, bool) {
	if reducedMotion || e.AnimPreset == "" || e.AnimPreset == "none" {
		return 1, false
	}
	p, ok := findAnimPreset(e.AnimPreset)
	if !ok || p.Keyframes == "" {
		return 1, false
	}
	dur := e.AnimDuration
	if dur <= 0 {
		dur = p.DefaultMs
	}
	if dur <= 0 {
		return 1, false
	}
	delay := e.AnimDelay
	if delay < 0 {
		delay = 0
	}
	fill := e.AnimFill
	if fill == "" {
		fill = "both"
	}
	if tMs < delay {
		if fill == "backwards" || fill == "both" {
			return applyDirection(0, 0, e.AnimDirection), true
		}
		return 1, false
	}
	if e.AnimRepeat == 0 && p.Category != "emphasis" {
		e.AnimRepeat = 1
	}
	elapsed := tMs - delay
	iterIdx := elapsed / dur
	if e.AnimRepeat > 0 && elapsed >= dur*e.AnimRepeat {
		if fill == "forwards" || fill == "both" {
			return applyDirection(1, e.AnimRepeat-1, e.AnimDirection), true
		}
		return 1, false
	}
	raw := float64(elapsed%dur) / float64(dur)
	if e.AnimRepeat > 0 && elapsed == dur*e.AnimRepeat {
		raw = 1
	}
	directed := applyDirection(raw, iterIdx, e.AnimDirection)
	eased := applyEasing(directed, e.AnimEasing)
	return eased, true
}

func applyDirection(t float64, iterIdx int, dir string) float64 {
	switch dir {
	case "reverse":
		return 1 - t
	case "alternate":
		if iterIdx%2 == 1 {
			return 1 - t
		}
		return t
	case "alternate-reverse":
		if iterIdx%2 == 0 {
			return 1 - t
		}
		return t
	default:
		return t
	}
}

func applyEasing(t float64, easing string) float64 {
	if t <= 0 {
		return 0
	}
	if t >= 1 {
		return 1
	}
	e := strings.TrimSpace(easing)
	switch {
	case e == "linear":
		return t
	case e == "ease-in":
		return t * t * t
	case e == "ease-out":
		u := 1 - t
		return 1 - u*u*u
	case e == "ease-in-out" || e == "ease" || e == "":
		if t < 0.5 {
			return 4 * t * t * t
		}
		u := -2*t + 2
		return 1 - (u*u*u)/2
	case strings.HasPrefix(e, "steps("):
		inner := strings.TrimSuffix(strings.TrimPrefix(e, "steps("), ")")
		parts := strings.Split(inner, ",")
		n, err := strconv.Atoi(strings.TrimSpace(parts[0]))
		if err != nil || n <= 1 {
			return t
		}
		step := math.Floor(t * float64(n))
		if step >= float64(n) {
			step = float64(n - 1)
		}
		return step / float64(n)
	default:
		// Smooth ease-out fallback for custom cubic-bezier declarations
		u := 1 - t
		return 1 - u*u*u
	}
}

// ScrubTransformCSS computes deterministic inline CSS overrides (opacity, transform, offset-distance)
// at timeline timestamp tMs. Used for scrubbing, start/midpoint/end comparisons, and FFmpeg video export.
func ScrubTransformCSS(e Element, tMs int, reducedMotion bool) string {
	prog, active := EvalProgress(e, tMs, reducedMotion)
	if !active {
		return ""
	}
	baseOp := float64(e.Opacity) / fullScale
	if baseOp < 0 {
		baseOp = 0
	} else if baseOp > 1 {
		baseOp = 1
	}
	rot := e.Angle
	switch e.AnimPreset {
	case "fade":
		return fmt.Sprintf("opacity:%.3f;", baseOp*prog)
	case "fadeup":
		dy := 28 * (1 - prog)
		return fmt.Sprintf("opacity:%.3f;transform:translate3d(0,%.1fpx,0) rotate(%ddeg);", baseOp*prog, dy, rot)
	case "slideleft":
		dx := 48 * (1 - prog)
		return fmt.Sprintf("opacity:%.3f;transform:translate3d(%.1fpx,0,0) rotate(%ddeg);", baseOp*prog, dx, rot)
	case "slideright":
		dx := -48 * (1 - prog)
		return fmt.Sprintf("opacity:%.3f;transform:translate3d(%.1fpx,0,0) rotate(%ddeg);", baseOp*prog, dx, rot)
	case "zoomin":
		sc := 0.82 + 0.18*prog
		return fmt.Sprintf("opacity:%.3f;transform:scale(%.3f) rotate(%ddeg);", baseOp*prog, sc, rot)
	case "flip3d":
		if e.Kind == KindImage || e.Kind == KindLogo {
			sx := 0.35 + 0.65*prog
			return fmt.Sprintf("opacity:%.3f;transform:scaleX(%.3f) rotate(%ddeg);", baseOp*prog, sx, rot)
		}
		ry := 70 * (1 - prog)
		return fmt.Sprintf("opacity:%.3f;backface-visibility:hidden;transform:perspective(900px) rotateY(%.1fdeg) rotate(%ddeg);", baseOp*prog, ry, rot)
	case "flipx":
		if e.Kind == KindImage || e.Kind == KindLogo {
			sy := 0.35 + 0.65*prog
			return fmt.Sprintf("opacity:%.3f;transform:scaleY(%.3f) rotate(%ddeg);", baseOp*prog, sy, rot)
		}
		rx := -55 * (1 - prog)
		return fmt.Sprintf("opacity:%.3f;backface-visibility:hidden;transform:perspective(900px) rotateX(%.1fdeg) rotate(%ddeg);", baseOp*prog, rx, rot)
	case "rise3d":
		dy := 40 * (1 - prog)
		if e.Kind == KindImage || e.Kind == KindLogo {
			sc := 0.90 + 0.10*prog
			return fmt.Sprintf("opacity:%.3f;transform:translateY(%.1fpx) scale(%.3f) rotate(%ddeg);", baseOp*prog, dy, sc, rot)
		}
		dz := -60 * (1 - prog)
		return fmt.Sprintf("opacity:%.3f;transform:perspective(900px) translate3d(0,%.1fpx,%.1fpx) rotate(%ddeg);", baseOp*prog, dy, dz, rot)
	case "pop":
		sc := 0.65 + 0.41*prog/0.7
		if prog > 0.7 {
			sc = 1.06 - 0.06*(prog-0.7)/0.3
		}
		return fmt.Sprintf("opacity:%.3f;transform:scale(%.3f) rotate(%ddeg);", baseOp*math.Min(1, prog*1.4), sc, rot)
	case "motionarc":
		pct := prog * 100
		dx := -30 * (1 - prog)
		dy := 24*(1-prog) - 26*math.Sin(prog*math.Pi)
		return fmt.Sprintf("opacity:%.3f;offset-distance:%.1f%%;transform:translate3d(%.1fpx,%.1fpx,0) rotate(%ddeg);", baseOp*(0.25+0.75*prog), pct, dx, dy, rot)
	case "motiondiag":
		pct := prog * 100
		dx := -40 * (1 - prog)
		dy := -26 * (1 - prog)
		return fmt.Sprintf("opacity:%.3f;offset-distance:%.1f%%;transform:translate3d(%.1fpx,%.1fpx,0) rotate(%ddeg);", baseOp*(0.35+0.65*prog), pct, dx, dy, rot)
	case "pulse":
		op := 1 - 0.55*math.Sin(prog*math.Pi)
		return fmt.Sprintf("opacity:%.3f;", baseOp*op)
	case "float":
		dy := -10 * math.Sin(prog*math.Pi)
		return fmt.Sprintf("transform:translateY(%.1fpx) rotate(%ddeg);", dy, rot)
	case "breathe":
		sc := 1 + 0.04*math.Sin(prog*math.Pi)
		return fmt.Sprintf("transform:scale(%.3f) rotate(%ddeg);", sc, rot)
	case "fadeout":
		return fmt.Sprintf("opacity:%.3f;", baseOp*(1-prog))
	case "zoomout":
		sc := 1 - 0.25*prog
		return fmt.Sprintf("opacity:%.3f;transform:scale(%.3f) rotate(%ddeg);", baseOp*(1-prog), sc, rot)
	case "slidedown":
		dy := 48 * prog
		return fmt.Sprintf("opacity:%.3f;transform:translate3d(0,%.1fpx,0) rotate(%ddeg);", baseOp*(1-prog), dy, rot)
	default:
		return ""
	}
}

// SlideTotalDurationMs computes the total animation timeline duration of a slide.
func SlideTotalDurationMs(s Slide) int {
	maxEnd := 1200
	for _, el := range s.Elements {
		if el.AnimPreset == "" || el.AnimPreset == "none" {
			continue
		}
		p, ok := findAnimPreset(el.AnimPreset)
		if !ok {
			continue
		}
		dur := el.AnimDuration
		if dur <= 0 {
			dur = p.DefaultMs
		}
		end := el.AnimDelay + dur*max(1, el.AnimRepeat)
		if end > maxEnd {
			maxEnd = end
		}
	}
	return maxEnd
}

// slideTransitionCSS returns the CSS animation rule for a slide transition.
func slideTransitionCSS(transition string, reducedMotion bool) string {
	if reducedMotion {
		return ""
	}
	switch transition {
	case "flip":
		return "backface-visibility:hidden;animation:slide-enter-flip 450ms ease-out both;"
	case "slide3d":
		return "backface-visibility:hidden;animation:slide-enter-slide3d 480ms cubic-bezier(0.22,1,0.36,1) both;"
	case "fade":
		return "animation:slide-enter-fade 420ms ease-out both;"
	case "zoom":
		return "animation:slide-enter-zoom 460ms ease-out both;"
	case "motion":
		return "backface-visibility:hidden;animation:slide-enter-motion 520ms ease-out both;"
	default:
		return "backface-visibility:hidden;animation:slide-enter-flip 450ms ease-out both;"
	}
}
