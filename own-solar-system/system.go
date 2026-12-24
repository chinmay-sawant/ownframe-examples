//go:build !js

//nolint:mnd // reason: fact-sheet data; naming each would hide it.
package main

import (
	"math"
	"time"
)

// body is the Sun or a planet. The numbers are NASA fact-sheet values, rounded;
// moon counts are the confirmed counts as of 2025.
type body struct {
	ID, Name, Kind string
	DiameterKM     float64
	DistanceMKM    float64 // mean distance from the Sun, million km
	PeriodDays     float64 // sidereal year
	Longitude      float64 // mean longitude at J2000, degrees
	Day, Temp      string
	Gravity        float64 // m/s²
	Moons          int
	Fact           string
	Light, Dark    string
}

const (
	earthKM = 12756.0
	auMKM   = 149.6
)

// bodies lists the Sun first, then the planets outward.
var bodies = []body{ //nolint:gochecknoglobals // reason: read-only planet fact table.
	{"sun", "Sun", "G-type main-sequence star", 1392700, 0, 0, 0, "25 days (equator)", "5,500 °C surface", 274, 0,
		"The Sun holds 99.8% of all the mass in the solar system.", "#fff3b0", "#ff8a1f"},
	{"mercury", "Mercury", "Rocky planet", 4879, 57.9, 87.97, 252.25, "176 days", "167 °C mean", 3.7, 0,
		"One solar day on Mercury lasts two Mercury years.", "#d9d2c7", "#5f584f"},
	{"venus", "Venus", "Rocky planet", 12104, 108.2, 224.70, 181.98, "117 days", "464 °C mean", 8.9, 0,
		"Venus spins backwards, and it is the hottest planet.", "#ffe6ae", "#a8651f"},
	{"earth", "Earth", "Rocky planet", 12756, 149.6, 365.26, 100.46, "24 hours", "15 °C mean", 9.8, 1,
		"The only world known to hold liquid water on its surface.", "#8fd3ff", "#103a8a"},
	{"mars", "Mars", "Rocky planet", 6792, 228.0, 686.98, 355.45, "24.7 hours", "-65 °C mean", 3.7, 2,
		"Olympus Mons on Mars is about 22 km high.", "#ff9d6c", "#86280f"},
	{"jupiter", "Jupiter", "Gas giant", 142984, 778.5, 4332.6, 34.40, "9.9 hours", "-110 °C (1 bar)", 23.1, 97,
		"The Great Red Spot is a storm wider than Earth.", "#f6dcb8", "#8a5a3a"},
	{"saturn", "Saturn", "Gas giant", 120536, 1432.0, 10759, 49.94, "10.7 hours", "-140 °C (1 bar)", 9.0, 274,
		"Saturn's average density is lower than that of water.", "#ffeab5", "#98763c"},
	{"uranus", "Uranus", "Ice giant", 51118, 2867.0, 30687, 313.23, "17.2 hours", "-195 °C (1 bar)", 8.7, 29,
		"Uranus is tipped about 98°, so it rolls around the Sun on its side.", "#c5f6f4", "#2f8b95"},
	{"neptune", "Neptune", "Ice giant", 49528, 4515.0, 60190, 304.88, "16.1 hours", "-200 °C (1 bar)", 11.0, 16,
		"Winds on Neptune pass 2,000 km/h.", "#84a9ff", "#1b2f91"},
}

// orbitShare compresses each planet's distance into a share of the outer orbit,
// and sizePx is its drawn diameter on a 900px tall stage. Neither is to scale.
var (
	orbitShare = []float64{0, .17, .27, .37, .47, .62, .74, .87, 1} //nolint:gochecknoglobals // reason: read-only drawing table.
	sizePx     = []float64{78, 15, 22, 24, 19, 54, 46, 34, 33}      //nolint:gochecknoglobals // reason: read-only drawing table.
)

var j2000 = time.Date(2000, 1, 1, 12, 0, 0, 0, time.UTC) //nolint:gochecknoglobals // reason: astronomical epoch; Go has no time constants.

func daysSinceJ2000(t time.Time) float64 { return t.Sub(j2000).Hours() / 24 }

func dateOf(days float64) time.Time {
	return j2000.Add(time.Duration(days * 24 * float64(time.Hour)))
}

// turn is the fraction of an orbit (0..1) that body i has covered on a day,
// using a circular orbit and its mean longitude.
func turn(i int, days float64) float64 {
	if i == 0 {
		return 0
	}
	f := bodies[i].Longitude/360 + days/bodies[i].PeriodDays
	return f - math.Floor(f)
}

func indexOf(id string) int {
	for i, b := range bodies {
		if b.ID == id {
			return i
		}
	}
	return -1
}
