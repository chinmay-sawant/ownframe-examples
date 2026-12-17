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

func TestCommitButtonsTrackFieldWidth(t *testing.T) {
	commitW, amendX, amendW := commitButtonWidths(260)
	if commitW+commitBtnGap+amendW != 260 || amendX != CommitPad+commitW+commitBtnGap {
		t.Fatalf("wide buttons = %d at %d and %d", commitW, amendX, amendW)
	}

	commitW, amendX, amendW = commitButtonWidths(180)
	if commitW+commitBtnGap+amendW != 180 || amendX != CommitPad+commitW+commitBtnGap {
		t.Fatalf("narrow buttons = %d at %d and %d", commitW, amendX, amendW)
	}

	if commitW < 1 || amendW < 1 {
		t.Fatalf("collapsed buttons = %d %d", commitW, amendW)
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

	if lay.Sidebar.W != SidebarW || lay.Detail.W != 360 || lay.History.W != 360 {
		t.Fatalf("default widths = %+v", lay)
	}

	if got := layoutForWidths(1000, 700, 0, 0); got != lay {
		t.Fatalf("zero widths = %+v, want default %+v", got, lay)
	}
}

func TestLayoutCustomWidths(t *testing.T) {
	lay := layoutForWidths(1400, 700, 360, 600)
	if lay.Sidebar.W != 360 || lay.Detail.W != 600 {
		t.Fatalf("custom widths = %+v", lay)
	}

	if lay.Sidebar.W+lay.History.W+lay.Detail.W != 1400 {
		t.Fatalf("custom sum = %+v", lay)
	}

	if lay.Detail.W <= MaxDetailW {
		t.Fatalf("detail = %d, want wider than MaxDetailW %d", lay.Detail.W, MaxDetailW)
	}

	clamped := layoutForWidths(1400, 700, 0, 100)
	if clamped.Detail.W != MinDetailW {
		t.Fatalf("detail = %d, want %d", clamped.Detail.W, MinDetailW)
	}

	if clamped.History.W < MinHistoryW {
		t.Fatalf("history = %d, want >= %d", clamped.History.W, MinHistoryW)
	}

	if clamped.Sidebar.W+clamped.History.W+clamped.Detail.W != 1400 {
		t.Fatalf("clamped sum = %+v", clamped)
	}

	narrow := layoutForWidths(1400, 700, 100, 600)
	if narrow.Sidebar.W != MinSidebarW {
		t.Fatalf("sidebar = %d, want %d", narrow.Sidebar.W, MinSidebarW)
	}

	if narrow.History.W < MinHistoryW || narrow.Sidebar.W+narrow.History.W+narrow.Detail.W != 1400 {
		t.Fatalf("narrow sidebar = %+v", narrow)
	}
}
