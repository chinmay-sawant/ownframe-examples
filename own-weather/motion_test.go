//go:build !js

package main

import (
	"strings"
	"testing"
)

func TestSetReduced(t *testing.T) {
	w := &weather{Playing: true, AnimEpoch: 3}
	w.setReduced(true)
	if !w.Reduced {
		t.Error("setReduced(true): Reduced = false, want true")
	}
	if w.Playing {
		t.Error("setReduced(true): Playing = true, want false")
	}
	if w.AnimEpoch != 4 {
		t.Errorf("setReduced(true): AnimEpoch = %d, want 4", w.AnimEpoch)
	}

	w2 := &weather{Reduced: true, Playing: false, AnimEpoch: 5}
	w2.setReduced(false)
	if w2.Reduced {
		t.Error("setReduced(false): Reduced = true, want false")
	}
	if w2.Playing {
		t.Error("setReduced(false): Playing = true, want false (unchanged)")
	}
	if w2.AnimEpoch != 6 {
		t.Errorf("setReduced(false): AnimEpoch = %d, want 6", w2.AnimEpoch)
	}
}

func TestAnimationsEnabled(t *testing.T) {
	w := &weather{}
	if !w.animationsEnabled() {
		t.Error("animationsEnabled with Reduced=false: got false, want true")
	}
	w.Reduced = true
	if w.animationsEnabled() {
		t.Error("animationsEnabled with Reduced=true: got true, want false")
	}
}

func TestOnSceneChange(t *testing.T) {
	w := &weather{Reduced: true, Playing: true, AnimEpoch: 2}
	w.onSceneChange()
	if w.AnimEpoch != 3 {
		t.Errorf("onSceneChange reduced: AnimEpoch = %d, want 3", w.AnimEpoch)
	}
	if w.Playing {
		t.Error("onSceneChange reduced: Playing = true, want false")
	}

	w2 := &weather{Reduced: false, Playing: true, AnimEpoch: 7}
	w2.onSceneChange()
	if w2.AnimEpoch != 8 {
		t.Errorf("onSceneChange not reduced: AnimEpoch = %d, want 8", w2.AnimEpoch)
	}
	if !w2.Playing {
		t.Error("onSceneChange not reduced: Playing = false, want true (untouched)")
	}
}

func TestMotionCSSReduced(t *testing.T) {
	reduced := motionCSS(&weather{Reduced: true})
	if !strings.Contains(reduced, "animation:none") {
		t.Error("motionCSS reduced: missing animation:none kill rule")
	}
	if !strings.Contains(reduced, ".scene *{animation:none!important;transition:none!important}") {
		t.Error("motionCSS reduced: missing full kill rule")
	}

	normal := motionCSS(&weather{Reduced: false})
	if strings.Contains(normal, "animation:none!important") {
		t.Error("motionCSS not reduced: contains animation:none!important kill rule")
	}
}

func TestMotionCSSKeyframes(t *testing.T) {
	css := motionCSS(&weather{})
	for _, name := range []string{"rain-fall", "snow-drift", "fog-slide", "lightning-flash", "twinkle"} {
		if !strings.Contains(css, "@keyframes "+name) {
			t.Errorf("motionCSS: missing @keyframes %s", name)
		}
	}
	if strings.Contains(css, "@keyframes spin-slow") {
		t.Error("motionCSS: must not define @keyframes spin-slow (owned by sky.go)")
	}
}
