//go:build !js

package main

import (
	"fmt"
	"time"

	"github.com/chinmay-sawant/ownframe"
)

// City is a forecast location. Sunrise and Sunset are minutes after midnight local time.
type City struct {
	ID, Name, TZ    string
	Sunrise, Sunset int
}

// HourPoint is one hourly reading. Missing marks a missing sensor reading.
type HourPoint struct {
	Hour                int
	TempC               float64
	Condition           string
	Precip, WindKmh, UV float64
	WindDir             string
	Humidity, AQI       int
	Missing             bool
}

// DayForecast is one daily summary row.
type DayForecast struct {
	Day       string
	HiC, LoC  float64
	Condition string
	Precip    float64
}

// Forecast is the full fixture for one city.
type Forecast struct {
	City           City
	Hours          []HourPoint
	Days           []DayForecast
	Updated        string
	Stale, Offline bool
}

// weather is the OwnWeather app state. Agent-owned logic lives in
// fixtures.go, convert.go, sky.go, conditions.go, motion.go, charts.go,
// details.go, glass.go, scenes.go and input.go. This file, main.go and
// weather.html are owned by the integrator and must not be edited by agents.
type weather struct {
	page           *ownframe.Page
	Data           []Forecast
	CityIdx        int
	Hour           int
	Unit           string // "C" or "F"
	Reduced        bool
	Playing        bool
	AnimEpoch      int
	Status         string
	SidebarOpen    bool
	View           string // "weather" or "aqi"
	DetailTab      string // "overview", "atmosphere", "air"
	SelectedAQI    string
	HoveredAQI     string
	AQILayer       string // "aqi", "pm25", "o3"
	MapZoom        float64
	AppZoom        int // percent: 70..150, default 100
	ctrlDown       bool
	closingAt      time.Time  // sidebar slide-out start
	mapStage       [2]float64 // measured stage sizes, CSS px
	sunStage       [2]float64
	viewH          int
	draggingSlider bool
	dragMoved      bool
	dragX          float64
	dragTrackX     float64
	dragTrackW     float64
	sliderPct      float64
	tweenActive    bool
	tweenFrom      float64
	tweenTo        float64
	tweenStart     time.Time
	tweenDur       time.Duration
	PrevSkyPhase   string
	PrevHour       int
	PrevTimeMin    float64
	HasPrevTime    bool
	PrevCondition  string
}

func (w *weather) forecast() Forecast {
	if len(w.Data) == 0 {
		return Forecast{}
	}
	i := w.CityIdx
	if i < 0 || i >= len(w.Data) {
		i = 0
	}
	return w.Data[i]
}

func (w *weather) hourPoint() HourPoint {
	f := w.forecast()
	if len(f.Hours) == 0 {
		return HourPoint{}
	}
	h := normalizeHour(w.Hour)
	if h >= len(f.Hours) {
		h = len(f.Hours) - 1
	}
	return f.Hours[h]
}

func fmtHour(minutes int) string {
	minutes = ((minutes % 1440) + 1440) % 1440
	return fmt.Sprintf("%02d:%02d", minutes/60, minutes%60)
}
