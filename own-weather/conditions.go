//go:build !js

package main

import (
	"fmt"
	"strings"
)

func conditionLayers(cond string) []string {
	switch cond {
	case "clear":
		return []string{}
	case "cloudy":
		return []string{"clouds"}
	case "rain":
		return []string{"clouds", "rain"}
	case "snow":
		return []string{"clouds", "snow"}
	case "fog":
		return []string{"fog"}
	case "storm":
		return []string{"clouds", "storm", "lightning"}
	default:
		return []string{}
	}
}

func conditionCSS(w *weather) string {
	_ = w
	return ".layer{position:absolute;inset:0;pointer-events:none;z-index:1}" +
		".layer.lightning{z-index:2}" +
		".layer.rain,.layer.snow{z-index:3}" +
		".clouds{background:radial-gradient(ellipse 45% 28% at 22% 18%,rgba(255,255,255,.55),transparent 70%),radial-gradient(ellipse 50% 32% at 58% 12%,rgba(220,228,238,.5),transparent 70%),radial-gradient(ellipse 40% 26% at 82% 22%,rgba(200,210,222,.45),transparent 70%),radial-gradient(ellipse 55% 30% at 38% 28%,rgba(255,255,255,.35),transparent 70%)}" +
		".clouds-enter{animation:clouds-fade-in 1.2s ease-out forwards}" +
		".clouds-exit{animation:clouds-fade-out 1.2s ease-out forwards}" +
		".rain{overflow:hidden}" +
		".rain .drop{position:absolute;border-radius:999px;background:rgba(18,26,38,.44)}" +
		".rain .drop-dark{background:rgba(8,12,20,.6)}" +
		".rain .drop-micro{background:rgba(20,28,42,.38)}" +
		".rain .drop-hi{position:absolute;left:14%;top:14%;width:52%;height:46%;border-radius:999px;background:rgba(220,234,248,.26)}" +
		".rain .drop-glint{position:absolute;right:15%;bottom:15%;width:32%;height:28%;border-radius:999px;background:rgba(255,255,255,.94)}" +
		".rain .s1{border-radius:999px}" +
		".rain .s2{border-radius:999px}" +
		".rain .s3{border-radius:999px}" +
		".rain .slide{top:0;animation:stick-slip 14s linear infinite}" +
		".rain .slide-alt{top:0;animation:stick-slip-alt 18s linear infinite}" +
		".rain .wake{position:absolute;bottom:92%;left:36%;width:28%;height:24px;border-radius:999px;background:rgba(220,234,248,.16)}" +
		".snow{overflow:hidden}" +
		".snow span{position:absolute;top:0;border-radius:50%;background:rgba(255,255,255,.92);animation:snow-fall-a 8s linear infinite}" +
		".snow span.b{animation-name:snow-fall-b}" +
		".fog{background:linear-gradient(180deg,transparent 12%,rgba(232,238,244,.42) 30%,rgba(210,220,232,.28) 48%,transparent 68%),linear-gradient(180deg,transparent 38%,rgba(238,243,248,.36) 56%,rgba(214,224,234,.22) 74%,transparent 92%);filter:blur(4px);animation:fog-slide 14s ease-in-out infinite alternate}" +
		".storm{background:linear-gradient(180deg,rgba(22,28,44,.62),rgba(38,44,62,.38) 55%,rgba(22,28,44,.18))}" +
		".lightning{background:rgba(255,251,220,.8);animation:lightning-flash 3.2s linear infinite}"
}

// rainDropsHTML renders vector-smooth monochrome rain-on-glass using solid
// border-radius:999px fills (zero rectangular gradient clipping, zero bitmap
// fallback, high FPS): evenly randomized static glossy beaded droplets across
// the full width plus 10 randomized stick-slip sliding droplets.
func rainDropsHTML() string {
	var b strings.Builder
	state := uint32(0x9E3779B9)
	next := func() uint32 { state = state*1664525 + 1013904223; return state >> 8 }

	// Static beaded droplets & micro-condensation randomized across the full glass.
	for i := 0; i < 46; i++ {
		left := 1.5 + float64(next()%960)/10
		top := 5.0 + float64(next()%880)/10
		shape := 1 + next()%3
		dark := ""
		if left > 58.0 {
			dark = " drop-dark"
		}
		if i%3 == 0 {
			w := 4 + next()%3
			h := 5 + next()%4
			fmt.Fprintf(&b, `<span class="drop s%d%s drop-micro" style="left:%.1f%%;top:%.1f%%;width:%dpx;height:%dpx"></span>`, shape, dark, left, top, w, h)
		} else {
			w := 7 + next()%6
			h := 10 + next()%8
			fmt.Fprintf(&b, `<span class="drop s%d%s" style="left:%.1f%%;top:%.1f%%;width:%dpx;height:%dpx"><span class="drop-hi"></span><span class="drop-glint"></span></span>`, shape, dark, left, top, w, h)
		}
	}

	// 10 randomized stick-slip sliding droplets distributed across the full width.
	for i := 0; i < 10; i++ {
		left := 3.0 + float64(next()%930)/10
		w := 8 + next()%4
		h := 12 + next()%6
		dur := 12 + next()%10
		del := 1 + next()%18
		cls := "slide"
		if i%2 == 1 {
			cls = "slide-alt"
		}
		dark := ""
		if left > 58.0 {
			dark = " drop-dark"
		}
		shape := 1 + (i % 3)
		fmt.Fprintf(&b, `<span class="drop s%d%s %s" style="left:%.1f%%;width:%dpx;height:%dpx;animation-duration:%ds;animation-delay:-%ds"><span class="wake"></span><span class="drop-hi"></span><span class="drop-glint"></span></span>`, shape, dark, cls, left, w, h, dur, del)
	}
	return b.String()
}

// snowflakesHTML renders randomized individual snowflakes (deterministic
// LCG): varied size, opacity, fall duration and delay, alternating drift
// direction — no repeating tile pattern.
func snowflakesHTML() string {
	state := uint32(0x85EBCA6B)
	next := func() uint32 { state = state*1664525 + 1013904223; return state >> 8 }
	var b strings.Builder
	for i := 0; i < 48; i++ {
		left := float64(next()%990) / 10
		size := 2 + next()%4
		if next()%12 == 0 {
			size = 6
		}
		opacity := 0.45 + float64(next()%55)/100
		dur := 5 + float64(next()%60)/10
		delay := float64(next()%110) / 10
		class := "span"
		_ = class
		if i%2 == 0 {
			fmt.Fprintf(&b, `<span style="left:%.1f%%;width:%dpx;height:%dpx;opacity:%.2f;animation-duration:%.1fs;animation-delay:-%.1fs"></span>`, left, size, size, opacity, dur, delay)
		} else {
			fmt.Fprintf(&b, `<span class="b" style="left:%.1f%%;width:%dpx;height:%dpx;opacity:%.2f;animation-duration:%.1fs;animation-delay:-%.1fs"></span>`, left, size, size, opacity, dur, delay)
		}
	}
	return b.String()
}

func hasCloudsLayer(cond string) bool {
	for _, l := range conditionLayers(strings.ToLower(cond)) {
		if l == "clouds" {
			return true
		}
	}
	return false
}

func conditionHTML(w *weather) string {
	if w == nil {
		return ""
	}
	cond := strings.ToLower(w.hourPoint().Condition)
	layers := conditionLayers(cond)
	prevHasClouds := w.PrevCondition != "" && hasCloudsLayer(w.PrevCondition)
	curHasClouds := hasCloudsLayer(cond)
	var b strings.Builder
	for _, layer := range layers {
		if layer == "lightning" && !(cond == "storm" && w.Playing && !w.Reduced) {
			continue
		}
		if layer == "clouds" && !w.Reduced && w.PrevCondition != "" && !prevHasClouds {
			b.WriteString(`<div class="layer clouds clouds-enter"></div>`)
			continue
		}
		if layer == "rain" {
			b.WriteString(`<div class="layer rain">` + rainDropsHTML() + `</div>`)
			continue
		}
		if layer == "snow" {
			b.WriteString(`<div class="layer snow">` + snowflakesHTML() + `</div>`)
			continue
		}
		b.WriteString(`<div class="layer ` + layer + `"></div>`)
	}
	if !w.Reduced && prevHasClouds && !curHasClouds {
		b.WriteString(`<div class="layer clouds clouds-exit"></div>`)
	}
	return b.String()
}
