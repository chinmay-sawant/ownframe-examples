package ui

import "testing"

func TestRowWindowClamps(t *testing.T) {
	start, end := rowWindow(100, 50, 10, 20, 2)
	if start != 8 || end != 17 {
		t.Fatalf("window = [%d,%d), want [8,17)", start, end)
	}

	start, end = rowWindow(100, 50, 10, 20, 0)
	if start != 10 || end != 15 {
		t.Fatalf("no overscan window = [%d,%d), want [10,15)", start, end)
	}

	start, end = rowWindow(500, 50, 10, 20, 2)
	if start != 20 || end != 20 {
		t.Fatalf("past end window = [%d,%d), want [20,20)", start, end)
	}

	if s, e := rowWindow(0, 50, 10, 0, 2); s != 0 || e != 0 {
		t.Fatalf("empty window = [%d,%d)", s, e)
	}
}

func TestLayoutPanesFitWindow(t *testing.T) {
	lay := layoutFor(1000, 700)
	if lay.Toolbar.H+lay.History.H+lay.Status.H != 700 {
		t.Fatalf("vertical split = %+v", lay)
	}

	if lay.Sidebar.W+lay.History.W+lay.Detail.W != 1000 {
		t.Fatalf("horizontal split = %+v", lay)
	}
}
