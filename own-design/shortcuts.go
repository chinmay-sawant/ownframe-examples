//go:build !js

package main

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

const (
	maxPastedText = 400
	maxPastedW    = 260 // widest pasted text layer
	minPastedH    = 42
)

// The window turns Ctrl/Cmd+Z, Ctrl+Y, Ctrl+Shift+Z, Ctrl+C, Ctrl+X and
// Ctrl+V into these page handlers. A focused text field handles its own
// copy, cut and paste, so these only run when the canvas has the focus.

func (s *studio) canvasKeys() bool {
	return !s.Overlay() && s.page.Edit().FocusedField() == ""
}

func (s *studio) shortcutUndo(context.Context) error {
	if s.canvasKeys() {
		s.history(&s.past, &s.future)
		s.refresh()
	}
	return nil
}

func (s *studio) shortcutRedo(context.Context) error {
	if s.canvasKeys() {
		s.history(&s.future, &s.past)
		s.refresh()
	}
	return nil
}

// shortcutCopy keeps the selected layer and its children. The markup goes to the
// system clipboard so it can also be pasted into a text editor.
func (s *studio) shortcutCopy(context.Context) (string, bool, error) {
	if !s.canvasKeys() || len(s.Layers) == 0 {
		return "", false, nil
	}
	s.layerClip = slices.Clone(s.Layers[s.Selected:s.endOf(s.Selected)])
	s.clipText = s.Markup()
	s.Status = "Copied " + s.Active().Name
	s.page.SetData(s)
	return s.clipText, true, nil
}

func (s *studio) shortcutCut(ctx context.Context) (string, bool, error) {
	if len(s.Layers) == 0 || s.Active().Locked || s.blocked(s.Selected) {
		return "", false, nil
	}
	text, ok, err := s.shortcutCopy(ctx)
	if err != nil || !ok {
		return text, ok, err
	}
	if s.edit("remove") {
		s.Status = "Cut to clipboard"
		s.refresh()
	}
	return text, true, nil
}

// shortcutPaste puts our own copied layers back, or turns plain clipboard
// text into a Text layer.
func (s *studio) shortcutPaste(_ context.Context, text string) error {
	if !s.canvasKeys() {
		return nil
	}
	switch {
	case len(s.layerClip) > 0 && (text == s.clipText || strings.TrimSpace(text) == ""):
		s.pasteLayers()
	case strings.TrimSpace(text) != "":
		s.record()
		s.insert("Text", s.Width/insertDivision, s.Height/insertDivision)
		l := &s.Layers[s.Selected]
		l.Text = strings.TrimSpace(text)
		if r := []rune(l.Text); len(r) > maxPastedText {
			l.Text = string(r[:maxPastedText])
		}
		l.W = min(s.Width-l.X, maxPastedW)
		l.H = max(l.H, minPastedH)
	default:
		return nil
	}
	s.refresh()
	return nil
}

// pasteLayers adds the copied block at the sheet level with fresh names.
func (s *studio) pasteLayers() {
	if len(s.layerClip) == 0 {
		return
	}
	s.record()
	block := slices.Clone(s.layerClip)
	base := block[0].Depth
	used := map[string]bool{}
	for _, l := range s.Layers {
		used[l.Name] = true
	}
	id := len(s.Layers)
	for j := range block {
		block[j].Depth -= base
		for {
			id++
			if name := fmt.Sprintf("Paste%d", id); !used[name] {
				block[j].Name, used[name] = name, true
				break
			}
		}
	}
	block[0].X += duplicateOffset
	block[0].Y += duplicateOffset
	// A second paste steps further so copies never stack exactly.
	s.layerClip[0].X += duplicateOffset
	s.layerClip[0].Y += duplicateOffset
	s.Layers = append(s.Layers, block...)
	s.selectLayer(len(s.Layers) - len(block))
	s.Status = "Pasted " + s.Active().Name
}
