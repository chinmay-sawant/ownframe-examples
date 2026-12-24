//go:build !js

package main

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func openTemp(t *testing.T) (*Store, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "OwnBoard", "board.json")
	s, err := OpenStore(path)
	if err != nil {
		t.Fatal(err)
	}
	return s, path
}

func addCards(t *testing.T, s *Store, column string, titles ...string) []Card {
	t.Helper()
	cards := make([]Card, 0, len(titles))
	for _, title := range titles {
		c, err := s.AddCard(column, title)
		if err != nil {
			t.Fatal(err)
		}
		cards = append(cards, c)
	}
	return cards
}

func titles(col Column) string {
	var b strings.Builder
	for _, c := range col.Cards {
		b.WriteString(c.Title)
	}
	return b.String()
}

func TestOpenMissingFile(t *testing.T) {
	s, path := openTemp(t)
	var got []string
	for _, col := range s.Columns() {
		got = append(got, col.Title)
		if len(col.Cards) != 0 {
			t.Errorf("%s has %d cards", col.Title, len(col.Cards))
		}
	}
	if want := []string{"To do", "In progress", "Done"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("columns = %q, want %q", got, want)
	}
	if err := s.Flush(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("flush without changes wrote a file: %v", err)
	}
}

func TestOpenCorruptFile(t *testing.T) {
	for _, content := range []string{"", "{", "null", "{}", `{"Columns":[]}`, `{"Columns":3}`} {
		path := filepath.Join(t.TempDir(), "board.json")
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := OpenStore(path); err == nil {
			t.Errorf("OpenStore accepted %q", content)
		}
		got, err := os.ReadFile(filepath.Clean(path))
		if err != nil || string(got) != content {
			t.Errorf("file %q changed to %q (%v)", content, got, err)
		}
	}
}

func TestMoveCard(t *testing.T) {
	tests := []struct {
		name       string
		card       int
		to         string
		index      int
		todo, done string
	}{
		{"down within column", 0, "todo", 2, "BCAD", ""},
		{"up within column", 3, "todo", 1, "ADBC", ""},
		{"same place", 1, "todo", 1, "ABCD", ""},
		{"clamped high", 0, "todo", 99, "BCDA", ""},
		{"clamped low", 2, "todo", -5, "CABD", ""},
		{"other column", 1, "done", 7, "ACD", "B"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, _ := openTemp(t)
			cards := addCards(t, s, "todo", "A", "B", "C", "D")
			if err := s.MoveCard(cards[tt.card].ID, tt.to, tt.index); err != nil {
				t.Fatal(err)
			}
			cols := s.Columns()
			if got := titles(cols[0]); got != tt.todo {
				t.Errorf("todo = %q, want %q", got, tt.todo)
			}
			if got := titles(cols[2]); got != tt.done {
				t.Errorf("done = %q, want %q", got, tt.done)
			}
		})
	}
}

func TestUpdateDeleteAndReload(t *testing.T) {
	s, path := openTemp(t)
	cards := addCards(t, s, "todo", "A", "B")
	if cards[0].ID == cards[1].ID {
		t.Fatal("duplicate card ID")
	}
	edit := Card{ID: cards[0].ID, Title: "A2", Description: "d", Label: "bug", Priority: 3}
	if err := s.UpdateCard(edit); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteCard(cards[1].ID); err != nil {
		t.Fatal(err)
	}
	if err := s.Flush(); err != nil {
		t.Fatal(err)
	}
	reloaded, err := OpenStore(path)
	if err != nil {
		t.Fatal(err)
	}
	got := reloaded.Columns()[0].Cards
	if len(got) != 1 {
		t.Fatalf("cards = %d, want 1", len(got))
	}
	c := got[0]
	if c.Title != "A2" || c.Description != "d" || c.Label != "bug" || c.Priority != 3 {
		t.Errorf("card = %+v", c)
	}
	if !c.Created.Equal(cards[0].Created) || c.Updated.Before(c.Created) {
		t.Errorf("times: created %v updated %v", c.Created, c.Updated)
	}
	files, err := os.ReadDir(filepath.Dir(path))
	if err != nil || len(files) != 1 {
		t.Errorf("files left behind: %v (%v)", files, err)
	}
}

func TestColumnsIsACopy(t *testing.T) {
	s, _ := openTemp(t)
	addCards(t, s, "todo", "A")
	cols := s.Columns()
	cols[0].Title = "x"
	cols[0].Cards[0].Title = "x"
	if got := s.Columns()[0]; got.Title != "To do" || got.Cards[0].Title != "A" {
		t.Fatalf("store changed through the copy: %+v", got)
	}
}

func TestUnknownIDs(t *testing.T) {
	s, _ := openTemp(t)
	card := addCards(t, s, "todo", "A")[0]
	_, addErr := s.AddCard("nope", "B")
	for name, err := range map[string]error{
		"add":         addErr,
		"update":      s.UpdateCard(Card{ID: "nope"}),
		"move card":   s.MoveCard("nope", "done", 0),
		"move column": s.MoveCard(card.ID, "nope", 0),
		"delete":      s.DeleteCard("nope"),
	} {
		if err == nil {
			t.Errorf("%s: no error", name)
		}
	}
	if got := titles(s.Columns()[0]); got != "A" {
		t.Errorf("todo = %q after failed calls", got)
	}
}
