package ui

import (
	_ "embed"

	"github.com/chinmay-sawant/ownframe"
)

// pageHTML is the one template the window displays.
//
//go:embed ui.html
var pageHTML string

// handlers wires the input callbacks. Click redraws after the handler. KeyDown,
// KeyUp, Wheel, and DragMove do not, so those handlers redraw when they change
// state.
func (a *App) handlers() ownframe.Handlers {
	return ownframe.Handlers{
		Click:     a.onClick,
		KeyDown:   a.onKeyDown,
		KeyUp:     a.onKeyUp,
		Wheel:     a.onWheel,
		Change:    a.onChange,
		Submit:    a.onSubmit,
		DragStart: a.onDragStart,
		DragMove:  a.onDragMove,
		DragEnd:   a.onDragEnd,
	}
}
