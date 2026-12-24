//go:build !js

package main

import "github.com/chinmay-sawant/ownframe-examples/internal/webui"

// webConfig is the editor as the browser server (-web / -v) sees it.
func webConfig(a *app) webui.Config {
	return webui.Config{
		Name:       "OwnNotes",
		Page:       a.page,
		Markup:     func() (string, string) { return css + wsCSS, string(a.view().HTML) },
		Shortcuts:  []string{"d", "f", "g", "h", "l", "o", "q", "s", "u", "f3"},
		CancelDrag: func() { a.dragging = false },
		Menu: func(x, y int) {
			a.contextTarget(a.idAt(float64(x), float64(y)))
			a.presentMenu(x, y, nil)
		},
		Wheel:     a.wheel,
		Modifiers: func(ctrl, shift bool) { a.ctrl, a.shift = ctrl, shift },
	}
}

// idAt is the id of the topmost element under a point, as the window reports
// it for a right click.
func (a *app) idAt(x, y float64) string {
	id := ""
	for _, b := range a.page.Boxes() {
		if b.ID != "" && x >= b.X && x < b.X+b.W && y >= b.Y && y < b.Y+b.H {
			id = b.ID
		}
	}
	return id
}
