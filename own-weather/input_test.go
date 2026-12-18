//go:build !js

package main

import (
	"strings"
	"testing"
)

func TestDataState(t *testing.T) {
	cases := []struct {
		name string
		f    Forecast
		want string
	}{
		{"live", Forecast{}, "live"},
		{"stale", Forecast{Stale: true}, "stale"},
		{"offline", Forecast{Offline: true}, "offline"},
		{"offline takes precedence over stale", Forecast{Offline: true, Stale: true}, "offline"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.f.dataState(); got != tc.want {
				t.Errorf("dataState() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestDataBadge(t *testing.T) {
	cases := []struct {
		name    string
		f       Forecast
		wantSub string
	}{
		{
			"offline",
			Forecast{Updated: "2026-12-18 06:00 UTC", Offline: true},
			"Offline",
		},
		{
			"stale",
			Forecast{Updated: "2026-12-18 07:30 UTC", Stale: true},
			"Stale",
		},
		{
			"live",
			Forecast{Updated: "2026-12-18 09:15 UTC"},
			"Live",
		},
		{
			"offline takes precedence over stale",
			Forecast{Updated: "2026-12-18 06:00 UTC", Offline: true, Stale: true},
			"Offline",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := &weather{Data: []Forecast{tc.f}}
			badge := w.dataBadge()
			if !strings.Contains(badge, tc.wantSub) {
				t.Errorf("dataBadge() = %q, want it to contain %q", badge, tc.wantSub)
			}
			if !strings.Contains(badge, tc.f.Updated) {
				t.Errorf("dataBadge() = %q, want it to contain Updated %q", badge, tc.f.Updated)
			}
		})
	}
}

func syntheticWeather() *weather {
	return &weather{
		Data: []Forecast{
			{City: City{Name: "Alpha"}},
			{City: City{Name: "Beta"}},
			{City: City{Name: "Gamma"}},
		},
		Hour:    23,
		Unit:    "C",
		Playing: true,
	}
}

func TestHandleKey(t *testing.T) {
	w := syntheticWeather()

	if !w.handleKey("right") {
		t.Error(`handleKey("right") = false, want true`)
	}
	if w.Hour != 0 {
		t.Errorf(`after handleKey("right") from 23: Hour = %d, want 0`, w.Hour)
	}

	if !w.handleKey("left") {
		t.Error(`handleKey("left") = false, want true`)
	}
	if w.Hour != 23 {
		t.Errorf(`after handleKey("left") from 0: Hour = %d, want 23`, w.Hour)
	}

	if !w.handleKey("home") {
		t.Error(`handleKey("home") = false, want true`)
	}
	if w.Hour != 0 {
		t.Errorf(`after handleKey("home"): Hour = %d, want 0`, w.Hour)
	}

	if !w.handleKey("end") {
		t.Error(`handleKey("end") = false, want true`)
	}
	if w.Hour != 23 {
		t.Errorf(`after handleKey("end"): Hour = %d, want 23`, w.Hour)
	}

	if !w.handleKey("down") {
		t.Error(`handleKey("down") = false, want true`)
	}
	if w.CityIdx != 2 {
		t.Errorf(`after handleKey("down") from city 0: CityIdx = %d, want 2 (wrap)`, w.CityIdx)
	}

	if !w.handleKey("u") {
		t.Error(`handleKey("u") = false, want true`)
	}
	if w.Unit != "F" {
		t.Errorf(`after handleKey("u") from "C": Unit = %q, want "F"`, w.Unit)
	}
	if !w.handleKey("u") {
		t.Error(`second handleKey("u") = false, want true`)
	}
	if w.Unit != "C" {
		t.Errorf(`after second handleKey("u"): Unit = %q, want "C"`, w.Unit)
	}

	if !w.handleKey("r") {
		t.Error(`handleKey("r") = false, want true`)
	}
	if !w.Reduced {
		t.Error(`after handleKey("r"): Reduced = false, want true`)
	}
	if w.Playing {
		t.Error(`after handleKey("r"): Playing = true, want false`)
	}

	hour, cityIdx, unit := w.Hour, w.CityIdx, w.Unit
	reduced, playing, animEpoch, status := w.Reduced, w.Playing, w.AnimEpoch, w.Status
	if w.handleKey("bogus") {
		t.Error(`handleKey("bogus") = true, want false`)
	}
	if w.Hour != hour || w.CityIdx != cityIdx || w.Unit != unit ||
		w.Reduced != reduced || w.Playing != playing ||
		w.AnimEpoch != animEpoch || w.Status != status {
		t.Errorf("handleKey(\"bogus\") changed state: Hour %d->%d CityIdx %d->%d Unit %q->%q Reduced %v->%v Playing %v->%v AnimEpoch %d->%d Status %q->%q",
			hour, w.Hour, cityIdx, w.CityIdx, unit, w.Unit,
			reduced, w.Reduced, playing, w.Playing, animEpoch, w.AnimEpoch, status, w.Status)
	}
}

func TestHandleKeyAliasesAndCase(t *testing.T) {
	w := syntheticWeather()
	w.Hour = 5

	if !w.handleKey("PageDown") {
		t.Error(`handleKey("PageDown") = false, want true`)
	}
	if w.Hour != 6 {
		t.Errorf(`after handleKey("PageDown"): Hour = %d, want 6`, w.Hour)
	}

	if !w.handleKey("PAGEUP") {
		t.Error(`handleKey("PAGEUP") = false, want true`)
	}
	if w.Hour != 5 {
		t.Errorf(`after handleKey("PAGEUP"): Hour = %d, want 5`, w.Hour)
	}

	if !w.handleKey("Up") {
		t.Error(`handleKey("Up") = false, want true`)
	}
	if w.CityIdx != 1 {
		t.Errorf(`after handleKey("Up"): CityIdx = %d, want 1`, w.CityIdx)
	}
}

func TestHandleKeySpace(t *testing.T) {
	w := syntheticWeather()
	if !w.Playing {
		t.Fatal("test setup: Playing = false, want true")
	}

	if !w.handleKey(" ") {
		t.Error(`handleKey(" ") = false, want true`)
	}
	if w.Playing {
		t.Error(`after handleKey(" "): Playing = true, want false`)
	}

	if !w.handleKey("space") {
		t.Error(`handleKey("space") = false, want true`)
	}
	if !w.Playing {
		t.Error(`after handleKey("space"): Playing = false, want true`)
	}

	w.Reduced = true
	if !w.handleKey(" ") {
		t.Error(`handleKey(" ") with Reduced = false, want true`)
	}
	if !w.Playing {
		t.Error(`handleKey(" ") with Reduced changed Playing to false, want unchanged (true)`)
	}
}
