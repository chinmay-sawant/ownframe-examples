//go:build !js

package main

import "strings"

func (f Forecast) dataState() string {
	if f.Offline {
		return "offline"
	}
	if f.Stale {
		return "stale"
	}
	return "live"
}

func (w *weather) dataBadge() string {
	f := w.forecast()
	switch f.dataState() {
	case "offline":
		return "Offline fixture · last update " + f.Updated
	case "stale":
		return "Stale · updated " + f.Updated
	default:
		return "Live · updated " + f.Updated
	}
}

func (w *weather) handleKey(key string) bool {
	switch strings.ToLower(key) {
	case "right", "pagedown":
		w.selectHour(w.Hour + 1)
		w.onSceneChange()
		return true
	case "left", "pageup":
		w.selectHour(w.Hour - 1)
		w.onSceneChange()
		return true
	case "up":
		w.selectCity(w.CityIdx + 1)
		w.onSceneChange()
		return true
	case "down":
		w.selectCity(w.CityIdx - 1)
		w.onSceneChange()
		return true
	case "home":
		w.selectHour(0)
		w.onSceneChange()
		return true
	case "end":
		w.selectHour(23)
		w.onSceneChange()
		return true
	case "u":
		if w.Unit == "C" {
			w.setUnit("F")
		} else {
			w.setUnit("C")
		}
		return true
	case "r":
		w.setReduced(!w.Reduced)
		return true
	case " ", "space":
		if !w.Reduced {
			w.Playing = !w.Playing
		}
		return true
	default:
		return false
	}
}
