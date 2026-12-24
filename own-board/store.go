//go:build !js

package main

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"time"
)

// Card is one issue on the board. Priority is 0=none, 1=low, 2=medium, 3=high.
type Card struct {
	ID, Title, Description, Label string
	Priority                      int
	Created, Updated              time.Time
	Num                           int    // the number in the key, as in OWN-12
	Type                          string // "story", "bug" or "task"
	Points                        int
	DoneAt                        time.Time // zero until the issue reaches done
	Assignee                      string    // a team ID, empty when unassigned
}

// Sprint is the sprint in progress.
type Sprint struct {
	Number     int
	Start, End time.Time
}

// SprintRecord is the velocity of a finished sprint, in story points.
type SprintRecord struct {
	Number, Committed, Completed int
}

// Column is an ordered list of cards.
type Column struct {
	ID, Title string
	Cards     []Card
}

// boardDirPerm keeps the board directory private to the user.
const boardDirPerm = 0o700

// boardFile is the on-disk JSON document.
type boardFile struct {
	Version int // which one-time upgrades have run
	Columns []Column
	Sprint  Sprint
	History []SprintRecord
	Archive []Card // issues finished in earlier sprints
	LastNum int
}

const (
	doneColumn  = "done"
	sprintDays  = 14
	defaultType = "task"
	// boardVersion 1 added assignees.
	boardVersion = 1
)

// assignSamples gives the sample cards of a board saved before assignees their
// people. A card someone has assigned is left alone.
func (b *boardFile) assignSamples() {
	who := map[string]string{}
	for _, c := range sampleCards() {
		who[c.title] = c.assignee
	}
	for i := range b.Columns {
		for j := range b.Columns[i].Cards {
			if c := &b.Columns[i].Cards[j]; c.Assignee == "" {
				c.Assignee = who[c.Title]
			}
		}
	}
}

// upgrade fills what boards saved by earlier versions do not have.
func (b *boardFile) upgrade(now time.Time) {
	if b.Version < boardVersion {
		b.assignSamples()
		b.Version = boardVersion
	}
	if b.Sprint.Number == 0 {
		b.Sprint = Sprint{Number: 1, Start: now, End: now.AddDate(0, 0, sprintDays)}
	}
	for i := range b.Columns {
		for j := range b.Columns[i].Cards {
			c := &b.Columns[i].Cards[j]
			if c.Num == 0 {
				b.LastNum++
				c.Num = b.LastNum
			}
			if c.Type == "" {
				c.Type = defaultType
			}
			if b.Columns[i].ID == doneColumn && c.DoneAt.IsZero() {
				c.DoneAt = c.Updated
			}
		}
	}
}

// Sprint returns the sprint in progress and the finished ones, oldest first.
func (s *Store) Sprint() (Sprint, []SprintRecord) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.board.Sprint, slices.Clone(s.board.History)
}

// CompleteSprint records the sprint's velocity, archives the done issues and
// starts the next sprint with the unfinished ones.
func (s *Store) CompleteSprint(now time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	done, err := s.column(doneColumn)
	if err != nil {
		return err
	}
	r := SprintRecord{Number: s.board.Sprint.Number}
	for _, col := range s.board.Columns {
		for _, c := range col.Cards {
			r.Committed += c.Points
		}
	}
	for _, c := range done.Cards {
		r.Completed += c.Points
	}
	s.board.History = append(s.board.History, r)
	s.board.Archive = append(s.board.Archive, done.Cards...)
	done.Cards = nil
	s.board.Sprint = Sprint{Number: r.Number + 1, Start: now, End: now.AddDate(0, 0, sprintDays)}
	s.dirty = true
	return nil
}

// Store holds the board in memory. Mutations only mark it dirty; Flush saves it.
type Store struct {
	mu    sync.Mutex
	path  string
	board boardFile
	dirty bool
}

// DefaultPath is where the app keeps its board.
func DefaultPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "OwnBoard", "board.json"), nil
}

// OpenStore loads the board at path, or starts an empty one if there is no file.
// A file that cannot be read as a board is an error and is left untouched.
func OpenStore(path string) (*Store, error) {
	s := &Store{path: path}
	data, err := os.ReadFile(filepath.Clean(path))
	if errors.Is(err, fs.ErrNotExist) {
		s.board.Columns = []Column{
			{ID: "todo", Title: "To do"},
			{ID: "in-progress", Title: "In progress"},
			{ID: "done", Title: "Done"},
		}
		s.board.upgrade(time.Now().Round(0))
		return s, nil
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(data, &s.board); err != nil {
		return nil, fmt.Errorf("corrupt board file %s: %w", path, err)
	}
	// Valid JSON such as {} or null is not a board; saving over it would lose it.
	if len(s.board.Columns) == 0 {
		return nil, fmt.Errorf("corrupt board file %s: no columns", path)
	}
	s.board.upgrade(time.Now().Round(0))
	return s, nil
}

// Columns returns a copy of the board in display order.
func (s *Store) Columns() []Column {
	s.mu.Lock()
	defer s.mu.Unlock()
	cols := slices.Clone(s.board.Columns)
	for i := range cols {
		cols[i].Cards = slices.Clone(cols[i].Cards)
	}
	return cols
}

// AddCard appends a new card to the end of a column.
func (s *Store) AddCard(columnID, title string) (Card, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	col, err := s.column(columnID)
	if err != nil {
		return Card{}, err
	}
	now := time.Now().Round(0) // drop the monotonic reading, which is not saved
	s.board.LastNum++
	c := Card{ID: rand.Text(), Title: title, Created: now, Updated: now, Num: s.board.LastNum, Type: defaultType}
	if columnID == doneColumn {
		c.DoneAt = now
	}
	col.Cards = append(col.Cards, c)
	s.dirty = true
	return c, nil
}

// UpdateCard replaces the editable fields of the card with c.ID. Created is
// kept and Updated is set to now.
func (s *Store) UpdateCard(c Card) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	col, i, err := s.card(c.ID)
	if err != nil {
		return err
	}
	c.Created = col.Cards[i].Created
	c.Updated = time.Now().Round(0)
	col.Cards[i] = c
	s.dirty = true
	return nil
}

// MoveCard puts a card at index in a column. The index counts positions after
// the card has been taken out, and is clamped to the column.
func (s *Store) MoveCard(cardID, toColumnID string, index int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	from, i, err := s.card(cardID)
	if err != nil {
		return err
	}
	to, err := s.column(toColumnID)
	if err != nil {
		return err
	}
	c := from.Cards[i]
	c.Updated = time.Now().Round(0)
	switch {
	case to.ID != doneColumn:
		c.DoneAt = time.Time{}
	case from.ID != doneColumn:
		c.DoneAt = c.Updated
	}
	from.Cards = slices.Delete(from.Cards, i, i+1)
	index = max(0, min(index, len(to.Cards)))
	to.Cards = slices.Insert(to.Cards, index, c)
	s.dirty = true
	return nil
}

// DeleteCard removes a card from the board.
func (s *Store) DeleteCard(cardID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	col, i, err := s.card(cardID)
	if err != nil {
		return err
	}
	col.Cards = slices.Delete(col.Cards, i, i+1)
	s.dirty = true
	return nil
}

// Flush saves unsaved changes by writing a temporary file and renaming it over
// the board, so a failed save leaves the previous file intact.
func (s *Store) Flush() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.dirty {
		return nil
	}
	data, err := json.MarshalIndent(s.board, "", "  ")
	if err != nil {
		return err
	}
	dir := filepath.Dir(s.path)
	if err := os.MkdirAll(dir, boardDirPerm); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, "board-*.tmp")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(tmp.Name()) }() // no-op after the rename
	_, err = tmp.Write(data)
	if err == nil {
		err = tmp.Sync()
	}
	if err := errors.Join(err, tmp.Close()); err != nil {
		return err
	}
	if err := os.Rename(tmp.Name(), s.path); err != nil {
		return err
	}
	s.dirty = false
	return nil
}

// column finds a column by ID. The caller holds s.mu.
func (s *Store) column(id string) (*Column, error) {
	for i := range s.board.Columns {
		if s.board.Columns[i].ID == id {
			return &s.board.Columns[i], nil
		}
	}
	return nil, fmt.Errorf("unknown column %q", id)
}

// card finds the column and position of a card. The caller holds s.mu.
func (s *Store) card(id string) (*Column, int, error) {
	for i := range s.board.Columns {
		col := &s.board.Columns[i]
		for j := range col.Cards {
			if col.Cards[j].ID == id {
				return col, j, nil
			}
		}
	}
	return nil, 0, fmt.Errorf("unknown card %q", id)
}
