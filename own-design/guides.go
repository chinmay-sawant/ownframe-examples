package main

import (
	"context"
	"fmt"
	"strings"
)

// Smart guides: while a layer is dragged its left, centre and right edges (and
// top, middle and bottom) snap to the artboard's edges and centre and to the
// edges and centres of the other layers, and a pink line shows what it snapped
// to. Holding Alt turns snapping off so a layer can be placed by hand, like
// the Alt/Ctrl override in Photoshop.

const (
	snapPixels = 6 // screen pixels within which an edge snaps
	guideInk   = "#ff3da8"
)

// guide is one line across the artboard, in artboard units.
type guide struct {
	Vertical bool
	At       int
}

// keyUp tracks the Alt key being released.
func (s *studio) keyUp(_ context.Context, key string) error {
	if strings.HasPrefix(key, "alt") {
		s.altDown = false
	}
	return nil
}

// subtreeEnd is the index of the last descendant of layer i.
func (s *studio) subtreeEnd(i int) int {
	j := i + 1
	for j < len(s.Layers) && s.Layers[j].Depth > s.Layers[i].Depth {
		j++
	}
	return j - 1
}

// snapLines collects the x and y lines a dragged layer can snap to.
func (s *studio) snapLines(skip int) (xs, ys []int) {
	xs = []int{0, s.Width / 2, s.Width}
	ys = []int{0, s.Height / 2, s.Height}
	end := s.subtreeEnd(skip)
	for i, o := range s.Layers {
		if i >= skip && i <= end || o.Hidden || o.Locked {
			continue
		}
		ox, oy := s.ancestorOffset(i)
		x, y := ox+o.X, oy+o.Y
		xs = append(xs, x, x+o.W/2, x+o.W)
		ys = append(ys, y, y+o.H/2, y+o.H)
	}
	return xs, ys
}

// nearest finds the smallest shift that puts one of the edges on a line.
func nearest(edges, lines []int, within int) (shift int, ok bool) {
	best := within + 1
	for _, e := range edges {
		for _, ln := range lines {
			if d := ln - e; abs(d) < abs(best) {
				best, ok = d, true
			}
		}
	}
	return best, ok && abs(best) <= within
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

// snap moves l onto nearby lines and records the guides to draw. l is the
// dragged layer's new geometry; the layer at s.Selected is its old self.
func (s *studio) snap(l *layer) {
	s.guides = nil
	if s.altDown || s.Snap { // Alt places by hand; the 10px grid has its own snapping
		return
	}
	within := max(1, snapPixels*fullScale/max(1, s.Zoom))
	ax, ay := s.ancestorOffset(s.Selected)
	xs, ys := s.snapLines(s.Selected)
	edgesX := func() []int { return []int{ax + l.X, ax + l.X + l.W/2, ax + l.X + l.W} }
	edgesY := func() []int { return []int{ay + l.Y, ay + l.Y + l.H/2, ay + l.Y + l.H} }
	if d, ok := nearest(edgesX(), xs, within); ok {
		l.X += d
	}
	if d, ok := nearest(edgesY(), ys, within); ok {
		l.Y += d
	}
	// Show every line the layer now sits exactly on.
	for _, e := range edgesX() {
		for _, ln := range xs {
			if e == ln {
				s.addGuide(true, ln)
			}
		}
	}
	for _, e := range edgesY() {
		for _, ln := range ys {
			if e == ln {
				s.addGuide(false, ln)
			}
		}
	}
}

func (s *studio) addGuide(vertical bool, at int) {
	g := guide{vertical, at}
	for _, have := range s.guides {
		if have == g {
			return
		}
	}
	s.guides = append(s.guides, g)
}

// GuideLines is the CSS of each guide, in screen pixels over the artboard.
func (s *studio) GuideLines() []string {
	px := func(v int) float64 { return float64(v*s.Zoom) / fullScale }
	var out []string
	for _, g := range s.guides {
		if g.Vertical {
			out = append(out, fmt.Sprintf("position:absolute;left:%gpx;top:0px;width:1px;height:%gpx;background:%s;", px(g.At), px(s.Height), guideInk))
		} else {
			out = append(out, fmt.Sprintf("position:absolute;left:0px;top:%gpx;width:%gpx;height:1px;background:%s;", px(g.At), px(s.Width), guideInk))
		}
	}
	return out
}

const (
	gridStep = 20 // design pixels between ruled lines
	gridInk  = "#e1e3ee"
)

// GridLines is the CSS of the ruled-paper lines, drawn under the layers.
// They exist only in the editor; export never sees them.
func (s *studio) GridLines() []string {
	if !s.Grid || s.Zoom*gridStep/fullScale < 4 {
		return nil
	}
	px := func(v int) float64 { return float64(v*s.Zoom) / fullScale }
	var out []string
	for x := gridStep; x < s.Width; x += gridStep {
		out = append(out, fmt.Sprintf("position:absolute;left:%gpx;top:0px;width:1px;height:%gpx;background:%s;", px(x), px(s.Height), gridInk))
	}
	for y := gridStep; y < s.Height; y += gridStep {
		out = append(out, fmt.Sprintf("position:absolute;left:0px;top:%gpx;width:%gpx;height:1px;background:%s;", px(y), px(s.Width), gridInk))
	}
	return out
}
