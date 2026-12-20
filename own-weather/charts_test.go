//go:build !js

package main

import (
	"strings"
	"testing"
)

func TestSunArcPoint(t *testing.T) {
	cases := []struct {
		name                  string
		hour, sunrise, sunset int
		wantX, wantY          float64
	}{
		{"sunrise", 6, 360, 1080, 10, 150},
		{"midday", 12, 360, 1080, 360, 35},
		{"sunset", 18, 360, 1080, 710, 150},
		{"night clamps", 0, 360, 1080, 10, 150},
		{"degenerate", 12, 1080, 360, 360, 35},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			x, y := sunArcPoint(tc.hour, tc.sunrise, tc.sunset)
			if x != tc.wantX || y != tc.wantY {
				t.Errorf("sunArcPoint(%d, %d, %d) = (%v, %v), want (%v, %v)", tc.hour, tc.sunrise, tc.sunset, x, y, tc.wantX, tc.wantY)
			}
		})
	}
}

func TestHourlyStripHTML(t *testing.T) {
	hours := make([]HourPoint, 24)
	for i := range hours {
		hours[i] = HourPoint{Hour: i, TempC: float64(i), Condition: "Sunny"}
	}
	w := &weather{Unit: "C", Hour: 5, Data: []Forecast{{Hours: hours}}}
	got := hourlyStripHTML(w)
	if !strings.Contains(got, `<div class="strip hourly-strip">`) {
		t.Errorf("hourlyStripHTML missing hourly-strip container: %s", got)
	}
	if !strings.Contains(got, `id="hour-0"`) {
		t.Errorf("hourlyStripHTML missing id=\"hour-0\": %s", got)
	}
	if !strings.Contains(got, `id="hour-23"`) {
		t.Errorf("hourlyStripHTML missing id=\"hour-23\": %s", got)
	}
	if n := strings.Count(got, `class="hour on"`); n != 1 {
		t.Errorf("hourlyStripHTML has %d class=\"hour on\", want 1: %s", n, got)
	}
	if !strings.Contains(got, `<span class="hh">05</span>`) {
		t.Errorf("hourlyStripHTML missing hour 05 label: %s", got)
	}
	if !strings.Contains(got, `id="hour-slider"`) || !strings.Contains(got, `id="hour-thumb"`) {
		t.Errorf("hourlyStripHTML missing slider track/thumb: %s", got)
	}
	if !strings.Contains(got, `<span class="ht on">5°</span>`) {
		t.Errorf("hourlyStripHTML missing highlighted temp for hour 5: %s", got)
	}
	if !strings.Contains(got, `title="05:00 Sunny"`) {
		t.Errorf("hourlyStripHTML missing title for hour 5: %s", got)
	}
	if !strings.Contains(got, `aria-label="05:00, 5 degrees, Sunny"`) {
		t.Errorf("hourlyStripHTML missing aria-label for hour 5: %s", got)
	}
	if strings.Contains(got, ">Sunny<") || strings.Contains(got, "<br>Sunny") {
		t.Errorf("hourlyStripHTML shows condition as visible text: %s", got)
	}
}

func TestDailyStripHTML(t *testing.T) {
	days := []DayForecast{
		{Day: "Mon", HiC: 30, LoC: 20, Condition: "Sunny", Precip: 10},
		{Day: "Tue", HiC: 31, LoC: 21, Condition: "Sunny", Precip: 20},
		{Day: "Wed", HiC: 29, LoC: 19, Condition: "Cloudy", Precip: 30},
		{Day: "Thu", HiC: 28, LoC: 18, Condition: "Rain", Precip: 40},
		{Day: "Fri", HiC: 27, LoC: 17, Condition: "Rain", Precip: 50},
		{Day: "Sat", HiC: 26, LoC: 16, Condition: "Cloudy", Precip: 60},
		{Day: "Sun", HiC: 25, LoC: 15, Condition: "Sunny", Precip: 70},
	}
	w := &weather{Unit: "C", Data: []Forecast{{Days: days}}}
	got := dailyStripHTML(w)
	for _, d := range days {
		if !strings.Contains(got, d.Day) {
			t.Errorf("dailyStripHTML missing day %q: %s", d.Day, got)
		}
	}
}

func TestPrecipChartHTML(t *testing.T) {
	hours := make([]HourPoint, 24)
	for i := range hours {
		hours[i] = HourPoint{Hour: i, Precip: float64(i)}
	}
	w := &weather{Unit: "C", Data: []Forecast{{Hours: hours}}}
	got := precipChartHTML(w)
	if n := strings.Count(got, `class="bar"`); n != 24 {
		t.Errorf("precipChartHTML has %d class=\"bar\", want 24: %s", n, got)
	}
	if !strings.Contains(got, `title="13:00 13%"`) {
		t.Errorf("precipChartHTML missing percent title for 13:00: %s", got)
	}
	if strings.Contains(got, "mm") {
		t.Errorf("precipChartHTML still uses mm titles: %s", got)
	}
	if !strings.Contains(got, `<div class="barlabels">`) {
		t.Errorf("precipChartHTML missing barlabels: %s", got)
	}
	if n := strings.Count(got, "<span>"); n != 24 {
		t.Errorf("precipChartHTML has %d label spans, want 24: %s", n, got)
	}
	for _, label := range []string{"<span>00</span>", "<span>03</span>", "<span>21</span>"} {
		if !strings.Contains(got, label) {
			t.Errorf("precipChartHTML missing label %s: %s", label, got)
		}
	}
	if !strings.Contains(got, "<span></span>") {
		t.Errorf("precipChartHTML missing empty label span: %s", got)
	}
	if !strings.Contains(got, `<p class="chartnote">Peak 23% at 23:00 · chance of precipitation (%)</p>`) {
		t.Errorf("precipChartHTML missing peak chartnote: %s", got)
	}

	missing := make([]HourPoint, 24)
	for i := range missing {
		missing[i] = HourPoint{Hour: i, Precip: 90, Missing: true}
	}
	gotMissing := precipChartHTML(&weather{Unit: "C", Data: []Forecast{{Hours: missing}}})
	if !strings.Contains(gotMissing, `<p class="chartnote">No precipitation readings today</p>`) {
		t.Errorf("precipChartHTML all-missing missing no-readings note: %s", gotMissing)
	}
}

func TestSunArcHTML(t *testing.T) {
	w := &weather{Unit: "C", Hour: 12, Data: []Forecast{{City: City{Sunrise: 360, Sunset: 1080}}}}
	got := sunArcHTML(w)
	if !strings.Contains(got, "<svg") {
		t.Errorf("sunArcHTML missing \"<svg\": %s", got)
	}
	if !strings.Contains(got, `viewBox="0 0 720 190"`) {
		t.Errorf("sunArcHTML missing 720x190 viewBox: %s", got)
	}
	if !strings.Contains(got, `preserveAspectRatio="xMidYMid meet"`) {
		t.Errorf("sunArcHTML missing preserveAspectRatio: %s", got)
	}
	if !strings.Contains(got, "M10 150 A350 115 0 0 1 710 150") {
		t.Errorf("sunArcHTML missing elliptical arc path: %s", got)
	}
	if !strings.Contains(got, "Sunrise 06:00") {
		t.Errorf("sunArcHTML missing \"Sunrise 06:00\": %s", got)
	}
	if !strings.Contains(got, "Sunset 18:00") {
		t.Errorf("sunArcHTML missing \"Sunset 18:00\": %s", got)
	}
	if !strings.Contains(got, "Day length 12h00m") {
		t.Errorf("sunArcHTML missing day length: %s", got)
	}
	if !strings.Contains(got, "Now 12:00") {
		t.Errorf("sunArcHTML missing now time: %s", got)
	}
	if !strings.Contains(got, "sunset in 6h 0m") {
		t.Errorf("sunArcHTML missing next event: %s", got)
	}
	if !strings.Contains(got, "<circle") {
		t.Errorf("sunArcHTML missing circle: %s", got)
	}
	if !strings.Contains(got, `r="9"`) || !strings.Contains(got, `fill="#ffcf5c"`) {
		t.Errorf("sunArcHTML day circle missing r=9/fill: %s", got)
	}

	night := &weather{Unit: "C", Hour: 0, Data: []Forecast{{City: City{Sunrise: 360, Sunset: 1080}}}}
	gotNight := sunArcHTML(night)
	if !strings.Contains(gotNight, "Sun below horizon") {
		t.Errorf("sunArcHTML night missing \"Sun below horizon\": %s", gotNight)
	}
	if !strings.Contains(gotNight, `fill="none"`) || !strings.Contains(gotNight, `cy="168"`) {
		t.Errorf("sunArcHTML night circle missing hollow/below-horizon styling: %s", gotNight)
	}
	if !strings.Contains(gotNight, "sunrise in 6h 0m") {
		t.Errorf("sunArcHTML night missing sunrise countdown: %s", gotNight)
	}

	after := &weather{Unit: "C", Hour: 19, Data: []Forecast{{City: City{Sunrise: 360, Sunset: 1080}}}}
	if gotAfter := sunArcHTML(after); !strings.Contains(gotAfter, "sunrise tomorrow") {
		t.Errorf("sunArcHTML after sunset missing \"sunrise tomorrow\": %s", gotAfter)
	}
}

func TestHeatColor(t *testing.T) {
	cases := []struct {
		name string
		temp float64
		want string
	}{
		{"clamp low", -100, "#263f9e"},
		{"clamp high", 100, "#d93a2b"},
		{"first stop", -5, "#263f9e"},
		{"exact stop", 22, "#e8c832"},
		{"last stop", 35, "#d93a2b"},
		{"midpoint 16-22", 19, "#b1c841"},
		{"midpoint -5-2", -1.5, "#2367b7"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := heatColor(tc.temp); got != tc.want {
				t.Errorf("heatColor(%v) = %q, want %q", tc.temp, got, tc.want)
			}
		})
	}
}

func TestHeatTextColor(t *testing.T) {
	cases := []struct {
		bg, want string
	}{
		{"#e8c832", "#20304a"},
		{"#263f9e", "#ffffff"},
		{"#d93a2b", "#ffffff"},
	}
	for _, tc := range cases {
		if got := heatTextColor(tc.bg); got != tc.want {
			t.Errorf("heatTextColor(%q) = %q, want %q", tc.bg, got, tc.want)
		}
	}
}

func TestPastHeatHTML(t *testing.T) {
	hours := make([]HourPoint, 24)
	for i := range hours {
		hours[i] = HourPoint{Hour: i, TempC: float64(i), Condition: "clear"}
	}
	w := &weather{Unit: "C", Hour: 5, Data: []Forecast{{Hours: hours}}}
	got := pastHeatHTML(w)
	if !strings.Contains(got, `<div class="heatgrid">`) {
		t.Errorf("pastHeatHTML missing heatgrid: %s", got)
	}
	if !strings.Contains(got, `class="heatcell heatfuture"`) {
		t.Errorf("pastHeatHTML at Hour=5 missing heatfuture cell: %s", got)
	}
	if n := strings.Count(got, `class="heatcell"`); n != 6 {
		t.Errorf("pastHeatHTML at Hour=5 has %d filled cells, want 6: %s", n, got)
	}
	if strings.Contains(got, "outline") || strings.Contains(got, "box-shadow:inset") {
		t.Errorf("pastHeatHTML must not draw a box around the selected cell: %s", got)
	}
	if !strings.Contains(got, `<p class="chartnote">So far today: high 5° at 05:00 · low 0° at 00:00</p>`) {
		t.Errorf("pastHeatHTML missing summary: %s", got)
	}
	if !strings.Contains(got, `<div class="heatlegend">`) {
		t.Errorf("pastHeatHTML missing heatlegend: %s", got)
	}
	if !strings.Contains(got, "background:linear-gradient(90deg,#263f9e,#1f8fd0,#1fb99a,#7ac74f,#e8c832,#f28c28,#d93a2b)") {
		t.Errorf("pastHeatHTML missing legend gradient: %s", got)
	}
	for _, tick := range []string{"-5°", "16°", "35°"} {
		if !strings.Contains(got, tick) {
			t.Errorf("pastHeatHTML missing legend tick %q: %s", tick, got)
		}
	}

	// Pune fixture: hour 14 is Missing.
	pune := &weather{Unit: "C", Hour: 18, Data: fixtures()}
	gotPune := pastHeatHTML(pune)
	wantMissing := `<div class="heatcell heatmissing" title="14:00, no reading" aria-label="14:00, no reading">—</div>`
	if !strings.Contains(gotPune, wantMissing) {
		t.Errorf("pastHeatHTML Pune missing cell = %s, want containing %s", gotPune, wantMissing)
	}
	if !strings.Contains(gotPune, "high 29° at 13:00 · low 15° at 05:00") {
		t.Errorf("pastHeatHTML Pune summary missing high/low: %s", gotPune)
	}

	missing := make([]HourPoint, 24)
	for i := range missing {
		missing[i] = HourPoint{Hour: i, Missing: true}
	}
	gotNone := pastHeatHTML(&weather{Unit: "C", Hour: 5, Data: []Forecast{{Hours: missing}}})
	if !strings.Contains(gotNone, `<p class="chartnote">No readings yet today</p>`) {
		t.Errorf("pastHeatHTML all-missing missing no-readings note: %s", gotNone)
	}
}
