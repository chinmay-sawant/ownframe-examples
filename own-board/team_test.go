//go:build !js

package main

import (
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// shown is the titles of every card that passes the filters.
func shown(a *app) []string {
	var out []string
	for i := range a.cols {
		out = append(out, cardTitles(a.visible(i))...)
	}
	return out
}

func rightClick(t *testing.T, a *app, id string) {
	t.Helper()
	b := boxOf(t, a, id)
	x, y := int(b.X+b.W/2), int(b.Y+b.H/2)
	if !a.presentMenu(x, y, a.page.ContextMenuFor(id)) {
		t.Fatal("the engine would draw its own menu")
	}
}

// pick clicks the open menu's row with label.
func pick(t *testing.T, a *app, label string) {
	t.Helper()
	if a.menu == nil {
		t.Fatal("no menu is open")
	}
	i := slices.IndexFunc(a.menu.items, func(m menuItem) bool { return m.label == label })
	if i < 0 {
		t.Fatal("no menu row", label)
	}
	click(t, a, "ctx-"+strconv.Itoa(i))
}

func TestFilters(t *testing.T) {
	a, _ := setup(t)
	all := len(shown(a))

	click(t, a, "who-asha")
	if got := len(shown(a)); got != 2 {
		t.Fatalf("Asha has %d issues shown, want 2", got)
	}
	click(t, a, "who-none")
	if got := shown(a); len(got) != 3 || !slices.Contains(got, "Tidy up the settings screen") {
		t.Fatalf("Asha and unassigned = %q", got)
	}
	click(t, a, "f-type")
	pick(t, a, "Story")
	if got := shown(a); !slices.Equal(got, []string{"Save the board automatically"}) {
		t.Fatalf("stories = %q", got)
	}
	click(t, a, "f-prio")
	snap(t, a, "priority-menu")
	pick(t, a, "Low")
	if got := shown(a); len(got) != 0 {
		t.Fatalf("low stories = %q", got)
	}
	snap(t, a, "filtered-empty")
	click(t, a, "clear")
	if len(shown(a)) != all || a.filtered() {
		t.Fatal("Clear filters left some in place")
	}

	a.query = "carla m"
	if got := len(shown(a)); got != 3 {
		t.Fatalf("searching a name shows %d issues, want 3", got)
	}
}

// A new issue takes the filtered person; one that the filters would hide
// clears them.
func TestCreateWhileFiltered(t *testing.T) {
	a, _ := setup(t)
	add := func(title string, extra ...string) Card {
		t.Helper()
		click(t, a, "create")
		for _, id := range extra {
			click(t, a, id)
		}
		must(t, a.page.Form().Focus(t.Context(), "c-title"))
		must(t, a.page.Edit().Type(t.Context(), title))
		click(t, a, "create-ok")
		last := a.cols[0].Cards[len(a.cols[0].Cards)-1]
		if _, ok := a.page.BoxByID("card-" + last.ID); !ok || last.Title != title {
			t.Fatalf("new issue %q is not on screen", title)
		}
		return last
	}
	click(t, a, "who-ben")
	if c := add("For Ben"); c.Assignee != "ben" || !a.who["ben"] {
		t.Fatalf("assignee %q, filters %v", c.Assignee, a.who)
	}
	if c := add("For Dev", "set-who-dev"); c.Assignee != "dev" || a.filtered() {
		t.Fatalf("assignee %q, filters %v", c.Assignee, a.who)
	}
}

func TestContextMenu(t *testing.T) {
	a, _ := setup(t)
	card := a.cols[1].Cards[0]
	id := "card-" + card.ID

	rightClick(t, a, id)
	snap(t, a, "context-menu")
	pick(t, a, "Move to Done")
	if _, col, _ := a.findCard(card.ID); col != 2 || a.menu != nil || a.dialog != "" {
		t.Fatalf("column %d, dialog %q", col, a.dialog)
	}
	rightClick(t, a, id)
	pick(t, a, "Assign to Elin Larsson")
	if c, _, _ := a.findCard(card.ID); c.Assignee != "elin" {
		t.Fatalf("assignee = %q", c.Assignee)
	}
	rightClick(t, a, id)
	click(t, a, "ctx-catch")
	if a.menu != nil || a.dialog != "" {
		t.Fatal("clicking away did not just close the menu")
	}
	rightClick(t, a, id)
	pick(t, a, "Delete…")
	click(t, a, "keep")
	if _, _, ok := a.findCard(card.ID); !ok || a.dialog != "" {
		t.Fatalf("cancel: dialog %q", a.dialog)
	}
	rightClick(t, a, id)
	pick(t, a, "Delete…")
	click(t, a, "del-ok")
	if _, _, ok := a.findCard(card.ID); ok {
		t.Fatal("card was not deleted")
	}
	rightClick(t, a, "add-todo") // the footer of a column
	pick(t, a, "Create issue")
	if a.dialog != dialogCreate {
		t.Fatal("no Create dialog")
	}
}

func TestReportsFollowTheBoard(t *testing.T) {
	a, _ := setup(t)
	current := func() SprintRecord { return a.recent()[len(a.recent())-1] }
	total, done := a.points()
	if got := current(); got != (SprintRecord{7, total, done}) || len(a.recent()) != velocityShown {
		t.Fatalf("current bar = %+v of %d", got, len(a.recent()))
	}
	average := a.averageVelocity()

	card := a.cols[0].Cards[1] // five points
	a.commit(a.store.MoveCard(card.ID, doneColumn, 0))
	if got := current().Completed; got != done+5 || a.averageVelocity() <= average {
		t.Fatalf("after a move: completed %d, average %d", got, a.averageVelocity())
	}
	card.Points = 13
	a.commit(a.store.UpdateCard(card))
	if got := current().Committed; got != total+8 {
		t.Fatalf("after an edit: committed %d", got)
	}
	a.commit(a.store.DeleteCard(card.ID))
	if got := current().Committed; got != total-5 {
		t.Fatalf("after a delete: committed %d", got)
	}
	added, err := a.store.AddCard("todo", "No estimate")
	must(t, err)
	a.commit(nil)
	if a.unestimated() != 1 || added.Points != 0 {
		t.Fatalf("unestimated = %d", a.unestimated())
	}
}

func TestEmptyBoard(t *testing.T) {
	a, _ := setup(t)
	for _, col := range a.cols {
		for _, c := range col.Cards {
			must(t, a.store.DeleteCard(c.ID))
		}
	}
	a.commit(nil)
	must(t, a.redraw(t.Context()))
	snap(t, a, "empty-board")
	click(t, a, "complete")
	snap(t, a, "empty-complete")
	if _, ok := a.page.BoxByID("complete-ok"); ok {
		t.Fatal("an empty sprint can be completed")
	}
	click(t, a, "cancel")
	click(t, a, "nav-reports")
	snap(t, a, "empty-reports")
}

func TestAssigneeIsSaved(t *testing.T) {
	a, path := setup(t)
	id := a.cols[0].Cards[0].ID
	must(t, a.openCard(t.Context(), id))
	click(t, a, "set-who-dev")
	store, err := OpenStore(path)
	must(t, err)
	if got := store.Columns()[0].Cards[0].Assignee; got != "dev" {
		t.Fatalf("saved assignee %q", got)
	}
	click(t, a, "set-who-none")
	store, err = OpenStore(path)
	must(t, err)
	if got := store.Columns()[0].Cards[0].Assignee; got != "" {
		t.Fatalf("saved assignee %q, want none", got)
	}
}

func TestEnterInTheSummaryFinishes(t *testing.T) {
	a, _ := setup(t)
	ctx := t.Context()
	id := a.cols[0].Cards[0].ID
	must(t, a.openCard(ctx, id))
	must(t, a.page.Form().Focus(ctx, "f-title"))
	must(t, a.page.Edit().KeyDown(ctx, "enter"))
	c, _, _ := a.findCard(id)
	if a.dialog != "" || strings.Contains(c.Title, "\n") || c.Title == "" {
		t.Fatalf("dialog %q, summary %q", a.dialog, c.Title)
	}
}

// A board saved before assignees gives its sample cards people, once.
func TestUpgradeAssignsSamples(t *testing.T) {
	path := filepath.Join(t.TempDir(), "board.json")
	must(t, os.WriteFile(path, []byte(`{"Columns":[{"ID":"todo","Title":"To do","Cards":[
		{"ID":"a","Title":"Set up the project","Num":1,"Type":"task"},
		{"ID":"b","Title":"My own card","Num":2,"Type":"bug","Description":"keep me"}]}],"LastNum":2}`), 0o600))
	before, err := os.ReadFile(filepath.Clean(path))
	must(t, err)
	s, err := OpenStore(path)
	must(t, err)
	cards := s.Columns()[0].Cards
	if cards[0].Assignee != "asha" || cards[1].Assignee != "" || cards[1].Description != "keep me" {
		t.Fatalf("upgraded to %+v", cards)
	}
	must(t, s.Flush())
	if after, err := os.ReadFile(filepath.Clean(path)); err != nil || string(after) != string(before) {
		t.Fatalf("opening rewrote the file (%v)", err)
	}

	cards[0].Assignee = ""
	must(t, s.UpdateCard(cards[0]))
	must(t, s.Flush())
	s, err = OpenStore(path)
	must(t, err)
	if got := s.Columns()[0].Cards[0].Assignee; got != "" {
		t.Fatalf("an unassigned sample was assigned again: %q", got)
	}
}

// TestDialogsWithHardText draws dialogs and cards with text that could break
// them, at the smallest and a large size.
func TestDialogsWithHardText(t *testing.T) {
	a, _ := setup(t)
	ctx := t.Context()
	c := a.cols[0].Cards[0]
	c.Title = `Fix <b>bold</b> & "quotes" {{.}} in a very long summary that keeps going well past the width of any field on the screen`
	c.Description = "First line <script>alert(1)</script>\nSecond & third\n\n" + strings.Repeat("A long paragraph of text that must wrap. ", 12) +
		"\n" + strings.Repeat("Another line\n", 20)
	c.Label = strings.Repeat("enormouslabel", 6)
	must(t, a.store.UpdateCard(c))
	long := a.cols[0].Cards[1]
	long.Title = strings.Repeat("unbroken", 30)
	must(t, a.store.UpdateCard(long))
	a.commit(nil)
	for _, size := range [][2]int{{minimumWidth, minimumHeight}, {1920, 1080}} {
		a.page.SetSize(size[0], size[1])
		must(t, a.redraw(ctx))
		suffix := "-" + strconv.Itoa(size[0])
		snap(t, a, "hard-board"+suffix)
		must(t, a.openCard(ctx, c.ID))
		snap(t, a, "hard-issue"+suffix)
		for _, id := range []string{"set-who-none", "set-points-13", "f-label", "del", "close"} {
			b := boxOf(t, a, id)
			if b.X+b.W > float64(size[0]) || b.Y+b.H > float64(size[1]) {
				t.Errorf("%v: %s is outside the window", size, id)
			}
		}
		click(t, a, "close")
		click(t, a, "create")
		click(t, a, "create-ok")
		snap(t, a, "hard-create"+suffix)
		click(t, a, "cancel")
		click(t, a, "nav-reports")
		snap(t, a, "hard-reports"+suffix)
		must(t, func() error { _, err := a.onWheel(ctx, 500, 300, 0, -100); return err }())
		snap(t, a, "hard-reports-end"+suffix)
		click(t, a, "nav-board")
	}
}
