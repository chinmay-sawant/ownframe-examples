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

// graphLines turns row-local graph segments into CSS-drawn lines. Vertical
// and horizontal runs stay crisp integer boxes; diagonal merge edges rotate
// around their start endpoint.
func graphLines(segs []GraphSeg) []GraphLine {
	out := make([]GraphLine, 0, len(segs))

	for _, s := range segs {
		x1, y1 := float64(s.X1), float64(s.Y1)
		x2, y2 := float64(s.X2), float64(s.Y2)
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

// roundGraph trims float geometry to two decimals before templating.
func roundGraph(v float64) float64 {
	return math.Round(v*graphRoundScale) / graphRoundScale
}
