package main

import (
	"math"
	"regexp"
	"strconv"
	"strings"
)

// The engine cannot seek a running animation, so a parked or scrubbed preview
// does not use animations at all: poseAt works out where each animated layer
// would be at a given time and the layer is drawn with that as plain CSS.
// Presets only change transform and opacity, so those are all it handles.

const bezierEpsilon = 1e-6 // curve-solving tolerance for bezier

// fn is one transform function, such as translateY(-12px).
type fn struct {
	name  string
	args  []float64
	units []string
}

// stop is one keyframe's value for a single property.
type stop struct {
	at  float64 // 0..1
	fns []fn    // transform, if that is the property
	num float64 // opacity
}

var (
	stopRE = regexp.MustCompile(`([0-9.]+)%\{([^}]*)\}`)
	fnRE   = regexp.MustCompile(`([a-zA-Z]+)\(([^)]*)\)`)
	numRE  = regexp.MustCompile(`^(-?[0-9.]+)([a-z%]*)$`)
)

// parseTransform reads "translateX(4px) rotate(5deg)".
func parseTransform(v string) []fn {
	var out []fn
	for _, m := range fnRE.FindAllStringSubmatch(v, -1) {
		f := fn{name: m[1]}
		for _, a := range strings.Split(m[2], ",") {
			n := numRE.FindStringSubmatch(strings.TrimSpace(a))
			if n == nil {
				return nil
			}
			x, _ := strconv.ParseFloat(n[1], 64)
			f.args, f.units = append(f.args, x), append(f.units, n[2])
		}
		out = append(out, f)
	}
	return out
}

// tracks splits keyframes into one list of stops per property.
func tracks(frames string) (transform, opacity []stop) {
	for _, m := range stopRE.FindAllStringSubmatch(frames, -1) {
		pct, _ := strconv.ParseFloat(m[1], 64)
		for _, decl := range strings.Split(m[2], ";") {
			name, val, ok := strings.Cut(decl, ":")
			if !ok {
				continue
			}
			switch strings.TrimSpace(name) {
			case "transform":
				if f := parseTransform(val); f != nil {
					transform = append(transform, stop{at: pct / fullScale, fns: f})
				}
			case "opacity":
				if x, err := strconv.ParseFloat(strings.TrimSpace(val), 64); err == nil {
					opacity = append(opacity, stop{at: pct / fullScale, num: x})
				}
			}
		}
	}
	return transform, opacity
}

// bezier solves a CSS cubic-bezier timing curve for progress x.
func bezier(x1, y1, x2, y2, x float64) float64 {
	axis := func(a, b, t float64) float64 { // 3(1-t)^2 t a + 3(1-t) t^2 b + t^3
		u := 1 - t
		return 3*u*u*t*a + 3*u*t*t*b + t*t*t
	}
	lo, hi, t := 0.0, 1.0, x
	for range 40 {
		if cx := axis(x1, x2, t); math.Abs(cx-x) < bezierEpsilon {
			break
		} else if cx < x {
			lo = t
		} else {
			hi = t
		}
		t = (lo + hi) / 2 //nolint:mnd // bisection midpoint.
	}
	return axis(y1, y2, t)
}

// ease maps linear progress through a named CSS timing function.

//nolint:mnd // The bezier control points are the CSS timing-function definitions.
func ease(name string, x float64) float64 {
	switch name {
	case "linear":
		return x
	case "ease-in":
		return bezier(0.42, 0, 1, 1, x)
	case "ease-out":
		return bezier(0, 0, 0.58, 1, x)
	case "ease-in-out":
		return bezier(0.42, 0, 0.58, 1, x)
	}
	return bezier(0.25, 0.1, 0.25, 1, x) // ease
}

// segment finds the keyframes around progress p and how far between them.
func segment(stops []stop, p float64, timing string) (a, b stop, f float64) {
	if p <= stops[0].at {
		return stops[0], stops[0], 0
	}
	for i := 1; i < len(stops); i++ {
		if p <= stops[i].at {
			a, b = stops[i-1], stops[i]
			span := b.at - a.at
			if span <= 0 {
				return b, b, 0
			}
			return a, b, ease(timing, (p-a.at)/span)
		}
	}
	last := stops[len(stops)-1]
	return last, last, 0
}

func number(x float64) string {
	return strconv.FormatFloat(math.Round(x*1000)/1000, 'f', -1, 64) //nolint:mnd // round to 3 decimal places.
}

// mix interpolates two transform lists that share the same functions.
func mix(a, b []fn, f float64) string {
	parts := make([]string, 0, len(a))
	for i := range a {
		args := make([]string, len(a[i].args))
		for k := range a[i].args {
			v := a[i].args[k]
			if i < len(b) && b[i].name == a[i].name && k < len(b[i].args) {
				v += (b[i].args[k] - v) * f
			}
			args[k] = number(v) + a[i].units[k]
		}
		parts = append(parts, a[i].name+"("+strings.Join(args, ",")+")")
	}
	return strings.Join(parts, " ")
}

// progress is how far through one run of an animation it is at time t (ms
// since its start), including delay, repeat count and alternate direction.
func progress(t, dur int, count int, alt bool) float64 {
	if t <= 0 || dur <= 0 {
		return 0 // before it starts, the first keyframe holds
	}
	runs := float64(t) / float64(dur)
	if count > 0 && runs >= float64(count) {
		runs = float64(count) // finished: the last keyframe holds
	}
	whole := math.Floor(runs)
	frac := runs - whole
	if count > 0 && runs >= float64(count) {
		whole, frac = float64(count-1), 1
	}
	if alt && int(whole)%2 == 1 {
		return 1 - frac
	}
	return frac
}

// poseCSS is where the layer's animations put it at ms, as plain CSS. Later
// effects override earlier ones for the same property, as in CSS.
func (l layer) poseCSS(ms int) string {
	var transform string
	opacity := ""
	for _, id := range l.animIDs() {
		p, _ := findPreset(id)
		timing := p.Ease
		if l.Ease != "" {
			timing = l.Ease
		}
		prog := progress(ms-l.DelayMS(), l.speed(), l.Repeat, l.Alt)
		ts, os := tracks(p.Frames)
		if len(ts) > 0 {
			a, b, f := segment(ts, prog, timing)
			transform = mix(a.fns, b.fns, f)
		}
		if len(os) > 0 {
			a, b, f := segment(os, prog, timing)
			opacity = number(a.num + (b.num-a.num)*f)
		}
	}
	var css string
	if transform != "" {
		css += "transform:" + transform + ";"
	}
	if opacity != "" {
		css += "opacity:" + opacity + ";"
	}
	return css
}
