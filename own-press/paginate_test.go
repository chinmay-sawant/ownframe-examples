package main

import (
	"fmt"
	"testing"
	"time"
)

func specMatrix() []PageSpec {
	var out []PageSpec
	for cols := 1; cols <= 4; cols++ {
		for _, fs := range []float64{14, 17, 22} {
			for _, h := range []int{500, 700, 900} {
				out = append(out, PageSpec{Cols: cols, FontPx: fs, LineHeight: 1.5, MeasurePx: 960, PageHeightPx: h})
			}
		}
	}
	return out
}

func TestPaginateMatrix(t *testing.T) {
	for _, a := range articles() {
		for _, s := range specMatrix() {
			name := fmt.Sprintf("%s/%+v", a.ID, s)
			pages := paginate(a.Blocks, s)
			pc := verifyPages(a.Blocks, pages)
			if !pc.OK {
				t.Errorf("%s: verify %+v", name, pc)
			}
			if pc.Pages != len(pages) || pageCount(a.Blocks, s) != len(pages) {
				t.Errorf("%s: page count mismatch", name)
			}
			for pi, pg := range pages {
				if len(pg) == 0 {
					t.Errorf("%s: page %d empty", name, pi)
					continue
				}
				last := pg[len(pg)-1]
				if a.Blocks[last.Block].Kind == "h2" && last.Block != len(a.Blocks)-1 {
					t.Errorf("%s: page %d ends with heading %s", name, pi, a.Blocks[last.Block].ID)
				}
				for _, it := range pg {
					if it.Parts > 1 {
						if a.Blocks[it.Block].Kind != "p" {
							t.Errorf("%s: non-paragraph %s split", name, a.Blocks[it.Block].ID)
						}
						if it.Lines < 2 {
							t.Errorf("%s: %s part %d has %d lines (<2)", name, a.Blocks[it.Block].ID, it.Part, it.Lines)
						}
					}
				}
			}
		}
	}
}

func TestStraddleHappens(t *testing.T) {
	a := articleByID("coast")
	found := false
	for _, s := range specMatrix() {
		for _, pg := range paginate(a.Blocks, s) {
			for _, it := range pg {
				if it.Parts > 1 {
					found = true
				}
			}
		}
	}
	if !found {
		t.Error("no paragraph ever straddled; heavy-paragraph path untested")
	}
}

func TestPositionPreserved(t *testing.T) {
	a := articleByID("coast")
	specs := specMatrix()
	for idx := 0; idx < len(a.Blocks); idx += 3 {
		for i := range specs {
			s2 := specs[(i*7+3)%len(specs)]
			pages := paginate(a.Blocks, s2)
			p := pageOfBlock(pages, idx)
			if p < 0 {
				t.Fatalf("block %d not on any page", idx)
			}
			found := false
			for _, it := range pages[p] {
				found = found || it.Block == idx
			}
			if !found {
				t.Errorf("page %d lacks block %d", p, idx)
			}
		}
	}
	if pageOfBlock(nil, 0) != -1 || pageOfBlock([][]PageItem{{{Block: 1}}}, 5) != -1 {
		t.Error("missing block should be -1")
	}
}

func TestClampPage(t *testing.T) {
	for _, c := range []struct{ p, n, want int }{{-3, 5, 0}, {2, 5, 2}, {9, 5, 4}, {3, 0, 0}} {
		if got := clampPage(c.p, c.n); got != c.want {
			t.Errorf("clampPage(%d,%d)=%d want %d", c.p, c.n, got, c.want)
		}
	}
}

func TestVerifyDetects(t *testing.T) {
	bl := []Block{{ID: "p-001"}, {ID: "p-002"}, {ID: "p-003"}}
	pc := verifyPages(bl, [][]PageItem{{{Block: 0, Parts: 1}, {Block: 0, Parts: 1}}, {{Block: 2, Parts: 1}}})
	if pc.OK || pc.Missing != 1 || pc.MissingIDs[0] != "p-002" || pc.Duplicates != 1 {
		t.Errorf("got %+v", pc)
	}
	ok := verifyPages(bl, [][]PageItem{{{Block: 0, Parts: 1}, {Block: 1, Part: 0, Parts: 2}}, {{Block: 1, Part: 1, Parts: 2}, {Block: 2, Parts: 1}}})
	if !ok.OK {
		t.Errorf("straddle should verify: %+v", ok)
	}
}

func TestDegenerateSpecs(t *testing.T) {
	a := articleByID("coast")
	specs := []PageSpec{{}, {Cols: 0}, {Cols: 12, FontPx: 40, LineHeight: 3, MeasurePx: 100, PageHeightPx: 10},
		{Cols: 1, FontPx: 100, LineHeight: 2, MeasurePx: 50, PageHeightPx: 1}, {Cols: -2, FontPx: -1, LineHeight: -1, MeasurePx: -5, PageHeightPx: -9},
		{Cols: 4, FontPx: 22, LineHeight: 1.2, MeasurePx: 300, PageHeightPx: 60}}
	done := make(chan struct{})
	go func() {
		defer close(done)
		for _, s := range specs {
			pages := paginate(a.Blocks, s)
			if pc := verifyPages(a.Blocks, pages); !pc.OK {
				t.Errorf("%+v: %+v", s, pc)
			}
		}
		if got := paginate(nil, PageSpec{}); len(got) != 0 {
			t.Error("empty input should give no pages")
		}
	}()
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatal("paginate hung")
	}
}

func TestWeightMonotone(t *testing.T) {
	b := Block{Kind: "p", Lines: 6}
	narrow := blockWeight(b, PageSpec{Cols: 4, FontPx: 17, LineHeight: 1.5, MeasurePx: 960, PageHeightPx: 700})
	wide := blockWeight(b, PageSpec{Cols: 1, FontPx: 17, LineHeight: 1.5, MeasurePx: 960, PageHeightPx: 700})
	if narrow <= wide {
		t.Errorf("narrow %d should exceed wide %d", narrow, wide)
	}
	if blockWeight(Block{Kind: "p", Lines: 0}, PageSpec{}) < 1 {
		t.Error("weight min 1")
	}
}
