//go:build !js

package main

import (
	"fmt"
	"math"
	"strings"
)

func windDirectionDeg(dir string) int {
	switch strings.ToUpper(strings.TrimSpace(dir)) {
	case "N":
		return 0
	case "NE":
		return 45
	case "E":
		return 90
	case "SE":
		return 135
	case "S":
		return 180
	case "SW":
		return 225
	case "W":
		return 270
	case "NW":
		return 315
	default:
		return 0
	}
}

func aqiCategory(aqi int) string {
	switch {
	case aqi <= 50:
		return "Good"
	case aqi <= 100:
		return "Moderate"
	case aqi <= 150:
		return "Unhealthy for sensitive groups"
	case aqi <= 200:
		return "Unhealthy"
	case aqi <= 300:
		return "Very unhealthy"
	default:
		return "Hazardous"
	}
}

func aqiAdvice(aqi int) string {
	switch {
	case aqi <= 50:
		return "Enjoy outdoors"
	case aqi <= 100:
		return "Fine for most"
	case aqi <= 150:
		return "Sensitive: ease off"
	default:
		return "Limit time outside"
	}
}

func uvCategory(uv float64) string {
	switch {
	case uv < 3:
		return "Low"
	case uv < 6:
		return "Moderate"
	case uv < 8:
		return "High"
	case uv < 11:
		return "Very high"
	default:
		return "Extreme"
	}
}

func dewPointC(tempC float64, humidity int) float64 {
	if humidity <= 0 {
		return tempC - 20
	}
	return tempC - float64(100-humidity)/5.0
}

func feelsLikeC(tempC, windKmh float64, humidity int) float64 {
	if tempC <= 10 && windKmh > 4.8 {
		// Standard wind chill approximation.
		v := math.Pow(windKmh, 0.16)
		return 13.12 + 0.6215*tempC - 11.37*v + 0.3965*tempC*v
	}
	if tempC >= 24 && humidity >= 40 {
		return tempC + float64(humidity-40)*0.05
	}
	return tempC
}

func cloudCoverPct(cond string) int {
	switch strings.ToLower(strings.TrimSpace(cond)) {
	case "clear":
		return 12
	case "cloudy":
		return 68
	case "fog":
		return 84
	case "rain":
		return 92
	case "snow":
		return 88
	case "storm":
		return 98
	default:
		return 35
	}
}

func visibilityKm(cond string, humidity int) float64 {
	switch strings.ToLower(strings.TrimSpace(cond)) {
	case "fog":
		return 1.8
	case "storm":
		return 4.5
	case "rain", "snow":
		return 7.2
	case "cloudy":
		return 14.0
	default:
		if humidity > 85 {
			return 12.0
		}
		return 18.0
	}
}

func pressureHPa(cond string, hour int) (int, string) {
	base := 1016
	trend := "Steady"
	switch strings.ToLower(strings.TrimSpace(cond)) {
	case "storm":
		base, trend = 998, "Falling"
	case "rain":
		base, trend = 1006, "Falling"
	case "snow":
		base, trend = 1009, "Steady"
	case "fog":
		base, trend = 1018, "Rising"
	case "clear":
		base, trend = 1020, "Rising"
	}
	return base + (hour%3 - 1), trend
}

func detailsHTML(w *weather) string {
	h := w.hourPoint()
	if h.Missing {
		return `<div class="details"><p>No reading for wind, humidity, UV or air quality at this hour.</p></div>`
	}
	tab := strings.ToLower(strings.TrimSpace(w.DetailTab))
	switch tab {
	case "atmosphere":
		dew := convertTemp(dewPointC(h.TempC, h.Humidity), w.Unit)
		feels := convertTemp(feelsLikeC(h.TempC, h.WindKmh, h.Humidity), w.Unit)
		press, trend := pressureHPa(h.Condition, h.Hour)
		vis := visibilityKm(h.Condition, h.Humidity)
		clouds := cloudCoverPct(h.Condition)
		return `<div class="details">` +
			fmt.Sprintf(`<div class="dtile"><span>Feels like</span><strong>%d°%s</strong></div>`, feels, w.Unit) +
			fmt.Sprintf(`<div class="dtile"><span>Dew point</span><strong>%d°%s</strong></div>`, dew, w.Unit) +
			fmt.Sprintf(`<div class="dtile"><span>Pressure</span><strong>%d hPa · %s</strong></div>`, press, trend) +
			fmt.Sprintf(`<div class="dtile"><span>Visibility</span><strong>%.1f km</strong></div>`, vis) +
			fmt.Sprintf(`<div class="dtile"><span>Cloud cover</span><strong>%d%%</strong></div>`, clouds) +
			fmt.Sprintf(`<div class="dtile"><span>Moon</span><strong>%s</strong></div>`, moonPhaseName(h.Hour)) +
			`</div>`
	case "air":
		// Find matching AQI city metrics if available, otherwise derive from hourly AQI.
		pm25 := float64(h.AQI) * 0.34
		pm10 := float64(h.AQI) * 0.72
		o3 := 24.0 + float64(h.AQI)*0.22
		no2 := 10.0 + float64(h.AQI)*0.18
		for _, c := range globalAQICities(w) {
			if c.ForecastIdx == w.CityIdx {
				pm25, pm10, o3, no2 = c.PM25, c.PM10, c.O3, c.NO2
				break
			}
		}
		return `<div class="details">` +
			fmt.Sprintf(`<div class="dtile"><span>US EPA AQI</span><strong>%d (%s)</strong></div>`, h.AQI, aqiCategory(h.AQI)) +
			fmt.Sprintf(`<div class="dtile"><span>PM2.5</span><strong>%.1f µg/m³</strong></div>`, pm25) +
			fmt.Sprintf(`<div class="dtile"><span>PM10</span><strong>%.1f µg/m³</strong></div>`, pm10) +
			fmt.Sprintf(`<div class="dtile"><span>Ozone (O3)</span><strong>%.1f ppb</strong></div>`, o3) +
			fmt.Sprintf(`<div class="dtile"><span>NO2</span><strong>%.1f ppb</strong></div>`, no2) +
			fmt.Sprintf(`<div class="dtile"><span>Health advice</span><strong>%s</strong></div>`, aqiAdvice(h.AQI)) +
			`</div>`
	default:
		dir := strings.ToUpper(strings.TrimSpace(h.WindDir))
		svg := fmt.Sprintf(`<svg width="14" height="14" viewBox="0 0 24 24" aria-hidden="true" style="vertical-align:-2px"><path d="M12 2 L20 21 L12 16 L4 21 Z" fill="#7dd3fc" transform="rotate(%d 12 12)"/></svg>`, windDirectionDeg(h.WindDir))
		return `<div class="details">` +
			fmt.Sprintf(`<div class="dtile"><span>Wind</span><strong>%s %s · %.0f km/h</strong></div>`, svg, dir, h.WindKmh) +
			fmt.Sprintf(`<div class="dtile"><span>Humidity</span><strong>Humidity: %d%%</strong></div>`, h.Humidity) +
			fmt.Sprintf(`<div class="dtile"><span>UV index</span><strong>UV index: %.0f (%s)</strong></div>`, h.UV, uvCategory(h.UV)) +
			fmt.Sprintf(`<div class="dtile"><span>Air quality</span><strong>Air quality: %d (%s)</strong></div>`, h.AQI, aqiCategory(h.AQI)) +
			fmt.Sprintf(`<div class="dtile"><span>Precipitation</span><strong>Precipitation: %.0f%%</strong></div>`, h.Precip) +
			fmt.Sprintf(`<div class="dtile"><span>Feels like</span><strong>%d°%s</strong></div>`, convertTemp(feelsLikeC(h.TempC, h.WindKmh, h.Humidity), w.Unit), w.Unit) +
			`</div>`
	}
}
