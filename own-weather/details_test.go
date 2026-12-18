//go:build !js

package main

import (
	"strings"
	"testing"
)

func TestWindDirectionDeg(t *testing.T) {
	tests := []struct {
		dir  string
		want int
	}{
		{"N", 0},
		{"NE", 45},
		{"E", 90},
		{"SE", 135},
		{"S", 180},
		{"SW", 225},
		{"W", 270},
		{"NW", 315},
		{"nw", 315},
		{" ne ", 45},
		{"", 0},
		{"XYZ", 0},
	}
	for _, tc := range tests {
		if got := windDirectionDeg(tc.dir); got != tc.want {
			t.Errorf("windDirectionDeg(%q) = %d, want %d", tc.dir, got, tc.want)
		}
	}
}

func TestAQICategory(t *testing.T) {
	tests := []struct {
		aqi  int
		want string
	}{
		{-5, "Good"},
		{50, "Good"},
		{51, "Moderate"},
		{100, "Moderate"},
		{101, "Unhealthy for sensitive groups"},
		{150, "Unhealthy for sensitive groups"},
		{151, "Unhealthy"},
		{200, "Unhealthy"},
		{201, "Very unhealthy"},
		{300, "Very unhealthy"},
		{301, "Hazardous"},
	}
	for _, tc := range tests {
		if got := aqiCategory(tc.aqi); got != tc.want {
			t.Errorf("aqiCategory(%d) = %q, want %q", tc.aqi, got, tc.want)
		}
	}
}

func TestUVCategory(t *testing.T) {
	tests := []struct {
		uv   float64
		want string
	}{
		{-1, "Low"},
		{0, "Low"},
		{2.9, "Low"},
		{3, "Moderate"},
		{5.9, "Moderate"},
		{6, "High"},
		{7.9, "High"},
		{8, "Very high"},
		{10.9, "Very high"},
		{11, "Extreme"},
	}
	for _, tc := range tests {
		if got := uvCategory(tc.uv); got != tc.want {
			t.Errorf("uvCategory(%v) = %q, want %q", tc.uv, got, tc.want)
		}
	}
}

func TestDetailsHTML(t *testing.T) {
	w := &weather{Data: []Forecast{{Hours: []HourPoint{{Hour: 3, WindDir: "SE", WindKmh: 14, Humidity: 62, UV: 0, AQI: 80, Precip: 5}}}}, Hour: 3}
	got := detailsHTML(w)
	for _, want := range []string{"rotate(135 12 12)", "<svg", "SE", "14 km/h", "Humidity: 62%", "Moderate", "Precipitation:"} {
		if !strings.Contains(got, want) {
			t.Errorf("detailsHTML() = %q, missing %q", got, want)
		}
	}
}

func TestDetailsHTMLMissing(t *testing.T) {
	w := &weather{Data: []Forecast{{Hours: []HourPoint{{Hour: 3, Missing: true}}}}, Hour: 3}
	got := detailsHTML(w)
	if !strings.Contains(got, "No reading") {
		t.Errorf("detailsHTML() missing variant = %q, want it to contain %q", got, "No reading")
	}
}
