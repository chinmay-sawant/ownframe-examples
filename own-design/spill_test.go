//go:build !js

package main

import (
	"strings"
	"testing"
)

func TestSpillingLayerDrawsWholeUnderMasks(t *testing.T) {
	s := openDesktop(t)
	if s.Spills() || len(s.Masks()) != 0 {
		t.Fatal("the starter poster sits inside its artboard")
	}
	s.insert("Circle", -54, 40)
	if !s.Spills() || len(s.Masks()) != 4 {
		t.Fatal("a circle over the edge should be masked, not clipped")
	}
	if !strings.Contains(s.BoardStyle(), "overflow:visible") {
		t.Fatal("the board must not clip the circle itself")
	}
	s.Layers[len(s.Layers)-1].X = 10
	if s.Spills() {
		t.Fatal("a layer back inside should restore the normal clip")
	}
}
