package ui

// Window, pane, and row geometry in CSS pixels.
const (
	DefaultWidth  = 1180
	DefaultHeight = 760
	MinWidth      = 900
	MinHeight     = 560

	ToolbarH = 44
	StatusH  = 26
	SidebarW = 280

	MinHistoryW = 240
	MinDetailW  = 300
	MaxDetailW  = 520
	DetailPct   = 36
	percentBase = 100

	CommitRowH  = 28
	SideRowH    = 26
	DetailRowH  = 20
	RowOverscan = 2
	WheelStep   = 48

	CommitBoxH     = 186
	CommitPad      = 10
	commitBoxSides = 2

	DiffCodeLeft = 72
	DiffRightPad = 8

	LanePitch     = 16
	MaxGraphLanes = 12
	paletteSize   = 8
	rowStripe     = 2
	rowCenterDiv  = 2

	SkeletonMaxRows     = 40
	skeletonDelayStepMs = 120
	skeletonDelayRows   = 5

	CompactHistoryW   = 560
	CompactGraphLanes = 4
)

// Rect is one pane rectangle in CSS pixels.
type Rect struct {
	X, Y, W, H int
}

// paneLayout is the window split into toolbar, sidebar, history, detail, and
// status bar. CommitBox sits at the bottom of the sidebar.
type paneLayout struct {
	Toolbar   Rect
	Sidebar   Rect
	CommitBox Rect
	History   Rect
	Detail    Rect
	Status    Rect
}

// sidebarListH is the height of the scrollable sidebar list above the commit
// box.
func sidebarListH(lay paneLayout) int {
	h := lay.CommitBox.Y - lay.Sidebar.Y
	if h < 0 {
		h = 0
	}

	if h > lay.Sidebar.H {
		h = lay.Sidebar.H
	}

	return h
}

// layoutFor splits a window of w by h CSS pixels into its five panes.
func layoutFor(w, h int) paneLayout {
	if w < 0 {
		w = 0
	}

	if h < 0 {
		h = 0
	}

	mainH := h - ToolbarH - StatusH
	if mainH < 0 {
		mainH = 0
	}

	detailW := w * DetailPct / percentBase
	if detailW < MinDetailW {
		detailW = MinDetailW
	}

	if detailW > MaxDetailW {
		detailW = MaxDetailW
	}

	maxDetail := w - SidebarW - MinHistoryW
	if detailW > maxDetail {
		detailW = maxDetail
	}

	if detailW < 0 {
		detailW = 0
	}

	historyW := w - SidebarW - detailW
	if historyW < 0 {
		historyW = 0
	}

	commitH := CommitBoxH
	if commitH > mainH {
		commitH = mainH
	}

	return paneLayout{
		Toolbar:   Rect{X: 0, Y: 0, W: w, H: ToolbarH},
		Sidebar:   Rect{X: 0, Y: ToolbarH, W: SidebarW, H: mainH},
		CommitBox: Rect{X: 0, Y: ToolbarH + mainH - commitH, W: SidebarW, H: commitH},
		History:   Rect{X: SidebarW, Y: ToolbarH, W: historyW, H: mainH},
		Detail:    Rect{X: SidebarW + historyW, Y: ToolbarH, W: detailW, H: mainH},
		Status:    Rect{X: 0, Y: ToolbarH + mainH, W: w, H: StatusH},
	}
}

// clampScroll keeps offset inside content taller than the viewport.
func clampScroll(offset, contentH, viewH int) int {
	maxOffset := contentH - viewH
	if maxOffset < 0 {
		maxOffset = 0
	}

	if offset < 0 {
		return 0
	}

	if offset > maxOffset {
		return maxOffset
	}

	return offset
}

// rowWindow returns the half-open range [start, end) of fixed-height rows that
// intersect the viewport plus overscan rows on each side.
func rowWindow(offset, viewH, rowH, total, overscan int) (start, end int) {
	if total <= 0 || viewH <= 0 || rowH <= 0 {
		return 0, 0
	}

	if overscan < 0 {
		overscan = 0
	}

	if offset < 0 {
		offset = 0
	}

	start = offset/rowH - overscan
	if start < 0 {
		start = 0
	}

	last := offset + viewH - 1
	if last < offset {
		last = offset
	}

	end = last/rowH + overscan + 1
	if end > total {
		end = total
	}

	if start > total {
		start = total
	}

	if end < start {
		end = start
	}

	return start, end
}

// pointIn reports whether a page point lies inside rect.
func pointIn(r Rect, x, y float64) bool {
	return x >= float64(r.X) && x < float64(r.X+r.W) &&
		y >= float64(r.Y) && y < float64(r.Y+r.H)
}

// laneCenter is the horizontal centre of a graph lane.
func laneCenter(lane int) int {
	return lane*LanePitch + LanePitch/2
}
