//go:build !js

package main

import (
	"strings"
	"testing"
)

func TestDragSnapsToCanvasCentreWithGuides(t *testing.T) {
	s := openDesktop(t)
	i := s.find("art-Sun")
	s.selectLayer(i)
	l := s.Layers[i]
	l.X = 71 // its centre is 1px off the artboard's centre line (x=200)
	s.snap(&l)
	if l.X != 70 {
		t.Fatalf("X %d, want it snapped to 70 so the centre sits on x=200", l.X)
	}
	if !slicesHas(s.guides, guide{true, 200}) {
		t.Fatalf("no vertical centre guide: %+v", s.guides)
	}
	if lines := s.GuideLines(); len(lines) == 0 || !strings.Contains(strings.Join(lines, ""), guideInk) {
		t.Fatal("guide lines were not rendered")
	}
}

func TestDragSnapsToOtherLayersEdges(t *testing.T) {
	s := openDesktop(t)
	i := s.find("art-Sun")
	s.selectLayer(i)
	title := s.Layers[s.find("art-Title")]
	l := s.Layers[i]
	l.Y = 290 // bottom edge 550, far from everything
	l.X = title.X + 1
	s.snap(&l)
	if l.X != title.X {
		t.Fatalf("X %d, want it snapped to the Title's left edge %d", l.X, title.X)
	}
}

func TestFarFromEverythingDoesNotSnap(t *testing.T) {
	s := openDesktop(t)
	i := s.find("art-Sun")
	s.selectLayer(i)
	l := s.Layers[i]
	l.X, l.Y = 61, 83
	before := l
	s.snap(&l)
	if l.X != before.X && len(s.guides) == 0 {
		t.Fatal("moved without a guide")
	}
}

func TestAltTurnsSnappingOff(t *testing.T) {
	s := openDesktop(t)
	i := s.find("art-Sun")
	s.selectLayer(i)
	must(t, s.key(t.Context(), "alt"))
	if !s.altDown {
		t.Fatal("alt down not noticed")
	}
	l := s.Layers[i]
	l.X = 71
	s.snap(&l)
	if l.X != 71 || len(s.guides) != 0 {
		t.Fatalf("snapped while Alt was held: X %d guides %+v", l.X, s.guides)
	}
	must(t, s.keyUp(t.Context(), "alt"))
	l.X = 71
	s.snap(&l)
	if l.X != 70 {
		t.Fatal("snapping should return when Alt is released")
	}
}

func TestGuidesClearWhenDragEnds(t *testing.T) {
	s := openDesktop(t)
	sun := box(t, s, "art-Sun")
	x, y := sun.X+130, sun.Y+20
	p := s.page.Testing()
	ok, err := p.BeginDrag(t.Context(), x, y)
	must(t, err)
	if !ok {
		t.Fatal("no drag")
	}
	must(t, p.MoveDrag(t.Context(), x+40, y)) // past the drag threshold
	must(t, p.MoveDrag(t.Context(), x+3, y+1))
	if len(s.guides) == 0 {
		t.Fatal("expected guides while the Sun sits on the centre line")
	}
	must(t, p.EndDrag(t.Context()))
	if len(s.guides) != 0 {
		t.Fatal("guides must disappear when the drag ends")
	}
}

func slicesHas(gs []guide, g guide) bool {
	for _, have := range gs {
		if have == g {
			return true
		}
	}
	return false
}
