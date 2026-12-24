//go:build !js

//nolint:mnd // the numbers are drawing geometry.
package main

import (
	"fmt"
	"io"
	"math"
	"regexp"
	"strconv"
	"strings"
)

const baseCSS = `
*{box-sizing:border-box}
body{margin:0;font:14px sans-serif;color:#eef2ff;background:#060a18}
.scene{position:relative;height:100vh;overflow:hidden;display:flex;flex-direction:column;gap:14px;padding:16px 20px;background:linear-gradient(160deg,#0a1030,#070b1c 55%,#150a2a);user-select:none;-webkit-user-select:none}
.bg{position:absolute;left:0;top:0;right:0;bottom:0;overflow:hidden}
.bg div,.bg span{pointer-events:none}
.bg span{position:absolute;border-radius:999px;background:#fff}
.bg span.tw{animation:twinkle 3s ease-in-out infinite}
.bg .neb{width:70%;height:80%;background:radial-gradient(ellipse at center,rgba(76,110,245,.22),transparent 68%);animation:drift 19s ease-in-out infinite alternate}
.bg .neb.two{background:radial-gradient(ellipse at center,rgba(192,80,220,.18),transparent 68%);animation-duration:27s;animation-direction:alternate-reverse}
.bg .neb.three{background:radial-gradient(ellipse at center,rgba(20,200,180,.14),transparent 68%);animation-duration:23s}
header{position:relative;display:flex;align-items:center;gap:14px;flex:none;height:44px}
h1{margin:0;font-size:28px;letter-spacing:.01em}
.sub{margin:0;flex:1;font-size:14px;color:#94a3c8}
button{display:inline-flex;align-items:center;justify-content:center;border:1px solid rgba(160,180,255,.28);background:rgba(20,28,60,.85);color:#e6ebff;border-radius:999px;height:36px;padding:0 16px;font:bold 14px sans-serif;cursor:pointer;line-height:1}
button:hover{background:rgba(80,110,220,.55)}
button.on{background:#e6ebff;color:#141c3c}
button.on:hover{background:#c9d4ff}
main{position:relative;flex:1;min-height:0;display:flex;gap:14px}
.col{display:flex;flex-direction:column;gap:14px;min-height:0;flex:none}
.left{width:390px}
.right{width:440px}
.panel{display:flex;flex-direction:column;padding:14px 18px;border-radius:16px;background:rgba(14,20,46,.78);border:1px solid rgba(160,180,255,.18)}
.panel.grow{flex:1;min-height:0;overflow:hidden}
h3{margin:0 0 10px;font-size:13px;letter-spacing:.09em;text-transform:uppercase;color:#93a4d8}
.tile{display:flex;align-items:center;gap:18px}
.symbox{position:relative;width:148px;height:148px;flex:none;border-radius:18px;border-width:2px;border-style:solid;background:rgba(255,255,255,.05);display:flex;align-items:center;justify-content:center}
.symbox .sym{font-size:72px;font-weight:bold}
.symbox .a,.symbox .z,.symbox .q{position:absolute;font-size:19px;font-weight:bold}
.symbox .a{left:10px;top:8px}
.symbox .z{left:10px;bottom:8px}
.symbox .q{right:10px;top:8px}
.who{display:flex;flex-direction:column;gap:5px;min-width:0}
.name{margin:0;font-size:30px;font-weight:bold}
.cat{margin:0;font-size:14px;font-weight:bold}
.weight{margin:0;font-size:13px;color:#93a4d8}
.badge{display:flex;flex-direction:column;gap:4px;margin-top:12px;padding:10px 14px;border-radius:12px;border-width:1px;border-style:solid}
.badge strong{font-size:17px}
.badge span{font-size:13px;color:#cbd5f5}
.stable{background:rgba(34,197,94,.14);border-color:rgba(74,222,128,.6);color:#86efac}
.radio{background:rgba(249,115,22,.16);border-color:rgba(251,146,60,.7);color:#fdba74}
.unknown{background:rgba(244,63,94,.16);border-color:rgba(251,113,133,.7);color:#fda4af}
.badge button{margin-top:4px;height:32px;background:#fb923c;border-color:#fdba74;color:#2a1204}
.badge button:hover{background:#fdba74}
.stats{display:grid;grid-template-columns:repeat(3,minmax(0,1fr));gap:8px;margin-top:12px}
.stat{display:flex;flex-direction:column;align-items:center;padding:8px 4px;border-radius:10px;background:rgba(255,255,255,.07)}
.stat span{font-size:11px;color:#93a4d8;margin-bottom:4px}
.stat strong{font-size:19px}
.presets{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));grid-template-rows:repeat(6,minmax(0,1fr));gap:8px;flex:1;min-height:0}
.presets button{height:auto;min-height:0;border-radius:10px;font-size:14px}
.stagewrap{flex:1;min-width:0;display:flex;flex-direction:column;position:relative}
#stage{position:relative;flex:1;min-height:0;overflow:hidden}
#stage div,#stage span{position:absolute}
.legend{display:flex;justify-content:center;gap:24px;flex:none;height:30px;align-items:center;font-size:13px;color:#cbd5f5}
.legend p{margin:0;display:flex;align-items:center;gap:8px}
.dot{width:14px;height:14px;border-radius:999px;flex:none}
.pro{background:radial-gradient(circle at center,#ffd5d9 0%,#fb5a73 30%,#e11d48 52%,#8f1233 68%,transparent 71%)}
.neu{background:radial-gradient(circle at center,#f6f8ff 0%,#a5b2da 30%,#7381b0 52%,#3b4670 68%,transparent 71%)}
.ele{background:radial-gradient(circle at center,#ffffff 0%,#7dd3fc 24%,#38bdf8 42%,rgba(56,189,248,.35) 50%,transparent 70%)}
.ring{border-radius:999px;border:2px solid rgba(125,190,255,.28)}
.shellname{font-size:12px;color:#8fb6e8;font-weight:bold}
.glow{border-radius:999px;animation:breathe 3.6s ease-in-out infinite}
.hot{animation:breathe 1.1s ease-in-out infinite}
.nucleon{border-radius:999px;animation:jiggle .9s ease-in-out infinite alternate}
.trail{border-radius:999px;background:#38bdf8}
.cloud{border-radius:999px;background:#56c8ff;animation:twinkle 2.4s ease-in-out infinite}
.cloud.p{background:#c794ff}
.cloud.d{background:#5eead4}
.haze{border-radius:999px;animation:breathe 4.8s ease-in-out infinite}
.ray{border-radius:999px;animation:emit 2.2s ease-out infinite}
.ctl{display:flex;flex-direction:column;gap:6px;margin-bottom:14px}
.ctlhead{display:flex;align-items:center;gap:10px}
.ctlhead p{margin:0;flex:1;font-size:16px;font-weight:bold}
.ctlhead strong{width:40px;text-align:right;font-size:24px}
.ctlhead button{width:36px;padding:0;font-size:20px}
.slider{position:relative;height:22px;display:flex;align-items:center;cursor:pointer}
.rail{position:relative;width:100%;height:7px;border-radius:999px;background:rgba(255,255,255,.14)}
.fill{position:absolute;left:0;top:0;bottom:0;border-radius:999px;pointer-events:none}
.thumb{position:absolute;top:2px;width:18px;height:18px;margin-left:-9px;border-radius:999px;background:#fff;border-width:3px;border-style:solid}
.config{margin:0;font-size:22px;font-weight:bold;line-height:1.5}
.shelltext{margin:8px 0 0;font-size:13px;color:#93a4d8}
.isos{display:grid;grid-template-columns:repeat(3,minmax(0,1fr));grid-auto-rows:minmax(0,1fr);gap:8px;flex:1;min-height:0}
.isos button{flex-direction:column;gap:3px;height:auto;min-height:0;max-height:64px;padding:0 6px;border-radius:10px;overflow:hidden}
.isos small{font-size:11px;font-weight:normal;color:#93a4d8}
.isos button.on small{color:#414b73}
.isos .s{border-color:rgba(74,222,128,.55)}
.isos .r{border-color:rgba(251,146,60,.55)}
.fact{margin:12px 0 0;font-size:13px;line-height:1.45;color:#cbd5f5}
footer{position:relative;display:grid;grid-template-columns:repeat(20,minmax(0,1fr));gap:6px;flex:none;height:64px}
footer button{flex-direction:column;gap:5px;height:64px;padding:0;border-radius:10px}
footer small{font-size:11px;font-weight:normal;opacity:.75}
footer strong{font-size:19px}
@keyframes twinkle{0%,100%{opacity:.25}50%{opacity:1}}
@keyframes drift{from{transform:translate(-6%,-4%)}to{transform:translate(8%,6%)}}
@keyframes breathe{0%,100%{transform:scale(.9);opacity:.6}50%{transform:scale(1.08);opacity:1}}
`

var pxRe = regexp.MustCompile(`(\d+\.\d+|\d+|\.\d+)px`)

// scaleCSS multiplies every length above a hairline by k.
func scaleCSS(css string, k float64) string {
	return pxRe.ReplaceAllStringFunc(css, func(m string) string {
		v, err := strconv.ParseFloat(strings.TrimSuffix(m, "px"), 64)
		if err != nil || v <= 1 {
			return m
		}
		return strconv.FormatFloat(math.Round(v*k*100)/100, 'f', -1, 64) + "px"
	})
}

// lcg is a small fixed-seed generator so scenes are the same on every render.
type lcg uint32

func (g *lcg) next() float64 {
	*g = *g*1664525 + 1013904223
	return float64(*g>>8) / float64(1<<24)
}

func backgroundHTML(b *strings.Builder) {
	b.WriteString(`<div class="bg" style="pointer-events:none"><div id="neb-0" class="neb" style="position:absolute;left:-10%;top:-20%"></div><div id="neb-1" class="neb two" style="position:absolute;left:42%;top:30%"></div><div id="neb-2" class="neb three" style="position:absolute;left:18%;top:42%"></div>`)
	g := lcg(0x2545F491)
	for i := range 110 {
		x, y, size := g.next()*100, g.next()*100, 1+int(g.next()*g.next()*3)
		if i%4 == 0 {
			fmt.Fprintf(b, `<span id="star-%d" class="tw" style="left:%.1f%%;top:%.1f%%;width:%dpx;height:%dpx;animation-delay:-%.1fs"></span>`, i, x, y, size, size, g.next()*3)
		} else {
			fmt.Fprintf(b, `<span style="left:%.1f%%;top:%.1f%%;width:%dpx;height:%dpx;opacity:%.2f"></span>`, x, y, size, size, .2+g.next()*.5)
		}
	}
	b.WriteString(`</div>`)
}

// disc places a round element of diameter d centred on (x, y).
func disc(b *strings.Builder, id, class string, x, y, d float64, extra string) {
	fmt.Fprintf(b, `<div id="%s" class="%s" style="left:%.1fpx;top:%.1fpx;width:%.1fpx;height:%.1fpx;%s"></div>`, id, class, x-d/2, y-d/2, d, d, extra)
}

// nucleusKinds interleaves protons and neutrons evenly; true is a proton.
func nucleusKinds(z, n int) []bool {
	out := make([]bool, z+n)
	for i := range out {
		out[i] = (i+1)*z/(z+n) > i*z/(z+n)
	}
	return out
}

// atomHTML draws the atom into a stage of the measured size, and the keyframes
// its moving parts need.
func atomHTML(a *app) (html, css string) {
	w, h := a.stage[0], a.stage[1]
	if w < 1 || h < 1 {
		w, h = 760, 700
	}
	k := a.scale()
	cx, cy := w/2, h/2
	radius := math.Min(w, h)/2 - 26*k
	shellR := func(n int) float64 { return radius * (0.19*float64(n) + 0.24) }

	var b, keys strings.Builder
	iso, known := isotope(a.Z, a.N)
	radioactive := !known || !iso.Stable()

	nucleon := 29 * k
	spread := nucleon * 0.54
	core := spread*math.Sqrt(float64(a.Z+a.N)) + nucleon/2
	glow, glowClass := "rgba(125,150,255,.34)", "glow"
	if radioactive {
		glow, glowClass = "rgba(251,146,60,.46)", "glow hot"
	}
	disc(&b, "halo", glowClass, cx, cy, core*3.4, "background:radial-gradient(circle,"+glow+",transparent 68%)")

	per := shells(a.E)
	if a.Cloud {
		cloudHTML(&b, a, cx, cy, k, shellR)
	} else {
		for i, count := range per {
			n := i + 1
			rad := shellR(n)
			disc(&b, fmt.Sprintf("ring-%d", n), "ring", cx, cy, rad*2, "")
			fmt.Fprintf(&b, `<span class="shellname" style="left:%.1fpx;top:%.1fpx">%c · %d</span>`, cx+rad*.5+6*k, cy-rad*.866-17*k, "KLMN"[i], count)
			// Each shell is a ring of keyframed positions; electrons differ by delay.
			const steps = 48
			dir := 1.0
			if i%2 == 1 {
				dir = -1
			}
			fmt.Fprintf(&keys, "@keyframes orbit%d{", n)
			for s := 0; s <= steps; s++ {
				t := dir * 2 * math.Pi * float64(s) / steps
				fmt.Fprintf(&keys, "%.2f%%{transform:translate(%.1fpx,%.1fpx)}", float64(s)*100/steps, rad*math.Cos(t), rad*math.Sin(t))
			}
			keys.WriteString("}\n")
			dur := 5 + 3*float64(n)
			for e := range count {
				for trail := 3; trail >= 0; trail-- {
					frac := float64(e)/float64(count) - float64(trail)*0.11/dur
					t := dir * 2 * math.Pi * frac
					size, class, id := 28*k, "ele", fmt.Sprintf("e-%d-%d", n, e)
					opacity := 1.0
					if trail > 0 {
						size, class, id = (14-2.5*float64(trail))*k, "trail", fmt.Sprintf("%s-t%d", id, trail)
						opacity = 0.5 - 0.13*float64(trail)
					}
					disc(&b, id, class, cx, cy, size, fmt.Sprintf("opacity:%.2f;transform:translate(%.1fpx,%.1fpx);animation:orbit%d %.0fs linear -%.3fs infinite",
						opacity, rad*math.Cos(t), rad*math.Sin(t), n, dur, math.Mod(frac+1, 1)*dur))
				}
			}
		}
	}

	// Nucleons fill a sunflower spiral, outermost drawn first so the centre sits on top.
	kinds := nucleusKinds(a.Z, a.N)
	for i := len(kinds) - 1; i >= 0; i-- {
		r, t := spread*math.Sqrt(float64(i)+0.4), float64(i)*2.39996
		class := "nucleon neu"
		if kinds[i] {
			class = "nucleon pro"
		}
		disc(&b, fmt.Sprintf("nuc-%d", i), class, cx+r*math.Cos(t), cy+r*math.Sin(t), nucleon,
			fmt.Sprintf("animation-delay:-%.2fs", math.Mod(float64(i)*0.37, 1.8)))
	}
	fmt.Fprintf(&keys, "@keyframes jiggle{from{transform:translate(%.1fpx,%.1fpx)}to{transform:translate(%.1fpx,%.1fpx)}}\n", -1.6*k, k, 1.6*k, -k)

	if known && radioactive {
		color := map[string]string{"β−": "#38bdf8", "β+": "#f472b6", "EC": "#facc15", "α": "#fb923c", "ββ": "#38bdf8"}[iso.Mode]
		for i := range 6 {
			t := float64(i)*math.Pi/3 + 0.4
			fmt.Fprintf(&keys, "@keyframes emit%d{0%%{transform:translate(0px,0px);opacity:0}12%%{opacity:1}100%%{transform:translate(%.1fpx,%.1fpx);opacity:0}}\n",
				i, radius*math.Cos(t), radius*math.Sin(t))
			disc(&b, fmt.Sprintf("ray-%d", i), "ray", cx, cy, 9*k, fmt.Sprintf("opacity:0;background:%s;animation-name:emit%d;animation-delay:-%.2fs", color, i, float64(i)*0.73))
		}
	}
	return b.String(), keys.String()
}

// cloudHTML scatters probability dots: a soft sphere for s orbitals, a pair of
// lobes per filled p orbital, and four lobes for d.
func cloudHTML(b *strings.Builder, a *app, cx, cy, k float64, shellR func(int) float64) {
	g := lcg(0x9E3779B9)
	dot := 0
	put := func(class string, x, y float64) {
		size := (3 + g.next()*4) * k
		disc(b, fmt.Sprintf("c-%d", dot), class, x, y, size, fmt.Sprintf("animation-delay:-%.2fs", g.next()*2.4))
		dot++
	}
	axes := []float64{0, math.Pi / 3, -math.Pi / 3}
	for _, sub := range configuration(a.E) {
		rad := shellR(sub.N)
		switch sub.L {
		case 's':
			d := rad * 2.5
			disc(b, fmt.Sprintf("haze-%d", sub.N), "haze", cx, cy, d, "background:radial-gradient(circle,transparent 34%,rgba(56,189,248,.13) 56%,transparent 70%)")
			for range 18 * sub.Count {
				t, r := g.next()*2*math.Pi, rad*(1+(g.next()+g.next()-1)*0.22)
				put("cloud", cx+r*math.Cos(t), cy+r*math.Sin(t))
			}
		default:
			class, lobes := "cloud p", 2
			if sub.L == 'd' {
				class, lobes = "cloud d", 4
			}
			haze := "background:radial-gradient(circle,rgba(167,110,255,.22),transparent 68%)"
			// Hund's rule: the three p axes fill one after another.
			for i := range min(sub.Count, 3) * lobes {
				t := axes[i/lobes] + float64(sub.N)*0.5 + float64(i%lobes)*2*math.Pi/float64(lobes)
				disc(b, fmt.Sprintf("lobe-%d%c-%d", sub.N, sub.L, i), "haze", cx+rad*.86*math.Cos(t), cy+rad*.86*math.Sin(t), rad*.8, haze)
			}
			for i := range 11 * sub.Count {
				axis := axes[i/11%min(sub.Count, 3)] + float64(sub.N)*0.5 + float64(i%lobes)*2*math.Pi/float64(lobes)
				r := rad * (0.55 + 0.6*g.next())
				off := math.Sin(math.Pi*(r/rad-0.55)/0.6) * (g.next() - 0.5) * 0.62
				put(class, cx+r*math.Cos(axis+off), cy+r*math.Sin(axis+off))
			}
		}
	}
}

func button(b *strings.Builder, id string, on bool, class, inner string) {
	if on {
		class += " on"
	}
	fmt.Fprintf(b, `<button id="%s" class="%s">%s</button>`, id, strings.TrimSpace(class), inner)
}

func leftHTML(b *strings.Builder, a *app) {
	el := elements[a.Z-1]
	q := a.Z - a.E
	charge := ""
	if q != 0 {
		charge = chargeText(q)
	}
	b.WriteString(`<div class="col left"><section class="panel">`)
	fmt.Fprintf(b, `<div class="tile"><div class="symbox" style="border-color:%s"><span class="a">%d</span><span class="z">%d</span><span class="q">%s</span><span class="sym" style="color:%s">%s</span></div>`,
		el.Color, a.Z+a.N, a.Z, charge, el.Color, el.Symbol)
	fmt.Fprintf(b, `<div class="who"><p class="name">%s</p><p class="cat" style="color:%s">%s</p><p class="weight">Atomic weight %s</p></div></div>`,
		el.Name, el.Color, el.Category, el.Weight)

	iso, known := isotope(a.Z, a.N)
	switch {
	case known && iso.Stable():
		detail := "Does not decay."
		if iso.Abundance != "" {
			detail = "Natural abundance " + iso.Abundance
		}
		fmt.Fprintf(b, `<div class="badge stable"><strong>● Stable isotope</strong><span>%s</span></div>`, detail)
	case known:
		detail := fmt.Sprintf("Half-life %s · %s decay", iso.HalfLife, iso.Mode)
		if iso.Abundance != "" {
			detail += " · " + iso.Abundance + " of natural"
		}
		fmt.Fprintf(b, `<div class="badge radio"><strong>▲ Radioactive</strong><span>%s</span>`, detail)
		if z, n, _, ok := decay(a.Z, a.N, a.E); ok {
			fmt.Fprintf(b, `<button id="decay">Decay into %s-%d</button>`, elements[z-1].Name, z+n)
		}
		b.WriteString(`</div>`)
	default:
		b.WriteString(`<div class="badge unknown"><strong>✕ Highly unstable</strong><span>No measured isotope here: it would fall apart almost at once.</span></div>`)
	}

	ion := "Neutral atom"
	if q > 0 {
		ion = "Cation"
	} else if q < 0 {
		ion = "Anion"
	}
	fmt.Fprintf(b, `<div class="stats"><div class="stat"><span>Atomic no. Z</span><strong>%d</strong></div><div class="stat"><span>Mass no. A</span><strong>%d</strong></div><div class="stat"><span>%s</span><strong>%s</strong></div></div></section>`,
		a.Z, a.Z+a.N, ion, chargeText(q))

	b.WriteString(`<section class="panel grow"><h3>Preset atoms</h3><div class="presets">`)
	for i, p := range presets {
		button(b, fmt.Sprintf("preset-%d", i), p.z == a.Z && p.n == a.N && p.e == a.E, "", p.name)
	}
	b.WriteString(`</div></section></div>`)
}

func control(b *strings.Builder, kind byte, label, dotClass, color string, value int) {
	lo, hi := sliderRange(kind)
	pct := float64(value-lo) * 100 / float64(hi-lo)
	fmt.Fprintf(b, `<div class="ctl"><div class="ctlhead"><span class="dot %s"></span><p>%s</p><button id="dec-%c">−</button><strong>%d</strong><button id="inc-%c">+</button></div>`,
		dotClass, label, kind, value, kind)
	fmt.Fprintf(b, `<div id="slider-%c" class="slider"><div class="rail"><div class="fill" style="width:%.2f%%;background:%s"></div></div><div id="thumb-%c" class="thumb" style="left:%.2f%%;border-color:%s"></div></div></div>`,
		kind, pct, color, kind, pct, color)
}

func rightHTML(b *strings.Builder, a *app) {
	b.WriteString(`<div class="col right"><section class="panel"><h3>Particles</h3>`)
	control(b, 'p', "Protons", "pro", "#f43f5e", a.Z)
	control(b, 'n', "Neutrons", "neu", "#8b9ac6", a.N)
	control(b, 'e', "Electrons", "ele", "#38bdf8", a.E)
	button(b, "neutral", false, "", "Balance charge")
	b.WriteString(`</section>`)

	config, per := "", []string{}
	for _, sub := range configuration(a.E) {
		config += fmt.Sprintf("%d%c%s ", sub.N, sub.L, superscript(sub.Count))
	}
	for i, n := range shells(a.E) {
		per = append(per, fmt.Sprintf("%c %d", "KLMN"[i], n))
	}
	if config == "" {
		config = "bare nucleus"
	}
	fmt.Fprintf(b, `<section class="panel"><h3>Electron configuration</h3><p class="config">%s</p><p class="shelltext">Shells: %s</p></section>`,
		config, strings.Join(per, " · "))

	el := elements[a.Z-1]
	fmt.Fprintf(b, `<section class="panel grow"><h3>Isotopes of %s</h3><div class="isos">`, strings.ToLower(el.Name))
	for _, i := range el.Iso {
		class, note := "s", "stable"
		if !i.Stable() {
			class, note = "r", i.HalfLife
		}
		button(b, fmt.Sprintf("iso-%d", i.A), i.A == a.Z+a.N, class, fmt.Sprintf(`%s-%d<small>%s</small>`, el.Symbol, i.A, note))
	}
	fmt.Fprintf(b, `</div><p class="fact">%s</p></section></div>`, el.Fact)
}

func render(out io.Writer, data any) error {
	a, ok := data.(*app)
	if !ok || a == nil {
		return nil
	}
	atom, keys := atomHTML(a)
	css := scaleCSS(baseCSS, a.scale()) + keys
	if a.Reduced {
		css += ".scene *{animation:none!important;transition:none!important}\n.ray{visibility:hidden}\n"
	}

	var b strings.Builder
	b.WriteString(`<!doctype html><html><head><meta charset="utf-8"><style>` + css + `</style></head><body><section class="scene">`)
	backgroundHTML(&b)
	b.WriteString(`<header><h1>OwnAtomBuilder</h1><p class="sub">Build any of the first 20 elements, one particle at a time</p>`)
	button(&b, "view-orbit", !a.Cloud, "", "Shells")
	button(&b, "view-cloud", a.Cloud, "", "Orbital cloud")
	motion := "Reduced motion: off"
	if a.Reduced {
		motion = "Reduced motion: on"
	}
	button(&b, "reduced", a.Reduced, "", motion)
	b.WriteString(`</header><main>`)
	leftHTML(&b, a)
	b.WriteString(`<div class="stagewrap"><div id="stage">` + atom + `</div><div class="legend">`)
	fmt.Fprintf(&b, `<p><span class="dot pro"></span>%s</p><p><span class="dot neu"></span>%s</p><p><span class="dot ele"></span>%s</p><p>Not to scale</p></div></div>`, countLabel(a.Z, "proton"), countLabel(a.N, "neutron"), countLabel(a.E, "electron"))
	rightHTML(&b, a)
	b.WriteString(`</main><footer>`)
	for i, el := range elements {
		button(&b, fmt.Sprintf("el-%d", i+1), i+1 == a.Z, "", fmt.Sprintf(`<small>%d</small><strong style="color:%s">%s</strong>`, i+1, elementColor(i+1 == a.Z, el), el.Symbol))
	}
	b.WriteString(`</footer></section></body></html>`)
	_, err := io.WriteString(out, b.String())
	return err
}

func superscript(n int) string {
	digits := []rune("⁰¹²³⁴⁵⁶⁷⁸⁹")
	out := ""
	for _, c := range strconv.Itoa(n) {
		out += string(digits[c-'0'])
	}
	return out
}

// elementColor keeps the selected tile's symbol readable on its light fill.
func elementColor(selected bool, el Element) string {
	if selected {
		return "#141c3c"
	}
	return el.Color
}

// countLabel is "1 proton", "2 protons".
func countLabel(n int, noun string) string {
	if n != 1 {
		noun += "s"
	}
	return fmt.Sprintf("%d %s", n, noun)
}
