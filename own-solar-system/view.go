//go:build !js

//nolint:mnd // reason: drawing values (path shares, SVG shapes, layout px) sit next to what they draw; naming each would hide it.
package main

import (
	"fmt"
	"image"
	"io"
	"math"
	"strings"
)

const (
	tilt = 0.75 // orbit height as a share of its width, at most
	// The followed planet is drawn this much larger.
	followScale = 2.0
	// keyStops is the number of keyframes in one orbit.
	keyStops = 72
	// anchor is half the box that carries one body; it holds the largest art.
	anchor = 240.0
	// A follow window holds at most this many Mercury orbits and seconds.
	windowOrbits  = 3.0
	windowSeconds = 30.0
	windowStops   = 36 // keyframes per orbit inside a follow window
)

type point struct{ x, y float64 }

// scale is the drawing factor for planet sizes on the current stage.
func (a *app) scale() float64 {
	return math.Max(.7, math.Min(a.stageH/900, a.stageW/1300))
}

func (a *app) size(i int) float64 {
	s := sizePx[i] * a.scale()
	if a.following() && i == a.selected {
		s *= followScale
	}
	return math.Round(s)
}

func (a *app) radii() (rx, ry float64) {
	rx = a.stageW/2 - 40*a.scale()
	ry = math.Min(a.stageH/2-44*a.scale(), rx*tilt)
	return rx, ry
}

// zoom is the follow camera's magnification. Outer planets get less, so the
// Sun and their orbit stay in view.
func (a *app) zoom() float64 {
	if !a.following() {
		return 1
	}
	return math.Max(1, math.Min(2.2, .6/orbitShare[a.selected]))
}

// orbit is body i's offset from the Sun after a fraction of its orbit.
func (a *app) orbit(i int, frac float64) point {
	rx, ry := a.radii()
	s, c := math.Sincos(2 * math.Pi * frac)
	return point{orbitShare[i] * rx * c, -orbitShare[i] * ry * s}
}

func (a *app) following() bool { return a.follow && a.selected > 0 }

// position is body i's centre in stage pixels on a simulated day.
func (a *app) position(i int, days float64) point {
	p := a.orbit(i, turn(i, days))
	c := point{a.stageW / 2, a.stageH / 2}
	if !a.following() {
		return point{c.x + p.x, c.y + p.y}
	}
	s := a.orbit(a.selected, turn(a.selected, days))
	return point{c.x + a.zoom()*(p.x-s.x), c.y + a.zoom()*(p.y-s.y)}
}

// window is how long the follow keyframes last before they are rebuilt.
func (a *app) window() float64 {
	return math.Min(windowSeconds, windowOrbits*bodies[1].PeriodDays/a.rate())
}

func translate(p point) string { return fmt.Sprintf("translate(%.1fpx,%.1fpx)", p.x, p.y) }

// boxed shifts a centre so the body's box sits around it.
func boxed(p point) string { return translate(point{p.x - anchor, p.y - anchor}) }

// motion returns the keyframes and the animation rule of body i. Outside follow
// mode an orbit loops forever; in follow mode the Sun loops with the followed
// planet and every other planet gets a finite window from the epoch.
func (a *app) motion(i int, css *strings.Builder) string {
	return a.animate(i, fmt.Sprintf("m%d-%d", i, a.gen), boxed, css)
}

// ringAt places the orbit rings' box around a Sun position. The offset is part
// of the translate because a transformed box with a negative left or top draws
// its SVG in the wrong place.
func (a *app) ringAt(sun point) string {
	rx, ry := a.radii()
	return translate(point{sun.x - rx*a.zoom() - 4, sun.y - ry*a.zoom() - 4})
}

// ringMotion carries the orbit rings along with the Sun in follow mode.
func (a *app) ringMotion(css *strings.Builder) string {
	return a.animate(0, fmt.Sprintf("r-%d", a.gen), a.ringAt, css)
}

func (a *app) animate(i int, name string, place func(point) string, css *strings.Builder) string {
	if !a.moving() || (!a.following() && i == 0) || (a.following() && i == a.selected) {
		return ""
	}
	loop := !a.following() || i == 0
	ref := i // the body whose period times one loop
	if a.following() && i == 0 {
		ref = a.selected
	}
	dur, stops := a.window(), 0
	if loop {
		dur, stops = bodies[ref].PeriodDays/a.rate(), keyStops
	} else {
		fastest := math.Min(bodies[i].PeriodDays, bodies[a.selected].PeriodDays)
		stops = max(2, int(math.Ceil(dur*a.rate()/fastest*windowStops)))
	}
	fmt.Fprintf(css, "@keyframes %s{", name)
	for k := 0; k <= stops; k++ {
		f := float64(k) / float64(stops)
		fmt.Fprintf(css, "%.3f%%{transform:%s}", f*100, place(a.position(i, a.epochDays+f*dur*a.rate())))
	}
	css.WriteString("}\n")
	mode := "infinite"
	if !loop {
		mode = "1 forwards"
	}
	return fmt.Sprintf("animation:%s %.3fs linear %s;", name, dur, mode)
}

func sphere(b body, id string) string {
	return fmt.Sprintf(`<radialGradient id="%s" cx="35%%" cy="32%%" r="75%%"><stop offset="0%%" stop-color="%s"/><stop offset="100%%" stop-color="%s"/></radialGradient>`, id, b.Light, b.Dark)
}

// planetSVG draws one body into a w×h box whose centre is the body's centre.
func planetSVG(i int, d float64, idPrefix string) (svg string, w, h float64) {
	b := bodies[i]
	id := idPrefix + b.ID
	w, h = d, d
	switch b.ID {
	case "saturn":
		w = d * 2.1
	case "sun":
		w, h = d*2.2, d*2.2
	}
	cx, cy, r := w/2, h/2, d/2
	var s strings.Builder
	fmt.Fprintf(&s, `<svg width="%.0f" height="%.0f" viewBox="0 0 %.1f %.1f"><defs>%s`, w, h, w, h, sphere(b, id))
	if i == 0 {
		fmt.Fprintf(&s, `<radialGradient id="%sg"><stop offset="35%%" stop-color="#ffb43c" stop-opacity="0.65"/><stop offset="65%%" stop-color="#ff7a1f" stop-opacity="0.16"/><stop offset="100%%" stop-color="#ff7a1f" stop-opacity="0"/></radialGradient>`, id)
	}
	s.WriteString(`</defs>`)
	ringArc := func(sweep int) {
		for _, ring := range [][3]float64{{.98, .16, .85}, {.76, .11, .55}} {
			rx := r * 2 * ring[0]
			fmt.Fprintf(&s, `<path d="M%.1f %.1f A%.1f %.1f 0 0 %d %.1f %.1f" fill="none" stroke="#e8d29c" stroke-opacity="%.2f" stroke-width="%.1f"/>`,
				cx-rx, cy, rx, rx*.3, sweep, cx+rx, cy, ring[2], r*ring[1])
		}
	}
	switch b.ID {
	case "sun":
		fmt.Fprintf(&s, `<circle cx="%.1f" cy="%.1f" r="%.1f" fill="url(#%sg)"/>`, cx, cy, w/2, id)
	case "saturn":
		ringArc(1) // far half, behind the globe
	}
	fmt.Fprintf(&s, `<circle cx="%.1f" cy="%.1f" r="%.1f" fill="url(#%s)"/>`, cx, cy, r, id)
	// band is a horizontal stripe across the globe at y (share of the radius).
	band := func(y, width float64, color string, opacity float64) {
		half := r * math.Sqrt(1-y*y) * .97
		fmt.Fprintf(&s, `<path d="M%.1f %.1f Q%.1f %.1f %.1f %.1f" fill="none" stroke="%s" stroke-opacity="%.2f" stroke-width="%.1f"/>`,
			cx-half, cy+y*r, cx, cy+y*r+r*.14, cx+half, cy+y*r, color, opacity, width*r)
	}
	blob := func(x, y, rx, ry float64, color string, opacity float64) {
		fmt.Fprintf(&s, `<ellipse cx="%.1f" cy="%.1f" rx="%.1f" ry="%.1f" fill="%s" fill-opacity="%.2f"/>`, cx+x*r, cy+y*r, rx*r, ry*r, color, opacity)
	}
	switch b.ID {
	case "mercury":
		blob(-.3, .2, .18, .18, "#4a443d", .7)
		blob(.35, -.25, .12, .12, "#4a443d", .7)
		blob(.2, .45, .1, .1, "#eee6da", .5)
	case "venus":
		band(-.35, .16, "#fff3d0", .45)
		band(.25, .22, "#c98a3c", .4)
	case "earth":
		blob(-.3, -.25, .34, .26, "#3fa45b", .95)
		blob(.25, .25, .24, .38, "#3fa45b", .95)
		blob(.05, -.72, .36, .1, "#ffffff", .85)
		band(.02, .09, "#ffffff", .35)
	case "mars":
		blob(-.2, .1, .36, .22, "#7a2a14", .55)
		blob(0, -.8, .28, .1, "#ffffff", .85)
	case "jupiter":
		for _, y := range []float64{-.62, -.3, .12, .48} {
			band(y, .14, "#a4643c", .6)
		}
		blob(.36, .3, .22, .13, "#c2492a", .95)
	case "saturn":
		band(-.4, .14, "#b58f4c", .5)
		band(.2, .12, "#b58f4c", .4)
		ringArc(0) // near half, over the globe
	case "uranus":
		band(-.1, .1, "#ffffff", .25)
	case "neptune":
		band(-.3, .1, "#cfe0ff", .45)
		blob(-.25, .25, .2, .12, "#12206a", .7)
	}
	s.WriteString(`</svg>`)
	return s.String(), w, h
}

func (a *app) bodyHTML(i int, days float64, css *strings.Builder) string {
	d := a.size(i)
	svg, w, h := planetSVG(i, d, "p")
	anim := a.motion(i, css)
	cls := "body"
	if i == a.selected {
		cls += " sel"
	}
	var b strings.Builder
	fmt.Fprintf(&b, `<div id="body-%s-%d" class="%s" style="transform:%s;%s">`, bodies[i].ID, a.gen, cls, boxed(a.position(i, days)), anim)
	fmt.Fprintf(&b, `<div class="art" style="left:%.1fpx;top:%.1fpx;width:%.0fpx;height:%.0fpx">%s</div>`, anchor-w/2, anchor-h/2, w, h, svg)
	if i == a.selected {
		fmt.Fprintf(&b, `<div class="halo" style="left:%.1fpx;top:%.1fpx;width:%.0fpx;height:%.0fpx"></div>`, anchor-d/2-7, anchor-d/2-7, d+14, d+14)
	}
	fmt.Fprintf(&b, `<div class="tag" style="top:%.1fpx">%s</div></div>`, anchor+d/2+6, bodies[i].Name)
	return b.String()
}

// ringTile is the largest side of one piece of the orbit drawing. The engine
// shrinks an SVG that does not fit inside the stage, and the zoomed rings are
// bigger than the stage, so they are cut into pieces placed with translate.
const ringTile = 1000.0

// ringCentre is the Sun's place inside the orbit drawing.
func (a *app) ringCentre(zoom float64) (cx, cy float64) {
	rx, ry := a.radii()
	return math.Ceil(rx*zoom) + 4, math.Ceil(ry*zoom) + 4
}

// orbitsHTML draws the part of the orbit rings and asteroid belt that lies in
// view, in tiles of at most ringTile pixels placed shift away from their spot.
func (a *app) orbitsHTML(zoom float64, view image.Rectangle, shift point) string {
	rx, ry := a.radii()
	rx, ry = rx*zoom, ry*zoom
	cx, cy := a.ringCentre(zoom)
	var rings strings.Builder
	for i := 1; i < len(bodies); i++ {
		color, op, width := "#8fa6ff", .24, 1.2
		if i == a.selected {
			color, op, width = "#ffd27a", .85, 2
		}
		fmt.Fprintf(&rings, `<ellipse cx="%.1f" cy="%.1f" rx="%.1f" ry="%.1f" fill="none" stroke="%s" stroke-opacity="%.2f" stroke-width="%.1f"/>`,
			cx, cy, rx*orbitShare[i], ry*orbitShare[i], color, op, width)
	}
	type rock struct{ x, y, r, op float64 }
	belt := make([]rock, 420)
	r := lcg(7)
	for k := range belt {
		share := .525 + float64(r()%1000)/1000*.05
		sin, cos := math.Sincos(float64(r()%6283) / 1000)
		belt[k] = rock{cx + rx*share*cos, cy + ry*share*sin, .6 + float64(r()%10)/10, .25 + float64(r()%40)/100}
	}
	var s strings.Builder
	// Pieces overlap by two pixels so no seam shows where they meet.
	size := math.Max(1, math.Floor(math.Min(ringTile, math.Min(a.stageW, a.stageH)))-2)
	right, bottom := float64(view.Max.X), float64(view.Max.Y)
	for y := float64(view.Min.Y); y < bottom; y += size {
		for x := float64(view.Min.X); x < right; x += size {
			w, h := math.Min(size+2, right-x), math.Min(size+2, bottom-y)
			fmt.Fprintf(&s, `<div class="ringtile" style="transform:translate(%.0fpx,%.0fpx);width:%.0fpx;height:%.0fpx"><svg width="%.0f" height="%.0f" viewBox="%.0f %.0f %.0f %.0f">%s`,
				x+shift.x, y+shift.y, w, h, w, h, x, y, w, h, rings.String())
			for _, k := range belt {
				if k.x+k.r >= x && k.x-k.r <= x+w && k.y+k.r >= y && k.y-k.r <= y+h {
					fmt.Fprintf(&s, `<circle cx="%.1f" cy="%.1f" r="%.1f" fill="#c9b79c" fill-opacity="%.2f"/>`, k.x, k.y, k.r, k.op)
				}
			}
			s.WriteString(`</svg></div>`)
		}
	}
	return s.String()
}

// fits reports whether body i, centred at p, is wholly on the stage.
func (a *app) fits(i int, p point) bool {
	half := a.size(i) / 2
	if bodies[i].ID == "sun" || bodies[i].ID == "saturn" {
		half *= 2.1 // glow and rings
	}
	return p.x >= half && p.x <= a.stageW-half && p.y >= half && p.y <= a.stageH-half
}

func lcg(seed uint32) func() uint32 {
	return func() uint32 {
		seed = seed*1664525 + 1013904223
		return seed >> 8
	}
}

// starsHTML is a deterministic sky; a few stars twinkle while time runs.
func (a *app) starsHTML() string {
	var b strings.Builder
	b.WriteString(`<div class="sky"><div class="nebula n1"></div><div class="nebula n2"></div><div class="nebula n3"></div>`)
	r := lcg(0x2545F491)
	for i := 0; i < 260; i++ {
		x, y := float64(r()%1000)/10, float64(r()%1000)/10
		size, alpha := 1+int(r()%10)/7, .25+float64(r()%60)/100
		if i%41 == 0 {
			size = 3
		}
		anim := ""
		if i%8 == 0 && a.moving() {
			anim = fmt.Sprintf(`animation:twinkle %.2fs ease-in-out -%.2fs infinite;`, 2.2+float64(r()%280)/100, float64(r()%400)/100)
		}
		fmt.Fprintf(&b, `<span id="star-%d" style="left:%.1f%%;top:%.1f%%;width:%dpx;height:%dpx;opacity:%.2f;%s"></span>`, i, x, y, size, size, alpha, anim)
	}
	if a.moving() {
		b.WriteString(`<div id="meteor" class="meteor"></div>`)
	}
	b.WriteString(`</div>`)
	return b.String()
}

func (a *app) stageHTML(days float64, css *strings.Builder) string {
	var b strings.Builder
	b.WriteString(`<div id="stage" class="stage">`)
	zoom := a.zoom()
	rcx, rcy := a.ringCentre(zoom)
	full := image.Rect(0, 0, int(rcx*2), int(rcy*2))
	sun := a.position(0, days)
	// A still follow view draws only what is on the stage: the engine does not
	// clip transformed boxes that are not animating.
	still := a.following() && !a.moving()
	switch {
	case still:
		off := point{math.Round(sun.x - rcx), math.Round(sun.y - rcy)}
		seen := image.Rect(0, 0, int(a.stageW), int(a.stageH)).Sub(image.Pt(int(off.x), int(off.y)))
		fmt.Fprintf(&b, `<div class="art">%s</div>`, a.orbitsHTML(zoom, full.Intersect(seen), off))
	case a.following():
		// The rings travel with the Sun.
		fmt.Fprintf(&b, `<div id="system-%d" class="system" style="width:%.0fpx;height:%.0fpx;transform:%s;%s">%s</div>`,
			a.gen, rcx*2, rcy*2, a.ringAt(sun), a.ringMotion(css), a.orbitsHTML(zoom, full, point{}))
	default:
		fmt.Fprintf(&b, `<div class="art" style="left:%.1fpx;top:%.1fpx">%s</div>`, sun.x-rcx, sun.y-rcy, a.orbitsHTML(zoom, full, point{}))
	}
	for i := range bodies {
		if !still || a.fits(i, a.position(i, days)) {
			b.WriteString(a.bodyHTML(i, days, css))
		}
	}
	mode := "Overview"
	if a.following() {
		mode = "Following " + bodies[a.selected].Name
	}
	fmt.Fprintf(&b, `<div class="note"><strong>%s</strong><span>Orbital periods are to scale with each other. Distances and sizes are compressed for legibility. Positions use circular orbits.</span></div></div>`, mode)
	return b.String()
}

func commas(v float64) string {
	s := fmt.Sprintf("%.0f", v)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	return s
}

func yearText(days float64) string {
	if days < 1000 {
		return fmt.Sprintf("%.0f days", days)
	}
	return fmt.Sprintf("%.1f years", days/365.26)
}

func (a *app) panelHTML() string {
	var b strings.Builder
	b.WriteString(`<aside class="side"><div class="picker">`)
	for i, p := range bodies {
		cls := "pick"
		if i == a.selected {
			cls = "pick on"
		}
		fmt.Fprintf(&b, `<button id="pick-%s" class="%s"><span class="dot" style="background:%s"></span>%s</button>`, p.ID, cls, p.Light, p.Name)
	}
	b.WriteString(`</div>`)
	p := bodies[a.selected]
	svg, _, _ := planetSVG(a.selected, map[bool]float64{true: 236, false: 120}[a.roomy()], "c")
	if a.selected == 0 {
		svg, _, _ = planetSVG(0, map[bool]float64{true: 150, false: 74}[a.roomy()], "c")
	}
	fmt.Fprintf(&b, `<div class="card"><div class="portrait">%s</div><h2>%s</h2><p class="kind">%s</p><div class="facts">`, svg, p.Name, p.Kind)
	tile := func(k, v string) { fmt.Fprintf(&b, `<div class="tile"><span>%s</span><strong>%s</strong></div>`, k, v) }
	tile("Diameter", commas(p.DiameterKM)+" km")
	tile("Compared with Earth", fmt.Sprintf("%.2f ×", p.DiameterKM/earthKM))
	if a.selected == 0 {
		tile("Mass", "333,000 Earths")
		tile("Age", "4.6 billion years")
		tile("Core temperature", "15 million °C")
		tile("Light to Earth", "8 min 19 s")
	} else {
		tile("Distance from Sun", fmt.Sprintf("%.2f AU", p.DistanceMKM/auMKM))
		tile("Sunlight takes", fmt.Sprintf("%.1f min", p.DistanceMKM*1e6/299792.458/60))
		tile("Year", yearText(p.PeriodDays))
		tile("Moons", fmt.Sprintf("%d", p.Moons))
	}
	tile("Day length", p.Day)
	tile("Temperature", p.Temp)
	tile("Surface gravity", fmt.Sprintf("%.1f m/s²", p.Gravity))
	if a.selected == 0 {
		tile("Planets", "8")
	} else {
		tile("Mean distance", commas(p.DistanceMKM)+" M km")
	}
	fmt.Fprintf(&b, `</div><p class="fact">%s</p></div></aside>`, p.Fact)
	return b.String()
}

func slider(id string, frac float64, value string) string {
	pct := math.Max(0, math.Min(1, frac)) * 100
	return fmt.Sprintf(`<div class="slide"><span class="slabel">%s</span><div id="%s" class="track"><div class="rail"></div><div class="fill" style="width:%.2f%%"></div><div class="thumb" style="left:%.2f%%"></div></div></div>`, value, id, pct, pct)
}

func (a *app) barHTML(days float64) string {
	button := func(id, label string, on bool) string {
		cls := "ctl"
		if on {
			cls = "ctl on"
		}
		return fmt.Sprintf(`<button id="%s" class="%s">%s</button>`, id, cls, label)
	}
	play := "&#9654; Play"
	if a.moving() {
		play = "&#10074;&#10074; Pause"
	}
	follow := "Follow planet"
	if a.following() {
		follow = "Back to overview"
	}
	rate := a.rate()
	speed := fmt.Sprintf("Speed: %.1f days / second", rate)
	if rate >= 10 {
		speed = fmt.Sprintf("Speed: %.0f days / second", rate)
	}
	return `<footer class="bar">` + button("play", play, a.moving()) +
		slider("speed", a.speed, speed) +
		slider("time", (days-a.today)/(2*scrubDays)+.5, "Time travel: ± 10 years around today") +
		button("today", "Today", false) +
		button("follow", follow, a.following()) +
		button("reduced", "Reduced motion", a.reduced) + `</footer>`
}

func render(out io.Writer, data any) error {
	a, ok := data.(*app)
	if !ok || a == nil {
		return nil
	}
	days := a.days()
	var css strings.Builder
	stage := a.stageHTML(days, &css)
	roomy := ""
	if a.roomy() {
		roomy = roomyCSS
	}
	_, err := fmt.Fprintf(out, `<!doctype html><html><head><meta charset="utf-8"><style>%s%s%s</style></head><body><section class="app">%s<header><h1>OwnSolarSystem</h1><p class="date">%s</p></header><main>%s%s</main>%s</section></body></html>`,
		baseCSS, roomy, css.String(), a.starsHTML(), dateOf(days).Format("2 January 2006"), stage, a.panelHTML(), a.barHTML(days))
	return err
}

const baseCSS = `
*{box-sizing:border-box}
body{margin:0;font:13px sans-serif;color:#eef2ff;background:#04050d}
.app{position:relative;height:100vh;display:flex;flex-direction:column;padding:14px 18px;gap:12px;overflow:hidden;user-select:none;-webkit-user-select:none}
.sky{position:absolute;inset:0;overflow:hidden;z-index:0;background:linear-gradient(160deg,#03040b,#0a0c22)}
.sky span{position:absolute;border-radius:50%;background:#fff}
.nebula{position:absolute;border-radius:50%}
.n1{left:-12%;top:-30%;width:60%;height:90%;background:radial-gradient(circle,rgba(88,56,190,.28),rgba(88,56,190,0) 68%)}
.n2{left:38%;top:36%;width:64%;height:96%;background:radial-gradient(circle,rgba(20,110,170,.22),rgba(20,110,170,0) 68%)}
.n3{left:62%;top:-36%;width:44%;height:80%;background:radial-gradient(circle,rgba(170,50,120,.16),rgba(170,50,120,0) 68%)}
.meteor{position:absolute;left:70%;top:6%;width:130px;height:2px;background:linear-gradient(90deg,#fff,rgba(255,255,255,0));opacity:0;animation:meteor 9s linear infinite}
@keyframes meteor{0%{transform:translate(0,0) rotate(-20deg);opacity:0}2%{opacity:1}11%{transform:translate(-360px,130px) rotate(-20deg);opacity:0}100%{transform:translate(-360px,130px) rotate(-20deg);opacity:0}}
@keyframes twinkle{0%,100%{opacity:.15}50%{opacity:1}}
header{position:relative;z-index:2;display:flex;align-items:baseline;justify-content:space-between;flex:none}
h1{margin:0;font-size:26px;letter-spacing:.01em}
.date{margin:0;width:300px;text-align:right;font-size:18px;font-weight:bold;color:#ffd27a}
main{position:relative;z-index:2;flex:1;min-height:0;display:flex;gap:14px}
.stage{position:relative;flex:1;min-width:0;min-height:0;overflow:hidden;border-radius:16px;border:1px solid rgba(160,175,255,.16);cursor:pointer}
.art,.system{position:absolute;pointer-events:none}
.system{left:0;top:0}
.system svg{display:block}
.art svg{display:block}
.ringtile{position:absolute;left:0;top:0}
.ringtile svg{display:block}
.body{position:absolute;left:0;top:0;width:480px;height:480px;pointer-events:none}
.tag{position:absolute;left:190px;width:100px;text-align:center;font-size:12px;color:rgba(226,232,255,.82)}
.body.sel .tag{color:#ffd27a;font-weight:bold}
.halo{position:absolute;border-radius:50%;border:2px solid #ffd27a}
.note{position:absolute;left:14px;top:12px;width:250px;font-size:11px;line-height:1.45;color:rgba(214,222,255,.66)}
.note strong{display:block;font-size:15px;color:#fff;margin-bottom:4px}
.side{width:340px;flex:none;display:flex;flex-direction:column;gap:10px;min-height:0}
.picker{display:grid;grid-template-columns:repeat(3,minmax(0,1fr));gap:6px;flex:none}
button{display:flex;align-items:center;justify-content:center;gap:7px;height:30px;padding:0 12px;border-radius:999px;border:1px solid rgba(180,195,255,.26);background:rgba(16,19,44,.9);color:#eef2ff;font:bold 12px sans-serif;cursor:pointer}
button:hover{background:rgba(120,140,255,.3)}
button.on{background:#ffd27a;border-color:#ffd27a;color:#1a1430}
.dot{width:9px;height:9px;border-radius:50%;flex:none}
.card{flex:1;min-height:0;display:flex;flex-direction:column;overflow:hidden;padding:14px;border-radius:16px;background:rgba(14,17,40,.9);border:1px solid rgba(160,175,255,.16)}
.portrait{flex:1;min-height:0;display:flex;align-items:center;justify-content:center;overflow:hidden}
.card h2{margin:8px 0 0;font-size:24px;text-align:center;flex:none}
.kind{margin:2px 0 10px;text-align:center;color:#9fb0e8;flex:none}
.facts{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:6px;flex:none}
.tile{padding:6px 9px;border-radius:9px;background:rgba(255,255,255,.07)}
.tile span{display:block;font-size:10px;color:#9fb0e8;margin-bottom:2px}
.tile strong{display:block;font-size:13px}
.fact{flex:none;margin:10px 0 0;line-height:1.45;color:#ffe3ad}
.bar{position:relative;z-index:2;flex:none;display:flex;align-items:center;gap:14px}
.bar .ctl{height:36px;flex:none;min-width:104px}
.slide{flex:1;min-width:0;display:flex;flex-direction:column;gap:2px}
.slabel{font-size:11px;color:#9fb0e8}
.track{position:relative;height:20px;cursor:pointer}
.rail,.fill{position:absolute;left:0;top:8px;height:4px;border-radius:999px;pointer-events:none}
.rail{width:100%;background:rgba(255,255,255,.16)}
.fill{background:#7c93ff}
.thumb{position:absolute;top:3px;width:14px;height:14px;margin-left:-7px;border-radius:50%;background:#fff;pointer-events:none}
`

// roomyCSS grows type and controls on tall windows such as 2560×1440.
const roomyCSS = `
.app{padding:20px 26px;gap:16px}
h1{font-size:36px}
.date{width:420px;font-size:26px}
.tag{font-size:16px}
.note{width:340px;font-size:14px}
.note strong{font-size:20px}
.side{width:500px;gap:14px}
button{height:42px;font-size:16px}
.card{padding:22px}
.card h2{font-size:36px}
.kind{font-size:17px;margin-bottom:16px}
.facts{gap:10px}
.tile{padding:12px 14px;border-radius:12px}
.tile span{font-size:13px;margin-bottom:4px}
.tile strong{font-size:19px}
.fact{font-size:17px;margin-top:16px}
.bar{gap:22px}
.bar .ctl{height:48px;min-width:150px}
.slabel{font-size:14px}
`
