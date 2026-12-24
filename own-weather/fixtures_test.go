//go:build !js

package main

import (
	"reflect"
	"testing"
)

func TestFixtures(t *testing.T) {
	data := fixtures()
	if len(data) != 5 {
		t.Fatalf("len(fixtures()) = %d, want 5", len(data))
	}

	wantNames := []string{"Pune", "London", "Reykjavik", "Stockholm", "Moscow"}
	wantTZ := []string{"IST (UTC+5:30)", "GMT (UTC+0)", "GMT (UTC+0)", "CET (UTC+1)", "MSK (UTC+3)"}
	wantSunrise := []int{365, 480, 660, 524, 538}
	wantSunset := []int{1092, 960, 780, 889, 958}
	wantUpdated := []string{"2026-12-18 17:30 IST", "2026-12-18 16:00 GMT", "2026-12-18 09:00 GMT", "2026-12-18 14:00 CET", "2026-12-18 15:00 MSK"}
	wantDays := []string{"Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"}

	validConditions := map[string]bool{
		"clear": true, "cloudy": true, "rain": true, "snow": true, "fog": true, "storm": true,
	}
	validDirs := map[string]bool{
		"N": true, "NE": true, "E": true, "SE": true, "S": true, "SW": true, "W": true, "NW": true,
	}

	for i, f := range data {
		if f.City.Name != wantNames[i] {
			t.Errorf("city %d name = %q, want %q", i, f.City.Name, wantNames[i])
		}
		if f.City.TZ != wantTZ[i] {
			t.Errorf("%s TZ = %q, want %q", f.City.Name, f.City.TZ, wantTZ[i])
		}
		if f.City.Sunrise != wantSunrise[i] {
			t.Errorf("%s Sunrise = %d, want %d", f.City.Name, f.City.Sunrise, wantSunrise[i])
		}
		if f.City.Sunset != wantSunset[i] {
			t.Errorf("%s Sunset = %d, want %d", f.City.Name, f.City.Sunset, wantSunset[i])
		}
		if f.Updated != wantUpdated[i] {
			t.Errorf("%s Updated = %q, want %q", f.City.Name, f.Updated, wantUpdated[i])
		}
		if len(f.Hours) != 24 {
			t.Fatalf("%s len(Hours) = %d, want 24", f.City.Name, len(f.Hours))
		}
		if len(f.Days) != 7 {
			t.Fatalf("%s len(Days) = %d, want 7", f.City.Name, len(f.Days))
		}
		for h, hp := range f.Hours {
			if hp.Hour != h {
				t.Errorf("%s Hours[%d].Hour = %d, want %d", f.City.Name, h, hp.Hour, h)
			}
			if !validConditions[hp.Condition] {
				t.Errorf("%s hour %d Condition = %q, not in vocabulary", f.City.Name, hp.Hour, hp.Condition)
			}
			if hp.Precip < 0 || hp.Precip > 100 {
				t.Errorf("%s hour %d Precip = %v, want 0..100", f.City.Name, hp.Hour, hp.Precip)
			}
			if hp.WindKmh < 0 || hp.WindKmh > 80 {
				t.Errorf("%s hour %d WindKmh = %v, want 0..80", f.City.Name, hp.Hour, hp.WindKmh)
			}
			if !validDirs[hp.WindDir] {
				t.Errorf("%s hour %d WindDir = %q, want 8-point compass", f.City.Name, hp.Hour, hp.WindDir)
			}
			if hp.Humidity < 10 || hp.Humidity > 100 {
				t.Errorf("%s hour %d Humidity = %d, want 10..100", f.City.Name, hp.Hour, hp.Humidity)
			}
			if hp.AQI < 20 || hp.AQI > 180 {
				t.Errorf("%s hour %d AQI = %d, want 20..180", f.City.Name, hp.Hour, hp.AQI)
			}
			if hp.UV < 0 || hp.UV > 8 {
				t.Errorf("%s hour %d UV = %v, want 0..8", f.City.Name, hp.Hour, hp.UV)
			}
			minutes := hp.Hour * 60
			if (minutes < f.City.Sunrise || minutes >= f.City.Sunset) && hp.UV != 0 {
				t.Errorf("%s hour %d UV = %v at night, want 0", f.City.Name, hp.Hour, hp.UV)
			}
		}
		for d, day := range f.Days {
			if day.Day != wantDays[d] {
				t.Errorf("%s Days[%d].Day = %q, want %q", f.City.Name, d, day.Day, wantDays[d])
			}
			if !validConditions[day.Condition] {
				t.Errorf("%s day %s Condition = %q, not in vocabulary", f.City.Name, day.Day, day.Condition)
			}
			if day.HiC <= day.LoC {
				t.Errorf("%s day %s HiC = %v, want > LoC %v", f.City.Name, day.Day, day.HiC, day.LoC)
			}
			if day.HiC > 42 {
				t.Errorf("%s day %s HiC = %v, want <= 42", f.City.Name, day.Day, day.HiC)
			}
			if day.Precip < 0 || day.Precip > 100 {
				t.Errorf("%s day %s Precip = %v, want 0..100", f.City.Name, day.Day, day.Precip)
			}
		}
	}

	// Pune sunrise/sunset exact.
	if data[0].City.Sunrise != 365 || data[0].City.Sunset != 1092 {
		t.Errorf("Pune sunrise/sunset = %d/%d, want 365/1092", data[0].City.Sunrise, data[0].City.Sunset)
	}
	// Pune has exactly one Missing hour, at hour 14.
	missing := 0
	for _, f := range data {
		for _, hp := range f.Hours {
			if hp.Missing {
				missing++
				if f.City.Name != "Pune" || hp.Hour != 14 {
					t.Errorf("Missing at %s hour %d, want only Pune hour 14", f.City.Name, hp.Hour)
				}
			}
		}
	}
	if missing != 1 {
		t.Errorf("total Missing hours = %d, want 1 (Pune hour 14)", missing)
	}
	if !data[0].Hours[14].Missing {
		t.Errorf("Pune hour 14 Missing = false, want true")
	}

	if data[0].Stale || data[0].Offline {
		t.Errorf("Pune Stale=%v Offline=%v, want live (false/false)", data[0].Stale, data[0].Offline)
	}
	if !data[1].Stale {
		t.Errorf("London Stale = false, want true")
	}
	if data[1].Offline {
		t.Errorf("London Offline = true, want false")
	}
	if !data[2].Offline {
		t.Errorf("Reykjavik Offline = false, want true")
	}
	if data[2].Stale {
		t.Errorf("Reykjavik Stale = true, want false")
	}

	if !reflect.DeepEqual(fixtures(), fixtures()) {
		t.Errorf("fixtures() is not deterministic: two calls differ")
	}
}
