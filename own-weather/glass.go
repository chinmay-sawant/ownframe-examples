//go:build !js

package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

func parseHex(s string) (r, g, b int, ok bool) {
	s = strings.TrimPrefix(s, "#")
	if len(s) != 6 {
		return 0, 0, 0, false
	}
	vals := make([]int, 3)
	for i := 0; i < 3; i++ {
		v, err := strconv.ParseInt(s[i*2:i*2+2], 16, 32)
		if err != nil {
			return 0, 0, 0, false
		}
		vals[i] = int(v)
	}
	return vals[0], vals[1], vals[2], true
}

func luminance(s string) float64 {
	r, g, b, ok := parseHex(s)
	if !ok {
		return 0
	}
	lin := func(c int) float64 {
		x := float64(c) / 255
		if x <= 0.03928 {
			return x / 12.92
		}
		return math.Pow((x+0.055)/1.055, 2.4)
	}
	return 0.2126*lin(r) + 0.7152*lin(g) + 0.0722*lin(b)
}

func contrastRatio(a, b string) float64 {
	if _, _, _, ok := parseHex(a); !ok {
		return 1
	}
	if _, _, _, ok := parseHex(b); !ok {
		return 1
	}
	l1 := luminance(a)
	l2 := luminance(b)
	if l1 < l2 {
		l1, l2 = l2, l1
	}
	return (l1 + 0.05) / (l2 + 0.05)
}

func blendOver(fg string, alpha float64, bg string) string {
	fr, fgG, fb, okF := parseHex(fg)
	br, bgG, bb, okB := parseHex(bg)
	if !okF || !okB || math.IsNaN(alpha) || alpha < 0 || alpha > 1 {
		return bg
	}
	blend := func(f, b int) int {
		v := int(math.Round(alpha*float64(f) + (1-alpha)*float64(b)))
		if v < 0 {
			return 0
		}
		if v > 255 {
			return 255
		}
		return v
	}
	return fmt.Sprintf("#%02x%02x%02x", blend(fr, br), blend(fgG, bgG), blend(fb, bb))
}

const glassAlpha = 0.75

func glassOK() bool {
	scenes := []string{"#2f6fd0", "#87ceeb", "#603784", "#fb865c", "#2b3a67", "#050914", "#101a33", "#ffd93b", "#ffffff"}
	for _, scene := range scenes {
		blended := blendOver("#0a0a14", glassAlpha, scene)
		if contrastRatio("#ffffff", blended) < 4.5 {
			return false
		}
	}
	icyScenes := []string{"#87ceeb", "#ffffff", "#cfd8dc", "#ffd93b"}
	for _, scene := range icyScenes {
		blended := blendOver("#bee1ff", 0.38, scene)
		if contrastRatio("#0f2a44", blended) < 4.5 {
			return false
		}
	}
	return true
}

func glassCSS(w *weather) string {
	if strings.EqualFold(w.hourPoint().Condition, "snow") {
		return fmt.Sprintf(`.glass{background:rgba(10,10,20,%g);border:1px solid rgba(255,255,255,0.35);color:#ffffff}.hero .glass{background:rgba(190,225,255,0.38);backdrop-filter:blur(6px) saturate(1.5) refract(8px);border:1px solid rgba(255,255,255,0.65);color:#0f2a44;box-shadow:inset 0 1px 0 rgba(255,255,255,0.55)}`, glassAlpha)
	}
	return fmt.Sprintf(`.glass{background:rgba(10,10,20,%g);border:1px solid rgba(255,255,255,0.35);color:#ffffff}`, glassAlpha)
}
