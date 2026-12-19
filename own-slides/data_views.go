//go:build !js

package main

import (
	"fmt"
	"html"
	"strings"
)

// dataView renders in slide coordinates, including for deterministic video frames.
type dataView struct {
	e        Element
	zoom, ms int
	reduced  bool
}

func (v dataView) px(n int) int { return n * v.zoom / fullScale }

func (v dataView) content() string {
	var b strings.Builder
	switch v.e.Kind {
	case KindChart:
		v.bars(&b)
	case KindDonut:
		v.donut(&b)
	case KindTable:
		v.table(&b)
	}
	return b.String()
}

// Stagger the marks within the parent's duration so the final frame is settled.
func (v dataView) motion(name string, i, n int) string {
	e := v.e
	p, ok := findAnimPreset(e.AnimPreset)
	if v.reduced || !ok || p.Category != "entrance" || p.Keyframes == "" {
		return ""
	}
	dur := e.AnimDuration
	if dur <= 0 {
		dur = p.DefaultMs
	}
	stagger := dur * i / (3 * max(1, n-1))
	e.AnimDuration = max(1, dur-dur/3)
	e.AnimDelay += stagger
	if v.ms < 0 {
		return strings.Replace(elementAnimationCSS(e, false), "el-"+p.ID, name, 1)
	}
	progress, active := EvalProgress(e, v.ms, false)
	if !active {
		return ""
	}
	switch name {
	case "chart-grow":
		return fmt.Sprintf("transform:scaleY(%.4f);", progress)
	default:
		return fmt.Sprintf("opacity:%.4f;transform:translateY(%.2fpx);", progress, 8*(1-progress))
	}
}

func markColor(bar ChartBar) string {
	if bar.Color == "" {
		return "#7968f4"
	}
	return html.EscapeString(bar.Color)
}

func (v dataView) title(b *strings.Builder) {
	fmt.Fprintf(b, `<div style="position:absolute;left:%dpx;top:%dpx;font-weight:700;font-size:%dpx;">%s</div>`, v.px(20), v.px(16), max(10, v.px(v.e.Size)), v.e.SafeText())
}

func (v dataView) bars(b *strings.Builder) {
	v.title(b)
	e := v.e
	h := max(1, e.H-116)
	base := e.H - 40
	font := max(8, v.px(14))
	for tick := 0; tick <= 100; tick += 25 {
		y := v.px(base - tick*h/100)
		fmt.Fprintf(b, `<div style="position:absolute;top:%dpx;left:%dpx;font-size:%dpx;opacity:0.8;">%d%%</div><div style="position:absolute;top:%dpx;left:%dpx;right:%dpx;height:1px;background:rgba(139,153,181,0.28);"></div>`, y-font/2, v.px(14), max(8, v.px(12)), tick, y, v.px(58), v.px(16))
	}
	for i, bar := range e.ChartBars {
		slot := max(1, (e.W-76)/len(e.ChartBars))
		x := v.px(58 + i*slot)
		height := v.px(h * min(100, max(0, bar.Value)) / 100)
		y := v.px(base) - height
		width := v.px(slot)
		fmt.Fprintf(b, `<div style="position:absolute;left:%dpx;top:%dpx;width:%dpx;height:%dpx;background:%s;border-radius:6px 6px 0 0;transform-origin:bottom center;%s"></div>`, x+width/4, y, width/2, height, markColor(bar), v.motion("chart-grow", i, len(e.ChartBars)))
		fmt.Fprintf(b, `<div style="position:absolute;text-align:center;left:%dpx;top:%dpx;width:%dpx;font-size:%dpx;font-weight:700;%s">%d%%</div><div style="position:absolute;left:%dpx;top:%dpx;width:%dpx;text-align:center;font-size:%dpx;">%s</div>`, x, y-font-5, width, font, v.motion("data-rise", i, len(e.ChartBars)), bar.Value, x, v.px(base+9), width, font, html.EscapeString(bar.Label))
	}
}

func (v dataView) donut(b *strings.Builder) {
	v.title(b)
	bars := v.e.ChartBars
	total, largest := 0.0, 0
	for i, bar := range bars {
		total += float64(max(0, bar.Value))
		if bar.Value > bars[largest].Value {
			largest = i
		}
	}
	if total == 0 {
		b.WriteString(`<div style="position:absolute;top:45%;left:35%;">No data</div>`)
		return
	}
	var stops []string
	sum := 0.0
	percent := func(n float64) float64 { return 100 * n / total }
	for _, bar := range bars {
		if bar.Value <= 0 {
			continue
		}
		stops = append(stops, fmt.Sprintf("%s %.4f%% %.4f%%", markColor(bar), percent(sum), percent(sum+float64(bar.Value))))
		sum += float64(bar.Value)
	}
	d := v.px(max(1, min(v.e.H-100, v.e.W*43/100)))
	x := v.px(16)
	y := (v.px(v.e.H+26) - d) / 2
	fmt.Fprintf(b, `<div style="position:absolute;left:%dpx;top:%dpx;width:%dpx;height:%dpx;border-radius:50%%;clip-path:circle(50%% at 50%% 50%%);background:conic-gradient(%s);display:flex;align-items:center;justify-content:center;%s"><div style="width:68%%;height:68%%;border-radius:50%%;background:#181e32;color:white;display:flex;flex-direction:column;align-items:center;justify-content:center;font-weight:700;font-size:%dpx;"><div>%.0f%%</div><div style="font-size:%dpx;">%s</div></div></div>`, x, y, d, d, strings.Join(stops, ", "), v.motion("data-rise", 0, 1), max(12, v.px(24)), percent(float64(bars[largest].Value)), max(8, v.px(11)), html.EscapeString(bars[largest].Label))
	line := min(46, (v.e.H-60)/len(bars))
	for i, bar := range bars {
		top := v.px((v.e.H+30-line*len(bars))/2 + i*line)
		fmt.Fprintf(b, `<div style="position:absolute;left:%dpx;right:%dpx;top:%dpx;font-size:%dpx;%s"><div style="display:flex;align-items:center;gap:5px;"><span style="width:%dpx;height:%dpx;background:%s;border-radius:3px;"></span>%s</div><div style="margin-top:2px;font-size:%dpx;font-weight:700;">%.0f%%</div></div>`, x+d+v.px(18), x, top, max(8, v.px(13)), v.motion("data-rise", i, len(bars)), v.px(10), v.px(10), markColor(bar), html.EscapeString(bar.Label), max(9, v.px(17)), percent(float64(max(0, bar.Value))))
	}
}

func (v dataView) table(b *strings.Builder) {
	rows := v.e.TableRows
	for i, row := range rows {
		h := (v.e.H - 20) / len(rows)
		bg := "transparent"
		weight := 500
		if i == 0 {
			bg = "rgba(119,129,239,0.22)"
			weight = 700
		} else if i%2 == 0 {
			bg = "rgba(140,150,180,0.08)"
		}
		fmt.Fprintf(b, `<div style="position:absolute;left:%dpx;right:%dpx;top:%dpx;height:%dpx;display:flex;align-items:center;background:%s;font-size:%dpx;font-weight:%d;%s">`, v.px(10), v.px(10), v.px(10+i*h), v.px(h), bg, max(8, v.px(v.e.Size)), weight, v.motion("data-rise", i, len(rows)))
		for j, cell := range row {
			flex := 1
			if len(row) == 4 && (j == 1 || j == 2) {
				flex = j + 1
			}
			fmt.Fprintf(b, `<div style="flex:%d;padding-left:%dpx;">%s</div>`, flex, v.px(12), html.EscapeString(cell))
		}
		b.WriteString("</div>")
	}
}
