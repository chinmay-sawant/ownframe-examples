//go:build !js

package main

func fixtures() []Forecast {
	return []Forecast{
		{
			City:    City{ID: "pune", Name: "Pune", TZ: "IST (UTC+5:30)", Sunrise: 365, Sunset: 1092},
			Updated: "2026-12-18 17:30 IST",
			Hours: []HourPoint{
				{Hour: 0, TempC: 17, Condition: "clear", Precip: 0, WindKmh: 8, WindDir: "W", Humidity: 55, UV: 0, AQI: 95},
				{Hour: 1, TempC: 16.5, Condition: "clear", Precip: 0, WindKmh: 7, WindDir: "NW", Humidity: 57, UV: 0, AQI: 88},
				{Hour: 2, TempC: 16, Condition: "clear", Precip: 0, WindKmh: 6, WindDir: "NW", Humidity: 60, UV: 0, AQI: 82},
				{Hour: 3, TempC: 15.5, Condition: "clear", Precip: 0, WindKmh: 5, WindDir: "N", Humidity: 62, UV: 0, AQI: 78},
				{Hour: 4, TempC: 15, Condition: "clear", Precip: 0, WindKmh: 5, WindDir: "N", Humidity: 64, UV: 0, AQI: 74},
				{Hour: 5, TempC: 14.5, Condition: "clear", Precip: 0, WindKmh: 6, WindDir: "NE", Humidity: 66, UV: 0, AQI: 70},
				{Hour: 6, TempC: 15.5, Condition: "clear", Precip: 0, WindKmh: 7, WindDir: "E", Humidity: 63, UV: 0, AQI: 72},
				{Hour: 7, TempC: 18, Condition: "clear", Precip: 0, WindKmh: 9, WindDir: "E", Humidity: 58, UV: 1.2, AQI: 76},
				{Hour: 8, TempC: 20, Condition: "clear", Precip: 0, WindKmh: 10, WindDir: "E", Humidity: 52, UV: 2.5, AQI: 84},
				{Hour: 9, TempC: 22, Condition: "clear", Precip: 0, WindKmh: 11, WindDir: "SE", Humidity: 48, UV: 4, AQI: 92},
				{Hour: 10, TempC: 24, Condition: "clear", Precip: 0, WindKmh: 12, WindDir: "SE", Humidity: 44, UV: 5.5, AQI: 100},
				{Hour: 11, TempC: 26, Condition: "cloudy", Precip: 0, WindKmh: 13, WindDir: "S", Humidity: 42, UV: 6.5, AQI: 108},
				{Hour: 12, TempC: 27.5, Condition: "cloudy", Precip: 0, WindKmh: 14, WindDir: "S", Humidity: 40, UV: 7.5, AQI: 115},
				{Hour: 13, TempC: 29, Condition: "cloudy", Precip: 5, WindKmh: 15, WindDir: "SW", Humidity: 38, UV: 8, AQI: 120},
				{Hour: 14, TempC: 0, Condition: "cloudy", Precip: 0, WindKmh: 12, WindDir: "SW", Humidity: 45, UV: 7, AQI: 118, Missing: true},
				{Hour: 15, TempC: 28, Condition: "cloudy", Precip: 10, WindKmh: 16, WindDir: "SW", Humidity: 42, UV: 6, AQI: 112},
				{Hour: 16, TempC: 26, Condition: "cloudy", Precip: 20, WindKmh: 18, WindDir: "W", Humidity: 48, UV: 4, AQI: 100},
				{Hour: 17, TempC: 24, Condition: "rain", Precip: 60, WindKmh: 22, WindDir: "W", Humidity: 62, UV: 1.5, AQI: 85},
				{Hour: 18, TempC: 22.5, Condition: "rain", Precip: 70, WindKmh: 24, WindDir: "W", Humidity: 68, UV: 0, AQI: 78},
				{Hour: 19, TempC: 21, Condition: "rain", Precip: 50, WindKmh: 20, WindDir: "NW", Humidity: 65, UV: 0, AQI: 72},
				{Hour: 20, TempC: 20, Condition: "cloudy", Precip: 20, WindKmh: 14, WindDir: "NW", Humidity: 58, UV: 0, AQI: 86},
				{Hour: 21, TempC: 19, Condition: "clear", Precip: 5, WindKmh: 10, WindDir: "NW", Humidity: 54, UV: 0, AQI: 90},
				{Hour: 22, TempC: 18, Condition: "clear", Precip: 0, WindKmh: 9, WindDir: "W", Humidity: 52, UV: 0, AQI: 93},
				{Hour: 23, TempC: 17.5, Condition: "clear", Precip: 0, WindKmh: 8, WindDir: "W", Humidity: 50, UV: 0, AQI: 96},
			},
			Days: []DayForecast{
				{Day: "Mon", HiC: 29, LoC: 16, Condition: "clear", Precip: 0},
				{Day: "Tue", HiC: 30, LoC: 17, Condition: "clear", Precip: 0},
				{Day: "Wed", HiC: 28, LoC: 16, Condition: "cloudy", Precip: 10},
				{Day: "Thu", HiC: 27, LoC: 17, Condition: "rain", Precip: 60},
				{Day: "Fri", HiC: 29, LoC: 18, Condition: "cloudy", Precip: 20},
				{Day: "Sat", HiC: 31, LoC: 18, Condition: "clear", Precip: 0},
				{Day: "Sun", HiC: 30, LoC: 17, Condition: "clear", Precip: 5},
			},
		},
		{
			City:    City{ID: "london", Name: "London", TZ: "GMT (UTC+0)", Sunrise: 480, Sunset: 960},
			Updated: "2026-12-18 16:00 GMT",
			Stale:   true,
			Hours: []HourPoint{
				{Hour: 0, TempC: 1, Condition: "snow", Precip: 70, WindKmh: 28, WindDir: "SW", Humidity: 88, UV: 0, AQI: 45},
				{Hour: 1, TempC: 0.5, Condition: "snow", Precip: 65, WindKmh: 26, WindDir: "SW", Humidity: 90, UV: 0, AQI: 42},
				{Hour: 2, TempC: 0, Condition: "snow", Precip: 60, WindKmh: 24, WindDir: "W", Humidity: 91, UV: 0, AQI: 40},
				{Hour: 3, TempC: 0, Condition: "fog", Precip: 10, WindKmh: 12, WindDir: "W", Humidity: 95, UV: 0, AQI: 38},
				{Hour: 4, TempC: -0.5, Condition: "fog", Precip: 5, WindKmh: 10, WindDir: "NW", Humidity: 96, UV: 0, AQI: 36},
				{Hour: 5, TempC: -1, Condition: "fog", Precip: 5, WindKmh: 8, WindDir: "NW", Humidity: 94, UV: 0, AQI: 35},
				{Hour: 6, TempC: -1, Condition: "cloudy", Precip: 10, WindKmh: 12, WindDir: "W", Humidity: 90, UV: 0, AQI: 38},
				{Hour: 7, TempC: -0.5, Condition: "fog", Precip: 15, WindKmh: 9, WindDir: "W", Humidity: 92, UV: 0, AQI: 40},
				{Hour: 8, TempC: 0, Condition: "rain", Precip: 40, WindKmh: 16, WindDir: "SW", Humidity: 85, UV: 0, AQI: 44},
				{Hour: 9, TempC: 1, Condition: "rain", Precip: 55, WindKmh: 20, WindDir: "SW", Humidity: 82, UV: 0.6, AQI: 48},
				{Hour: 10, TempC: 2, Condition: "cloudy", Precip: 30, WindKmh: 18, WindDir: "W", Humidity: 78, UV: 1, AQI: 52},
				{Hour: 11, TempC: 3, Condition: "rain", Precip: 45, WindKmh: 22, WindDir: "SW", Humidity: 76, UV: 1.4, AQI: 55},
				{Hour: 12, TempC: 3.5, Condition: "cloudy", Precip: 25, WindKmh: 20, WindDir: "W", Humidity: 74, UV: 1.8, AQI: 58},
				{Hour: 13, TempC: 4, Condition: "rain", Precip: 50, WindKmh: 24, WindDir: "SW", Humidity: 80, UV: 1.2, AQI: 55},
				{Hour: 14, TempC: 3.5, Condition: "fog", Precip: 20, WindKmh: 14, WindDir: "W", Humidity: 86, UV: 0.8, AQI: 50},
				{Hour: 15, TempC: 2.5, Condition: "rain", Precip: 60, WindKmh: 26, WindDir: "NW", Humidity: 88, UV: 0.4, AQI: 47},
				{Hour: 16, TempC: 2, Condition: "cloudy", Precip: 35, WindKmh: 20, WindDir: "NW", Humidity: 84, UV: 0, AQI: 45},
				{Hour: 17, TempC: 1.5, Condition: "snow", Precip: 65, WindKmh: 24, WindDir: "NW", Humidity: 90, UV: 0, AQI: 43},
				{Hour: 18, TempC: 1, Condition: "fog", Precip: 20, WindKmh: 16, WindDir: "N", Humidity: 93, UV: 0, AQI: 41},
				{Hour: 19, TempC: 0.5, Condition: "snow", Precip: 55, WindKmh: 22, WindDir: "N", Humidity: 89, UV: 0, AQI: 39},
				{Hour: 20, TempC: 0, Condition: "cloudy", Precip: 30, WindKmh: 18, WindDir: "NE", Humidity: 85, UV: 0, AQI: 38},
				{Hour: 21, TempC: 0, Condition: "fog", Precip: 10, WindKmh: 12, WindDir: "NE", Humidity: 91, UV: 0, AQI: 36},
				{Hour: 22, TempC: -0.5, Condition: "cloudy", Precip: 15, WindKmh: 14, WindDir: "E", Humidity: 88, UV: 0, AQI: 35},
				{Hour: 23, TempC: -0.5, Condition: "snow", Precip: 40, WindKmh: 16, WindDir: "E", Humidity: 87, UV: 0, AQI: 34},
			},
			Days: []DayForecast{
				{Day: "Mon", HiC: 4, LoC: 0, Condition: "snow", Precip: 70},
				{Day: "Tue", HiC: 3, LoC: -1, Condition: "fog", Precip: 20},
				{Day: "Wed", HiC: 5, LoC: 1, Condition: "snow", Precip: 60},
				{Day: "Thu", HiC: 2, LoC: -1, Condition: "cloudy", Precip: 30},
				{Day: "Fri", HiC: 4, LoC: 0, Condition: "rain", Precip: 55},
				{Day: "Sat", HiC: 3, LoC: -1, Condition: "fog", Precip: 15},
				{Day: "Sun", HiC: 5, LoC: 0, Condition: "cloudy", Precip: 25},
			},
		},
		{
			City:    City{ID: "reykjavik", Name: "Reykjavik", TZ: "GMT (UTC+0)", Sunrise: 660, Sunset: 780},
			Updated: "2026-12-18 09:00 GMT",
			Offline: true,
			Hours: []HourPoint{
				{Hour: 0, TempC: -1, Condition: "snow", Precip: 60, WindKmh: 32, WindDir: "NW", Humidity: 82, UV: 0, AQI: 28},
				{Hour: 1, TempC: -1.5, Condition: "snow", Precip: 55, WindKmh: 30, WindDir: "NW", Humidity: 84, UV: 0, AQI: 26},
				{Hour: 2, TempC: -2, Condition: "snow", Precip: 50, WindKmh: 28, WindDir: "N", Humidity: 85, UV: 0, AQI: 25},
				{Hour: 3, TempC: -2, Condition: "clear", Precip: 10, WindKmh: 22, WindDir: "N", Humidity: 78, UV: 0, AQI: 24},
				{Hour: 4, TempC: -2.5, Condition: "clear", Precip: 5, WindKmh: 20, WindDir: "N", Humidity: 76, UV: 0, AQI: 23},
				{Hour: 5, TempC: -3, Condition: "snow", Precip: 40, WindKmh: 24, WindDir: "NW", Humidity: 80, UV: 0, AQI: 24},
				{Hour: 6, TempC: -3, Condition: "clear", Precip: 5, WindKmh: 18, WindDir: "NW", Humidity: 74, UV: 0, AQI: 22},
				{Hour: 7, TempC: -2.5, Condition: "snow", Precip: 30, WindKmh: 20, WindDir: "NW", Humidity: 78, UV: 0, AQI: 22},
				{Hour: 8, TempC: -2, Condition: "cloudy", Precip: 15, WindKmh: 22, WindDir: "N", Humidity: 75, UV: 0, AQI: 24},
				{Hour: 9, TempC: -1.5, Condition: "snow", Precip: 35, WindKmh: 26, WindDir: "N", Humidity: 79, UV: 0, AQI: 26},
				{Hour: 10, TempC: -1, Condition: "cloudy", Precip: 20, WindKmh: 24, WindDir: "NW", Humidity: 77, UV: 0, AQI: 28},
				{Hour: 11, TempC: -0.5, Condition: "snow", Precip: 25, WindKmh: 20, WindDir: "NW", Humidity: 76, UV: 0, AQI: 30},
				{Hour: 12, TempC: 0, Condition: "clear", Precip: 5, WindKmh: 16, WindDir: "NW", Humidity: 70, UV: 0.3, AQI: 32},
				{Hour: 13, TempC: 0.5, Condition: "snow", Precip: 20, WindKmh: 18, WindDir: "W", Humidity: 74, UV: 0, AQI: 30},
				{Hour: 14, TempC: 0, Condition: "cloudy", Precip: 10, WindKmh: 20, WindDir: "W", Humidity: 72, UV: 0, AQI: 28},
				{Hour: 15, TempC: -0.5, Condition: "snow", Precip: 45, WindKmh: 26, WindDir: "W", Humidity: 80, UV: 0, AQI: 27},
				{Hour: 16, TempC: -1, Condition: "clear", Precip: 5, WindKmh: 22, WindDir: "NW", Humidity: 73, UV: 0, AQI: 26},
				{Hour: 17, TempC: -1.5, Condition: "snow", Precip: 50, WindKmh: 28, WindDir: "NW", Humidity: 82, UV: 0, AQI: 25},
				{Hour: 18, TempC: -2, Condition: "snow", Precip: 60, WindKmh: 30, WindDir: "N", Humidity: 84, UV: 0, AQI: 24},
				{Hour: 19, TempC: -2, Condition: "clear", Precip: 10, WindKmh: 24, WindDir: "N", Humidity: 78, UV: 0, AQI: 23},
				{Hour: 20, TempC: -2.5, Condition: "cloudy", Precip: 15, WindKmh: 22, WindDir: "NE", Humidity: 76, UV: 0, AQI: 22},
				{Hour: 21, TempC: -2, Condition: "snow", Precip: 35, WindKmh: 24, WindDir: "NE", Humidity: 79, UV: 0, AQI: 22},
				{Hour: 22, TempC: -1.5, Condition: "clear", Precip: 5, WindKmh: 20, WindDir: "E", Humidity: 75, UV: 0, AQI: 21},
				{Hour: 23, TempC: -1, Condition: "cloudy", Precip: 10, WindKmh: 18, WindDir: "E", Humidity: 73, UV: 0, AQI: 20},
			},
			Days: []DayForecast{
				{Day: "Mon", HiC: 0, LoC: -3, Condition: "snow", Precip: 60},
				{Day: "Tue", HiC: 1, LoC: -2, Condition: "clear", Precip: 10},
				{Day: "Wed", HiC: -1, LoC: -4, Condition: "snow", Precip: 50},
				{Day: "Thu", HiC: 0, LoC: -2, Condition: "cloudy", Precip: 20},
				{Day: "Fri", HiC: 1, LoC: -1, Condition: "snow", Precip: 40},
				{Day: "Sat", HiC: 0, LoC: -3, Condition: "clear", Precip: 5},
				{Day: "Sun", HiC: 0, LoC: -4, Condition: "snow", Precip: 55},
			},
		},
		snowCity(City{ID: "stockholm", Name: "Stockholm", TZ: "CET (UTC+1)", Sunrise: 524, Sunset: 889}, "2026-12-18 14:00 CET", -5, 22),
		snowCity(City{ID: "moscow", Name: "Moscow", TZ: "MSK (UTC+3)", Sunrise: 538, Sunset: 958}, "2026-12-18 15:00 MSK", -11, 64),
	}
}

// snowCity builds a winter fixture around a base temperature and AQI.
func snowCity(city City, updated string, baseC float64, aqi int) Forecast {
	conds := [...]string{"snow", "snow", "snow", "cloudy", "clear", "snow", "snow", "cloudy"}
	f := Forecast{City: city, Updated: updated}
	for h := 0; h < 24; h++ {
		c := conds[(h/2+len(city.ID))%len(conds)]
		precip := 10.0
		if c == "snow" {
			precip = float64(45 + h*7%40)
		}
		warm := float64(6-max(h-13, 13-h)/2) / 2
		f.Hours = append(f.Hours, HourPoint{Hour: h, TempC: baseC + warm, Condition: c, Precip: precip,
			WindKmh: float64(10 + h*5%18), WindDir: "N", Humidity: 78 + h%10, AQI: aqi + h%5})
	}
	for i, d := range []string{"Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"} {
		c := conds[(i+len(city.ID))%len(conds)]
		f.Days = append(f.Days, DayForecast{Day: d, HiC: baseC + float64(3+i%3), LoC: baseC - float64(i%4), Condition: c, Precip: float64(20 + i*9%50)})
	}
	return f
}
