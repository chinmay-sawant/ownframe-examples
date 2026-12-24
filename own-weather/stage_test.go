package main

import (
	"strings"
	"testing"
)

// The map view must take the stage's shape, or pins drift off their cities.
func TestMapViewMatchesStage(t *testing.T) {
	for _, aspect := range []float64{1.2, 1.8, 2, 2.5} {
		for _, zoom := range []float64{1, 2, 3} {
			_, _, vw, vh := mapView(zoom, 51.5, 0, aspect)
			if d := vw/vh - aspect; d > 1e-9 || d < -1e-9 {
				t.Fatalf("aspect %v zoom %v: view %vx%v", aspect, zoom, vw, vh)
			}
		}
	}
}

func TestStagesMeasuredAndRoomyLayout(t *testing.T) {
	w, err := newWeather()
	mustWeather(t, err)
	w.page.SetSize(2560, 1492)
	for range 3 {
		w.page.SetData(w)
		mustWeather(t, w.page.Redraw(t.Context()))
		mustWeather(t, w.page.Testing().Tick(t.Context()))
	}
	stage := weatherBox(t, w, "sun-stage")
	if !w.roomy() || w.sunStage[1] < 100 || stage.H < 100 {
		t.Fatalf("roomy=%v sunStage=%v box=%v", w.roomy(), w.sunStage, stage.H)
	}
	w.View = "aqi"
	for range 3 {
		w.page.SetData(w)
		mustWeather(t, w.page.Redraw(t.Context()))
		mustWeather(t, w.page.Testing().Tick(t.Context()))
	}
	if w.mapStage[0] <= svgMaxSide || !strings.Contains(aqiMapHTML(w, "london"), `class="world-svg"`) {
		t.Fatalf("mapStage=%v", w.mapStage)
	}
}
