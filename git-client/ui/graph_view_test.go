package ui

import "testing"

func TestGraphLinesClipToVisibleBand(t *testing.T) {
	segs := []GraphSeg{
		{X1: 8, Y1: 0, X2: 8, Y2: 28, Color: 1},
		{X1: 8, Y1: 0, X2: 24, Y2: 28, Color: 2},
		{X1: 24, Y1: 0, X2: 24, Y2: 8, Color: 3},
	}

	lines := graphLines(segs, 10, 28)
	if len(lines) != 2 {
		t.Fatalf("clipped lines = %d, want 2: %+v", len(lines), lines)
	}

	if lines[0].Top != 10 || lines[0].Height != 18 {
		t.Fatalf("vertical clip = top %v height %v, want 10/18", lines[0].Top, lines[0].Height)
	}

	if !lines[1].Rotate || lines[1].Top < 9.5 || lines[1].Top > 11 {
		t.Fatalf("diagonal clip = %+v, want rotated line starting near y=10", lines[1])
	}
}
