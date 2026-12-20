//go:build !js

package main

import "testing"

func TestNormalizeHour(t *testing.T) {
	cases := []struct {
		in   int
		want int
	}{
		{-1, 23},
		{24, 0},
		{25, 1},
		{-25, 23},
		{0, 0},
		{23, 23},
	}
	for _, tc := range cases {
		if got := normalizeHour(tc.in); got != tc.want {
			t.Errorf("normalizeHour(%d) = %d, want %d", tc.in, got, tc.want)
		}
	}
}

func TestConvertTemp(t *testing.T) {
	cases := []struct {
		c    float64
		unit string
		want int
	}{
		{0, "F", 32},
		{100, "F", 212},
		{-40, "F", -40},
		{21.4, "C", 21},
		{21.5, "C", 22},
		{22.6, "F", 73},
		{21.4, "K", 21},
		{21.4, "", 21},
	}
	for _, tc := range cases {
		if got := convertTemp(tc.c, tc.unit); got != tc.want {
			t.Errorf("convertTemp(%v, %q) = %d, want %d", tc.c, tc.unit, got, tc.want)
		}
	}
}

func TestSelectHourRollover(t *testing.T) {
	w := &weather{Hour: 23}
	w.selectHour(24)
	if w.Hour != 0 {
		t.Errorf("selectHour(24) from 23: Hour = %d, want 0", w.Hour)
	}
	w.selectHour(-1)
	if w.Hour != 23 {
		t.Errorf("selectHour(-1): Hour = %d, want 23", w.Hour)
	}
}

func TestSelectCityWrap(t *testing.T) {
	cases := []struct {
		in   int
		want int
	}{
		{2, 2},
		{3, 0},
		{-1, 2},
	}
	for _, tc := range cases {
		w := &weather{Data: []Forecast{{}, {}, {}}, Hour: 5}
		w.selectCity(tc.in)
		if w.CityIdx != tc.want {
			t.Errorf("selectCity(%d): CityIdx = %d, want %d", tc.in, w.CityIdx, tc.want)
		}
		if w.Hour != 5 {
			t.Errorf("selectCity(%d) changed Hour to %d, want 5", tc.in, w.Hour)
		}
	}
}

func TestSetUnitRejectsK(t *testing.T) {
	w := &weather{Unit: "C"}
	w.setUnit("K")
	if w.Unit != "C" {
		t.Errorf("setUnit(%q): Unit = %q, want %q (unchanged)", "K", w.Unit, "C")
	}
	w.setUnit("F")
	if w.Unit != "F" {
		t.Errorf("setUnit(%q): Unit = %q, want %q", "F", w.Unit, "F")
	}
	w.setUnit("k")
	if w.Unit != "F" {
		t.Errorf("setUnit(%q): Unit = %q, want %q (unchanged)", "k", w.Unit, "F")
	}
	w.setUnit("c")
	if w.Unit != "C" {
		t.Errorf("setUnit(%q): Unit = %q, want %q", "c", w.Unit, "C")
	}
}

func TestTempText(t *testing.T) {
	missing := HourPoint{Missing: true, TempC: 24}
	if got := missing.tempText("C"); got != "—" {
		t.Errorf("missing tempText = %q, want %q", got, "—")
	}
	h := HourPoint{TempC: 24.0}
	if got := h.tempText("C"); got != "24°" {
		t.Errorf("tempText C = %q, want %q", got, "24°")
	}
	if got := h.tempText("F"); got != "75°" {
		t.Errorf("tempText F = %q, want %q", got, "75°")
	}
}

func TestAtWrapsHour(t *testing.T) {
	hours := make([]HourPoint, 24)
	for i := range hours {
		hours[i] = HourPoint{Hour: i}
	}
	f := Forecast{Hours: hours}
	if got := f.at(-1); got.Hour != 23 {
		t.Errorf("at(-1).Hour = %d, want 23", got.Hour)
	}
	if got := f.at(24); got.Hour != 0 {
		t.Errorf("at(24).Hour = %d, want 0", got.Hour)
	}
	var empty Forecast
	if got := empty.at(5); got != (HourPoint{}) {
		t.Errorf("empty at(5) = %+v, want zero HourPoint", got)
	}
}
