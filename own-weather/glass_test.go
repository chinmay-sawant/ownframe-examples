//go:build !js

package main

import (
	"math"
	"strings"
	"testing"
)

func TestParseHex(t *testing.T) {
	r, g, b, ok := parseHex("#87b5e0")
	if !ok || r != 0x87 || g != 0xb5 || b != 0xe0 {
		t.Errorf("parseHex(#87b5e0) = %d,%d,%d,%v", r, g, b, ok)
	}
	r, g, b, ok = parseHex("87B5E0")
	if !ok || r != 0x87 || g != 0xb5 || b != 0xe0 {
		t.Errorf("parseHex(87B5E0) = %d,%d,%d,%v", r, g, b, ok)
	}
	for _, s := range []string{"", "#fff", "#87b5e", "#87b5e00", "#gggggg", "nothex", "##ffffff"} {
		if _, _, _, ok := parseHex(s); ok {
			t.Errorf("parseHex(%q) ok = true, want false", s)
		}
	}
}

func TestLuminance(t *testing.T) {
	if got := luminance("#ffffff"); math.Abs(got-1) > 0.001 {
		t.Errorf("luminance(white) = %v, want 1", got)
	}
	if got := luminance("#000000"); math.Abs(got) > 0.001 {
		t.Errorf("luminance(black) = %v, want 0", got)
	}
	if got := luminance("bogus"); got != 0 {
		t.Errorf("luminance(bogus) = %v, want 0", got)
	}
}

func TestContrastRatio(t *testing.T) {
	if got := contrastRatio("#000000", "#ffffff"); math.Abs(got-21) > 0.01 {
		t.Errorf("contrastRatio(black,white) = %v, want 21", got)
	}
	if got := contrastRatio("#ffffff", "#000000"); math.Abs(got-21) > 0.01 {
		t.Errorf("contrastRatio(white,black) = %v, want 21", got)
	}
	if got := contrastRatio("#87b5e0", "#87b5e0"); got != 1 {
		t.Errorf("contrastRatio(same) = %v, want 1", got)
	}
	for _, pair := range [][2]string{{"bogus", "#ffffff"}, {"#ffffff", "bogus"}, {"", ""}} {
		if got := contrastRatio(pair[0], pair[1]); got != 1 {
			t.Errorf("contrastRatio(%q,%q) = %v, want 1", pair[0], pair[1], got)
		}
	}
}

func TestBlendOver(t *testing.T) {
	if got := blendOver("#000000", 0, "#ffffff"); got != "#ffffff" {
		t.Errorf("blendOver alpha 0 = %q, want #ffffff", got)
	}
	if got := blendOver("#112233", 1, "#ffffff"); got != "#112233" {
		t.Errorf("blendOver alpha 1 = %q, want #112233", got)
	}
	if got := blendOver("#AABBCC", 1, "#ffffff"); got != "#aabbcc" {
		t.Errorf("blendOver alpha 1 uppercase = %q, want #aabbcc", got)
	}
	if got := blendOver("#000000", 0.5, "not-a-color"); got != "not-a-color" {
		t.Errorf("blendOver invalid bg = %q, want not-a-color", got)
	}
	if got := blendOver("bogus", 0.5, "#ffffff"); got != "#ffffff" {
		t.Errorf("blendOver invalid fg = %q, want #ffffff", got)
	}
}

func TestGlassOK(t *testing.T) {
	if !glassOK() {
		t.Error("glassOK() = false, want true")
	}
	// White is the brightest scene, so it is the binding case at glassAlpha.
	blended := blendOver("#0a0a14", glassAlpha, "#ffffff")
	if ratio := contrastRatio("#ffffff", blended); ratio < 4.5 {
		t.Errorf("white over white blend %s ratio = %v, want >= 4.5", blended, ratio)
	}
}

func TestGlassCSS(t *testing.T) {
	clear := &weather{Data: []Forecast{{Hours: []HourPoint{{Hour: 12, Condition: "clear"}}}}, Hour: 12}
	css := glassCSS(clear)
	if strings.Contains(css, "backdrop-filter") {
		t.Errorf("non-snow glassCSS must not contain backdrop-filter: %q", css)
	}
	if !strings.Contains(css, "rgba(10,10,20,0.75)") {
		t.Errorf("non-snow glassCSS missing rgba(10,10,20,0.75): %q", css)
	}
	if !strings.Contains(css, ".glass{") {
		t.Errorf("non-snow glassCSS missing .glass rule: %q", css)
	}

	snow := &weather{Data: []Forecast{{Hours: []HourPoint{{Hour: 12, Condition: "snow"}}}}, Hour: 12}
	css = glassCSS(snow)
	for _, want := range []string{
		"backdrop-filter:blur(6px) saturate(1.5) refract(8px)",
		"rgba(190,225,255,0.38)",
		"color:#0f2a44",
	} {
		if !strings.Contains(css, want) {
			t.Errorf("snow glassCSS missing %q: %q", want, css)
		}
	}
}
