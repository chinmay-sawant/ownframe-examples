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
		".snow .snowbank{position:absolute;left:0;right:0;bottom:0;height:30px;background:radial-gradient(ellipse 18% 60% at 12% 100%,rgba(240,247,255,.95),transparent 75%),radial-gradient(ellipse 24% 45% at 38% 100%,rgba(228,238,250,.9),transparent 75%),radial-gradient(ellipse 20% 70% at 67% 100%,rgba(240,247,255,.95),transparent 75%),radial-gradient(ellipse 22% 50% at 92% 100%,rgba(228,238,250,.9),transparent 75%),linear-gradient(transparent 60%,rgba(230,240,252,.4))}" +
		".aurora{animation:aurora-sway 9s ease-in-out infinite alternate;background:radial-gradient(ellipse 30% 55% at 28% 30%,rgba(70,240,170,.38),transparent 70%),radial-gradient(ellipse 26% 45% at 52% 42%,rgba(90,210,255,.26),transparent 70%)}" +
		".aurora.two{animation-duration:13s;animation-direction:alternate-reverse;background:radial-gradient(ellipse 28% 50% at 68% 28%,rgba(80,250,150,.34),transparent 70%),radial-gradient(ellipse 22% 40% at 82% 45%,rgba(180,120,255,.28),transparent 70%)}" +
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

// snowflakesHTML renders deterministic snow in three depth layers (small and
// slow far away, large and fast up close) over a drift along the bottom.
func snowflakesHTML() string {
	state := uint32(0x85EBCA6B)
	next := func() uint32 { state = state*1664525 + 1013904223; return state >> 8 }
	layers := []struct {
		count, size, spread int
		alpha, dur          float64
	}{
		{70, 2, 2, 0.45, 10},
		{45, 4, 2, 0.70, 6.5},
		{18, 7, 4, 0.85, 4},
	}
	var b strings.Builder
	b.WriteString(`<div class="snowbank"></div>`)
	for _, l := range layers {
		for i := 0; i < l.count; i++ {
			left := float64(next()%990) / 10
			size := l.size + int(next())%l.spread
			opacity := l.alpha + float64(next()%15)/100
			dur := l.dur + float64(next()%35)/10
			delay := float64(next()%140) / 10
			class := ""
			if i%2 == 1 {
				class = ` class="b"`
			}
			fmt.Fprintf(&b, `<span%s style="left:%.1f%%;width:%dpx;height:%dpx;opacity:%.2f;animation-duration:%.1fs;animation-delay:-%.1fs"></span>`, class, left, size, size, opacity, dur, delay)
		}
	}
	return b.String()
}

// hasAurora reports whether a northern city shows aurora on this night.
func hasAurora(city, cond, phase string) bool {
	north := city == "reykjavik" || city == "stockholm"
	return north && phase == "night" && (cond == "clear" || cond == "cloudy")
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
	city := w.forecast().City
	if hasAurora(city.ID, cond, dayPhase(normalizeHour(w.Hour), city.Sunrise, city.Sunset)) {
		b.WriteString(`<div class="layer aurora"></div><div class="layer aurora two"></div>`)
	}
	for _, layer := range layers {
		if layer == "lightning" && (cond != "storm" || !w.Playing || w.Reduced) {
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
