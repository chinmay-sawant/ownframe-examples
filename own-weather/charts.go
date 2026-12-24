//go:build !js

package main

import (
	"fmt"
	"html"
	"math"
	"strings"
)

func sunArcPoint(hour, sunrise, sunset int) (float64, float64) {
	var frac float64
	if sunset <= sunrise {
		frac = 0.5
	} else {
		frac = float64(hour*60-sunrise) / float64(sunset-sunrise)
		if frac < 0 {
			frac = 0
		} else if frac > 1 {
			frac = 1
		}
	}
	u := 2*frac - 1
	x := 360 + 350*u
	y := 150 - 115*math.Sqrt(math.Max(0, 1-u*u))
	return math.Round(x*10) / 10, math.Round(y*10) / 10
}

func hourlyStripHTML(w *weather) string {
	var b strings.Builder
	hours := w.forecast().Hours
	on := normalizeHour(w.Hour)
	pct := (float64(on) + 0.5) / 24.0 * 100.0
	if w.draggingSlider || w.tweenActive {
		pct = w.sliderPct
	}

	b.WriteString(`<div class="strip hourly-strip">`)
	// Top row: clickable hours (00..23).
	b.WriteString(`<div class="hour-hours">`)
	for i, point := range hours {
		class := "hour"
		if i == on {
			class = "hour on"
		}
		title := html.EscapeString(fmt.Sprintf("%02d:00 %s", i, point.Condition))
		var aria string
		if point.Missing {
			aria = html.EscapeString(fmt.Sprintf("%02d:00, no reading, %s", i, point.Condition))
		} else {
			aria = html.EscapeString(fmt.Sprintf("%02d:00, %d degrees, %s", i, convertTemp(point.TempC, w.Unit), point.Condition))
		}
		fmt.Fprintf(&b, `<button id="hour-%d" class="%s" title="%s" aria-label="%s"><span class="hh">%02d</span></button>`, i, class, title, aria, i)
	}
	b.WriteString(`</div>`)

	// Middle row: interactive draggable slider track + thumb.
	fmt.Fprintf(&b, `<div id="hour-slider" class="hour-slider"><div class="hour-rail"><div class="hour-fill" style="width:%.2f%%"></div></div><div id="hour-thumb" class="hour-thumb" style="left:%.2f%%"></div></div>`, pct, pct)

	// Bottom row: expected temperatures below the slider.
	b.WriteString(`<div class="hour-temps">`)
	for i, point := range hours {
		cls := "ht"
		if i == on {
			cls = "ht on"
		}
		fmt.Fprintf(&b, `<span class="%s">%s</span>`, cls, point.tempText(w.Unit))
	}
	b.WriteString(`</div></div>`)
	return b.String()
}

func dailyStripHTML(w *weather) string {
	var b strings.Builder
	b.WriteString(`<div class="strip">`)
	for _, d := range w.forecast().Days {
		fmt.Fprintf(&b, `<div class="day"><strong>%s</strong><br>%d° / %d° · %s %.0f%%</div>`, html.EscapeString(d.Day), convertTemp(d.HiC, w.Unit), convertTemp(d.LoC, w.Unit), html.EscapeString(d.Condition), d.Precip)
	}
	b.WriteString("</div>")
	return b.String()
}

func precipChartHTML(w *weather) string {
	var b strings.Builder
	hours := w.forecast().Hours
	b.WriteString(`<div class="bars">`)
	peak := 0.0
	peakHour := 0
	found := false
	for i, point := range hours {
		p := point.Precip
		if p < 0 {
			p = 0
		} else if p > 100 {
			p = 100
		}
		height := p
		if height < 2 {
			height = 2
		}
		fmt.Fprintf(&b, `<div class="bar" title="%02d:00 %.0f%%" style="height:%.0f%%"></div>`, i, p, height)
		if !point.Missing && (!found || p > peak) {
			peak = p
			peakHour = i
			found = true
		}
	}
	b.WriteString("</div>")
	b.WriteString(`<div class="barlabels">`)
	for i := range hours {
		label := ""
		if i%3 == 0 {
			label = fmt.Sprintf("%02d", i)
		}
		fmt.Fprintf(&b, "<span>%s</span>", label)
	}
	b.WriteString("</div>")
	if !found {
		b.WriteString(`<p class="chartnote">No precipitation readings today</p>`)
	} else {
		fmt.Fprintf(&b, `<p class="chartnote">Peak %.0f%% at %02d:00 · chance of precipitation (%%)</p>`, peak, peakHour)
	}
	return b.String()
}

func sunArcHTML(w *weather) string {
	f := w.forecast()
	nowHour := normalizeHour(w.Hour)
	nowMin := nowHour * 60
	sunrise := f.City.Sunrise
	sunset := f.City.Sunset
	cx, cy := sunArcPoint(nowHour, sunrise, sunset)
	night := nowMin < sunrise || nowMin > sunset

	if w.roomy() {
		return roomySunHTML(w)
	}

	var b strings.Builder
	b.WriteString(`<svg viewBox="0 0 720 190" preserveAspectRatio="xMidYMid meet" style="display:block;width:100%;max-width:500px;height:136px;margin:auto">`)
	b.WriteString(`<path d="M10 150 A350 115 0 0 1 710 150" fill="none" stroke="#ffcf5c" stroke-width="2"/>`)
	b.WriteString(`<line x1="10" y1="150" x2="710" y2="150" stroke="#fff" stroke-width="1"/>`)
	if night {
		frac := 0.5
		if sunset > sunrise {
			frac = float64(nowMin-sunrise) / float64(sunset-sunrise)
		}
		nx := 360 + 350*(2*frac-1)
		if nx < 16 {
			nx = 16
		} else if nx > 704 {
			nx = 704
		}
		nx = math.Round(nx*10) / 10
		fmt.Fprintf(&b, `<circle cx="%.1f" cy="168" r="9" fill="none" stroke="#ffcf5c"/>`, nx)
		b.WriteString(`<text fill="#fff" font-size="13" x="360" y="100" text-anchor="middle">Sun below horizon</text>`)
	} else {
		fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="9" fill="#ffcf5c"/>`, cx, cy)
	}
	fmt.Fprintf(&b, `<text x="10" y="172" text-anchor="start" font-size="13" fill="#fff">Sunrise %s</text>`, fmtHour(sunrise))
	fmt.Fprintf(&b, `<text x="710" y="172" text-anchor="end" font-size="13" fill="#fff">Sunset %s</text>`, fmtHour(sunset))
	b.WriteString("</svg>")

	dayLen := sunset - sunrise
	if dayLen < 0 {
		dayLen = 0
	}
	stats := fmt.Sprintf("Sunrise %s · Sunset %s · Day length %dh%02dm · Now %s", fmtHour(sunrise), fmtHour(sunset), dayLen/60, dayLen%60, fmtHour(nowMin))
	var next string
	switch {
	case nowMin < sunrise:
		d := sunrise - nowMin
		next = fmt.Sprintf("sunrise in %dh %dm", d/60, d%60)
	case nowMin < sunset:
		d := sunset - nowMin
		next = fmt.Sprintf("sunset in %dh %dm", d/60, d%60)
	default:
		next = "sunrise tomorrow"
	}
	fmt.Fprintf(&b, `<div class="sunlab"><span>%s · %s</span></div>`, stats, next)
	return b.String()
}

var heatStops = []struct {
	temp float64
	hex  string
}{
	{-5, "#263f9e"},
	{2, "#1f8fd0"},
	{9, "#1fb99a"},
	{16, "#7ac74f"},
	{22, "#e8c832"},
	{28, "#f28c28"},
	{35, "#d93a2b"},
}

func heatColor(tempC float64) string {
	if math.IsNaN(tempC) || tempC <= heatStops[0].temp {
		return heatStops[0].hex
	}
	if tempC >= heatStops[len(heatStops)-1].temp {
		return heatStops[len(heatStops)-1].hex
	}
	for i := 0; i < len(heatStops)-1; i++ {
		lo := heatStops[i]
		hi := heatStops[i+1]
		if tempC <= hi.temp {
			r1, g1, b1, _ := parseHex(lo.hex)
			r2, g2, b2, _ := parseHex(hi.hex)
			t := (tempC - lo.temp) / (hi.temp - lo.temp)
			mix := func(a, c int) int {
				return int(math.Round(float64(a) + t*float64(c-a)))
			}
			return fmt.Sprintf("#%02x%02x%02x", mix(r1, r2), mix(g1, g2), mix(b1, b2))
		}
	}
	return heatStops[len(heatStops)-1].hex
}

func heatTextColor(bg string) string {
	if luminance(bg) > 0.35 {
		return "#20304a"
	}
	return "#ffffff"
}

func pastHeatHTML(w *weather) string {
	var b strings.Builder
	hours := w.forecast().Hours
	now := normalizeHour(w.Hour)
	b.WriteString(`<div class="heatgrid">`)

	found := false
	var hiPoint, loPoint HourPoint
	hiIdx, loIdx := 0, 0

	for idx, point := range hours {
		if point.Missing {
			fmt.Fprintf(&b, `<div class="heatcell heatmissing" title="%02d:00, no reading" aria-label="%02d:00, no reading">—</div>`, idx, idx)
			continue
		}
		temp := point.tempText(w.Unit)
		title := html.EscapeString(fmt.Sprintf("%02d:00, %s, %s", idx, temp, point.Condition))
		if idx <= now {
			if !found {
				found = true
				hiPoint, loPoint = point, point
				hiIdx, loIdx = idx, idx
			} else {
				if point.TempC > hiPoint.TempC {
					hiPoint, hiIdx = point, idx
				}
				if point.TempC < loPoint.TempC {
					loPoint, loIdx = point, idx
				}
			}
			bg := heatColor(point.TempC)
			style := fmt.Sprintf("background:%s;color:%s", bg, heatTextColor(bg))
			fmt.Fprintf(&b, `<div class="heatcell" style="%s" title="%s">%s</div>`, style, title, temp)
		} else {
			fmt.Fprintf(&b, `<div class="heatcell heatfuture" title="%s">%s</div>`, title, temp)
		}
	}
	b.WriteString("</div>")

	if !found {
		b.WriteString(`<p class="chartnote">No readings yet today</p>`)
	} else {
		fmt.Fprintf(&b, `<p class="chartnote">So far today: high %s at %02d:00 · low %s at %02d:00</p>`, hiPoint.tempText(w.Unit), hiIdx, loPoint.tempText(w.Unit), loIdx)
	}

	hexes := make([]string, len(heatStops))
	for i, s := range heatStops {
		hexes[i] = s.hex
	}
	fmt.Fprintf(&b, `<div class="heatlegend"><div class="grad" style="background:linear-gradient(90deg,%s)"></div><div><span>%d°</span><span>%d°</span><span>%d°</span></div></div>`, strings.Join(hexes, ","), convertTemp(-5, w.Unit), convertTemp(16, w.Unit), convertTemp(35, w.Unit))
	return b.String()
}
