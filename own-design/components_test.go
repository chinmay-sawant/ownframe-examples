//go:build !js

package main

import (
	"os"
	"strings"
	"testing"

	"github.com/chinmay-sawant/ownframe"
)

// fire runs a control by id, for rows that sit below the fold of a scroll box.
func fire(t *testing.T, s *studio, id string) {
	t.Helper()
	must(t, s.click(t.Context(), ownframe.Box{ID: id}))
}

func openDesktop(t *testing.T) *studio {
	t.Helper()
	s := setup(t)
	dir := t.TempDir()
	must(t, s.openProject(dir, ""))
	must(t, s.page.Redraw(t.Context()))
	return s
}

func TestLibrarySearchAndInsert(t *testing.T) {
	s := openDesktop(t)
	click(t, s, "library")
	if !s.Library || s.FilesOpen {
		t.Fatal("library should replace the explorer")
	}
	s.LibQuery = "toggle"
	s.refresh()
	must(t, s.page.Redraw(t.Context()))
	if rows := s.LibraryRows(); len(rows) != 1 || rows[0].ID != "lib-Toggle" {
		t.Fatalf("search rows %+v", rows)
	}
	before := len(s.Layers)
	dragTo(t, s, "lib-Toggle", box(t, s, "board").X+120, box(t, s, "board").Y+120)
	if len(s.Layers) != before+2 || !s.Active().Group || s.Layers[len(s.Layers)-1].Depth != 1 {
		t.Fatalf("toggle did not insert a group: %d layers", len(s.Layers))
	}
	click(t, s, "files")
	if s.Library || !s.FilesOpen {
		t.Fatal("explorer should replace the library")
	}
}

func TestEveryComponentInserts(t *testing.T) {
	s := openDesktop(t)
	for _, c := range catalog {
		n := len(s.Layers)
		s.insert(c.Kind, 10, 10)
		if len(s.Layers) <= n {
			t.Fatal("no layer for", c.Kind)
		}
	}
	data := s.document()
	if _, err := parseDocument(data); err != nil {
		t.Fatal(err)
	}
}

func TestAnimationRoundTrip(t *testing.T) {
	s := openDesktop(t)
	click(t, s, "tab-motion")
	fire(t, s, "anim-bounce")
	click(t, s, "speed-inc")
	click(t, s, "loop")
	click(t, s, "fx-soft")
	l := s.Active()
	if l.Anim != "bounce" || l.speed() != defaultSpeed+speedStep || !l.Once || !strings.Contains(l.Extra, "box-shadow") {
		t.Fatalf("effects not applied: %+v", l)
	}
	data := string(s.document())
	if !strings.Contains(data, "@keyframes own-bounce") || !strings.Contains(data, `data-anim="bounce"`) {
		t.Fatal("export is missing the animation")
	}
	sheets, err := parseDocument([]byte(data))
	if err != nil {
		t.Fatal(err)
	}
	got := sheets[0].Layers[s.Selected]
	if got.Anim != "bounce" || got.speed() != l.speed() || !got.Once {
		t.Fatalf("reload lost the animation: %+v", got)
	}
	fire(t, s, "anim-none")
	if s.Active().Anim != "" {
		t.Fatal("animation not removed")
	}
}

func TestContextMenuIsAppSpecific(t *testing.T) {
	s := openDesktop(t)
	labels := func(id string) string {
		var out []string
		for _, r := range s.page.ContextMenuFor(id) {
			out = append(out, r.Label)
		}
		return strings.Join(out, "|")
	}
	if m := labels("art-" + s.Active().Name); !strings.Contains(m, "Duplicate layer") || strings.Contains(m, "Select All") {
		t.Fatal("layer menu:", m)
	}
	if m := labels("board"); !strings.Contains(m, "Add component") || !strings.Contains(m, "Save HTML") {
		t.Fatal("canvas menu:", m)
	}
	if m := labels("css"); !strings.Contains(m, "Paste") {
		t.Fatal("text fields keep the edit menu:", m)
	}
	name := s.Active().Name
	n := len(s.Layers)
	s.page.ContextMenuFor("art-" + name)
	must(t, s.page.MenuAction(t.Context(), "ctx-remove"))
	if len(s.Layers) != n-1 {
		t.Fatal("menu action did not delete the layer")
	}
}

func TestRecentComponents(t *testing.T) {
	s := openDesktop(t)
	click(t, s, "library")
	for _, k := range []string{"Card", "Star", "Card", "Alert", "Badge", "Link", "Input"} {
		s.insert(k, 10, 10)
	}
	rows := s.RecentRows()
	if len(rows) != recentMax || rows[0].ID != "rec-Input" || rows[len(rows)-1].ID == "rec-Star" {
		t.Fatalf("recent rows %+v", rows)
	}
	s.refresh()
	must(t, s.page.Redraw(t.Context()))
	before := len(s.Layers)
	click(t, s, "rec-Alert")
	if len(s.Layers) != before+1 || s.recent[0] != "Alert" {
		t.Fatal("recent row did not insert and move to the top")
	}
	s.LibQuery = "star"
	if s.RecentRows() != nil {
		t.Fatal("search should hide recents")
	}
}

func TestEveryPresetExportsAndStyles(t *testing.T) {
	page, err := os.ReadFile("studio.html")
	must(t, err)
	s := openDesktop(t)
	for _, p := range presets {
		if !strings.Contains(string(page), "@keyframes own-"+p.ID+"{") {
			t.Fatal("studio.html is missing keyframes for", p.ID)
		}
		fire(t, s, "anim-"+p.ID)
		if s.Active().Anim != p.ID {
			t.Fatal("preset not applied", p.ID)
		}
		if _, err := parseDocument(s.document()); err != nil {
			t.Fatal(p.ID, err)
		}
	}
}

func TestPresetListScrolls(t *testing.T) {
	s := openDesktop(t)
	click(t, s, "tab-motion")
	if len(s.Presets()) != animRows || s.Presets()[0].ID != "anim-none" {
		t.Fatal("first window wrong")
	}
	list := box(t, s, "anims")
	for range 3 {
		if ok, err := s.wheel(t.Context(), list.X+10, list.Y+10, 0, 1); err != nil || !ok {
			t.Fatal("wheel over the list should be consumed", err)
		}
	}
	if s.AnimOffset != 3 || s.Presets()[0].ID != "anim-slide" {
		t.Fatalf("offset %d first %s", s.AnimOffset, s.Presets()[0].ID)
	}
	if ok, _ := s.wheel(t.Context(), 5, 5, 0, 1); ok {
		t.Fatal("wheel outside the list must pass through")
	}
	must(t, s.page.Redraw(t.Context()))
	for range 5 {
		click(t, s, "anims-down")
	}
	if last := len(presets) + 1 - animRows; s.AnimOffset != last {
		t.Fatalf("offset %d want %d", s.AnimOffset, last)
	}
	click(t, s, "anims-up")
	if s.AnimOffset >= len(presets)+1-animRows {
		t.Fatal("up did not scroll back")
	}
	click(t, s, s.Presets()[2].ID)
	if s.Active().Anim == "" {
		t.Fatal("visible preset row should apply")
	}
}
