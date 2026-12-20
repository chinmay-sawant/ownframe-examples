//go:build !js

package main

import (
	"strings"
	"testing"
)

func TestNewSheetStartsRuled(t *testing.T) {
	s := openDesktop(t)
	if len(s.GridLines()) != 0 {
		t.Fatal("starter sheet should not be ruled")
	}
	click(t, s, "new")
	if len(s.GridLines()) == 0 {
		t.Fatal("a new sheet should open with grid lines")
	}
	if !strings.Contains(s.GridLines()[0], gridInk) {
		t.Fatal("grid line should use the grid ink")
	}
	click(t, s, "grid")
	if len(s.GridLines()) != 0 {
		t.Fatal("Grid lines button should switch the lines off")
	}
	click(t, s, "grid")
	if len(s.GridLines()) == 0 {
		t.Fatal("Grid lines button should switch the lines back on")
	}
}
