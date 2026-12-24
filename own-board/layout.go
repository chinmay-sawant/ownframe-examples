//go:build !js

//nolint:mnd // layout sizes are design values, written next to what they size
package main

import (
	"strings"
	"unicode/utf8"
)

// The board is positioned from Go, so drawing and drag and drop share one set
// of numbers. Sizes are written for a 1600x900 window and scaled by px.
const (
	navHeight  = 56
	sideWidth  = 240
	columnsTop = 180
	columnHead = 40
	columnFoot = 44
)

type rect struct{ X, Y, W, H int }

type cardBox struct {
	Card  Card
	Y     int // from the top of the column's scrolled content
	H     int
	Title []string
	chars int // characters that fit on one line
}

type colBox struct {
	rect
	Body      rect
	Cards     []cardBox // the visible cards, without the one being dragged
	Total     int       // cards in the column before filtering
	Matching  int       // cards that pass the filters
	Gap       int       // index of the drop placeholder, or -1
	GapY      int
	Scroll    int
	MaxScroll int
	Content   int
}

type boardLayout struct {
	scale   float64
	W, H    int
	headerH int // where the columns start
	cols    []colBox
}

func (b boardLayout) px(v int) int { return int(float64(v)*b.scale + 0.5) }

// columnAt returns the column under x, or -1.
func (b boardLayout) columnAt(x float64) int {
	for i, c := range b.cols {
		if x >= float64(c.X) && x < float64(c.X+c.W) {
			return i
		}
	}
	return -1
}

// wrap breaks s into at most two lines of about n characters. OwnFrame has no
// text measurement, and drop positions need exact card heights.
func wrap(s string, n int) []string {
	words := strings.Fields(s)
	if len(words) == 0 {
		return []string{""}
	}
	first, i := words[0], 1
	for i < len(words) && utf8.RuneCountInString(first)+1+utf8.RuneCountInString(words[i]) <= n {
		first += " " + words[i]
		i++
	}
	if i == len(words) {
		return []string{first}
	}
	return []string{first, strings.Join(words[i:], " ")}
}

func (a *app) layout() boardLayout {
	w, h := a.page.Size()
	b := boardLayout{W: w, H: h, scale: max(1, min(float64(w)/1600, float64(h)/900, 1.6))}
	b.headerH = b.px(columnsTop)
	left, margin, gap := b.px(sideWidth+32), b.px(24), b.px(12)
	n := len(a.cols)
	if n == 0 {
		return b
	}
	cw := (w - left - margin - gap*(n-1)) / n
	dragged := ""
	if a.drag != nil && a.drag.moved {
		dragged = a.drag.id
	}
	for i := range a.cols {
		c := colBox{rect: rect{left + i*(cw+gap), b.headerH, cw, h - b.headerH - margin}, Total: len(a.cols[i].Cards), Gap: -1}
		head := b.px(columnHead)
		c.Body = rect{c.X, c.Y + head, c.W, c.H - head - b.px(columnFoot)}
		chars := b.lineChars(cw - b.px(16))
		space := b.px(6)
		visible := a.visible(i)
		c.Matching = len(visible)
		if dragged != "" && a.drag.toCol == i {
			c.Gap = a.drag.toIndex
		}
		y := 0
		for _, card := range visible {
			if card.ID == dragged {
				continue
			}
			if len(c.Cards) == c.Gap {
				c.GapY, y = y, y+a.drag.h+space
			}
			box := b.card(card, chars)
			box.Y = y
			y += box.H + space
			c.Cards = append(c.Cards, box)
		}
		if c.Gap >= len(c.Cards) {
			c.Gap = len(c.Cards)
			c.GapY, y = y, y+a.drag.h+space
		}
		c.Content = y
		c.MaxScroll = max(0, y-c.Body.H)
		c.Scroll = max(0, min(a.scroll[i], c.MaxScroll))
		a.scroll[i] = c.Scroll
		b.cols = append(b.cols, c)
	}
	return b
}

// lineChars estimates how many characters fit inside a card of width w.
func (b boardLayout) lineChars(w int) int {
	return max(10, int(float64(w-b.px(26))/(7.4*b.scale)))
}

func (b boardLayout) card(c Card, chars int) cardBox {
	box := cardBox{Card: c, Title: wrap(c.Title, chars), chars: chars}
	box.H = b.px(10) + len(box.Title)*b.px(20) + b.px(8) + b.px(20) + b.px(10) + 2
	if c.Label != "" {
		box.H += b.px(8) + b.px(18)
	}
	return box
}

// cardRect is where a card is on screen, including scroll.
func (b boardLayout) cardRect(col int, c cardBox) rect {
	body := b.cols[col].Body
	return rect{body.X + b.px(8), body.Y + c.Y - b.cols[col].Scroll, body.W - b.px(16), c.H}
}
