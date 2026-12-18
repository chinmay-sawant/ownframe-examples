//go:build !js

package main

import (
	"fmt"
	"math"
	"strings"
)

func normalizeHour(h int) int {
	return ((h % 24) + 24) % 24
}

func convertTemp(c float64, unit string) int {
	if unit == "F" {
		return int(math.Round(c*9/5 + 32))
	}
	return int(math.Round(c))
}

func (w *weather) selectCity(i int) {
	n := len(w.Data)
	if n == 0 {
		w.CityIdx = 0
		return
	}
	w.CityIdx = ((i % n) + n) % n
}

func (w *weather) selectHour(h int) {
	w.Hour = normalizeHour(h)
}

func (w *weather) setUnit(u string) {
	switch strings.ToUpper(u) {
	case "C", "F":
		w.Unit = strings.ToUpper(u)
	}
}

func (f Forecast) at(hour int) HourPoint {
	if len(f.Hours) == 0 {
		return HourPoint{}
	}
	h := normalizeHour(hour)
	if h >= len(f.Hours) {
		h = len(f.Hours) - 1
	}
	return f.Hours[h]
}

func (h HourPoint) tempText(unit string) string {
	if h.Missing {
		return "—"
	}
	return fmt.Sprintf("%d°", convertTemp(h.TempC, unit))
}
