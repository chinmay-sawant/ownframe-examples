//go:build !js

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/chinmay-sawant/ownframe"
)

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func setup(t *testing.T) (*app, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "board.json")
	a, err := newApp(path)
	must(t, err)
	must(t, a.page.Redraw(t.Context()))
	return a, path
}

func boxOf(t *testing.T, a *app, id string) ownframe.Box {
	t.Helper()
	b, ok := a.page.BoxByID(id)
	if !ok {
		t.Fatal("missing box", id)
	}
	return b
}

func click(t *testing.T, a *app, id string) {
	t.Helper()
	b := boxOf(t, a, id)
	must(t, a.page.Click(t.Context(), b.X+b.W/2, b.Y+b.H/2))
}

func cardTitles(cards []Card) []string {
	out := make([]string, len(cards))
	for i, c := range cards {
		out[i] = c.Title
	}
	return out
}

// snap writes a screenshot when OWN_BOARD_SNAP names a directory.
func snap(t *testing.T, a *app, name string) {
	t.Helper()
	if dir := os.Getenv("OWN_BOARD_SNAP"); dir != "" {
		//nolint:gosec // the developer names the screenshot directory
		must(t, os.WriteFile(filepath.Join(dir, name+".png"), a.page.Probe().PNG(), 0o600))
	}
}

// dragTo drags a card by its middle to a point, through the page's pointer
// entry points.
func dragTo(t *testing.T, a *app, cardID string, x, y float64) {
	t.Helper()
	from := boxOf(t, a, "card-"+cardID)
	p := a.page.Testing()
	ok, err := p.BeginDrag(t.Context(), from.X+from.W/2, from.Y+from.H/2)
	must(t, err)
	if !ok {
		t.Fatal("card was not draggable")
	}
	for step := 1; step <= 4; step++ {
		f := float64(step) / 4
		must(t, p.MoveDrag(t.Context(), from.X+from.W/2+(x-from.X-from.W/2)*f, from.Y+from.H/2+(y-from.Y-from.H/2)*f))
	}
	snap(t, a, "dragging")
	must(t, p.EndDrag(t.Context()))
}

func TestSampleCardsOnlyForANewFile(t *testing.T) {
	a, path := setup(t)
	if len(a.cols[0].Cards) == 0 {
		t.Fatal("a new board has no sample cards")
	}
	for _, col := range a.cols {
		for _, c := range col.Cards {
			must(t, a.store.DeleteCard(c.ID))
		}
	}
	must(t, a.store.Flush())
	again, err := newApp(path)
	must(t, err)
	if n := len(again.cols[0].Cards) + len(again.cols[1].Cards) + len(again.cols[2].Cards); n != 0 {
		t.Fatalf("an emptied board was refilled with %d cards", n)
	}
}

func TestDragBetweenAndWithinColumns(t *testing.T) {
	a, path := setup(t)
	moved := a.cols[0].Cards[0]
	target := boxOf(t, a, "card-"+a.cols[1].Cards[1].ID)
	// Above the middle of the second card in progress.
	dragTo(t, a, moved.ID, target.X+target.W/2, target.Y+4)
	if _, col, _ := a.findCard(moved.ID); col != 1 || a.cols[1].Cards[1].ID != moved.ID {
		t.Fatalf("in progress = %q, want %q second", cardTitles(a.cols[1].Cards), moved.Title)
	}
	if a.dialog != "" || a.drag != nil {
		t.Fatal("a drag must not open the card or stay active")
	}

	// Within a column: the first card to the end.
	first := a.cols[0].Cards[0]
	want := append(cardTitles(a.cols[0].Cards[1:]), first.Title)
	last := boxOf(t, a, "card-"+a.cols[0].Cards[len(a.cols[0].Cards)-1].ID)
	dragTo(t, a, first.ID, last.X+last.W/2, last.Y+last.H+60)
	if got := cardTitles(a.cols[0].Cards); !slices.Equal(got, want) {
		t.Fatalf("to do = %q, want %q", got, want)
	}

	reopened, err := OpenStore(path)
	must(t, err)
	if got := cardTitles(reopened.Columns()[0].Cards); !slices.Equal(got, want) {
		t.Fatalf("saved to do = %q, want %q", got, want)
	}
}

func TestDragOutsideColumnsAndSmallMoves(t *testing.T) {
	a, _ := setup(t)
	before := cardTitles(a.cols[0].Cards)
	dragTo(t, a, a.cols[0].Cards[1].ID, 300, 10) // onto the header
	if got := cardTitles(a.cols[0].Cards); !slices.Equal(got, before) {
		t.Fatalf("to do = %q, want it unchanged", got)
	}
	b := boxOf(t, a, "card-"+a.cols[0].Cards[0].ID)
	p := a.page.Testing()
	_, err := p.BeginDrag(t.Context(), b.X+10, b.Y+10)
	must(t, err)
	must(t, p.MoveDrag(t.Context(), b.X+13, b.Y+12))
	if a.drag.moved {
		t.Fatal("a small wobble lifted the card")
	}
	must(t, p.EndDrag(t.Context()))
	click(t, a, "card-"+a.cols[0].Cards[0].ID)
	if a.dialog != dialogIssue {
		t.Fatal("a click did not open the card")
	}
}

func TestDropWhileFiltered(t *testing.T) {
	a, _ := setup(t)
	click(t, a, "f-type")
	click(t, a, "ctx-1") // only stories show
	moved := a.visible(1)[0]
	target := a.visible(0)[1]
	box := boxOf(t, a, "card-"+target.ID)
	dragTo(t, a, moved.ID, box.X+box.W/2, box.Y+4)
	i := slices.IndexFunc(a.cols[0].Cards, func(c Card) bool { return c.ID == moved.ID })
	if i < 0 || a.cols[0].Cards[i+1].ID != target.ID {
		t.Fatalf("to do = %q, want %q just before %q", cardTitles(a.cols[0].Cards), moved.Title, target.Title)
	}
}

func TestCreateEditDelete(t *testing.T) {
	a, path := setup(t)
	ctx := t.Context()
	n := len(a.cols[0].Cards)
	click(t, a, "create")
	click(t, a, "create-ok")
	if !a.invalid || a.dialog != dialogCreate || len(a.cols[0].Cards) != n {
		t.Fatal("an issue without a summary was accepted")
	}
	must(t, a.page.Form().Focus(ctx, "c-title"))
	must(t, a.page.Edit().Type(ctx, "Water the plants"))
	click(t, a, "set-type-bug")
	click(t, a, "set-points-5")
	click(t, a, "set-prio-3")
	snap(t, a, "create")
	click(t, a, "create-ok")
	if a.dialog != "" || len(a.cols[0].Cards) != n+1 {
		t.Fatalf("cards=%d dialog=%q", len(a.cols[0].Cards), a.dialog)
	}
	card := a.cols[0].Cards[n]
	if card.Title != "Water the plants" || card.Type != "bug" || card.Points != 5 || card.Priority != 3 {
		t.Fatalf("created %+v", card)
	}

	must(t, a.openCard(ctx, card.ID))
	must(t, a.page.Form().Focus(ctx, "f-title"))
	must(t, a.page.Edit().Type(ctx, " today"))
	must(t, a.page.Form().Focus(ctx, "f-desc"))
	must(t, a.page.Edit().Type(ctx, "Both of them."))
	click(t, a, "set-col-done")
	snap(t, a, "issue")
	click(t, a, "close")

	store, err := OpenStore(path)
	must(t, err)
	done := store.Columns()[2].Cards
	saved := done[len(done)-1]
	if saved.Title != "Water the plants today" || saved.Description != "Both of them." || saved.DoneAt.IsZero() {
		t.Fatalf("saved card = %+v", saved)
	}

	must(t, a.openCard(ctx, card.ID))
	click(t, a, "del")
	snap(t, a, "delete")
	if _, _, ok := a.findCard(card.ID); !ok {
		t.Fatal("deleted without confirmation")
	}
	click(t, a, "del-ok")
	if _, _, ok := a.findCard(card.ID); ok || a.dialog != "" {
		t.Fatal("card was not deleted")
	}
}

func TestReportsAndCompletingASprint(t *testing.T) {
	a, path := setup(t)
	total, done := a.points()
	if left := a.burndown(time.Now()); left[0] != total || left[len(left)-1] != total-done {
		t.Fatalf("burndown = %v, want %d falling to %d", left, total, total-done)
	}
	open := len(a.cols[0].Cards) + len(a.cols[1].Cards)
	click(t, a, "nav-reports")
	snap(t, a, "reports")
	click(t, a, "nav-board")
	click(t, a, "complete")
	snap(t, a, "complete")
	click(t, a, "complete-ok")
	last := a.history[len(a.history)-1]
	if last != (SprintRecord{7, total, done}) || a.sprint.Number != 8 || len(a.cols[2].Cards) != 0 {
		t.Fatalf("record %+v, sprint %d", last, a.sprint.Number)
	}
	if len(a.cols[0].Cards)+len(a.cols[1].Cards) != open {
		t.Fatal("unfinished issues were lost")
	}
	store, err := OpenStore(path)
	must(t, err)
	if sprint, history := store.Sprint(); sprint.Number != 8 || len(history) != 7 {
		t.Fatalf("saved sprint %d with %d records", sprint.Number, len(history))
	}
}

// Boards saved before issue keys and sprints must still open.
func TestOpensAnOlderBoard(t *testing.T) {
	path := filepath.Join(t.TempDir(), "board.json")
	must(t, os.WriteFile(path, []byte(`{"Columns":[{"ID":"todo","Title":"To do","Cards":[{"ID":"x","Title":"Old card"}]},{"ID":"done","Title":"Done","Cards":[]}]}`), 0o600))
	s, err := OpenStore(path)
	must(t, err)
	c := s.Columns()[0].Cards[0]
	if sprint, _ := s.Sprint(); c.Num != 1 || c.Type != "task" || sprint.Number != 1 {
		t.Fatalf("upgraded to %+v, sprint %+v", c, sprint)
	}
}

func TestScrollingAColumn(t *testing.T) {
	a, _ := setup(t)
	for i := range 40 {
		_, err := a.store.AddCard("todo", fmt.Sprintf("Task %d %s", i, strings.Repeat("with a long title ", i%5)))
		must(t, err)
	}
	a.commit(nil)
	must(t, a.redraw(t.Context()))
	last := a.cols[0].Cards[len(a.cols[0].Cards)-1]
	if _, ok := a.page.BoxByID("card-" + last.ID); ok {
		t.Fatal("the last card should start out of view")
	}
	c := a.layout().cols[0]
	for range 100 {
		handled, err := a.onWheel(t.Context(), float64(c.X+20), float64(c.Body.Y+20), 0, -1)
		must(t, err)
		if !handled {
			t.Fatal("wheel over a column was not handled")
		}
	}
	box := boxOf(t, a, "card-"+last.ID)
	if bottom := box.Y + box.H; bottom > float64(c.Body.Y+c.Body.H) {
		t.Fatalf("last card ends at %.0f, past the column body", bottom)
	}
	snap(t, a, "scrolled")

	// Holding a card at the top edge scrolls back without moving the pointer.
	p := a.page.Testing()
	_, err := p.BeginDrag(t.Context(), box.X+box.W/2, box.Y+box.H/2)
	must(t, err)
	must(t, p.MoveDrag(t.Context(), box.X+box.W/2, float64(c.Body.Y+10)))
	before := a.scroll[0]
	must(t, p.Tick(t.Context()))
	if a.scroll[0] >= before {
		t.Fatalf("scroll = %d, want less than %d", a.scroll[0], before)
	}
	must(t, p.EndDrag(t.Context()))
}

// TestScreenSizes checks that the board reaches the edges of large screens and
// that the page never grows past the window.
func TestScreenSizes(t *testing.T) {
	a, _ := setup(t)
	for _, size := range [][2]int{{minimumWidth, minimumHeight}, {1920, 1080}, {2560, 1440}} {
		a.page.SetSize(size[0], size[1])
		must(t, a.redraw(t.Context()))
		check := func(name string) {
			t.Helper()
			snap(t, a, fmt.Sprintf("%s-%dx%d", name, size[0], size[1]))
			for _, b := range a.page.Boxes() {
				// A card scrolled past the end of its column is clipped there.
				if b.ID != "" && !strings.HasPrefix(b.ID, "card-") && (b.X+b.W > float64(size[0])+1 || b.Y+b.H > float64(size[1])+1) {
					t.Errorf("%v %s: %s ends outside the window: %+v", size, name, b.ID, b)
				}
			}
		}
		check("board")
		click(t, a, "create")
		check("create")
		click(t, a, "create-ok")
		check("invalid")
		click(t, a, "cancel")
		click(t, a, "card-"+a.cols[1].Cards[0].ID)
		check("issue")
		click(t, a, "close")
		click(t, a, "nav-reports")
		check("reports")
		click(t, a, "nav-board")
	}
}

func TestShortcuts(t *testing.T) {
	a, _ := setup(t)
	ctx := t.Context()
	must(t, a.page.Edit().KeyUp(ctx, "c"))
	if a.dialog != dialogCreate || a.page.Form().FocusID() != "c-title" {
		t.Fatalf("c: dialog=%q focus=%q", a.dialog, a.page.Form().FocusID())
	}
	must(t, a.page.Edit().KeyDown(ctx, "escape"))
	must(t, a.page.Edit().KeyUp(ctx, "slash"))
	if a.page.Form().FocusID() != "search" {
		t.Fatal("slash did not focus the search field")
	}
	must(t, a.page.Edit().KeyUp(ctx, "c"))
	if a.dialog != "" {
		t.Fatal("c typed into the search field opened the dialog")
	}
}

// A resized window must be laid out again without waiting for input.
func TestResizeRedraws(t *testing.T) {
	a, _ := setup(t)
	a.page.SetSize(1920, 1080)
	must(t, a.page.Testing().Tick(t.Context()))
	if box := boxOf(t, a, "card-"+a.cols[0].Cards[0].ID); a.drawnW != 1920 || box.W < 350 {
		t.Fatalf("board drawn %d wide, card %v", a.drawnW, box.W)
	}
}
