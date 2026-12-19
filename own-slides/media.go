//go:build !js

package main

import (
	"bytes"
	"encoding/base64"
	"errors"
	"fmt"
	"image"
	"image/color"
	_ "image/jpeg"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"strings"
)

const (
	maxImageBytes  = 4 * 1024 * 1024 // 4 MiB limit
	maxImagePixels = 16_000_000      // 16 MP limit
)

// encodeImageDataURI validates raw PNG or JPEG bytes and encodes them as a data URI.
func encodeImageDataURI(raw []byte) (string, int, int, error) {
	if len(raw) == 0 {
		return "", 0, 0, errors.New("empty image data")
	}
	if len(raw) > maxImageBytes {
		return "", 0, 0, fmt.Errorf("image exceeds %d MiB limit", maxImageBytes/(1024*1024))
	}
	cfg, format, err := image.DecodeConfig(bytes.NewReader(raw))
	if err != nil {
		return "", 0, 0, fmt.Errorf("unsupported image format: %w", err)
	}
	if format != "png" && format != "jpeg" {
		return "", 0, 0, fmt.Errorf("only PNG and JPEG are supported, got %s", format)
	}
	if cfg.Width <= 0 || cfg.Height <= 0 || cfg.Width*cfg.Height > maxImagePixels {
		return "", 0, 0, fmt.Errorf("invalid image dimensions: %dx%d", cfg.Width, cfg.Height)
	}
	mime := "image/" + format
	uri := "data:" + mime + ";base64," + base64.StdEncoding.EncodeToString(raw)
	return uri, cfg.Width, cfg.Height, nil
}

// loadImageFile reads a PNG or JPEG from disk and returns a validated data URI.
func loadImageFile(path string) (string, int, int, error) {
	clean := filepath.Clean(path)
	raw, err := os.ReadFile(clean)
	if err != nil {
		return "", 0, 0, err
	}
	return encodeImageDataURI(raw)
}

// generateDefaultLogoPNG renders a crisp geometric brand logo PNG in memory
// so every starter deck ships with real embedded PNG logo art by default.
func generateDefaultLogoPNG(primaryHex, accentHex string) string {
	const sz = 128
	img := image.NewNRGBA(image.Rect(0, 0, sz, sz))
	p := parseHexColor(primaryHex, color.NRGBA{R: 99, G: 102, B: 241, A: 255})
	a := parseHexColor(accentHex, color.NRGBA{R: 56, G: 189, B: 248, A: 255})

	cx, cy := float64(sz)/2, float64(sz)/2
	for y := 0; y < sz; y++ {
		for x := 0; x < sz; x++ {
			dx := float64(x) - cx
			dy := float64(y) - cy
			r := math.Hypot(dx, dy)
			// Rounded diamond/badge background
			if r <= 56 {
				t := float64(x+y) / float64(2*sz)
				col := lerpColor(p, a, t)
				if r > 53 {
					// subtle anti-aliased edge
					col.A = uint8(math.Max(0, math.Min(255, (56-r)/3*255)))
				}
				img.SetNRGBA(x, y, col)
			}
			// Cutout sleek tilted frame bars resembling slides
			if x >= 34 && x <= 84 && y >= 38 && y <= 76 {
				if (x >= 34 && x <= 40) || (y >= 38 && y <= 44) || (x >= 78 && x <= 84) || (y >= 70 && y <= 76) {
					img.SetNRGBA(x, y, color.NRGBA{R: 255, G: 255, B: 255, A: 235})
				}
			}
			if x >= 44 && x <= 94 && y >= 50 && y <= 88 {
				if (x >= 44 && x <= 50) || (y >= 50 && y <= 56) || (x >= 88 && x <= 94) || (y >= 82 && y <= 88) {
					img.SetNRGBA(x, y, color.NRGBA{R: 255, G: 255, B: 255, A: 255})
				}
			}
		}
	}
	var buf bytes.Buffer
	_ = png.Encode(&buf, img)
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(buf.Bytes())
}

// generateHeroFramePNG builds a smooth gradient visual PNG frame used as default
// hero artwork inside Title and Split slide templates.
func generateHeroFramePNG(c1Hex, c2Hex, c3Hex string) string {
	const w, h = 420, 320
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	c1 := parseHexColor(c1Hex, color.NRGBA{R: 30, G: 41, B: 59, A: 255})
	c2 := parseHexColor(c2Hex, color.NRGBA{R: 99, G: 102, B: 241, A: 255})
	c3 := parseHexColor(c3Hex, color.NRGBA{R: 236, G: 72, B: 153, A: 255})

	for y := 0; y < h; y++ {
		fy := float64(y) / float64(h-1)
		for x := 0; x < w; x++ {
			fx := float64(x) / float64(w-1)
			// A setting sun behind layered ridgelines, tinted by the deck palette.
			base := lerpColor(c1, c2, fy)
			dist := math.Hypot((fx-.57)*w/h, fy-.38)
			base = lerpColor(base, c3, .65*math.Exp(-4*dist))
			if dist < .175 {
				base = lerpColor(color.NRGBA{255, 250, 229, 255}, c3, fy)
			}
			for layer := 0; layer < 6; layer++ {
				n := float64(layer)
				ridge := .47 + .078*n + .086*math.Sin(6*fx+2*n) + .025*math.Cos(14*fx+n)
				if fy > ridge {
					base = lerpColor(c2, c1, .16*n+.12*(fy-ridge))
					if layer == 0 {
						base = lerpColor(base, c3, .35)
					}
				}
			}
			img.SetNRGBA(x, y, base)
		}
	}
	var buf bytes.Buffer
	_ = png.Encode(&buf, img)
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(buf.Bytes())
}

// parseHexColor parses #RRGGBB or #RGB into NRGBA.
func parseHexColor(hex string, fallback color.NRGBA) color.NRGBA {
	s := strings.TrimPrefix(strings.TrimSpace(hex), "#")
	if len(s) == 3 {
		s = string([]byte{s[0], s[0], s[1], s[1], s[2], s[2]})
	}
	if len(s) != 6 {
		return fallback
	}
	var r, g, b uint8
	if _, err := fmt.Sscanf(s, "%02x%02x%02x", &r, &g, &b); err != nil {
		return fallback
	}
	return color.NRGBA{R: r, G: g, B: b, A: 255}
}

func lerpColor(a, b color.NRGBA, t float64) color.NRGBA {
	if t < 0 {
		t = 0
	} else if t > 1 {
		t = 1
	}
	return color.NRGBA{
		R: uint8(float64(a.R) + (float64(b.R)-float64(a.R))*t),
		G: uint8(float64(a.G) + (float64(b.G)-float64(a.G))*t),
		B: uint8(float64(a.B) + (float64(b.B)-float64(a.B))*t),
		A: uint8(float64(a.A) + (float64(b.A)-float64(a.A))*t),
	}
}
