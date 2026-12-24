//nolint:mnd // drawing, CSS and toy-model values read best inline
package main

import (
	"math"
	"math/rand/v2"
)

// An illustrative event model, not a physics simulation: the masses, rates and
// track shapes are chosen to look right and to make the peaks visible.

const (
	minEnergy, maxEnergy = 20.0, 200.0 // collision energy √s, GeV
	maxField             = 4.0         // tesla

	zMass, zWidth = 91.0, 2.5
	hMass, hWidth = 125.0, 1.8
	// Rates are wildly enhanced compared with nature so the peaks show up.
	zRate, hRate = 0.40, 0.18

	histBins  = 50
	histWidth = maxEnergy / histBins

	maxTracks     = 48
	curvePerTesla = 3.0           // curvature (1/detector radius) per T per unit charge at 1 GeV
	maxSweep      = 1.7 * math.Pi // a looping track stops short of closing on itself

	continuumFloor = 8.0
	continuumMean  = 30.0
)

// Track kinds, shared with scene.kage.
const (
	kindMuon = iota
	kindElectron
	kindHadron
	kindPhoton
	kindNeutral
)

// kindReach is how far out each kind gets, in detector radii.
var kindReach = [...]float64{kindMuon: 1.0, kindElectron: 0.62, kindHadron: 0.84, kindPhoton: 0.62, kindNeutral: 0.84} //nolint:gochecknoglobals // constant table

type track struct {
	theta, pt float64
	charge    int
	kind      int
}

type event struct {
	mass   float64
	label  string
	tracks []track
}

// arc returns the track's signed curvature in a field of b tesla and its path
// length inside the detector, both in detector radii.
func (t track) arc(b float64) (kappa, length float64) {
	kappa = float64(t.charge) * b * curvePerTesla / t.pt
	reach := kindReach[t.kind]
	k := math.Abs(kappa)
	switch {
	case k < 1e-6:
		return 0, reach
	case k*reach < 2: //nolint:mnd // the chord 2/k is the circle's diameter
		return kappa, 2 * math.Asin(k*reach/2) / k
	default:
		return kappa, maxSweep / k
	}
}

// drawMass picks the invariant mass of one collision at energy sqrtS.
func drawMass(r *rand.Rand, sqrtS float64) (float64, string) {
	p := r.Float64()
	switch {
	case sqrtS >= hMass && p < hRate:
		return hMass + r.NormFloat64()*hWidth, "H → γγ"
	case sqrtS >= zMass && p < hRate+zRate:
		return zMass + r.NormFloat64()*zWidth, "Z → μ⁺μ⁻"
	}
	m := continuumFloor + r.ExpFloat64()*continuumMean
	if m > sqrtS {
		m = continuumFloor + r.Float64()*(sqrtS-continuumFloor)
	}
	return m, "background"
}

func generate(r *rand.Rand, sqrtS float64) event {
	m, label := drawMass(r, sqrtS)
	ev := event{mass: m, label: label}
	axis := r.Float64() * 2 * math.Pi
	half := func(i int) float64 { return axis + float64(i)*math.Pi + r.NormFloat64()*0.08 }
	switch label {
	case "H → γγ":
		for i := range 2 {
			ev.tracks = append(ev.tracks, track{theta: half(i), pt: m / 2, kind: kindPhoton})
		}
	case "Z → μ⁺μ⁻":
		ev.tracks = append(ev.tracks,
			track{theta: half(0), pt: m / 2, charge: 1, kind: kindMuon},
			track{theta: half(1), pt: m / 2, charge: -1, kind: kindMuon})
	}
	// The rest of the event: two loose jets of soft particles.
	n := min(8+int(sqrtS/7)+r.IntN(5), maxTracks-len(ev.tracks))
	jet := r.Float64() * 2 * math.Pi
	for i := range n {
		t := track{
			theta: jet + float64(i%2)*math.Pi + r.NormFloat64()*0.55,
			pt:    1.2 + r.ExpFloat64()*sqrtS/25,
			kind:  kindHadron,
		}
		switch p := r.Float64(); {
		case p < 0.12:
			t.kind = kindElectron
		case p < 0.24:
			t.kind = kindNeutral
		case p < 0.34:
			t.kind = kindPhoton
		}
		if t.kind == kindHadron || t.kind == kindElectron {
			t.charge = 1 - 2*r.IntN(2)
		}
		ev.tracks = append(ev.tracks, t)
	}
	return ev
}

func histBin(mass float64) int {
	return max(0, min(histBins-1, int(mass/histWidth)))
}
