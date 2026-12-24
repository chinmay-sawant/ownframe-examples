//go:build !js

package main

import (
	"fmt"
	"math"
	"strings"
	"testing"
)

func TestAQIGlobalCities(t *testing.T) {
	cities := globalAQICities(nil)
	if len(cities) < 14 {
		t.Fatalf("expected at least 14 global cities, got %d", len(cities))
	}

	seenIDs := make(map[string]bool, len(cities))
	forecastCities := make(map[string]int)
	categories := make(map[string]bool)

	for _, c := range cities {
		if c.ID == "" || c.Name == "" || c.Country == "" || c.Region == "" || c.Dominant == "" {
			t.Errorf("city %+v has empty required string field", c)
		}
		if seenIDs[c.ID] {
			t.Errorf("duplicate city ID %q", c.ID)
		}
		seenIDs[c.ID] = true

		if c.Lat < -90 || c.Lat > 90 {
			t.Errorf("city %s lat %.2f out of [-90, 90]", c.ID, c.Lat)
		}
		if c.Lon < -180 || c.Lon > 180 {
			t.Errorf("city %s lon %.2f out of [-180, 180]", c.ID, c.Lon)
		}
		if c.AQI <= 0 {
			t.Errorf("city %s has non-positive AQI %d", c.ID, c.AQI)
		}
		if c.PM25 <= 0 || c.PM10 <= 0 || c.O3 <= 0 || c.NO2 <= 0 {
			t.Errorf("city %s has non-positive pollutant reading: %+v", c.ID, c)
		}
		if c.ForecastIdx >= 0 {
			forecastCities[c.ID] = c.ForecastIdx
		}
		categories[aqiCategory(c.AQI)] = true
	}

	wantForecast := map[string]int{"pune": 0, "london": 1, "reykjavik": 2, "stockholm": 3, "moscow": 4}
	if len(forecastCities) != len(wantForecast) {
		t.Fatalf("forecast cities = %v, want %v", forecastCities, wantForecast)
	}
	for id, wantIdx := range wantForecast {
		if gotIdx, ok := forecastCities[id]; !ok || gotIdx != wantIdx {
			t.Errorf("forecast city %q idx = %d (ok=%v), want %d", id, gotIdx, ok, wantIdx)
		}
	}

	// Ensure rich EPA color/category variety across the global map.
	for _, wantCat := range []string{"Good", "Moderate", "Unhealthy for sensitive groups", "Unhealthy", "Very unhealthy"} {
		if !categories[wantCat] {
			t.Errorf("expected at least one city in category %q; got %v", wantCat, categories)
		}
	}

	// Determinism check.
	again := globalAQICities(nil)
	if len(again) != len(cities) {
		t.Fatalf("non-deterministic city count: %d vs %d", len(again), len(cities))
	}
	for i := range cities {
		if again[i] != cities[i] {
			t.Errorf("non-deterministic city at %d: %+v vs %+v", i, again[i], cities[i])
		}
	}
}

func TestAQIForecastSync(t *testing.T) {
	data := fixtures()
	w := &weather{Data: data, CityIdx: 0, Hour: 13}

	cities := globalAQICities(w)
	byID := make(map[string]AQICity, len(cities))
	for _, c := range cities {
		byID[c.ID] = c
	}

	if got, want := byID["pune"].AQI, data[0].at(13).AQI; got != want {
		t.Errorf("pune AQI at hour 13 = %d, want %d", got, want)
	}
	if got, want := byID["london"].AQI, data[1].at(13).AQI; got != want {
		t.Errorf("london AQI at hour 13 = %d, want %d", got, want)
	}
	if got, want := byID["reykjavik"].AQI, data[2].at(13).AQI; got != want {
		t.Errorf("reykjavik AQI at hour 13 = %d, want %d", got, want)
	}

	// Hour 14 in Pune fixture has Missing: true — should retain static fallback AQI.
	fallback := globalAQICities(nil)
	var fallbackPune int
	for _, c := range fallback {
		if c.ID == "pune" {
			fallbackPune = c.AQI
		}
	}
	wMissing := &weather{Data: data, CityIdx: 0, Hour: 14}
	syncedMissing := globalAQICities(wMissing)
	for _, c := range syncedMissing {
		if c.ID == "pune" && c.AQI != fallbackPune {
			t.Errorf("pune AQI on missing hour 14 = %d, want fallback %d", c.AQI, fallbackPune)
		}
		if c.ID == "london" && c.AQI != data[1].at(14).AQI {
			t.Errorf("london AQI at hour 14 = %d, want %d", c.AQI, data[1].at(14).AQI)
		}
	}

	// Partial data (only 1 forecast city) must not panic.
	wPartial := &weather{Data: data[:1], CityIdx: 0, Hour: 10}
	partialCities := globalAQICities(wPartial)
	if len(partialCities) == 0 {
		t.Fatal("expected cities for partial weather data")
	}
}

func TestAQIColorAndAdvisory(t *testing.T) {
	cases := []struct {
		aqi   int
		color string
	}{
		{0, "#22c55e"},
		{50, "#22c55e"},
		{51, "#eab308"},
		{100, "#eab308"},
		{101, "#f97316"},
		{150, "#f97316"},
		{151, "#ef4444"},
		{200, "#ef4444"},
		{201, "#a855f7"},
		{300, "#a855f7"},
		{301, "#be123c"},
		{450, "#be123c"},
	}

	advisories := make(map[string]bool)
	for _, tc := range cases {
		if got := aqiColor(tc.aqi); got != tc.color {
			t.Errorf("aqiColor(%d) = %q, want %q", tc.aqi, got, tc.color)
		}
		adv := aqiAdvisory(tc.aqi)
		if strings.TrimSpace(adv) == "" {
			t.Errorf("aqiAdvisory(%d) returned empty string", tc.aqi)
		}
		advisories[adv] = true
	}
	if len(advisories) != 6 {
		t.Errorf("expected 6 distinct EPA advisories, got %d", len(advisories))
	}
}

func TestAQIProjectionBounds(t *testing.T) {
	points := []struct {
		lat, lon float64
		wantX    float64
		wantY    float64
	}{
		{0, 0, 50, 50},
		{90, -180, 0, 0},
		{-90, 180, 100, 100},
		{95, -200, 0, 0},
		{-95, 200, 100, 100},
	}
	for _, p := range points {
		x, y := aqiProject(p.lat, p.lon)
		if math.Abs(x-p.wantX) > 1e-6 || math.Abs(y-p.wantY) > 1e-6 {
			t.Errorf("aqiProject(%.1f, %.1f) = (%.2f, %.2f), want (%.2f, %.2f)", p.lat, p.lon, x, y, p.wantX, p.wantY)
		}
	}

	for _, c := range globalAQICities(nil) {
		x, y := aqiProject(c.Lat, c.Lon)
		if x <= 0 || x >= 100 || y <= 0 || y >= 100 {
			t.Errorf("city %s projected out of interior bounds: (%.2f%%, %.2f%%)", c.ID, x, y)
		}
	}
}

func TestAQIMapCSS(t *testing.T) {
	css := aqiMapCSS()
	required := []string{
		".aqi-view",
		".aqi-map-pane",
		".aqi-map-stage",
		".world-svg",
		".map-pin",
		".map-pin.on",
		".aqi-legend",
		".aqi-inspector",
		".aqi-pollutants",
		".aqi-jump",
	}
	for _, sel := range required {
		if !strings.Contains(css, sel) {
			t.Errorf("aqiMapCSS() missing selector %q", sel)
		}
	}

	// Ensure no OwnFrame bitmap-fallback CSS triggers are used.
	forbidden := []string{
		"filter:",
		"backdrop-filter",
		"data:image/svg+xml",
		"inset",
	}
	lower := strings.ToLower(css)
	for _, bad := range forbidden {
		if strings.Contains(lower, bad) {
			t.Errorf("aqiMapCSS() contains forbidden bitmap-fallback CSS %q", bad)
		}
	}
	// No 8-value border-radius (slash syntax inside a border-radius declaration).
	for _, decl := range strings.Split(lower, ";") {
		if idx := strings.Index(decl, "border-radius:"); idx >= 0 {
			val := decl[idx+len("border-radius:"):]
			if end := strings.IndexByte(val, '}'); end >= 0 {
				val = val[:end]
			}
			if strings.Contains(val, "/") {
				t.Errorf("aqiMapCSS() uses slash border-radius: %s", val)
			}
		}
	}
}

func TestAQIMapHTML(t *testing.T) {
	w := &weather{Data: fixtures(), CityIdx: 1, Hour: 12} // London active

	// Empty selectedID defaults to active forecast city (London).
	out := aqiMapHTML(w, "")
	for _, want := range []string{
		`<div class="aqi-view">`,
		`<svg class="world-svg" viewBox="0 0 1000 500" preserveAspectRatio="none"`,
		`id="aqi-city-london" class="map-pin on"`,
		`<h2>London</h2>`,
		`United Kingdom`,
		`Good 0-50`,
		`Moderate 51-100`,
		`Sensitive 101-150`,
		`Unhealthy 151-200`,
		`Very Unhealthy 201-300`,
		`Hazardous 301+`,
		`PM2.5`,
		`PM10`,
		`O3`,
		`NO2`,
		`<button id="aqi-open-forecast" class="aqi-jump">Open Weather Forecast</button>`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("aqiMapHTML(london default) missing %q", want)
		}
	}

	// All cities must be rendered as clickable map-pin buttons.
	for _, c := range globalAQICities(w) {
		pinID := fmt.Sprintf(`id="aqi-city-%s"`, c.ID)
		if !strings.Contains(out, pinID) {
			t.Errorf("aqiMapHTML missing pin %s", pinID)
		}
	}
	if got := strings.Count(out, `class="map-pin on"`); got != 1 {
		t.Errorf("expected exactly 1 active map-pin, got %d", got)
	}

	// Non-forecast city (Delhi) must NOT show the Open Weather Forecast button.
	delhiOut := aqiMapHTML(w, "delhi")
	if !strings.Contains(delhiOut, `id="aqi-city-delhi" class="map-pin on"`) {
		t.Errorf("expected delhi pin to be active")
	}
	if !strings.Contains(delhiOut, `<h2>Delhi</h2>`) {
		t.Errorf("expected Delhi inspector heading")
	}
	if strings.Contains(delhiOut, `id="aqi-open-forecast"`) {
		t.Errorf("non-forecast city Delhi should not render aqi-open-forecast button")
	}

	// Unknown selectedID with nil weather falls back cleanly to Pune.
	nilOut := aqiMapHTML(nil, "does-not-exist")
	if !strings.Contains(nilOut, `id="aqi-city-pune" class="map-pin on"`) {
		t.Errorf("expected fallback to pune when weather is nil and selectedID unknown")
	}
	if !strings.Contains(nilOut, `id="aqi-open-forecast"`) {
		t.Errorf("expected Pune fallback to include aqi-open-forecast button")
	}
}
