//go:build !js

package main

import (
	"fmt"
	"html"
	"math"
	"strings"
)

// AQICity holds static air-quality readings for one global monitoring city.
type AQICity struct {
	ID, Name, Country, Region string
	Lat, Lon                  float64
	AQI                       int
	PM25, PM10                float64
	O3, NO2                   float64
	Dominant                  string
	ForecastIdx               int
}

// globalAQICities returns 28 deterministic global monitoring cities across all
// inhabited continents. When w is non-nil, Pune, London, and Reykjavik sync
// their AQI with the active forecast hour (when non-missing).
func globalAQICities(w *weather) []AQICity {
	cities := []AQICity{
		// Forecast cities
		{
			ID: "pune", Name: "Pune", Country: "India", Region: "South Asia",
			Lat: 18.52, Lon: 73.86, AQI: 92,
			PM25: 31.4, PM10: 68.2, O3: 38.0, NO2: 24.5,
			Dominant: "PM2.5", ForecastIdx: 0,
		},
		{
			ID: "london", Name: "London", Country: "United Kingdom", Region: "Europe",
			Lat: 51.51, Lon: -0.13, AQI: 45,
			PM25: 10.8, PM10: 19.6, O3: 29.4, NO2: 21.8,
			Dominant: "NO2", ForecastIdx: 1,
		},
		{
			ID: "reykjavik", Name: "Reykjavik", Country: "Iceland", Region: "Europe",
			Lat: 64.15, Lon: -21.94, AQI: 26,
			PM25: 5.2, PM10: 11.4, O3: 24.1, NO2: 6.3,
			Dominant: "O3", ForecastIdx: 2,
		},
		// North America
		{
			ID: "seattle", Name: "Seattle", Country: "United States", Region: "North America",
			Lat: 47.61, Lon: -122.33, AQI: 31,
			PM25: 7.4, PM10: 13.8, O3: 26.5, NO2: 12.1,
			Dominant: "O3", ForecastIdx: -1,
		},
		{
			ID: "los-angeles", Name: "Los Angeles", Country: "United States", Region: "North America",
			Lat: 34.05, Lon: -118.24, AQI: 112,
			PM25: 34.8, PM10: 56.4, O3: 74.5, NO2: 31.2,
			Dominant: "O3", ForecastIdx: -1,
		},
		{
			ID: "denver", Name: "Denver", Country: "United States", Region: "North America",
			Lat: 39.74, Lon: -104.99, AQI: 48,
			PM25: 12.1, PM10: 23.4, O3: 36.2, NO2: 16.4,
			Dominant: "O3", ForecastIdx: -1,
		},
		{
			ID: "new-york", Name: "New York", Country: "United States", Region: "North America",
			Lat: 40.71, Lon: -74.01, AQI: 58,
			PM25: 15.6, PM10: 27.9, O3: 41.2, NO2: 19.7,
			Dominant: "PM2.5", ForecastIdx: -1,
		},
		{
			ID: "mexico-city", Name: "Mexico City", Country: "Mexico", Region: "North America",
			Lat: 19.43, Lon: -99.13, AQI: 96,
			PM25: 32.8, PM10: 59.0, O3: 66.5, NO2: 34.1,
			Dominant: "O3", ForecastIdx: -1,
		},
		// South America
		{
			ID: "bogota", Name: "Bogotá", Country: "Colombia", Region: "South America",
			Lat: 4.71, Lon: -74.07, AQI: 62,
			PM25: 17.5, PM10: 34.2, O3: 29.0, NO2: 22.4,
			Dominant: "PM2.5", ForecastIdx: -1,
		},
		{
			ID: "lima", Name: "Lima", Country: "Peru", Region: "South America",
			Lat: -12.05, Lon: -77.04, AQI: 84,
			PM25: 27.2, PM10: 52.6, O3: 33.4, NO2: 24.8,
			Dominant: "PM10", ForecastIdx: -1,
		},
		{
			ID: "sao-paulo", Name: "São Paulo", Country: "Brazil", Region: "South America",
			Lat: -23.55, Lon: -46.63, AQI: 74,
			PM25: 23.1, PM10: 44.8, O3: 45.6, NO2: 26.9,
			Dominant: "PM2.5", ForecastIdx: -1,
		},
		{
			ID: "buenos-aires", Name: "Buenos Aires", Country: "Argentina", Region: "South America",
			Lat: -34.60, Lon: -58.38, AQI: 42,
			PM25: 10.1, PM10: 21.4, O3: 30.2, NO2: 15.8,
			Dominant: "PM2.5", ForecastIdx: -1,
		},
		// Europe
		{
			ID: "madrid", Name: "Madrid", Country: "Spain", Region: "Europe",
			Lat: 40.42, Lon: -3.70, AQI: 49,
			PM25: 11.9, PM10: 23.5, O3: 38.4, NO2: 22.6,
			Dominant: "NO2", ForecastIdx: -1,
		},
		{
			ID: "vienna", Name: "Vienna", Country: "Austria", Region: "Europe",
			Lat: 48.21, Lon: 16.37, AQI: 38,
			PM25: 9.2, PM10: 17.8, O3: 31.6, NO2: 16.4,
			Dominant: "PM2.5", ForecastIdx: -1,
		},
		{
			ID: "stockholm", Name: "Stockholm", Country: "Sweden", Region: "Europe",
			Lat: 59.33, Lon: 18.07, AQI: 22,
			PM25: 4.9, PM10: 10.2, O3: 27.8, NO2: 8.5,
			Dominant: "O3", ForecastIdx: -1,
		},
		{
			ID: "athens", Name: "Athens", Country: "Greece", Region: "Europe",
			Lat: 37.98, Lon: 23.73, AQI: 71,
			PM25: 21.8, PM10: 46.2, O3: 52.0, NO2: 24.1,
			Dominant: "O3", ForecastIdx: -1,
		},
		{
			ID: "moscow", Name: "Moscow", Country: "Russia", Region: "Europe",
			Lat: 55.75, Lon: 37.62, AQI: 64,
			PM25: 18.2, PM10: 31.5, O3: 36.8, NO2: 28.4,
			Dominant: "NO2", ForecastIdx: -1,
		},
		// Africa & Middle East
		{
			ID: "lagos", Name: "Lagos", Country: "Nigeria", Region: "Africa",
			Lat: 6.52, Lon: 3.38, AQI: 134,
			PM25: 48.6, PM10: 96.4, O3: 41.0, NO2: 29.8,
			Dominant: "PM2.5", ForecastIdx: -1,
		},
		{
			ID: "cairo", Name: "Cairo", Country: "Egypt", Region: "Africa",
			Lat: 30.04, Lon: 31.24, AQI: 162,
			PM25: 62.5, PM10: 148.0, O3: 52.3, NO2: 39.6,
			Dominant: "PM10", ForecastIdx: -1,
		},
		{
			ID: "nairobi", Name: "Nairobi", Country: "Kenya", Region: "Africa",
			Lat: -1.29, Lon: 36.82, AQI: 68,
			PM25: 20.4, PM10: 41.0, O3: 33.7, NO2: 16.5,
			Dominant: "PM2.5", ForecastIdx: -1,
		},
		{
			ID: "johannesburg", Name: "Johannesburg", Country: "South Africa", Region: "Africa",
			Lat: -26.20, Lon: 28.05, AQI: 79,
			PM25: 25.4, PM10: 49.8, O3: 42.1, NO2: 27.3,
			Dominant: "PM2.5", ForecastIdx: -1,
		},
		{
			ID: "dubai", Name: "Dubai", Country: "UAE", Region: "Middle East",
			Lat: 25.20, Lon: 55.27, AQI: 126,
			PM25: 45.2, PM10: 118.4, O3: 49.0, NO2: 31.6,
			Dominant: "PM10", ForecastIdx: -1,
		},
		// Asia
		{
			ID: "delhi", Name: "Delhi", Country: "India", Region: "South Asia",
			Lat: 28.61, Lon: 77.21, AQI: 238,
			PM25: 168.4, PM10: 254.0, O3: 58.1, NO2: 49.2,
			Dominant: "PM2.5", ForecastIdx: -1,
		},
		{
			ID: "bangkok", Name: "Bangkok", Country: "Thailand", Region: "Southeast Asia",
			Lat: 13.76, Lon: 100.50, AQI: 118,
			PM25: 42.6, PM10: 76.2, O3: 44.8, NO2: 28.9,
			Dominant: "PM2.5", ForecastIdx: -1,
		},
		{
			ID: "singapore", Name: "Singapore", Country: "Singapore", Region: "Southeast Asia",
			Lat: 1.35, Lon: 103.82, AQI: 54,
			PM25: 14.1, PM10: 26.8, O3: 31.2, NO2: 17.6,
			Dominant: "PM2.5", ForecastIdx: -1,
		},
		{
			ID: "beijing", Name: "Beijing", Country: "China", Region: "East Asia",
			Lat: 39.90, Lon: 116.41, AQI: 158,
			PM25: 69.0, PM10: 116.5, O3: 49.4, NO2: 42.8,
			Dominant: "PM2.5", ForecastIdx: -1,
		},
		{
			ID: "tokyo", Name: "Tokyo", Country: "Japan", Region: "East Asia",
			Lat: 35.68, Lon: 139.69, AQI: 42,
			PM25: 9.8, PM10: 18.4, O3: 34.5, NO2: 18.2,
			Dominant: "O3", ForecastIdx: -1,
		},
		// Oceania
		{
			ID: "sydney", Name: "Sydney", Country: "Australia", Region: "Oceania",
			Lat: -33.87, Lon: 151.21, AQI: 29,
			PM25: 6.4, PM10: 14.0, O3: 26.2, NO2: 9.8,
			Dominant: "O3", ForecastIdx: -1,
		},
	}

	if w != nil && len(w.Data) > 0 {
		for i := range cities {
			idx := cities[i].ForecastIdx
			if idx >= 0 && idx < len(w.Data) {
				hp := w.Data[idx].at(w.Hour)
				if !hp.Missing && hp.AQI > 0 {
					cities[i].AQI = hp.AQI
				}
			}
		}
	}
	return cities
}

func aqiCityHistory(c AQICity, w *weather) []int {
	if w != nil && c.ForecastIdx >= 0 && c.ForecastIdx < len(w.Data) {
		hrs := w.Data[c.ForecastIdx].Hours
		if len(hrs) == 24 {
			out := make([]int, 24)
			for i, hp := range hrs {
				if hp.Missing || hp.AQI <= 0 {
					out[i] = c.AQI
				} else {
					out[i] = hp.AQI
				}
			}
			return out
		}
	}
	out := make([]int, 24)
	seed := 0
	for i := 0; i < len(c.ID); i++ {
		seed += int(c.ID[i]) * (i + 3)
	}
	phase := float64(seed%7) * 0.45
	for h := 0; h < 24; h++ {
		wave := 0.14*math.Sin(float64(h-7)*math.Pi/12.0+phase) + 0.08*math.Cos(float64(h-18)*math.Pi/6.0)
		v := int(math.Round(float64(c.AQI) * (1.0 + wave)))
		if v < 10 {
			v = 10
		}
		if v > 380 {
			v = 380
		}
		out[h] = v
	}
	return out
}

func aqiColor(aqi int) string {
	switch {
	case aqi <= 50:
		return "#22c55e"
	case aqi <= 100:
		return "#eab308"
	case aqi <= 150:
		return "#f97316"
	case aqi <= 200:
		return "#ef4444"
	case aqi <= 300:
		return "#a855f7"
	default:
		return "#be123c"
	}
}

func aqiTextColor(aqi int) string {
	if aqi <= 150 {
		return "#0f172a"
	}
	return "#ffffff"
}

func aqiAdvisory(aqi int) string {
	switch {
	case aqi <= 50:
		return "Air quality is satisfactory with little or no risk."
	case aqi <= 100:
		return "Acceptable air quality; unusually sensitive people should limit prolonged exertion."
	case aqi <= 150:
		return "Sensitive groups may experience health effects; general public less likely to be affected."
	case aqi <= 200:
		return "Everyone may begin to experience health effects; reduce prolonged outdoor exertion."
	case aqi <= 300:
		return "Health alert: risk of health effects is increased for everyone."
	default:
		return "Health warning of emergency conditions; avoid all outdoor physical activity."
	}
}

func aqiProject(lat, lon float64) (xPct, yPct float64) {
	if lat > 90 {
		lat = 90
	} else if lat < -90 {
		lat = -90
	}
	if lon > 180 {
		lon = 180
	} else if lon < -180 {
		lon = -180
	}
	xPct = (lon + 180.0) / 360.0 * 100.0
	yPct = (90.0 - lat) / 180.0 * 100.0
	return xPct, yPct
}

func mapViewBox(zoom float64, centerLat, centerLon float64) (vx, vy, vw, vh float64) {
	if zoom < 1.0 {
		zoom = 1.0
	}
	if zoom > 3.0 {
		zoom = 3.0
	}
	vw = 1000.0 / zoom
	vh = 500.0 / zoom
	if zoom <= 1.001 {
		return 0, 0, 1000, 500
	}
	cxPct, cyPct := aqiProject(centerLat, centerLon)
	cx := cxPct * 10.0
	cy := cyPct * 5.0
	vx = cx - vw/2.0
	vy = cy - vh/2.0
	if vx < 0 {
		vx = 0
	}
	if vy < 0 {
		vy = 0
	}
	if vx+vw > 1000 {
		vx = 1000 - vw
	}
	if vy+vh > 500 {
		vy = 500 - vh
	}
	return vx, vy, vw, vh
}

// aqiMapCSS returns the Google-Maps dark-mode stylesheet for the global 2D AQI
// map, zoom controls, hover HUD, 24h AQI heat map, and fixed-width inspector.
func aqiMapCSS() string {
	return `
.aqi-view{position:relative;z-index:5;flex:1;min-height:0;display:flex;background:#0b1322;border:1px solid rgba(255,255,255,0.14);border-radius:12px;color:#f8fafc;overflow:hidden}
.aqi-map-pane{flex:1 1 auto;min-width:0;min-height:0;padding:12px 14px;display:flex;flex-direction:column;gap:8px}
.aqi-map-head{display:flex;align-items:center;justify-content:space-between;gap:10px;flex:none}
.aqi-map-head h2{margin:0;font-size:15px;line-height:1.2;color:#f8fafc}
.aqi-map-sub{font-size:11px;color:#94a3b8}
.aqi-map-stage{position:relative;flex:1;min-height:240px;border-radius:10px;overflow:hidden;background:linear-gradient(180deg,#071324 0%,#0c1e36 50%,#071324 100%);border:1px solid rgba(148,163,184,0.22)}
.world-svg{position:absolute;top:0;left:0;width:100%;height:100%;display:block;z-index:5}
.map-layers{position:absolute;left:12px;top:12px;z-index:14;width:184px;display:flex;align-items:center;justify-content:space-between;gap:4px;padding:3px 5px;border-radius:10px;background:rgba(16,26,44,0.94);border:1px solid rgba(148,163,184,0.38);white-space:nowrap}
button.map-lbtn{height:24px;padding:0 10px;border:none;border-radius:7px;background:transparent;color:#cbd5e1;font:bold 11px/1 sans-serif;cursor:pointer;white-space:nowrap}
button.map-lbtn:hover{background:rgba(255,255,255,0.12);color:#ffffff}
button.map-lbtn.on{background:#0284c7;color:#ffffff}
button.map-pin{position:absolute;transform:translate(-50%,-50%);width:28px;height:28px;padding:0;border-radius:50%;border:2px solid rgba(10,18,32,0.88);font:bold 11px/1 sans-serif;display:inline-flex;align-items:center;justify-content:center;cursor:pointer;z-index:6}
button.map-pin:hover{border:2px solid #ffffff;z-index:12}
button.map-pin.on{border:2.5px solid #ffffff;z-index:10}
.map-pin .pin-num{display:block;line-height:1}
.map-hud{position:absolute;left:10px;bottom:10px;z-index:14;max-width:58%;display:inline-flex;align-items:center;gap:8px;padding:6px 14px 6px 10px;border-radius:10px;background:rgba(16,26,44,0.95);border:1px solid rgba(148,163,184,0.40);color:#f8fafc;font-size:11px;white-space:nowrap;overflow:hidden;text-overflow:ellipsis;pointer-events:none}
.map-hud-dot{width:9px;height:9px;border-radius:50%;flex:none}
.map-hud-city{font-weight:bold;color:#ffffff;white-space:nowrap}
.map-hud-meta{color:#cbd5e1;font-size:11px;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.map-zoom-bar{position:absolute;right:10px;bottom:10px;z-index:14;width:158px;display:flex;align-items:center;justify-content:space-between;gap:4px;padding:3px 5px;border-radius:10px;background:rgba(20,32,52,0.96);border:1px solid rgba(148,163,184,0.45);white-space:nowrap}
button.map-zbtn{height:24px;min-width:24px;flex:none;padding:0 6px;border:none;border-radius:6px;background:rgba(255,255,255,0.08);color:#ffffff;font:bold 12px/1 sans-serif;cursor:pointer;white-space:nowrap}
button.map-zbtn:hover{background:rgba(56,189,248,0.32);color:#ffffff}
button.map-zbtn.reset{font-size:11px;color:#7dd3fc;flex:1;min-width:0}
.aqi-heat-wrap{flex:none;display:flex;flex-direction:column;gap:4px;padding-top:6px;border-top:1px solid rgba(255,255,255,0.10)}
.aqi-heat-head{display:flex;align-items:center;justify-content:space-between;font-size:11px;color:#cbd5e1}
.aqi-heat-grid{display:grid;grid-template-columns:repeat(24,minmax(0,1fr));gap:2px}
.aqi-hcell{height:20px;border-radius:3px;display:flex;align-items:center;justify-content:center;font:bold 9px/1 sans-serif}
.aqi-legend{display:flex;flex-wrap:wrap;gap:6px 12px;align-items:center;flex:none;font-size:10px;color:#94a3b8}
.aqi-leg-item{display:inline-flex;align-items:center;gap:5px;white-space:nowrap}
.aqi-leg-swatch{width:8px;height:8px;border-radius:50%;display:inline-block;flex:none}
.aqi-inspector{width:316px;flex:none;min-height:0;padding:16px 18px;border-left:1px solid rgba(255,255,255,0.10);display:flex;flex-direction:column;gap:14px;overflow:hidden}
.aqi-insp-head{display:flex;flex-direction:column;gap:3px}
.aqi-insp-head h2{margin:0;font-size:21px;line-height:1.15;color:#ffffff}
.aqi-insp-meta{margin:0;font-size:12px;color:#cbd5e1}
.aqi-insp-coords{margin:0;font-size:11px;color:#64748b}
.aqi-hero-row{display:flex;align-items:center;gap:12px;padding:10px 0;border-top:1px solid rgba(255,255,255,0.10);border-bottom:1px solid rgba(255,255,255,0.10)}
.aqi-score{width:54px;height:54px;border-radius:50%;display:flex;align-items:center;justify-content:center;font:bold 22px/1 sans-serif;flex:none}
.aqi-cat-wrap{display:flex;flex-direction:column;gap:3px;min-width:0}
.aqi-cat-label{font-size:10px;text-transform:uppercase;letter-spacing:0.06em;color:#94a3b8}
.aqi-cat-name{font-size:15px;font-weight:bold;line-height:1.2}
.aqi-advisory{margin:0;font-size:12px;line-height:1.45;color:#cbd5e1}
.aqi-pollutants{display:grid;grid-template-columns:1fr 1fr;gap:10px 16px;padding:10px 0;border-top:1px solid rgba(255,255,255,0.10);border-bottom:1px solid rgba(255,255,255,0.10)}
.aqi-ptile{display:flex;flex-direction:column;gap:2px}
.aqi-ptile span{font-size:11px;color:#94a3b8}
.aqi-ptile strong{font-size:15px;line-height:1.25;color:#f8fafc}
.aqi-dominant{display:flex;align-items:center;justify-content:space-between;font-size:12px}
.aqi-dominant span{color:#94a3b8}
.aqi-dominant strong{color:#f8fafc}
button.aqi-jump{margin-top:auto;width:100%;height:34px;border-radius:8px;border:none;background:#0284c7;color:#ffffff;font:bold 12px/1 sans-serif;cursor:pointer}
button.aqi-jump:hover{background:#0ea5e9;color:#ffffff}
@media (max-width: 820px){
  .aqi-view{flex-direction:column}
  .aqi-inspector{width:auto;border-left:none;border-top:1px solid rgba(255,255,255,0.10)}
}
`
}

// Detailed Google-Maps dark-mode cartographic vector landmasses (1000x500 equirectangular).
const worldLandPaths = `` +
	// North America (Alaska, Canada, Hudson Bay, US, Baja, Florida, Central America)
	`<path d="M 38,68 L 62,56 L 94,54 L 122,64 L 146,56 L 182,58 L 214,66 L 238,56 L 266,62 L 284,78 L 268,94 L 280,104 L 312,96 L 336,104 L 328,118 L 306,124 L 296,138 L 284,154 L 278,176 L 270,180 L 264,168 L 246,166 L 232,174 L 234,192 L 248,204 L 264,218 L 280,228 L 272,235 L 254,224 L 236,214 L 214,200 L 196,184 L 184,166 L 176,174 L 166,158 L 160,136 L 152,118 L 136,102 L 114,90 L 84,84 L 62,92 L 42,84 Z"/>` +
	// Greenland
	`<path d="M 336,30 L 372,20 L 420,22 L 444,38 L 432,58 L 404,76 L 374,90 L 354,82 L 342,64 L 328,44 Z"/>` +
	// Baffin / Arctic islands
	`<path d="M 278,38 L 308,36 L 322,52 L 304,64 L 280,54 Z"/>` +
	// Iceland
	`<path d="M 434,68 L 456,66 L 462,74 L 444,78 L 432,74 Z"/>` +
	// Cuba & Caribbean
	`<path d="M 262,188 L 284,190 L 292,196 L 274,196 Z"/>` +
	// South America
	`<path d="M 282,226 L 304,220 L 332,228 L 358,244 L 386,256 L 404,268 L 398,292 L 386,316 L 368,334 L 348,354 L 332,378 L 316,404 L 304,406 L 296,384 L 292,350 L 288,314 L 276,282 L 272,256 L 276,238 Z"/>` +
	// Great Britain & Ireland
	`<path d="M 484,114 L 494,104 L 492,90 L 502,88 L 506,104 L 502,116 L 488,118 Z"/>` +
	`<path d="M 474,104 L 482,100 L 484,112 L 474,114 Z"/>` +
	// Mainland Europe (Iberia, France, Italy, Balkans, Greece, Scandinavia, Baltics)
	`<path d="M 474,146 L 474,132 L 486,126 L 498,128 L 504,118 L 518,112 L 526,104 L 522,86 L 542,64 L 566,54 L 584,58 L 574,78 L 560,92 L 568,100 L 586,84 L 604,68 L 636,60 L 668,62 L 668,116 L 642,124 L 614,132 L 586,136 L 574,146 L 562,148 L 558,136 L 544,130 L 538,144 L 528,144 L 522,130 L 506,132 L 496,144 L 482,150 Z"/>` +
	// Africa
	`<path d="M 474,162 L 498,152 L 528,150 L 552,160 L 576,162 L 594,166 L 604,188 L 618,210 L 642,216 L 634,238 L 618,256 L 612,282 L 602,312 L 584,338 L 562,348 L 548,334 L 538,302 L 532,268 L 524,242 L 502,238 L 478,234 L 456,214 L 452,190 L 460,174 Z"/>` +
	// Madagascar
	`<path d="M 634,284 L 642,294 L 634,320 L 624,316 L 626,294 Z"/>` +
	// Asia (Middle East, Arabia, India, Siberia, China, Korea, SE Asia, Kamchatka)
	`<path d="M 578,142 L 612,136 L 638,126 L 668,116 L 668,62 L 716,50 L 768,44 L 824,44 L 878,48 L 932,54 L 984,66 L 972,82 L 948,96 L 936,114 L 924,96 L 906,86 L 888,104 L 874,124 L 864,140 L 856,154 L 842,146 L 836,166 L 822,188 L 806,204 L 792,224 L 786,246 L 776,240 L 774,218 L 764,202 L 750,192 L 732,204 L 714,230 L 702,212 L 692,188 L 672,178 L 656,186 L 644,174 L 654,192 L 626,214 L 608,200 L 598,176 L 584,158 Z"/>` +
	// Sri Lanka
	`<path d="M 722,226 L 728,232 L 724,238 L 718,234 Z"/>` +
	// Japan
	`<path d="M 886,124 L 898,128 L 894,144 L 882,158 L 866,164 L 864,156 L 878,144 Z"/>` +
	// Taiwan & Philippines
	`<path d="M 836,182 L 842,186 L 838,194 L 834,190 Z"/>` +
	`<path d="M 836,204 L 846,208 L 850,226 L 840,228 L 834,214 Z"/>` +
	// Sumatra, Java, Borneo, New Guinea
	`<path d="M 766,238 L 786,258 L 796,268 L 788,272 L 768,252 Z"/>` +
	`<path d="M 796,270 L 824,272 L 826,278 L 798,276 Z"/>` +
	`<path d="M 804,242 L 826,236 L 828,258 L 808,260 Z"/>` +
	`<path d="M 868,258 L 904,264 L 916,278 L 896,280 L 870,268 Z"/>` +
	// Australia & Tasmania
	`<path d="M 818,312 L 846,294 L 876,284 L 896,286 L 914,306 L 926,332 L 914,354 L 890,358 L 866,342 L 842,344 L 820,342 Z"/>` +
	`<path d="M 898,366 L 908,366 L 906,374 L 898,374 Z"/>` +
	// New Zealand
	`<path d="M 976,346 L 990,354 L 972,380 L 962,374 L 972,358 Z"/>` +
	// Antarctica subtle southern ice shelf
	`<path d="M 60,486 L 220,478 L 380,484 L 540,476 L 720,482 L 880,478 L 960,488 L 960,500 L 60,500 Z"/>`

const worldInteriorBorders = `` +
	// US-Canada, US-Mexico
	`<path d="M 156,118 L 236,118 L 274,126 L 298,122"/>` +
	`<path d="M 176,160 L 216,166 L 236,174"/>` +
	// Brazil / South America dividers
	`<path d="M 304,244 L 348,256 L 352,318 L 328,334"/>` +
	`<path d="M 294,296 L 336,304"/>` +
	// Europe / Russia / Asia dividers
	`<path d="M 556,96 L 566,132"/>` +
	`<path d="M 606,84 L 614,128"/>` +
	`<path d="M 668,72 L 668,142 L 732,146 L 788,132 L 856,124"/>` +
	`<path d="M 684,166 L 716,164 L 744,186"/>` +
	// Africa regional dividers
	`<path d="M 466,196 L 598,196"/>` +
	`<path d="M 538,196 L 546,276 L 588,286"/>`

func buildWorldSVG(cities []AQICity, vx, vy, vw, vh float64) string {
	_ = cities
	var b strings.Builder
	fmt.Fprintf(&b, `<svg class="world-svg" viewBox="%g %g %g %g" preserveAspectRatio="none" aria-hidden="true">`, vx, vy, vw, vh)
	b.WriteString(`<rect x="0" y="0" width="1000" height="500" fill="#091628"/>`)
	// Subtle cartographic graticule.
	b.WriteString(`<g stroke="#12243d" stroke-width="0.65">`)
	for lon := -150; lon <= 150; lon += 30 {
		x := float64(lon+180) / 360.0 * 1000.0
		fmt.Fprintf(&b, `<line x1="%.1f" y1="0" x2="%.1f" y2="500"/>`, x, x)
	}
	for lat := -60; lat <= 60; lat += 30 {
		y := float64(90-lat) / 180.0 * 500.0
		if lat == 0 {
			fmt.Fprintf(&b, `<line x1="0" y1="%.1f" x2="1000" y2="%.1f" stroke="#1b3456" stroke-width="0.9"/>`, y, y)
		} else {
			fmt.Fprintf(&b, `<line x1="0" y1="%.1f" x2="1000" y2="%.1f"/>`, y, y)
		}
	}
	b.WriteString(`</g>`)
	// Coastal bathymetry shelf glow (Google Maps / Mapbox dark-mode style).
	b.WriteString(`<g fill="none" stroke="#122b49" stroke-width="7" stroke-linejoin="round">`)
	b.WriteString(worldLandPaths)
	b.WriteString(`</g>`)
	// Detailed dark-mode landmasses with crisp coastal outline.
	b.WriteString(`<g fill="#1d2d40" stroke="#3c5674" stroke-width="1.1" stroke-linejoin="round">`)
	b.WriteString(worldLandPaths)
	b.WriteString(`</g>`)
	// Subtle interior country/region borders.
	b.WriteString(`<g fill="none" stroke="#2c415c" stroke-width="0.7" stroke-dasharray="3,2">`)
	b.WriteString(worldInteriorBorders)
	b.WriteString(`</g>`)
	// Subtle cartographic ocean labels.
	b.WriteString(`<g fill="#2b4566" font-size="10" font-family="sans-serif" letter-spacing="2.5" text-anchor="middle">`)
	b.WriteString(`<text x="115" y="218">PACIFIC OCEAN</text>`)
	b.WriteString(`<text x="415" y="196">ATLANTIC OCEAN</text>`)
	b.WriteString(`<text x="720" y="318">INDIAN OCEAN</text>`)
	b.WriteString(`</g>`)
	b.WriteString(`</svg>`)
	return b.String()
}

func selectAQICity(cities []AQICity, w *weather, selectedID string) AQICity {
	want := strings.TrimSpace(selectedID)
	if want != "" {
		for _, c := range cities {
			if strings.EqualFold(c.ID, want) {
				return c
			}
		}
	}
	if w != nil && len(w.Data) > 0 {
		activeID := w.forecast().City.ID
		for _, c := range cities {
			if strings.EqualFold(c.ID, activeID) {
				return c
			}
		}
		for _, c := range cities {
			if c.ForecastIdx == w.CityIdx {
				return c
			}
		}
	}
	for _, c := range cities {
		if c.ID == "pune" {
			return c
		}
	}
	if len(cities) > 0 {
		return cities[0]
	}
	return AQICity{}
}

func formatLatLon(lat, lon float64) string {
	ns := "N"
	if lat < 0 {
		ns = "S"
		lat = -lat
	}
	ew := "E"
	if lon < 0 {
		ew = "W"
		lon = -lon
	}
	return fmt.Sprintf("%.2f°%s, %.2f°%s", lat, ns, lon, ew)
}

// aqiMapHTML renders the Google-Maps-style dark-mode global 2D AQI map with
// ambient AQI radar halos, zoom controls (+/-/Reset), hover HUD, 24h AQI heat
// map, and fixed-width selected-city inspector.
func aqiMapHTML(w *weather, selectedID string) string {
	cities := globalAQICities(w)
	sel := selectAQICity(cities, w, selectedID)

	zoom := 1.0
	hoveredID := ""
	layer := "aqi"
	if w != nil {
		if w.MapZoom >= 1.0 {
			zoom = w.MapZoom
		}
		hoveredID = w.HoveredAQI
		if w.AQILayer != "" {
			layer = w.AQILayer
		}
	}
	vx, vy, vw, vh := mapViewBox(zoom, sel.Lat, sel.Lon)

	var b strings.Builder
	b.WriteString(`<div class="aqi-view">`)

	// Left pane: 2D cartographic world map + 24h AQI heat map + EPA legend.
	b.WriteString(`<section class="aqi-map-pane">`)
	b.WriteString(`<div class="aqi-map-head">`)
	b.WriteString(`<h2>Global Air Quality Map</h2>`)
	fmt.Fprintf(&b, `<span class="aqi-map-sub">%d monitoring stations · hover or click a station</span>`, len(cities))
	b.WriteString(`</div>`)

	b.WriteString(`<div class="aqi-map-stage">`)
	b.WriteString(buildWorldSVG(cities, vx, vy, vw, vh))

	// Top-left layer switcher (AQI / PM2.5 / Ozone).
	b.WriteString(`<div class="map-layers">`)
	for _, lt := range []struct{ id, label string }{
		{"aqi", "AQI"},
		{"pm25", "PM2.5"},
		{"o3", "Ozone"},
	} {
		lCls := "map-lbtn"
		if lt.id == layer {
			lCls = "map-lbtn on"
		}
		fmt.Fprintf(&b, `<button id="aqi-layer-%s" class="%s">%s</button>`, lt.id, lCls, lt.label)
	}
	b.WriteString(`</div>`)

	for _, c := range cities {
		xPct, yPct := aqiProject(c.Lat, c.Lon)
		px := xPct * 10.0
		py := yPct * 5.0
		sx := (px - vx) / vw * 100.0
		sy := (py - vy) / vh * 100.0
		if sx < -2 || sx > 102 || sy < -2 || sy > 102 {
			continue
		}
		cls := "map-pin"
		if c.ID == sel.ID {
			cls = "map-pin on"
		}
		val := c.AQI
		switch layer {
		case "pm25":
			val = int(math.Round(c.PM25))
		case "o3":
			val = int(math.Round(c.O3))
		}
		bg := aqiColor(c.AQI)
		fg := aqiTextColor(c.AQI)
		tip := fmt.Sprintf("%s, %s — AQI %d (%s)", c.Name, c.Country, c.AQI, aqiCategory(c.AQI))
		fmt.Fprintf(&b,
			`<button id="aqi-city-%s" class="%s" title="%s" aria-label="%s" style="left:%.2f%%;top:%.2f%%;background:%s;color:%s">`+
				`<span class="pin-num">%d</span></button>`,
			html.EscapeString(c.ID),
			cls,
			html.EscapeString(tip),
			html.EscapeString(tip),
			sx,
			sy,
			bg,
			fg,
			val,
		)
	}

	// Bottom-left Google Maps-style floating hover/selection HUD.
	hudCity := sel
	if hoveredID != "" {
		for _, c := range cities {
			if strings.EqualFold(c.ID, hoveredID) {
				hudCity = c
				break
			}
		}
	}
	fmt.Fprintf(&b,
		`<div class="map-hud"><span class="map-hud-dot" style="background:%s"></span>`+
			`<span class="map-hud-city">%s, %s</span>`+
			`<span class="map-hud-meta">AQI %d · %s · PM2.5 %.1f µg/m³</span></div>`,
		aqiColor(hudCity.AQI),
		html.EscapeString(hudCity.Name),
		html.EscapeString(hudCity.Country),
		hudCity.AQI,
		html.EscapeString(aqiCategory(hudCity.AQI)),
		hudCity.PM25,
	)

	// Bottom-right Zoom Out / Reset Zoom / Zoom In controls.
	zoomPct := int(math.Round(zoom * 100))
	resetLabel := fmt.Sprintf("Reset %d%%", zoomPct)
	fmt.Fprintf(&b,
		`<div class="map-zoom-bar">`+
			`<button id="aqi-zoom-out" class="map-zbtn" title="Zoom out" aria-label="Zoom out">-</button>`+
			`<button id="aqi-zoom-reset" class="map-zbtn reset" title="Reset zoom" aria-label="Reset zoom">%s</button>`+
			`<button id="aqi-zoom-in" class="map-zbtn" title="Zoom in" aria-label="Zoom in">+</button>`+
			`</div>`,
		resetLabel,
	)
	b.WriteString(`</div>`)

	// 24h AQI heat map for the selected city.
	hist := aqiCityHistory(sel, w)
	loAQI, hiAQI := hist[0], hist[0]
	for _, v := range hist[1:] {
		if v < loAQI {
			loAQI = v
		}
		if v > hiAQI {
			hiAQI = v
		}
	}
	b.WriteString(`<div class="aqi-heat-wrap">`)
	fmt.Fprintf(&b, `<div class="aqi-heat-head"><span>24h AQI heat map — %s</span><span>Low %d · High %d</span></div>`, html.EscapeString(sel.Name), loAQI, hiAQI)
	b.WriteString(`<div class="aqi-heat-grid">`)
	for hr, v := range hist {
		fmt.Fprintf(&b, `<div class="aqi-hcell" title="%02d:00 AQI %d (%s)" style="background:%s;color:%s">%d</div>`,
			hr, v, html.EscapeString(aqiCategory(v)), aqiColor(v), aqiTextColor(v), v)
	}
	b.WriteString(`</div></div>`)

	// EPA legend.
	legend := []struct {
		label string
		color string
	}{
		{"Good 0-50", "#22c55e"},
		{"Moderate 51-100", "#eab308"},
		{"Sensitive 101-150", "#f97316"},
		{"Unhealthy 151-200", "#ef4444"},
		{"Very Unhealthy 201-300", "#a855f7"},
		{"Hazardous 301+", "#be123c"},
	}
	b.WriteString(`<div class="aqi-legend">`)
	for _, item := range legend {
		fmt.Fprintf(&b, `<span class="aqi-leg-item"><span class="aqi-leg-swatch" style="background:%s"></span>%s</span>`, item.color, item.label)
	}
	b.WriteString(`</div></section>`)

	// Right pane: fixed-width flat selected city inspector.
	selColor := aqiColor(sel.AQI)
	selFG := aqiTextColor(sel.AQI)
	selCat := aqiCategory(sel.AQI)

	b.WriteString(`<aside id="aqi-inspector" class="aqi-inspector">`)
	b.WriteString(`<div class="aqi-insp-head">`)
	fmt.Fprintf(&b, `<h2>%s</h2>`, html.EscapeString(sel.Name))
	fmt.Fprintf(&b, `<p class="aqi-insp-meta">%s · %s</p>`, html.EscapeString(sel.Country), html.EscapeString(sel.Region))
	fmt.Fprintf(&b, `<p class="aqi-insp-coords">%s</p>`, formatLatLon(sel.Lat, sel.Lon))
	b.WriteString(`</div>`)

	b.WriteString(`<div class="aqi-hero-row">`)
	fmt.Fprintf(&b, `<div class="aqi-score" style="background:%s;color:%s">%d</div>`, selColor, selFG, sel.AQI)
	b.WriteString(`<div class="aqi-cat-wrap">`)
	b.WriteString(`<span class="aqi-cat-label">US EPA AQI</span>`)
	fmt.Fprintf(&b, `<span class="aqi-cat-name" style="color:%s">%s</span>`, selColor, html.EscapeString(selCat))
	b.WriteString(`</div></div>`)

	fmt.Fprintf(&b, `<p class="aqi-advisory">%s</p>`, html.EscapeString(aqiAdvisory(sel.AQI)))

	b.WriteString(`<div class="aqi-pollutants">`)
	fmt.Fprintf(&b, `<div class="aqi-ptile"><span>PM2.5</span><strong>%.1f µg/m³</strong></div>`, sel.PM25)
	fmt.Fprintf(&b, `<div class="aqi-ptile"><span>PM10</span><strong>%.1f µg/m³</strong></div>`, sel.PM10)
	fmt.Fprintf(&b, `<div class="aqi-ptile"><span>O3</span><strong>%.1f ppb</strong></div>`, sel.O3)
	fmt.Fprintf(&b, `<div class="aqi-ptile"><span>NO2</span><strong>%.1f ppb</strong></div>`, sel.NO2)
	b.WriteString(`</div>`)

	fmt.Fprintf(&b, `<div class="aqi-dominant"><span>Dominant pollutant</span><strong>%s</strong></div>`, html.EscapeString(sel.Dominant))

	if sel.ForecastIdx >= 0 {
		b.WriteString(`<button id="aqi-open-forecast" class="aqi-jump">Open Weather Forecast</button>`)
	}
	b.WriteString(`</aside>`)

	b.WriteString(`</div>`)
	return b.String()
}
