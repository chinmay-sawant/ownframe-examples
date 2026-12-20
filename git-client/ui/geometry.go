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

	MinSidebarW = 200
	MinHistoryW = 240
	MinDetailW  = 300
	MaxDetailW  = 520
	DetailPct   = 36
	percentBase = 100

	// splitW is the drag target thickness. splitInset centers it on the pane edge.
	splitW     = 6
	splitInset = 3

	CommitRowH  = 28
	SideRowH    = 26
	DetailRowH  = 20
	RowOverscan = 2
	WheelStep   = 48

	CommitBoxH     = 186
	CommitPad      = 10
	commitBoxSides = 2
	commitBtnGap   = 8
	commitBtnDiv   = 2 // the field splits between Commit and Amend
	tagFieldChrome = 28
	tagFieldMinW   = 40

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

// commitButtonWidths splits the commit field between Commit and Amend.
// The two widths plus the gap equal fieldW, so both buttons track the box.
func commitButtonWidths(fieldW int) (commitW, amendX, amendW int) {
	if fieldW < commitBtnGap {
		if fieldW < 0 {
			fieldW = 0
		}

		return fieldW, CommitPad, 0
	}

	commitW = (fieldW - commitBtnGap) / commitBtnDiv
	amendW = fieldW - commitBtnGap - commitW
	amendX = CommitPad + commitW + commitBtnGap

	return commitW, amendX, amendW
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
	return layoutForWidths(w, h, 0, 0)
}

// layoutForWidths splits a window like layoutFor. A sidebar or detail width of
// 0 keeps that pane's default. A set detail width may pass MaxDetailW. The
// three panes stay at least MinSidebarW, MinHistoryW, and MinDetailW when the
// window can hold those floors, and they never sum past w or go negative.
func layoutForWidths(w, h, sidebarW, detailW int) paneLayout {
	if w < 0 {
		w = 0
	}

	if h < 0 {
		h = 0
	}

	side, detail := paneWidths(w, sidebarW, detailW)

	return placePanes(w, h, side, detail)
}

// paneWidths resolves one horizontal split. Both zeros take today's fixed
// sidebar and the capped 36% detail pane. A positive width is a user choice.
func paneWidths(w, sidebarW, detailW int) (side, detail int) {
	if sidebarW <= 0 && detailW <= 0 {
		return SidebarW, defaultDetailW(w)
	}

	side = SidebarW
	if sidebarW > 0 {
		side = sidebarW
		if side < MinSidebarW {
			side = MinSidebarW
		}
	}

	detail = defaultDetailW(w)
	if detailW > 0 {
		detail = detailW
		if detail < MinDetailW {
			detail = MinDetailW
		}
	}

	return fitCustom(w, side, detail)
}

// defaultDetailW is the untouched detail width: 36% of the window, clamped to
// MinDetailW and MaxDetailW, then to the room beside the default sidebar.
func defaultDetailW(w int) int {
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

	return detailW
}

// fitCustom keeps a user width inside the window. History keeps MinHistoryW
// when that still fits; otherwise the panes shrink so they sum to w.
func fitCustom(w, side, detail int) (int, int) {
	if side < 0 {
		side = 0
	}

	if detail < 0 {
		detail = 0
	}

	budget := w - MinHistoryW
	if budget < 0 {
		budget = 0
	}

	return limitPair(side, detail, budget)
}

// limitPair shrinks detail, then the sidebar, down to each minimum and then
// to zero, until the two widths sum to limit.
func limitPair(side, detail, limit int) (int, int) {
	if limit < 0 {
		limit = 0
	}

	extra := side + detail - limit
	if extra <= 0 {
		return side, detail
	}

	detail, extra = giveWidth(detail, min(detail, MinDetailW), extra)
	if extra <= 0 {
		return side, detail
	}

	side, extra = giveWidth(side, min(side, MinSidebarW), extra)
	if extra <= 0 {
		return side, detail
	}

	detail, extra = giveWidth(detail, 0, extra)
	if extra <= 0 {
		return side, detail
	}

	side, _ = giveWidth(side, 0, extra)

	return side, detail
}

// giveWidth moves up to extra pixels out of size without passing floor.
func giveWidth(size, floor, extra int) (int, int) {
	room := size - floor
	if room < 0 {
		room = 0
	}

	if room > extra {
		room = extra
	}

	return size - room, extra - room
}

// clampSplit applies one splitter move. moveSide changes the sidebar and
// leaves detail; otherwise detail changes and the sidebar stays. History
// absorbs the difference down to MinHistoryW.
func clampSplit(w, side, detail int, moveSide bool) (int, int) {
	if w < 0 {
		w = 0
	}

	if side < 0 {
		side = 0
	}

	if detail < 0 {
		detail = 0
	}

	if moveSide {
		if side < MinSidebarW {
			side = MinSidebarW
		}

		maxSide := w - detail - MinHistoryW
		if side > maxSide {
			side = maxSide
		}
	} else {
		if detail < MinDetailW {
			detail = MinDetailW
		}

		maxDetail := w - side - MinHistoryW
		if detail > maxDetail {
			detail = maxDetail
		}
	}

	if side < 0 {
		side = 0
	}

	if detail < 0 {
		detail = 0
	}

	if side > w {
		side = w
	}

	if detail > w-side {
		detail = w - side
	}

	return side, detail
}

// placePanes builds the five rectangles. Sidebar and detail are clipped so
// the three widths sum to w and none is negative.
func placePanes(w, h, side, detail int) paneLayout {
	mainH := h - ToolbarH - StatusH
	if mainH < 0 {
		mainH = 0
	}

	if side < 0 {
		side = 0
	}

	if detail < 0 {
		detail = 0
	}

	if side > w {
		side = w
	}

	if detail > w-side {
		detail = w - side
	}

	historyW := w - side - detail

	commitH := CommitBoxH
	if commitH > mainH {
		commitH = mainH
	}

	return paneLayout{
		Toolbar:   Rect{X: 0, Y: 0, W: w, H: ToolbarH},
		Sidebar:   Rect{X: 0, Y: ToolbarH, W: side, H: mainH},
		CommitBox: Rect{X: 0, Y: ToolbarH + mainH - commitH, W: side, H: commitH},
		History:   Rect{X: side, Y: ToolbarH, W: historyW, H: mainH},
		Detail:    Rect{X: side + historyW, Y: ToolbarH, W: detail, H: mainH},
		Status:    Rect{X: 0, Y: ToolbarH + mainH, W: w, H: StatusH},
	}
}

// splitterRects is the two drag strips centered on the pane edges.
func splitterRects(lay paneLayout) (side, detail Rect) {
	side = Rect{
		X: lay.Sidebar.X + lay.Sidebar.W - splitInset,
		Y: lay.Sidebar.Y,
		W: splitW,
		H: lay.Sidebar.H,
	}
	detail = Rect{
		X: lay.Detail.X - splitInset,
		Y: lay.Sidebar.Y,
		W: splitW,
		H: lay.Sidebar.H,
	}

	return side, detail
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
