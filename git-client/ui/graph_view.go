package ui

import (
	"math"
)

// Graph dot sizes in CSS pixels. They match the old SVG radii: normal dot
// radius 4, merge ring radius 6 with a 2px stroke, and inner dot radius 2.
const (
	rowDotRadius    = 4
	rowMergeOuter   = 6
	rowMergeInner   = 2
	graphLineWidth  = 2
	graphLineHalf   = 1
	graphEpsilonAbs = 0.001
	graphDegPerRad  = 180 / math.Pi
	graphRoundScale = 100
)

// graphLines turns row-local graph segments into CSS-drawn lines clipped to
// the visible band [clipTop, clipBottom] of the row. Vertical and horizontal
// runs stay crisp integer boxes; diagonal merge edges rotate around their
// start endpoint. Clipping here keeps partially scrolled rows from painting
// graph lines over the toolbar above the history pane.
func graphLines(segs []GraphSeg, clipTop, clipBottom int) []GraphLine {
	out := make([]GraphLine, 0, len(segs))

	for _, s := range segs {
		x1, y1, x2, y2, ok := clipGraphSeg(s, float64(clipTop), float64(clipBottom))
		if !ok {
			continue
		}

		dx, dy := x2-x1, y2-y1

		var line GraphLine

		switch {
		case math.Abs(dx) < graphEpsilonAbs:
			if math.Abs(dy) < graphEpsilonAbs {
				continue
			}

			top, bottom := y1, y2
			if top > bottom {
				top, bottom = bottom, top
			}

			line = GraphLine{
				Left:   x1 - graphLineHalf,
				Top:    top,
				Width:  graphLineWidth,
				Height: bottom - top,
				Color:  s.Color,
			}
		case math.Abs(dy) < graphEpsilonAbs:
			left, right := x1, x2
			if left > right {
				left, right = right, left
			}

			line = GraphLine{
				Left:   left,
				Top:    y1 - graphLineHalf,
				Width:  right - left,
				Height: graphLineWidth,
				Color:  s.Color,
			}
		default:
			length := math.Hypot(dx, dy)
			angle := math.Atan2(dy, dx)
			sin, cos := math.Sin(angle), math.Cos(angle)
			// A 2px-tall box rotated around its top-left corner has its
			// centerline at local y=1. Shift so the centerline starts at (x1,y1).
			line = GraphLine{
				Left:   roundGraph(x1 + sin*graphLineHalf),
				Top:    roundGraph(y1 - cos*graphLineHalf),
				Width:  roundGraph(length),
				Height: graphLineWidth,
				Angle:  roundGraph(angle * graphDegPerRad),
				Rotate: true,
				Color:  s.Color,
			}
		}

		out = append(out, line)
	}

	return out
}

// clipGraphSeg clips one segment to the horizontal band [top, bottom] in
// row-local pixels and reports its clipped endpoints.
func clipGraphSeg(s GraphSeg, top, bottom float64) (float64, float64, float64, float64, bool) {
	x1, y1 := float64(s.X1), float64(s.Y1)
	x2, y2 := float64(s.X2), float64(s.Y2)
	dy := y2 - y1
	if math.Abs(dy) < graphEpsilonAbs {
		if y1 < top || y1 > bottom {
			return 0, 0, 0, 0, false
		}

		return x1, y1, x2, y2, true
	}

	lo := min((top-y1)/dy, (bottom-y1)/dy)
	hi := max((top-y1)/dy, (bottom-y1)/dy)
	t0 := max(0, lo)
	t1 := min(1, hi)
	if t1 < t0 {
		return 0, 0, 0, 0, false
	}

	return x1 + (x2-x1)*t0, y1 + dy*t0, x1 + (x2-x1)*t1, y1 + dy*t1, true
}

// roundGraph trims float geometry to two decimals before templating.
func roundGraph(v float64) float64 {
	return math.Round(v*graphRoundScale) / graphRoundScale
}
