//go:build !js

//nolint:mnd // the numbers are nuclide data.
package main

import (
	"fmt"
	"strings"
)

// Slider and button limits. Elements 1-20 are covered; Ca-49 needs 29 neutrons.
const (
	maxZ = 20
	maxN = 29
	maxE = 22
)

// Isotope is one nuclide. HalfLife is empty for a stable one.
type Isotope struct {
	A         int
	Abundance string // natural abundance, empty for trace or synthetic
	HalfLife  string
	Mode      string // "β−", "β+", "EC", "α" or "ββ"
}

func (i Isotope) Stable() bool { return i.HalfLife == "" }

// Element is one row of the first twenty of the periodic table.
type Element struct {
	Symbol, Name, Category, Color string
	Weight                        string // IUPAC standard atomic weight, abridged
	Fact                          string
	Iso                           []Isotope
}

func s(a int, abundance string) Isotope      { return Isotope{A: a, Abundance: abundance} }
func r(a int, halfLife, mode string) Isotope { return Isotope{A: a, HalfLife: halfLife, Mode: mode} }
func rn(a int, ab, hl, mode string) Isotope {
	return Isotope{A: a, Abundance: ab, HalfLife: hl, Mode: mode}
}

const (
	nonmetal  = "#4ade80"
	noble     = "#c084fc"
	alkali    = "#fb7185"
	alkaline  = "#fbbf24"
	metalloid = "#2dd4bf"
	halogen   = "#a3e635"
	metal     = "#60a5fa"
)

// elements is indexed by atomic number minus one.
//
//nolint:gochecknoglobals // read-only table.
var elements = [maxZ]Element{
	{"H", "Hydrogen", "Nonmetal", nonmetal, "1.008", "The most abundant element in the universe.",
		[]Isotope{s(1, "99.98%"), s(2, "0.02%"), r(3, "12.32 y", "β−")}},
	{"He", "Helium", "Noble gas", noble, "4.0026", "Found in the Sun's spectrum before it was found on Earth.",
		[]Isotope{s(3, "0.0002%"), s(4, "99.9998%"), r(6, "807 ms", "β−"), r(8, "119 ms", "β−")}},
	{"Li", "Lithium", "Alkali metal", alkali, "6.94", "The lightest metal; it floats on oil.",
		[]Isotope{s(6, "7.6%"), s(7, "92.4%"), r(8, "839 ms", "β−"), r(9, "178 ms", "β−")}},
	{"Be", "Beryllium", "Alkaline earth metal", alkaline, "9.0122", "Nearly transparent to X-rays.",
		[]Isotope{r(7, "53.2 d", "EC"), r(8, "8.2e-17 s", "α"), s(9, "100%"), r(10, "1.39 million y", "β−"), r(11, "13.8 s", "β−")}},
	{"B", "Boron", "Metalloid", metalloid, "10.81", "Boron-10 is a strong neutron absorber.",
		[]Isotope{r(8, "772 ms", "β+"), s(10, "19.9%"), s(11, "80.1%"), r(12, "20.2 ms", "β−"), r(13, "17.3 ms", "β−")}},
	{"C", "Carbon", "Nonmetal", nonmetal, "12.011", "Carbon-14 dates things that were once alive.",
		[]Isotope{r(10, "19.3 s", "β+"), r(11, "20.4 min", "β+"), s(12, "98.9%"), s(13, "1.1%"), r(14, "5,700 y", "β−"), r(15, "2.45 s", "β−")}},
	{"N", "Nitrogen", "Nonmetal", nonmetal, "14.007", "About 78% of the air you breathe.",
		[]Isotope{r(13, "9.97 min", "β+"), s(14, "99.6%"), s(15, "0.4%"), r(16, "7.13 s", "β−"), r(17, "4.17 s", "β−")}},
	{"O", "Oxygen", "Nonmetal", nonmetal, "15.999", "The most abundant element in Earth's crust.",
		[]Isotope{r(14, "70.6 s", "β+"), r(15, "122 s", "β+"), s(16, "99.76%"), s(17, "0.04%"), s(18, "0.20%"), r(19, "26.9 s", "β−"), r(20, "13.5 s", "β−")}},
	{"F", "Fluorine", "Halogen", halogen, "18.998", "The most electronegative element.",
		[]Isotope{r(17, "64.5 s", "β+"), r(18, "109.8 min", "β+"), s(19, "100%"), r(20, "11.1 s", "β−"), r(21, "4.16 s", "β−")}},
	{"Ne", "Neon", "Noble gas", noble, "20.180", "Glows orange-red in a discharge tube.",
		[]Isotope{r(18, "1.67 s", "β+"), r(19, "17.3 s", "β+"), s(20, "90.48%"), s(21, "0.27%"), s(22, "9.25%"), r(23, "37.2 s", "β−"), r(24, "3.38 min", "β−")}},
	{"Na", "Sodium", "Alkali metal", alkali, "22.990", "Gives street lamps their yellow light.",
		[]Isotope{r(21, "22.5 s", "β+"), r(22, "2.60 y", "β+"), s(23, "100%"), r(24, "15.0 h", "β−"), r(25, "59 s", "β−")}},
	{"Mg", "Magnesium", "Alkaline earth metal", alkaline, "24.305", "Sits at the centre of every chlorophyll molecule.",
		[]Isotope{r(22, "3.88 s", "β+"), r(23, "11.3 s", "β+"), s(24, "78.99%"), s(25, "10.00%"), s(26, "11.01%"), r(27, "9.46 min", "β−"), r(28, "20.9 h", "β−")}},
	{"Al", "Aluminium", "Post-transition metal", metal, "26.982", "The most abundant metal in Earth's crust.",
		[]Isotope{r(25, "7.18 s", "β+"), r(26, "717,000 y", "β+"), s(27, "100%"), r(28, "2.24 min", "β−"), r(29, "6.56 min", "β−")}},
	{"Si", "Silicon", "Metalloid", metalloid, "28.085", "The base material of most computer chips.",
		[]Isotope{r(26, "2.25 s", "β+"), r(27, "4.15 s", "β+"), s(28, "92.22%"), s(29, "4.69%"), s(30, "3.09%"), r(31, "157 min", "β−"), r(32, "153 y", "β−")}},
	{"P", "Phosphorus", "Nonmetal", nonmetal, "30.974", "Part of the backbone of DNA.",
		[]Isotope{r(29, "4.14 s", "β+"), r(30, "2.50 min", "β+"), s(31, "100%"), r(32, "14.3 d", "β−"), r(33, "25.3 d", "β−")}},
	{"S", "Sulfur", "Nonmetal", nonmetal, "32.06", "Its compounds give rotten eggs their smell.",
		[]Isotope{r(30, "1.18 s", "β+"), r(31, "2.55 s", "β+"), s(32, "94.99%"), s(33, "0.75%"), s(34, "4.25%"), r(35, "87.4 d", "β−"), s(36, "0.01%"), r(37, "5.05 min", "β−"), r(38, "170 min", "β−")}},
	{"Cl", "Chlorine", "Halogen", halogen, "35.45", "Half of ordinary table salt.",
		[]Isotope{r(33, "2.51 s", "β+"), r(34, "1.53 s", "β+"), s(35, "75.76%"), r(36, "301,000 y", "β−"), s(37, "24.24%"), r(38, "37.2 min", "β−"), r(39, "56 min", "β−")}},
	{"Ar", "Argon", "Noble gas", noble, "39.95", "Nearly 1% of the atmosphere.",
		[]Isotope{r(35, "1.78 s", "β+"), s(36, "0.33%"), r(37, "35.0 d", "EC"), s(38, "0.06%"), r(39, "268 y", "β−"), s(40, "99.60%"), r(41, "110 min", "β−"), r(42, "32.9 y", "β−")}},
	{"K", "Potassium", "Alkali metal", alkali, "39.098", "Natural potassium-40 makes bananas faintly radioactive.",
		[]Isotope{r(37, "1.24 s", "β+"), r(38, "7.64 min", "β+"), s(39, "93.26%"), rn(40, "0.012%", "1.25 billion y", "β−"), s(41, "6.73%"), r(42, "12.4 h", "β−"), r(43, "22.3 h", "β−")}},
	{"Ca", "Calcium", "Alkaline earth metal", alkaline, "40.078", "The most abundant metal in the human body.",
		[]Isotope{r(39, "861 ms", "β+"), s(40, "96.94%"), r(41, "99,400 y", "EC"), s(42, "0.65%"), s(43, "0.14%"), s(44, "2.09%"), r(45, "163 d", "β−"), s(46, "0.004%"), r(47, "4.54 d", "β−"), rn(48, "0.19%", "6e19 y", "ββ"), r(49, "8.72 min", "β−")}},
}

func isotope(z, n int) (Isotope, bool) {
	for _, i := range elements[z-1].Iso {
		if i.A == z+n {
			return i, true
		}
	}
	return Isotope{}, false
}

// commonNeutrons is the neutron count of the most abundant isotope.
func commonNeutrons(z int) int {
	return [maxZ]int{0, 2, 4, 5, 6, 6, 7, 8, 10, 10, 12, 12, 14, 14, 16, 16, 18, 22, 20, 20}[z-1]
}

// decay returns the particle counts after one decay of the nuclide, and false
// when it is stable or the product is outside the covered elements.
func decay(z, n, e int) (nz, nn, ne int, ok bool) {
	iso, found := isotope(z, n)
	if !found || iso.Stable() {
		return z, n, e, false
	}
	nz, nn, ne = z, n, e
	switch iso.Mode {
	case "β−":
		nz, nn = z+1, n-1
	case "β+":
		nz, nn = z-1, n+1
	case "EC":
		nz, nn, ne = z-1, n+1, max(e-1, 0)
	case "α": // only Be-8, which splits into two He-4; follow one of them.
		nz, nn, ne = z-2, n-2, min(e, 2)
	case "ββ":
		nz, nn = z+2, n-2
	}
	if nz < 1 || nz > maxZ {
		return z, n, e, false
	}
	return nz, nn, ne, true
}

// Subshell is one filled entry of an electron configuration.
type Subshell struct {
	N     int
	L     byte
	Count int
}

// configuration fills e electrons in aufbau order, which holds for every
// neutral atom and common ion of the first twenty elements.
func configuration(e int) []Subshell {
	var out []Subshell
	for _, sub := range []Subshell{{1, 's', 2}, {2, 's', 2}, {2, 'p', 6}, {3, 's', 2}, {3, 'p', 6}, {4, 's', 2}, {3, 'd', 10}} {
		if e <= 0 {
			break
		}
		sub.Count = min(sub.Count, e)
		e -= sub.Count
		out = append(out, sub)
	}
	return out
}

// shells counts electrons per principal shell, K first.
func shells(e int) []int {
	var out []int
	for _, sub := range configuration(e) {
		for len(out) < sub.N {
			out = append(out, 0)
		}
		out[sub.N-1] += sub.Count
	}
	return out
}

func configText(e int) string {
	var parts []string
	for _, sub := range configuration(e) {
		parts = append(parts, fmt.Sprintf("%d%c%d", sub.N, sub.L, sub.Count))
	}
	return strings.Join(parts, " ")
}

// chargeText writes an ion charge the way chemistry does: "2+", "−", "0".
func chargeText(q int) string {
	sign := "+"
	if q < 0 {
		sign, q = "−", -q
	}
	switch q {
	case 0:
		return "0"
	case 1:
		return sign
	}
	return fmt.Sprintf("%d%s", q, sign)
}
