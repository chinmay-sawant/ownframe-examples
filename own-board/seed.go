//go:build !js

//nolint:mnd // sample data
package main

import "time"

type sampleCard struct {
	column, kind, title, description, label, assignee string
	priority, points, doneAgo                         int
}

// sampleCards is what a new board starts with. The titles also tell an older
// board which of its cards are samples and can be given an assignee.
func sampleCards() []sampleCard {
	return []sampleCard{
		{"todo", "story", "Draft the launch announcement", "A short post for the blog, plus two screenshots.", "Docs", "carla", 2, 3, 0},
		{"todo", "story", "Keyboard shortcuts for moving cards", "Arrow keys with a modifier should move the focused card.", "Board", "ben", 2, 5, 0},
		{"todo", "task", "Collect feedback from the first five users", "", "Research", "elin", 1, 2, 0},
		{"todo", "bug", "Date on archived items is one day off", "It happens near midnight.", "Reports", "dev", 3, 2, 0},
		{"todo", "task", "Tidy up the settings screen", "", "Design", "", 1, 1, 0},
		{"in-progress", "story", "Design the empty states", "Friendly hints for a new column and an empty search.", "Design", "carla", 2, 3, 0},
		{"in-progress", "story", "Save the board automatically", "Write to a temporary file, then rename it over the board.", "Storage", "asha", 3, 5, 0},
		{"in-progress", "bug", "Search misses labels with capitals", "", "Board", "ben", 2, 1, 0},
		{"done", "task", "Set up the project", "Module, tests and linting.", "Chore", "asha", 1, 2, 5},
		{"done", "story", "Sketch the three-column layout", "", "Design", "carla", 2, 3, 4},
		{"done", "story", "Drag cards between columns", "", "Board", "dev", 3, 5, 2},
		{"done", "bug", "Window does not redraw on resize", "", "Board", "elin", 3, 2, 1},
	}
}

// seed fills a board that has never been saved: a sprint halfway through and
// six finished ones, so the board and the reports have something to show.
func seed(s *Store) error {
	now := time.Now().Round(0)
	for _, c := range sampleCards() {
		card, err := s.AddCard(c.column, c.title)
		if err != nil {
			return err
		}
		card.Description, card.Label, card.Priority = c.description, c.label, c.priority
		card.Type, card.Points, card.Assignee = c.kind, c.points, c.assignee
		if c.doneAgo > 0 {
			card.DoneAt = now.AddDate(0, 0, -c.doneAgo)
		}
		if err := s.UpdateCard(card); err != nil {
			return err
		}
	}
	s.mu.Lock()
	s.board.Sprint = Sprint{Number: 7, Start: now.AddDate(0, 0, -6), End: now.AddDate(0, 0, sprintDays-6)}
	s.board.History = []SprintRecord{{1, 21, 16}, {2, 24, 22}, {3, 30, 21}, {4, 26, 26}, {5, 31, 27}, {6, 32, 30}}
	s.dirty = true
	s.mu.Unlock()
	return s.Flush()
}
