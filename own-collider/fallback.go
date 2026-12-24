//nolint:mnd // drawing, CSS and toy-model values read best inline
package main

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"
)

// The fallback is a plain CPU picture of the stage for when there is no GPU
// window (tests and -web). It is redrawn on input only; it does not animate.

const fallbackW = 800

var kindColors = [...]color.RGBA{ //nolint:gochecknoglobals // constant table
	kindMuon:     {74, 222, 128, 255},
	kindElectron: {56, 189, 248, 255},
	kindHadron:   {251, 146, 60, 255},
	kindPhoton:   {253, 224, 71, 255},
	kindNeutral:  {196, 181, 253, 255},
}

func dot(img *image.RGBA, x, y float64, r int, c color.RGBA) {
	draw.Draw(img, image.Rect(int(x)-r, int(y)-r, int(x)+r+1, int(y)+r+1), image.NewUniform(c), image.Point{}, draw.Src)
}

func circle(img *image.RGBA, r float64, c color.RGBA) {
	cx, cy := float64(img.Rect.Dx())/2, float64(img.Rect.Dy())/2
	for a := 0.0; a < 2*math.Pi; a += 1 / r {
		dot(img, cx+r*math.Cos(a), cy+r*math.Sin(a), 0, c)
	}
}

func (a *app) fallbackImage() *image.RGBA {
	// Match the stage's shape so circles stay round.
	w, h := fallbackW, fallbackW*3/4
	if b, ok := a.page.BoxByID("stage"); ok && b.W >= 1 && b.H >= 1 {
		h = int(float64(w) * b.H / b.W)
	}
	cx, cy := float64(w)/2, float64(h)/2
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.Draw(img, img.Bounds(), image.NewUniform(color.RGBA{7, 11, 22, 255}), image.Point{}, draw.Src)
	radius := float64(min(w, h)) * 0.42
	rim := color.RGBA{40, 66, 110, 255}
	if !a.detector {
		circle(img, radius, rim)
		if a.injected {
			for i, c := range []color.RGBA{{56, 189, 248, 255}, {244, 114, 182, 255}} {
				p := a.phase * float64(1-2*i)
				dot(img, cx+radius*math.Cos(p), cy+radius*math.Sin(p), 6, c)
			}
		}
		return img
	}
	for _, reach := range []float64{0.3, 0.62, 0.84, 1} {
		circle(img, radius*reach, rim)
	}
	for _, t := range a.ev.tracks {
		kappa, length := t.arc(a.field)
		for s := 0.0; s < length; s += 1 / radius {
			x, y := s*math.Cos(t.theta), s*math.Sin(t.theta)
			if kappa != 0 {
				x = (math.Sin(t.theta+kappa*s) - math.Sin(t.theta)) / kappa
				y = (math.Cos(t.theta) - math.Cos(t.theta+kappa*s)) / kappa
			}
			dot(img, cx+x*radius, cy+y*radius, 1, kindColors[t.kind])
		}
	}
	return img
}

func (a *app) imageName() string {
	if a.imgCount%2 == 0 {
		return "stage-a"
	}
	return "stage-b"
}

func (a *app) pushFallback(ctx context.Context) error {
	if a.gpu {
		return nil
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, a.fallbackImage()); err != nil {
		return err
	}
	a.imgCount++ // a new name, so the old picture is never reused
	a.page.SetImage(a.imageName(), buf.Bytes())
	a.page.SetData(a)
	return a.page.Redraw(ctx)
}
