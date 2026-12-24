//go:build !js

//nolint:mnd // layout sizes are design values, written next to what they size
package main

import (
	"context"
	"math"
	"slices"
	"strings"

	"github.com/chinmay-sawant/ownframe"
)

// dragSlop matches how far the window lets a press travel before it stops
// counting as a click.
const dragSlop = 8

type drag struct {
	id             string
	startX, startY float64
	x, y           float64
	grabX, grabY   float64 // pointer offset inside the card
	w, h           int
	moved          bool
	fromCol        int
	fromIndex      int // among the visible cards of fromCol
	toCol, toIndex int // toIndex counts visible cards without the dragged one
}

// onDragStart claims presses on cards. The pointer position arrives next, in
// onPress, because OwnFrame gives DragStart only the box.
func (a *app) onDragStart(_ context.Context, box ownframe.Box) (bool, error) {
	id, ok := strings.CutPrefix(box.ID, "card-")
	if !ok || a.dialog != "" || a.menu != nil || a.view != viewBoard {
		return false, nil
	}
	_, col, found := a.findCard(id)
	if !found {
		return false, nil
	}
	b := a.layout()
	i := slices.IndexFunc(b.cols[col].Cards, func(c cardBox) bool { return c.Card.ID == id })
	if i < 0 {
		return false, nil
	}
	r := b.cardRect(col, b.cols[col].Cards[i])
	a.drag = &drag{id: id, startX: math.NaN(), x: float64(r.X), y: float64(r.Y), w: r.W, h: r.H, fromCol: col, fromIndex: i, toCol: col, toIndex: i}
	return true, nil
}

func (a *app) onPress(_ context.Context, _ ownframe.Box, x, y float64) (bool, error) {
	if d := a.drag; d != nil && math.IsNaN(d.startX) {
		d.grabX, d.grabY = x-d.x, y-d.y
		d.startX, d.startY, d.x, d.y = x, y, x, y
	}
	return false, nil
}

func (a *app) onDragMove(ctx context.Context, dx, dy float64) error {
	d := a.drag
	if d == nil {
		return nil
	}
	d.x, d.y = d.x+dx, d.y+dy
	if !d.moved && math.Abs(d.x-d.startX) <= dragSlop && math.Abs(d.y-d.startY) <= dragSlop {
		return nil
	}
	wasMoved, col, index, scroll := d.moved, d.toCol, d.toIndex, slices.Clone(a.scroll)
	d.moved = true
	a.autoScroll()
	a.retarget()
	// The browser moves the card itself: draw only when the board changes.
	if a.ghost && wasMoved && col == d.toCol && index == d.toIndex && slices.Equal(scroll, a.scroll) {
		return nil
	}
	a.page.WantFrameIn(0)
	return a.redraw(ctx)
}

// retarget picks the drop column and position from the lifted card's middle.
// A card held outside every column goes back where it came from.
func (a *app) retarget() {
	d := a.drag
	if !d.moved {
		return
	}
	b := a.layout()
	col := b.columnAt(d.x - d.grabX + float64(d.w)/2)
	if col < 0 || d.y < float64(b.headerH) {
		d.toCol, d.toIndex = d.fromCol, d.fromIndex
		return
	}
	// Measure without the placeholder, so moving it cannot change the answer.
	d.toCol = -1
	flat := a.layout().cols[col]
	d.toCol = col
	mid := d.y - d.grabY + float64(d.h)/2 - float64(flat.Body.Y-flat.Scroll)
	d.toIndex = 0
	for _, c := range flat.Cards {
		if mid > float64(c.Y)+float64(c.H)/2 {
			d.toIndex++
		}
	}
}

// autoScroll moves the column under a held card when it nears an edge.
func (a *app) autoScroll() bool {
	d := a.drag
	if d == nil || !d.moved {
		return false
	}
	b := a.layout()
	i := d.toCol
	c := b.cols[i]
	edge, step := float64(b.px(48)), b.px(14)
	switch {
	case d.y < float64(c.Body.Y)+edge && c.Scroll > 0:
		a.scroll[i] = max(0, c.Scroll-step)
	case d.y > float64(c.Body.Y+c.Body.H)-edge && c.Scroll < c.MaxScroll:
		a.scroll[i] = min(c.MaxScroll, c.Scroll+step)
	default:
		return false
	}
	a.retarget()
	return true
}

func (a *app) onDragEnd(ctx context.Context) error {
	d := a.drag
	a.drag = nil
	if d == nil || !d.moved {
		return nil // a plain click; the Click handler opens the card
	}
	if d.toCol != d.fromCol || d.toIndex != d.fromIndex {
		a.commit(a.store.MoveCard(d.id, a.cols[d.toCol].ID, a.storeIndex(d)))
	}
	return a.redraw(ctx)
}

// storeIndex turns a position among the visible cards into the position in the
// whole column once the dragged card has been taken out.
func (a *app) storeIndex(d *drag) int {
	var all []Card
	for _, c := range a.cols[d.toCol].Cards {
		if c.ID != d.id {
			all = append(all, c)
		}
	}
	at := func(id string) int { return slices.IndexFunc(all, func(c Card) bool { return c.ID == id }) }
	var shown []Card
	for _, c := range all {
		if a.matches(c) {
			shown = append(shown, c)
		}
	}
	switch {
	case d.toIndex < len(shown):
		return at(shown[d.toIndex].ID)
	case len(shown) > 0:
		return at(shown[len(shown)-1].ID) + 1
	}
	return len(all)
}
