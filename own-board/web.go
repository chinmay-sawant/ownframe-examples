//go:build !js

package main

import (
	"log"
	"strings"

	"github.com/chinmay-sawant/ownframe-examples/internal/webui"
)

// webConfig is the board as the browser server (-web / -v) sees it.
func webConfig(a *app) webui.Config {
	a.ghost = true
	return webui.Config{
		Name:       "OwnBoard",
		Page:       a.page,
		Markup:     a.markup,
		CancelDrag: func() { a.drag = nil },
		Lift: func() (string, bool) {
			if a.drag == nil {
				return "", false
			}
			return "card-" + a.drag.id, true
		},
		Menu:  func(x, y int) { a.presentMenu(x, y, nil) },
		Wheel: a.onWheel,
	}
}

// markup splits the drawn page into its style sheet and its body.
func (a *app) markup() (css, body string) {
	var s strings.Builder
	if err := a.render(&s, nil); err != nil {
		log.Print("render: ", err)
	}
	css, body, _ = strings.Cut(s.String(), "</style>")
	_, css, _ = strings.Cut(css, "<style>")
	return css, body
}
