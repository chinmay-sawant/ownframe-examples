//go:build !js

package main

import (
	"context"
	"slices"
	"strings"

	"github.com/chinmay-sawant/ownframe"
)

// textFields keep the built-in Cut/Copy/Paste menu: that is what a person
// right-clicking inside an input expects.
var textFields = []string{"content", "css", "markup", "search", "lib-search", "dimensions", "paper", "new-name", "project-path"}

func row(id, label, hint string, on bool) ownframe.MenuItem {
	return ownframe.MenuItem{ID: "ctx-" + id, Label: label, Hint: hint, Enabled: on}
}

// contextRows builds the right-click menu for the element under the pointer:
// layer commands over a layer, document commands over the canvas.
func (s *studio) contextRows(id string) []ownframe.MenuItem {
	if !s.Desktop || slices.Contains(textFields, id) {
		return nil
	}
	if s.Overlay() {
		return []ownframe.MenuItem{row("dismiss", "Close", "Esc", true)}
	}
	s.ctxTarget = id
	if i := s.find(id); i >= 0 {
		l := s.Layers[i]
		lock, hide := "Lock layer", "Hide layer"
		if l.Locked {
			lock = "Unlock layer"
		}
		if l.Hidden {
			hide = "Show layer"
		}
		free := !l.Locked && !s.blocked(i)
		rows := []ownframe.MenuItem{
			row("copy-layer", "Duplicate layer", "", free),
			row("wrap", "Group", "", free),
			row("indent", "Nest into layer above", "", free),
			row("outdent", "Lift out of group", "", free),
			row("raise", "Bring forward", "", free),
			row("lower", "Send backward", "", free),
			row("align", "Center on artboard", "", free),
			row("tab-motion", "Animation and effects…", "", true),
		}
		if l.Anim != "" {
			rows = append(rows, row("fx-clear", "Clear all effects", "", free))
		}
		return append(rows, row("lock", lock, "", true), row("hide", hide, "", true), row("remove", "Delete layer", "Del", free))
	}
	return []ownframe.MenuItem{
		row("library", "Add component…", "", true),
		row("paste-clip", "Paste layer", "Ctrl+V", len(s.layerClip) > 0),
		row("undo", "Undo", "Ctrl+Z", len(s.past) > 0),
		row("redo", "Redo", "Ctrl+Y", len(s.future) > 0),
		row("preview", "Preview animations", "", len(s.Layers) > 0),
		row("plus", "Zoom in", "", s.Zoom < maxZoom),
		row("minus", "Zoom out", "", s.Zoom > minZoom),
		row("center", "Reset view", "", true),
		row("duplicate", "Duplicate sheet", "", true),
		row("files", "Show or hide explorer", "", true),
		row("export", "Save HTML", "", true),
	}
}

func (s *studio) menuAction(ctx context.Context, id string) error {
	action := strings.TrimPrefix(id, "ctx-")
	if action == "dismiss" {
		s.dismiss()
		s.page.SetData(s)
		return nil
	}
	if i := s.find(s.ctxTarget); i >= 0 {
		s.selectLayer(i)
	}
	return s.click(ctx, ownframe.Box{ID: action})
}
