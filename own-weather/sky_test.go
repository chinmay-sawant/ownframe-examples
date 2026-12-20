//go:build !js

package main

import (
	"math"
	"strings"
	"testing"
)

func skyTestWeather(hour int) *weather {
	hours := make([]HourPoint, 24)
	for i := range hours {
		hours[i] = HourPoint{Hour: i, TempC: 20, Condition: "Clear"}
	}
	return &weather{
		Hour: hour,
		Unit: "C",
		Data: []Forecast{{
			City:  City{Name: "Test", Sunrise: 360, Sunset: 1080},
			Hours: hours,
		}},
	}
}

func TestDayPhaseBoundaries(t *testing.T) {
	cases := []struct {
		hour int
		want string
	}{
		{5, "night"},
		{6, "dawn"},
		{12, "day"},
		{18, "dusk"},
		{19, "night"},
	}
	for _, tc := range cases {
		if got := dayPhase(tc.hour, 360, 1080); got != tc.want {
			t.Errorf("dayPhase(%d, 360, 1080) = %q, want %q", tc.hour, got, tc.want)
		}
	}
}

func TestSunElevation(t *testing.T) {
	if got := sunElevation(6, 360, 1080); math.Abs(got) > 1e-9 {
		t.Errorf("sunElevation at sunrise = %v, want ~0", got)
	}
	if got := sunElevation(12, 360, 1080); math.Abs(got-1) > 1e-9 {
		t.Errorf("sunElevation at midday = %v, want ~1", got)
	}
	if got := sunElevation(0, 360, 1080); got >= 0 {
		t.Errorf("sunElevation at midnight = %v, want <0", got)
	}
	if got := sunElevation(12, 1080, 360); got != 0 {
		t.Errorf("sunElevation with sunset<=sunrise = %v, want 0", got)
	}
}

func TestMoonPhaseName(t *testing.T) {
	known := map[string]bool{
		"New": true, "Waxing Crescent": true, "First Quarter": true,
		"Waxing Gibbous": true, "Full": true, "Waning Gibbous": true,
		"Last Quarter": true, "Waning Crescent": true,
	}
	for _, h := range []int{0, 100, 354} {
		if got := moonPhaseName(h); !known[got] {
			t.Errorf("moonPhaseName(%d) = %q, want a known phase name", h, got)
		}
	}
	if got := moonPhaseName(0); got != "New" {
		t.Errorf("moonPhaseName(0) = %q, want New", got)
	}
	if got := moonPhaseName(354); got != "Full" {
		t.Errorf("moonPhaseName(354) = %q, want Full", got)
	}
}

func TestSkyHTMLDay(t *testing.T) {
	html := skyHTML(skyTestWeather(12))
	if !strings.Contains(html, "sky-day") {
		t.Errorf("skyHTML at hour 12 missing sky-day: %s", html)
	}
	if !strings.Contains(html, "sun-track") {
		t.Errorf("skyHTML at hour 12 missing sun-track: %s", html)
	}
	if !strings.Contains(html, "sun") {
		t.Errorf("skyHTML at hour 12 missing sun: %s", html)
	}
}

func TestSkyHTMLNight(t *testing.T) {
	html := skyHTML(skyTestWeather(0))
	if !strings.Contains(html, "sky-night") {
		t.Errorf("skyHTML at hour 0 missing sky-night: %s", html)
	}
	if !strings.Contains(html, "moon") {
		t.Errorf("skyHTML at hour 0 missing moon: %s", html)
	}
	if n := strings.Count(html, "shooting-star"); n < 3 {
		t.Errorf("skyHTML at hour 0 has %d shooting stars, want at least 3: %s", n, html)
	}
	if strings.Contains(html, "moon-caption") {
		t.Errorf("skyHTML at hour 0 must not contain moon-caption: %s", html)
	}
	if !strings.Contains(html, "moon-phase-0") {
		t.Errorf("skyHTML at hour 0 missing moon-phase-0: %s", html)
	}
	// The phase name belongs in the caption beside the disc, not inside it.
	if strings.Contains(html, `class="moon moon-phase-0">New`) {
		t.Errorf("skyHTML at hour 0 puts phase name inside moon disc: %s", html)
	}
	if n := strings.Count(html, "<span"); n < 100 {
		t.Errorf("skyHTML at hour 0 has %d spans, want at least 100: %s", n, html)
	}
	for _, id := range []string{`id="shooting-star-0"`, `id="shooting-star-1"`, `id="shooting-star-2"`} {
		if !strings.Contains(html, id) {
			t.Errorf("skyHTML at hour 0 missing %s: %s", id, html)
		}
	}
	if strings.Contains(html, "animation-delay:0s") {
		t.Errorf("skyHTML at hour 0 must not use animation-delay:0s on shooting stars: %s", html)
	}
}

func TestSkyCSS(t *testing.T) {
	css := skyCSS(skyTestWeather(18))
	for _, want := range []string{".sky-day", ".sky-dawn", ".sky-night", "linear-gradient(#603784,#fb865c)", ".sun-track .sun", ".stars span", ".moon", ".shooting-star", "@keyframes shooting-star", ".moon-shadow", "--moon-shadow-x"} {
		if !strings.Contains(css, want) {
			t.Errorf("skyCSS missing %q", want)
		}
	}
	if !strings.Contains(css, ".sky-dusk") {
		t.Errorf("skyCSS missing .sky-dusk")
	}
	// The disc rules must stay scoped: a bare .sun rule would leak onto
	// the <section class="panel glass sun"> layout panel.
	if strings.Contains(css, "\n.sun{") {
		t.Errorf("skyCSS uses bare .sun selector, want .sun-track .sun")
	}
	if !strings.Contains(css, "animation-fill-mode:both") {
		t.Errorf("skyCSS missing animation-fill-mode:both on .shooting-star")
	}
	if !strings.Contains(css, "3%{transform:translate(-60px,19.5px) rotate(-18deg);opacity:1}") {
		t.Errorf("skyCSS @keyframes shooting-star 3%% stop missing explicit transform and opacity")
	}
	if !strings.Contains(css, ".moon-wrap{position:absolute;z-index:2;") {
		t.Errorf("skyCSS .moon-wrap missing position:absolute and z-index:2")
	}
	if !strings.Contains(css, ".moon-exit{animation:moon-set") {
		t.Errorf("skyCSS missing .moon-exit fade-away animation")
	}
}

func TestMoonPosition(t *testing.T) {
	// Pune sunrise=365 (06:05), sunset=1092 (18:12)
	left19, _ := moonPosition(19, 365, 1092)
	left00, top00 := moonPosition(0, 365, 1092)
	left05, top05 := moonPosition(5, 365, 1092)
	if left19 >= 30 {
		t.Errorf("moon at 19:00 left=%.1f%%, want left side (<30%%)", left19)
	}
	if left00 < 40 || left00 > 60 {
		t.Errorf("moon at 00:00 left=%.1f%%, want near center (40..60%%)", left00)
	}
	if left05 <= 70 {
		t.Errorf("moon at 05:00 left=%.1f%%, want right side (>70%%)", left05)
	}
	if top00 >= top05 {
		t.Errorf("moon at midnight (top=%.1f%%) should be higher than at 05:00 (top=%.1f%%)", top00, top05)
	}
}
