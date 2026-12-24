//go:build !js

package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"log"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/chinmay-sawant/ownframe"
)

//go:generate go run github.com/chinmay-sawant/ownframe/cmd/ownframegen -in weather.html -out weather_gen.go -pkg main -type WeatherView

const (
	windowWidth   = 1280
	windowHeight  = 820
	minimumWidth  = 1000
	minimumHeight = 780
)

const baseCSS = `
*{box-sizing:border-box}
body{margin:0;font:13px sans-serif;color:#fff;background:#0e1726}
.scene{position:relative;height:100vh;display:flex;flex-direction:column;padding:12px 16px;overflow:hidden;user-select:none;-webkit-user-select:none}
.hero{position:relative;height:144px;overflow:hidden;flex:none;margin:-12px -16px 10px;padding:12px 16px 0}
header{position:relative;z-index:5;display:flex;align-items:center;gap:12px;flex-wrap:nowrap}
.menu-btn{width:34px;height:34px;flex:none;padding:0;font-size:16px;border-radius:50%;border:1px solid rgba(255,255,255,.35);background:rgba(10,10,20,.75);color:#fff}
h1{width:152px;flex:none;font-size:26px;line-height:1.15;margin:0;white-space:nowrap;overflow:hidden;text-overflow:ellipsis;text-shadow:0 2px 6px rgba(10,10,20,.85),0 0 12px rgba(10,10,20,.5)}
header p{margin:0}
.forecast{display:inline-flex;align-items:center;justify-content:center;width:276px;height:32px;flex:none;padding:0 12px;border-radius:999px;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.badge{display:inline-flex;align-items:center;justify-content:center;width:308px;height:30px;flex:none;padding:0 12px;border-radius:999px;white-space:nowrap;overflow:hidden;text-overflow:ellipsis;font-size:12px}
nav{position:relative;z-index:5;display:flex;gap:6px;flex-wrap:nowrap;margin:10px 0}
button{border:1px solid rgba(255,255,255,.35);background:rgba(10,10,20,.75);color:#fff;border-radius:999px;height:30px;padding:0 12px;font:bold 12px sans-serif;cursor:pointer;transition:background-color .15s ease,color .15s ease;display:inline-flex;align-items:center;justify-content:center;line-height:1;text-align:center;user-select:none;-webkit-user-select:none}
button:hover{background:rgba(255,255,255,.38);color:#20304a}
button:active{background:rgba(255,255,255,.55);color:#20304a}
button:focus-visible{background:rgba(255,255,255,.38)}
button.on{background:#fff;color:#20304a}
button.on:hover{background:#dbe6f2}
main.weather-grid{position:relative;z-index:5;flex:1;min-height:0;display:grid;gap:10px;grid-template-columns:repeat(12,minmax(0,1fr));grid-template-rows:94px 86px 76px 112px minmax(0,1fr)}
main.aqi-main{position:relative;z-index:5;flex:1;min-height:0;display:flex;flex-direction:column}
.hourly,.daily,.precip,.heatpanel{grid-column:1/-1}
.sun{grid-column:span 5}
.panel.sun{position:relative;width:auto;height:auto;transform:none;box-shadow:none;border-radius:10px}
.details-panel{grid-column:span 7;position:relative}
.panel{display:flex;flex-direction:column;min-width:0;min-height:0;padding:8px 12px;border-radius:10px;overflow:hidden}
.panel h3{margin:0 0 6px;font-size:13px;line-height:1.2;letter-spacing:.02em;opacity:.92}
.hourly-head{display:flex;align-items:center;justify-content:space-between;gap:12px;margin:0 0 6px;flex:none}
.hourly-head h3{margin:0}
.hourly-status{display:flex;align-items:center;gap:10px;flex:none}
.hourly-meta{width:248px;flex:none;text-align:right;font-size:12px;font-weight:bold;color:#f8fafc;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.hourly-badge{width:280px;flex:none;text-align:right;font-size:11px;color:#94a3b8;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.strip{display:flex;gap:3px;flex-wrap:wrap}
.hourly-strip{display:flex;flex-direction:column;flex-wrap:nowrap;gap:3px;flex:1;justify-content:center;min-height:0;width:100%}
.hour-hours,.hour-temps{display:grid;grid-template-columns:repeat(24,minmax(0,1fr));gap:2px;width:100%;flex:none}
button.hour{width:100%;min-width:0;height:19px;padding:0;border:none;border-radius:6px;background:transparent;color:rgba(226,232,240,.78);font:bold 11px/1 sans-serif;display:flex;align-items:center;justify-content:center}
button.hour:hover{background:rgba(255,255,255,.14);color:#ffffff}
button.hour.on{background:rgba(56,189,248,.22);color:#7dd3fc}
button.hour.on:hover{background:rgba(56,189,248,.32);color:#ffffff}
.hour .hh{display:block}
.hour-slider{position:relative;width:100%;height:16px;flex:none;display:flex;align-items:center;cursor:pointer}
.hour-rail{position:relative;width:100%;height:5px;border-radius:999px;background:rgba(255,255,255,.18);overflow:hidden;pointer-events:none}
.hour-fill{position:absolute;top:0;left:0;bottom:0;border-radius:999px;background:#38bdf8;pointer-events:none}
.hour-thumb{position:absolute;top:1px;width:14px;height:14px;transform:translateX(-50%);border-radius:50%;background:#ffffff;border:2px solid #38bdf8;cursor:pointer}
.hour-temps .ht{display:block;text-align:center;font:11px/1.1 sans-serif;color:rgba(226,232,240,.82);white-space:nowrap}
.hour-temps .ht.on{color:#7dd3fc;font-weight:bold}
.daily{padding:8px 12px 12px}
.daily .strip{display:grid;grid-template-columns:repeat(7,minmax(0,1fr));gap:8px;flex:1;align-items:center}
.day{min-width:0;padding:4px 6px 6px;font-size:12px;line-height:1.4;color:#fff}
.bars{display:flex;align-items:flex-end;gap:3px;flex:none;height:52px;width:100%}
.bar{flex:1 1 0;width:auto;min-width:0;background:#7fd4ff;border-radius:3px 3px 0 0}
.barlabels{display:flex;gap:3px;margin-top:3px}
.barlabels span{flex:1 1 0;text-align:center;font-size:10px;opacity:.85}
.chartnote{margin:4px 0 0;font-size:11px}
.sun svg{width:100%;max-width:500px;height:136px;flex:none;margin:auto}
.sunlab{font-size:11px;opacity:.9;margin-top:4px;text-align:center}
.details-head{display:flex;align-items:center;justify-content:space-between;gap:8px;margin:0 0 6px;flex:none}
.details-head h3{margin:0}
.detail-tabs{display:flex;align-items:center;gap:4px}
button.dtab{height:22px;padding:0 9px;border-radius:999px;border:1px solid rgba(255,255,255,.18);background:transparent;color:#cbd5e1;font:bold 11px/1 sans-serif}
button.dtab:hover{background:rgba(255,255,255,.12);color:#ffffff}
button.dtab.on{background:rgba(56,189,248,.22);border-color:rgba(56,189,248,.55);color:#7dd3fc}
.details{display:grid;grid-template-columns:repeat(3,minmax(0,1fr));gap:8px 10px;flex:1;align-content:center}
.details p{margin:0}
.dtile{border-radius:8px;padding:8px 10px;background:rgba(255,255,255,.10);line-height:1.35}
.dtile span{display:block;font-size:11px;opacity:.85;margin-bottom:4px}
.dtile strong{display:block;line-height:1.35}
.heatgrid{display:grid;grid-template-columns:repeat(24,minmax(0,1fr));gap:2px;flex:1;min-height:0}
.heatcell{display:flex;align-items:center;justify-content:center;font-size:11px;border-radius:3px;min-height:18px}
.heatfuture{background:rgba(255,255,255,.08);color:#9fb4cc}
.heatmissing{background:rgba(255,255,255,.14);color:#fff}
.heatlegend{display:flex;align-items:center;gap:8px;margin-top:4px;font-size:10px}
.heatlegend .grad{height:8px;flex:1;border-radius:4px}
.heatlegend span{margin:0 4px}
.sidebar-backdrop{position:absolute;inset:0;z-index:25;background:rgba(4,8,18,.52);cursor:pointer}
.sidebar{position:absolute;top:0;left:-310px;height:100vh;width:276px;z-index:30;background:rgba(10,14,24,.97);border-right:1px solid rgba(255,255,255,.16);padding:16px 14px;display:flex;flex-direction:column;gap:14px;visibility:hidden;pointer-events:none}
.sidebar.open{left:0;visibility:visible;pointer-events:auto;animation:sidebar-slide-in .28s ease-out forwards}
.sidebar.closing{left:0;visibility:visible;animation:sidebar-slide-out .18s ease-in forwards}
.sb-head{display:flex;align-items:center;justify-content:space-between;padding-bottom:10px;border-bottom:1px solid rgba(255,255,255,.12)}
.sb-title{font-size:15px;font-weight:bold;letter-spacing:.02em;color:#f8fafc}
button.sb-close{width:28px;height:28px;padding:0;border:none;background:transparent;border-radius:6px;font-size:14px;color:rgba(255,255,255,.78)}
button.sb-close:hover{background:rgba(255,255,255,.12);color:#ffffff}
button.sb-close:active{background:rgba(255,255,255,.18);color:#ffffff}
.sb-status{display:flex;flex-direction:column;gap:4px;padding:0 8px 10px;border-bottom:1px solid rgba(255,255,255,.10)}
.sb-forecast{margin:0;font-size:13px;font-weight:bold;color:#f8fafc;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.sb-badge{margin:0;font-size:11px;color:#94a3b8;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.sb-group{display:flex;flex-direction:column;gap:2px;padding-bottom:10px;border-bottom:1px solid rgba(255,255,255,.10)}
.sb-label{font-size:10px;text-transform:uppercase;letter-spacing:.09em;color:rgba(226,232,240,.55);padding:0 8px 4px}
button.sb-item{width:100%;height:34px;border-radius:6px;padding:0 8px;justify-content:space-between;font-size:12px;font-weight:normal;background:transparent;border:none;color:#cbd5e1}
button.sb-item:hover{background:rgba(255,255,255,.09);color:#ffffff}
button.sb-item:active{background:rgba(255,255,255,.15);color:#ffffff}
button.sb-item.on{background:rgba(255,255,255,.14);color:#ffffff;font-weight:bold}
button.sb-item.on:hover{background:rgba(255,255,255,.20);color:#ffffff}
.sb-city-meta{font-size:11px;color:rgba(226,232,240,.8);display:inline-flex;align-items:center;gap:6px;white-space:nowrap}
.sb-aqi-pill{display:inline-block;padding:1px 6px;border-radius:999px;font-size:10px;font-weight:bold;color:#08101c}
button.reset-zoom-btn{position:absolute;right:24px;bottom:18px;z-index:20;height:26px;padding:0 12px;border:1px solid rgba(148,163,184,.35);border-radius:999px;background:rgba(15,23,42,.88);color:#7dd3fc;font:bold 11px/1 sans-serif;cursor:pointer;white-space:nowrap}
button.reset-zoom-btn:hover{background:rgba(56,189,248,.24);border-color:#7dd3fc;color:#ffffff}
`

func sidebarHTML(w *weather) string {
	var b strings.Builder
	if w.SidebarOpen {
		b.WriteString(`<div id="sidebar-backdrop" class="sidebar-backdrop"></div>`)
	}
	cls := "sidebar"
	if w.SidebarOpen {
		cls = "sidebar open"
	} else if !w.closingAt.IsZero() {
		cls = "sidebar closing"
	}
	fmt.Fprintf(&b, `<aside id="sidebar" class="%s">`, cls)
	b.WriteString(`<div class="sb-head"><span class="sb-title">OwnWeather</span><button id="sidebar-close" class="sb-close" aria-label="Close sidebar">&#10005;</button></div>`)

	// Views section.
	b.WriteString(`<div class="sb-group"><span class="sb-label">Views</span>`)
	wCls, aCls := "sb-item", "sb-item"
	if w.View == "aqi" {
		aCls = "sb-item on"
	} else {
		wCls = "sb-item on"
	}
	fmt.Fprintf(&b, `<button id="sb-view-weather" class="%s"><span>Forecast Dashboard</span><span>24h / 7d</span></button>`, wCls)
	fmt.Fprintf(&b, `<button id="sb-view-aqi" class="%s"><span>Global Cities Map</span><span>%d cities</span></button>`, aCls, len(globalAQICities(w)))
	b.WriteString(`</div>`)

	// Cities section.
	b.WriteString(`<div class="sb-group"><span class="sb-label">Cities</span>`)
	for i, f := range w.Data {
		hp := f.at(w.Hour)
		cCls := "sb-item"
		if i == w.CityIdx {
			cCls = "sb-item on"
		}
		aqiCol := aqiColor(hp.AQI)
		fmt.Fprintf(&b, `<button id="city-%d" class="%s"><span>%s</span><span class="sb-city-meta">%s · %s <span class="sb-aqi-pill" style="background:%s">AQI %d</span></span></button>`,
			i, cCls, f.City.Name, hp.tempText(w.Unit), hp.Condition, aqiCol, hp.AQI)
	}
	b.WriteString(`</div>`)

	// Controls section.
	b.WriteString(`<div class="sb-group"><span class="sb-label">Display &amp; Motion</span>`)
	fmt.Fprintf(&b, `<button id="unit" class="sb-item"><span>Temperature Unit</span><span>°%s</span></button>`, w.Unit)
	redLabel := "Off"
	redCls := "sb-item"
	if w.Reduced {
		redLabel = "On"
		redCls = "sb-item on"
	}
	fmt.Fprintf(&b, `<button id="reduced" class="%s"><span>Reduced Motion</span><span>%s</span></button>`, redCls, redLabel)
	playLabel := "Paused"
	if w.Reduced {
		playLabel = "Static"
	} else if w.Playing {
		playLabel = "Playing"
	}
	fmt.Fprintf(&b, `<button id="play" class="sb-item"><span>Scene Animation</span><span>%s</span></button>`, playLabel)
	b.WriteString(`</div>`)

	b.WriteString(`</aside>`)
	return b.String()
}

func detailTabsHTML(w *weather) string {
	active := strings.ToLower(strings.TrimSpace(w.DetailTab))
	if active == "" {
		active = "overview"
	}
	tabs := []struct{ id, label string }{
		{"overview", "Overview"},
		{"atmosphere", "Atmosphere"},
		{"air", "Air & Pollen"},
	}
	var b strings.Builder
	for _, t := range tabs {
		cls := "dtab"
		if t.id == active {
			cls = "dtab on"
		}
		fmt.Fprintf(&b, `<button id="detail-tab-%s" class="%s">%s</button>`, t.id, cls, t.label)
	}
	return b.String()
}

var pxLengthRe = regexp.MustCompile(`(\d+\.\d+|\d+|\.\d+)px`)

func scaleCSS(css string, pct int) string {
	if pct == 100 || pct <= 0 {
		return css
	}
	lines := strings.Split(css, "\n")
	for i, ln := range lines {
		if strings.Contains(ln, "@media") || !strings.Contains(ln, "px") {
			continue
		}
		lines[i] = pxLengthRe.ReplaceAllStringFunc(ln, func(m string) string {
			v, err := strconv.ParseFloat(strings.TrimSuffix(m, "px"), 64)
			if err != nil || v <= 1 {
				return m
			}
			scaled := math.Round(v*float64(pct)) / 100.0
			if scaled < 1 {
				scaled = 1
			}
			if scaled == math.Trunc(scaled) {
				return strconv.Itoa(int(scaled)) + "px"
			}
			return strconv.FormatFloat(scaled, 'f', 2, 64) + "px"
		})
	}
	return strings.Join(lines, "\n")
}

func (w *weather) appZoomPct() int {
	if w.AppZoom < 70 || w.AppZoom > 150 {
		return 100
	}
	return w.AppZoom
}

func (w *weather) stepAppZoom(delta int) {
	pct := w.appZoomPct() + delta
	if pct < 70 {
		pct = 70
	}
	if pct > 150 {
		pct = 150
	}
	w.AppZoom = pct
}

func renderView(out io.Writer, data any) error {
	w, ok := data.(*weather)
	if !ok || w == nil {
		return nil
	}
	f := w.forecast()
	h := w.hourPoint()
	zoomPct := w.appZoomPct()
	fullCSS := scaleCSS(baseCSS+skyCSS(w)+conditionCSS(w)+motionCSS(w)+glassCSS(w)+aqiMapCSS()+w.roomyCSS(), zoomPct)
	zoomLabel := "Reset Zoom"
	if zoomPct != 100 {
		zoomLabel = fmt.Sprintf("Reset %d%%", zoomPct)
	}
	mapHTML := ""
	if w.View == "aqi" {
		mapHTML = aqiMapHTML(w, w.SelectedAQI)
	}
	v := NewWeatherView().
		WithCSS(fullCSS).
		WithSkyHTML(skyHTML(w)).
		WithConditionHTML(conditionHTML(w)).
		WithHourlyHTML(hourlyStripHTML(w)).
		WithHeatHTML(pastHeatHTML(w)).
		WithDailyHTML(dailyStripHTML(w)).
		WithPrecipHTML(precipChartHTML(w)).
		WithSunArcHTML(sunArcHTML(w)).
		WithDetailTabsHTML(detailTabsHTML(w)).
		WithDetailsHTML(detailsHTML(w)).
		WithAQIMapHTML(mapHTML).
		WithSidebarHTML(sidebarHTML(w)).
		WithIsAQIView(w.View == "aqi").
		WithCityName(f.City.Name).
		WithTempText(h.tempText(w.Unit)).
		WithCondText(h.Condition).
		WithTimeText(fmt.Sprintf("%02d:00 %s", normalizeHour(w.Hour), f.City.TZ)).
		WithBadgeText(w.dataBadge()).
		WithZoomResetLabel(zoomLabel)
	return v.Render(out, v)
}

func newWeather() (*weather, error) { return newWeatherOpts(false, false) }

func newWeatherOpts(devtools, perf bool) (*weather, error) {
	p, err := ownframe.New(ownframe.Config{
		Title:            "OwnWeather",
		Render:           renderView,
		Width:            windowWidth,
		Height:           windowHeight,
		MinWidth:         minimumWidth,
		MinHeight:        minimumHeight,
		DevTools:         devtools,
		Perf:             perf,
		DisableKeyZoom:   true,
		DisableWheelZoom: true,
	})
	if err != nil {
		return nil, err
	}
	w := &weather{page: p, Data: fixtures(), Unit: "C", Hour: 18, Playing: true, Status: "Live fixture", View: "weather", DetailTab: "overview", SelectedAQI: "pune", AQILayer: "aqi", MapZoom: 1.0, AppZoom: 100}
	p.Handle(ownframe.Handlers{Click: w.click, Hover: w.hover, Wheel: w.wheel, Press: w.press, DragStart: w.dragStart, DragMove: w.dragMove, DragEnd: w.dragEnd, KeyDown: w.key, KeyUp: w.keyUp})
	p.SetTick(w.tick)
	p.SetData(w)
	return w, nil
}

func (w *weather) click(_ context.Context, b ownframe.Box) error {
	id := b.ID
	wasOpen := w.SidebarOpen
	w.HoveredAQI = ""
	switch {
	case id == "sidebar-toggle":
		w.SidebarOpen = !w.SidebarOpen
	case id == "sidebar-close", id == "sidebar-backdrop":
		w.SidebarOpen = false
	case id == "view-aqi":
		if w.View == "aqi" {
			w.View = "weather"
		} else {
			w.View = "aqi"
		}
	case id == "sb-view-weather":
		w.View = "weather"
		w.SidebarOpen = false
	case id == "sb-view-aqi":
		w.View = "aqi"
		w.SidebarOpen = false
	case id == "reset-zoom":
		w.AppZoom = 100
		w.MapZoom = 1.0
	case strings.HasPrefix(id, "detail-tab-"):
		w.DetailTab = strings.TrimPrefix(id, "detail-tab-")
	case strings.HasPrefix(id, "aqi-layer-"):
		w.AQILayer = strings.TrimPrefix(id, "aqi-layer-")
	case id == "aqi-zoom-in":
		if w.MapZoom < 1.0 {
			w.MapZoom = 1.0
		}
		if w.MapZoom < 3.0 {
			w.MapZoom += 0.5
		}
	case id == "aqi-zoom-out":
		if w.MapZoom > 1.0 {
			w.MapZoom -= 0.5
		}
		if w.MapZoom < 1.0 {
			w.MapZoom = 1.0
		}
	case id == "aqi-zoom-reset":
		w.MapZoom = 1.0
	case strings.HasPrefix(id, "aqi-city-"):
		w.SelectedAQI = strings.TrimPrefix(id, "aqi-city-")
	case id == "aqi-open-forecast":
		for _, c := range globalAQICities(w) {
			if c.ID == w.SelectedAQI && c.ForecastIdx >= 0 {
				w.selectCity(c.ForecastIdx)
				w.onSceneChange()
				break
			}
		}
		w.View = "weather"
	case strings.HasPrefix(id, "city-"):
		n, err := strconv.Atoi(strings.TrimPrefix(id, "city-"))
		if err == nil {
			w.recordSkyPhase()
			w.selectCity(n)
			w.SelectedAQI = w.forecast().City.ID
			w.onSceneChange()
			w.SidebarOpen = false
		}
	case strings.HasPrefix(id, "hour-"):
		if w.dragMoved {
			w.dragMoved = false
			return nil
		}
		n, err := strconv.Atoi(strings.TrimPrefix(id, "hour-"))
		if err == nil {
			w.animateToHour(n)
		}
	case id == "unit":
		if w.Unit == "C" {
			w.setUnit("F")
		} else {
			w.setUnit("C")
		}
	case id == "reduced":
		w.setReduced(!w.Reduced)
	case id == "play":
		if !w.Reduced {
			w.Playing = !w.Playing
		}
	}
	switch {
	case w.SidebarOpen:
		w.closingAt = time.Time{}
	case wasOpen && !w.Reduced:
		w.closingAt = time.Now()
	}
	w.page.SetData(w)
	// Always ask for a frame: tick measures the new layout's stages.
	w.page.WantFrameIn(6 * time.Millisecond)
	return nil
}

func (w *weather) hourPct(h int) float64 {
	return (float64(normalizeHour(h)) + 0.5) / 24.0 * 100.0
}

func (w *weather) startTween(fromPct, toPct float64) {
	if w.Reduced || math.Abs(toPct-fromPct) < 0.05 {
		w.tweenActive = false
		w.sliderPct = toPct
		return
	}
	deltaHours := math.Abs(toPct-fromPct) / 100.0 * 24.0
	durMs := 260.0 + deltaHours*20.0
	if durMs > 480.0 {
		durMs = 480.0
	}
	w.tweenActive = true
	w.tweenFrom = fromPct
	w.tweenTo = toPct
	w.tweenStart = time.Now()
	w.tweenDur = time.Duration(durMs) * time.Millisecond
	w.sliderPct = fromPct
}

func (w *weather) animateToHour(target int) {
	target = normalizeHour(target)
	if target == w.Hour && !w.tweenActive {
		return
	}
	fromPct := w.hourPct(w.Hour)
	if w.tweenActive || w.draggingSlider {
		fromPct = w.sliderPct
	}
	w.recordSkyPhase()
	w.selectHour(target)
	w.onSceneChange()
	w.startTween(fromPct, w.hourPct(target))
}

func (w *weather) tick(ctx context.Context) error {
	closed := !w.closingAt.IsZero() && time.Since(w.closingAt) > 200*time.Millisecond
	if closed {
		w.closingAt = time.Time{}
	}
	if w.measureStages() || closed {
		w.page.SetData(w)
		w.page.WantFrameIn(6 * time.Millisecond)
		return w.page.Redraw(ctx)
	}
	if !w.closingAt.IsZero() {
		w.page.WantFrameIn(16 * time.Millisecond)
	}
	if w.tweenActive && !w.draggingSlider {
		elapsed := time.Since(w.tweenStart)
		t := float64(elapsed) / float64(w.tweenDur)
		if t >= 1.0 {
			w.tweenActive = false
			w.sliderPct = w.tweenTo
		} else {
			// Quintic ease-in-out (smootherstep): zero velocity & acceleration at both ends.
			ease := t * t * t * (t*(t*6.0-15.0) + 10.0)
			w.sliderPct = w.tweenFrom + (w.tweenTo-w.tweenFrom)*ease
		}
		w.page.SetData(w)
		if w.tweenActive {
			w.page.WantFrameIn(16 * time.Millisecond)
		} else if w.Playing && !w.Reduced {
			w.page.WantFrameIn(6 * time.Millisecond)
		}
		return w.page.Redraw(ctx)
	}
	if w.Playing && !w.Reduced {
		w.page.WantFrameIn(6 * time.Millisecond)
	}
	return nil
}

func (w *weather) sliderFrac(x, trackX, trackW float64) float64 {
	if trackW <= 0 {
		return (float64(normalizeHour(w.Hour)) + 0.5) / 24.0
	}
	frac := (x - trackX) / trackW
	if frac < 0 {
		return 0
	}
	if frac > 1 {
		return 1
	}
	return frac
}

func (w *weather) hourFromFrac(frac float64) int {
	if frac >= 1 {
		return 23
	}
	if frac <= 0 {
		return 0
	}
	return normalizeHour(int(frac * 24))
}

func (w *weather) recordSkyPhase() {
	f := w.forecast()
	w.PrevHour = normalizeHour(w.Hour)
	w.PrevTimeMin = float64(w.PrevHour * 60)
	w.HasPrevTime = true
	w.PrevSkyPhase = dayPhase(w.PrevHour, f.City.Sunrise, f.City.Sunset)
	w.PrevCondition = strings.ToLower(w.hourPoint().Condition)
}

func (w *weather) seekSlider(ctx context.Context, x float64) error {
	frac := w.sliderFrac(x, w.dragTrackX, w.dragTrackW)
	w.sliderPct = frac * 100.0
	h := w.hourFromFrac(frac)
	if h != w.Hour {
		w.recordSkyPhase()
		w.selectHour(h)
		w.onSceneChange()
	}
	w.page.SetData(w)
	if w.Playing && !w.Reduced {
		w.page.WantFrameIn(6 * time.Millisecond)
	}
	return w.page.Redraw(ctx)
}

func (w *weather) press(ctx context.Context, b ownframe.Box, x, y float64) (bool, error) {
	track, ok := w.page.BoxByID("hour-slider")
	if !ok || track.W <= 0 {
		return false, nil
	}
	onSlider := b.ID == "hour-slider" || b.ID == "hour-thumb" ||
		(b.ID == "" && x >= track.X && x <= track.X+track.W && y >= track.Y && y <= track.Y+track.H)
	if w.draggingSlider || onSlider {
		w.dragX = x
		w.dragTrackX = track.X
		w.dragTrackW = track.W
		if onSlider {
			return false, w.seekSlider(ctx, x)
		}
	}
	return false, nil
}

func (w *weather) dragStart(_ context.Context, b ownframe.Box) (bool, error) {
	if b.ID == "hour-slider" || b.ID == "hour-thumb" {
		track, ok := w.page.BoxByID("hour-slider")
		if ok && track.W > 0 {
			w.tweenActive = false
			w.draggingSlider = true
			w.dragMoved = false
			w.dragTrackX = track.X
			w.dragTrackW = track.W
			w.dragX = b.X + b.W/2
			w.sliderPct = w.sliderFrac(w.dragX, track.X, track.W) * 100.0
			return true, nil
		}
	}
	return false, nil
}

func (w *weather) dragMove(ctx context.Context, dx, _ float64) error {
	if !w.draggingSlider {
		return nil
	}
	w.dragX += dx
	if dx != 0 {
		w.dragMoved = true
	}
	return w.seekSlider(ctx, w.dragX)
}

func (w *weather) dragEnd(ctx context.Context) error {
	if !w.draggingSlider {
		return nil
	}
	releasePct := w.sliderPct
	w.draggingSlider = false
	w.startTween(releasePct, w.hourPct(w.Hour))
	w.page.SetData(w)
	if w.tweenActive || (w.Playing && !w.Reduced) {
		w.page.WantFrameIn(6 * time.Millisecond)
	}
	return w.page.Redraw(ctx)
}

func (w *weather) hover(_ context.Context, _, next ownframe.Box) (bool, error) {
	if w.View != "aqi" {
		return false, nil
	}
	hovered, _ := strings.CutPrefix(next.ID, "aqi-city-")
	if hovered == next.ID {
		hovered = ""
	}
	if hovered == w.HoveredAQI {
		return false, nil
	}
	w.HoveredAQI = hovered
	w.page.SetData(w)
	return false, nil
}

func (w *weather) wheel(ctx context.Context, _, _, _, dy float64) (bool, error) {
	if w.ctrlDown && dy != 0 {
		if dy > 0 {
			w.stepAppZoom(10)
		} else {
			w.stepAppZoom(-10)
		}
		w.page.SetData(w)
		return true, w.page.Redraw(ctx)
	}
	return false, nil
}

func (w *weather) keyUp(_ context.Context, key string) error {
	switch strings.ToLower(key) {
	case "control", "controlleft", "controlright", "meta", "metaleft", "metaright":
		w.ctrlDown = false
	}
	return nil
}

func (w *weather) key(_ context.Context, key string) error {
	lk := strings.ToLower(key)
	switch lk {
	case "control", "controlleft", "controlright", "meta", "metaleft", "metaright":
		w.ctrlDown = true
		return nil
	}
	if w.ctrlDown {
		switch lk {
		case "equal", "plus", "+", "=", "kpadd":
			w.stepAppZoom(10)
			w.page.SetData(w)
			return nil
		case "minus", "-", "kpsubtract":
			w.stepAppZoom(-10)
			w.page.SetData(w)
			return nil
		case "0", "kp0":
			w.AppZoom = 100
			w.page.SetData(w)
			return nil
		}
	}
	switch lk {
	case "ctrl+=", "ctrl++", "ctrl+equal", "ctrl+plus", "ctrl+kpadd", "ctrl+shift+=", "ctrl+shift+equal", "ctrl+shift+plus":
		w.stepAppZoom(10)
		w.page.SetData(w)
		return nil
	case "ctrl+-", "ctrl+minus", "ctrl+kpsubtract", "ctrl+shift+minus":
		w.stepAppZoom(-10)
		w.page.SetData(w)
		return nil
	case "ctrl+0", "ctrl+kp0":
		w.AppZoom = 100
		w.page.SetData(w)
		return nil
	}
	if w.View == "aqi" {
		switch lk {
		case "+", "=":
			if w.MapZoom < 1.0 {
				w.MapZoom = 1.0
			}
			if w.MapZoom < 3.0 {
				w.MapZoom += 0.5
			}
			w.page.SetData(w)
			return nil
		case "-":
			if w.MapZoom > 1.0 {
				w.MapZoom -= 0.5
			}
			if w.MapZoom < 1.0 {
				w.MapZoom = 1.0
			}
			w.page.SetData(w)
			return nil
		case "0":
			w.MapZoom = 1.0
			w.page.SetData(w)
			return nil
		}
	}
	prevHour := normalizeHour(w.Hour)
	fromPct := w.hourPct(prevHour)
	if w.tweenActive || w.draggingSlider {
		fromPct = w.sliderPct
	}
	prevPhase := dayPhase(prevHour, w.forecast().City.Sunrise, w.forecast().City.Sunset)
	prevCond := strings.ToLower(w.hourPoint().Condition)
	if w.handleKey(key) {
		w.PrevHour = prevHour
		w.PrevTimeMin = float64(prevHour * 60)
		w.HasPrevTime = true
		w.PrevSkyPhase = prevPhase
		w.PrevCondition = prevCond
		w.SelectedAQI = w.forecast().City.ID
		if normalizeHour(w.Hour) != prevHour {
			w.startTween(fromPct, w.hourPct(w.Hour))
		}
		w.page.SetData(w)
		if w.tweenActive || (w.Playing && !w.Reduced) {
			w.page.WantFrameIn(6 * time.Millisecond)
		}
	}
	return nil
}

func main() {
	web := flag.Bool("web", false, "serve in a browser")
	addr := flag.String("addr", "127.0.0.1:8197", "web address")
	// DevTools defaults on: the engine only makes F12 available to pages
	// that opted in via Config.DevTools, and F12 then toggles the dock.
	devtools := flag.Bool("dev", true, "developer tools dock at startup (F12 toggles); -dev=false disables F12 too")
	perf := flag.Bool("perf", false, "record pipeline and frame timings")
	flag.Parse()
	app, err := newWeatherOpts(*devtools, *perf)
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	if *web {
		if err := ownframe.ServeWithOptions(ctx, app.page, *addr, ownframe.ServeOptions{InsecureAllowPprof: *perf}); err != nil {
			log.Fatal(err)
		}
		return
	}
	// MaxFPS 240: don't let the auto-detected 60Hz present cap limit the
	// animation tick (frame work is ~6ms worst case, well under a 6.25ms
	// 160 FPS budget for composited animation frames).
	if err := ownframe.RunWithOptions(ctx, app.page, ownframe.WindowOptions{NoAudio: true, MaxFPS: 240}); err != nil {
		log.Fatal(err)
	}
}
