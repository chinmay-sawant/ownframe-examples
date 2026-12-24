//go:build !js

package main

import (
	"fmt"
	"math"
	"strings"
)

// roomyHeight is the viewport height from which the dashboard grows its rows,
// type and widgets. Below it (1080p and smaller) the compact layout is kept.
const roomyHeight = 1200

const (
	// Day cards start at dayPadMin px and gain 1px per dayPadStep px of height.
	dayPadMin  = 6
	dayPadStep = 12
	// Sun path drawing, in stage px.
	sunMinRadius = 20.0
	sunNightDrop = 22.0 // below the horizon line
	sunLabelDrop = 56.0
	sunMaxRise   = 0.75 // arc height as a share of its half width
	half         = 2

	minutesPerHour = 60
)

func (w *weather) roomy() bool { return w.viewH >= roomyHeight }

// measureStages records the viewport height and the laid-out size of the boxes
// whose SVG must match them. It reports whether anything changed, in which
// case the page has to be rendered again.
func (w *weather) measureStages() bool {
	changed := false
	if _, h := w.page.Size(); h != w.viewH {
		w.viewH, changed = h, true
	}
	for id, dst := range map[string]*[2]float64{"aqi-map-stage": &w.mapStage, "sun-stage": &w.sunStage} {
		b, ok := w.page.BoxByID(id)
		if !ok || b.W < 1 || b.H < 1 {
			continue
		}
		if size := [2]float64{math.Round(b.W), math.Round(b.H)}; size != *dst {
			*dst, changed = size, true
		}
	}
	return changed
}

func (w *weather) roomyCSS() string {
	if !w.roomy() {
		return ""
	}
	// The engine drops a stretched flex card's text, so day cards grow by padding.
	dayPad := dayPadMin + (w.viewH-roomyHeight)/dayPadStep
	return fmt.Sprintf(".day{padding:%dpx 6px}\n", dayPad) + `
main.weather-grid{grid-template-rows:minmax(0,1fr) minmax(0,.9fr) minmax(0,.9fr) minmax(0,1.6fr) minmax(0,3fr)}
.panel{padding:14px 18px}
.panel h3{font-size:17px}
.hourly-strip{gap:12px}
button.hour{height:30px;font-size:15px}
.hour-temps .ht{font-size:15px}
.hourly-meta{width:320px;font-size:16px}
.hourly-badge{width:360px;font-size:14px}
.heatcell{font-size:15px}
.chartnote{font-size:14px;margin-top:8px}
.heatlegend{font-size:13px}
.daily .strip{align-items:center}
.heatgrid{grid-template-rows:minmax(0,1fr)}
.day{display:flex;flex-direction:column;justify-content:center;align-items:center;border-radius:10px;background:rgba(255,255,255,.07);font-size:17px;line-height:1.7}
.bars{flex:1;height:auto;min-height:0}
.barlabels span{font-size:13px}
button.dtab{height:30px;font-size:14px;padding:0 14px}
.details{grid-template-rows:repeat(2,minmax(0,1fr));align-content:stretch;gap:14px;min-height:0}
.details .dtile{min-height:0}
.dtile{display:flex;flex-direction:column;justify-content:center;align-items:center;border-radius:12px;text-align:center}
.details-panel{padding-bottom:56px}
.dtile span{font-size:16px;margin-bottom:12px}
.dtile strong{font-size:26px}
.sun-stage{position:relative;flex:1;min-height:0}
.sun-stage svg{position:absolute;left:0;top:0;max-width:none;margin:0}
.sun-facts{display:grid;grid-template-columns:repeat(4,minmax(0,1fr));gap:10px;flex:none;margin-top:10px}
.sun-facts .dtile{padding:14px 6px}
.sun-facts .dtile strong{font-size:22px}
.sun-facts .dtile span{font-size:14px;margin-bottom:6px}
`
}

// roomySunHTML draws the sun path to fill its panel, with the day's facts
// underneath.
func roomySunHTML(w *weather) string {
	f := w.forecast()
	sunrise, sunset := f.City.Sunrise, f.City.Sunset
	nowMin := normalizeHour(w.Hour) * minutesPerHour
	sw, sh := w.sunStage[0], w.sunStage[1]
	if sw < 1 || sh < 1 {
		sw, sh = 720, 300
	}
	const side, top, bottom = 24.0, 36.0, 70.0
	cx := sw / half
	rx := cx - side
	base := sh - bottom
	ry := math.Max(sunMinRadius, math.Min(base-top, rx*sunMaxRise))
	frac := 0.5
	if sunset > sunrise {
		frac = float64(nowMin-sunrise) / float64(sunset-sunrise)
	}
	u := half*math.Min(math.Max(frac, 0), 1) - 1

	var b strings.Builder
	fmt.Fprintf(&b, `<div id="sun-stage" class="sun-stage"><svg viewBox="0 0 %.0f %.0f" style="width:%.0fpx;height:%.0fpx">`, sw, sh, sw, sh)
	fmt.Fprintf(&b, `<path d="M%.1f %.1f A%.1f %.1f 0 0 1 %.1f %.1f Z" fill="#ffcf5c" fill-opacity="0.08" stroke="#ffcf5c" stroke-width="3"/>`, side, base, rx, ry, sw-side, base)
	fmt.Fprintf(&b, `<line x1="%.1f" y1="%.1f" x2="%.1f" y2="%.1f" stroke="#fff" stroke-width="1.5"/>`, side, base, sw-side, base)
	text := func(x, y float64, anchor, s string) {
		fmt.Fprintf(&b, `<text x="%.1f" y="%.1f" text-anchor="%s" font-family="sans-serif" font-size="18" fill="#fff">%s</text>`, x, y, anchor, s)
	}
	next := "sunrise tomorrow"
	switch {
	case nowMin < sunrise:
		next = fmt.Sprintf("sunrise in %dh %dm", (sunrise-nowMin)/minutesPerHour, (sunrise-nowMin)%minutesPerHour)
	case nowMin < sunset:
		next = fmt.Sprintf("sunset in %dh %dm", (sunset-nowMin)/minutesPerHour, (sunset-nowMin)%minutesPerHour)
	}
	if nowMin < sunrise || nowMin > sunset {
		fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="14" fill="none" stroke="#ffcf5c" stroke-width="2"/>`, cx+rx*u, base+sunNightDrop)
		text(cx, base-ry/2, "middle", "Sun below horizon")
	} else {
		x, y := cx+rx*u, base-ry*math.Sqrt(math.Max(0, 1-u*u))
		fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="26" fill="#ffcf5c" fill-opacity="0.25"/><circle cx="%.1f" cy="%.1f" r="15" fill="#ffcf5c"/>`, x, y, x, y)
	}
	text(side, base+sunLabelDrop, "start", "Sunrise "+fmtHour(sunrise))
	text(cx, base+sunLabelDrop, "middle", "Now "+fmtHour(nowMin)+" · "+next)
	text(sw-side, base+sunLabelDrop, "end", "Sunset "+fmtHour(sunset))
	b.WriteString(`</svg></div><div class="sun-facts">`)
	day := max(sunset-sunrise, 0)
	for _, t := range [][2]string{
		{"Day length", fmt.Sprintf("%dh%02dm", day/minutesPerHour, day%minutesPerHour)},
		{"Solar noon", fmtHour((sunrise + sunset) / half)},
		{"Golden hour", fmtHour(sunset - minutesPerHour)},
		{"Moon", moonPhaseName(normalizeHour(w.Hour))},
	} {
		fmt.Fprintf(&b, `<div class="dtile"><span>%s</span><strong>%s</strong></div>`, t[0], t[1])
	}
	b.WriteString(`</div>`)
	return b.String()
}
