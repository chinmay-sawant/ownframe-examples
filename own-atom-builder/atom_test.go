//go:build !js

package main

import "testing"

func TestElementData(t *testing.T) {
	stable := [maxZ]int{2, 2, 2, 1, 2, 2, 2, 3, 1, 3, 1, 3, 1, 3, 1, 4, 2, 3, 2, 5}
	for z := 1; z <= maxZ; z++ {
		n := 0
		for _, i := range elements[z-1].Iso {
			if i.Stable() {
				n++
			} else if i.Mode == "" {
				t.Errorf("%s-%d has no decay mode", elements[z-1].Symbol, i.A)
			}
			if i.A-z < 0 || i.A-z > maxN {
				t.Errorf("%s-%d is out of slider range", elements[z-1].Symbol, i.A)
			}
		}
		if n != stable[z-1] {
			t.Errorf("Z=%d: %d stable isotopes, want %d", z, n, stable[z-1])
		}
		if i, ok := isotope(z, commonNeutrons(z)); !ok || !i.Stable() {
			t.Errorf("Z=%d: common isotope is not stable", z)
		}
	}
}

func TestConfiguration(t *testing.T) {
	for e, want := range map[int]string{0: "", 1: "1s1", 10: "1s2 2s2 2p6", 19: "1s2 2s2 2p6 3s2 3p6 4s1", 20: "1s2 2s2 2p6 3s2 3p6 4s2"} {
		if got := configText(e); got != want {
			t.Errorf("e=%d: %q, want %q", e, got, want)
		}
	}
	for q, want := range map[int]string{0: "0", 1: "+", 2: "2+", -1: "−"} {
		if got := chargeText(q); got != want {
			t.Errorf("charge %d: %q", q, got)
		}
	}
}

func TestClicksAndDecay(t *testing.T) {
	a, err := newApp()
	if err != nil {
		t.Fatal(err)
	}
	click := func(id string) {
		t.Helper()
		if err := a.page.Redraw(t.Context()); err != nil {
			t.Fatal(err)
		}
		b, ok := a.page.BoxByID(id)
		if !ok {
			t.Fatal("missing box", id)
		}
		if err := a.page.Click(t.Context(), b.X+b.W/2, b.Y+b.H/2); err != nil {
			t.Fatal(err)
		}
	}
	click("preset-5") // carbon-14
	click("decay")
	if a.Z != 7 || a.N != 7 || a.E != 6 {
		t.Fatalf("C-14 decayed to Z=%d N=%d E=%d, want N-14+", a.Z, a.N, a.E)
	}
	click("inc-p")
	click("dec-e")
	click("el-20")
	click("iso-48")
	if a.Z != 20 || a.N != 28 || a.E != 20 {
		t.Fatalf("got Z=%d N=%d E=%d", a.Z, a.N, a.E)
	}
	click("view-cloud")
	click("reduced")
	if !a.Cloud || !a.Reduced {
		t.Fatal("toggles did not switch")
	}
	if err := a.page.Redraw(t.Context()); err != nil {
		t.Fatal(err)
	}
	if n := a.page.Probe().Motion().Active; n != 0 {
		t.Fatalf("%d animations still active with reduced motion", n)
	}
}
