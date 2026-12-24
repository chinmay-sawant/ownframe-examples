//go:build !js

// Command own-board is a sprint board with reports, kept in a local JSON file.
//
//nolint:mnd // layout sizes are design values, written next to what they size
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"math"
	"os"
	"os/signal"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/chinmay-sawant/ownframe"
	"github.com/chinmay-sawant/ownframe-examples/internal/webui"
)

const (
	windowWidth   = 1400
	windowHeight  = 860
	minimumWidth  = 1000
	minimumHeight = 640
	saveDelay     = 600 * time.Millisecond
)

const (
	viewBoard   = "board"
	viewReports = "reports"

	dialogCreate = "create"
	dialogIssue  = "issue"
	dialogDelete = "delete"
	dialogSprint = "sprint"
)

// app is the whole state of the window. It belongs to the page loop.
type app struct {
	// drawnW and drawnH are the window size of the last redraw.
	drawnW, drawnH int
	page           *ownframe.Page
	store          *Store
	cols           []Column
	sprint         Sprint
	history        []SprintRecord

	view         string
	query, kind  string          // kind "" shows every issue type
	prio         int             // 0 shows every priority
	who          map[string]bool // selected assignees; none selected shows all
	menu         *popup
	fromMenu     bool  // the delete dialog was opened by a right click
	scroll       []int // per column, in pixels
	reportScroll int
	dialog       string
	editing      string // card ID the issue dialog shows
	draft        Card   // the issue being created
	draftCol     string
	invalid      bool // Create was pressed without a summary
	drag         *drag
	clipboard    string // used when there is no system clipboard
	// ghost is set when the browser draws the lifted card itself.
	ghost bool

	saveAt time.Time // pending debounced save, zero when none
	status string    // last save error
}

func newApp(path string) (*app, error) {
	_, statErr := os.Stat(path)
	store, err := OpenStore(path)
	if err != nil {
		return nil, err
	}
	a := &app{store: store, view: viewBoard, who: map[string]bool{}}
	if errors.Is(statErr, fs.ErrNotExist) {
		if err := seed(store); err != nil {
			return nil, err
		}
	}
	a.reload()
	a.scroll = make([]int, len(a.cols))

	p, err := ownframe.New(ownframe.Config{
		Title:     "OwnBoard",
		Render:    a.render,
		Width:     windowWidth,
		Height:    windowHeight,
		MinWidth:  minimumWidth,
		MinHeight: minimumHeight,
	})
	if err != nil {
		return nil, err
	}
	a.page = p
	p.SetData(a)
	p.Handle(ownframe.Handlers{
		Click:     a.onClick,
		Press:     a.onPress,
		DragStart: a.onDragStart,
		DragMove:  a.onDragMove,
		DragEnd:   a.onDragEnd,
		Wheel:     a.onWheel,
		KeyDown:   a.onKeyDown,
		KeyUp:     a.onKeyUp,
		Change:    a.onChange,
		Submit:    a.onSubmit,

		ContextMenuFor: a.contextTarget,
		PresentMenu:    a.presentMenu,
	})
	p.SetTick(a.onTick)
	return a, nil
}

// redraw re-reads nothing; it paints the current state.
func (a *app) redraw(ctx context.Context) error {
	a.drawnW, a.drawnH = a.page.Size()
	a.page.SetData(a)
	return a.page.Redraw(ctx)
}

// save writes pending changes now. A failure stays on screen and is retried by
// the next save, so it does not end the app.
func (a *app) save() {
	a.saveAt = time.Time{}
	if err := a.store.Flush(); err != nil {
		a.status = "Could not save: " + err.Error()
		return
	}
	a.status = ""
}

// reload reads the board back from the store.
func (a *app) reload() {
	a.cols = a.store.Columns()
	a.sprint, a.history = a.store.Sprint()
}

// commit reloads the columns after a mutation and saves.
func (a *app) commit(err error) {
	a.reload()
	if err != nil {
		a.status = err.Error()
		return
	}
	a.save()
}

// findCard returns the card with id and its column index.
func (a *app) findCard(id string) (Card, int, bool) {
	for i, col := range a.cols {
		for _, c := range col.Cards {
			if c.ID == id {
				return c, i, true
			}
		}
	}
	return Card{}, 0, false
}

func (a *app) columnIndex(id string) int {
	return slices.IndexFunc(a.cols, func(c Column) bool { return c.ID == id })
}

func (a *app) filtered() bool {
	return a.query != "" || a.kind != "" || a.prio != 0 || len(a.who) > 0
}

func key(c Card) string { return "OWN-" + strconv.Itoa(c.Num) }

func (a *app) matches(c Card) bool {
	who := personOf(c.Assignee)
	if a.kind != "" && c.Type != a.kind || a.prio != 0 && c.Priority != a.prio || len(a.who) > 0 && !a.who[who.ID] {
		return false
	}
	q := strings.ToLower(strings.TrimSpace(a.query))
	return q == "" || strings.Contains(strings.ToLower(key(c)+"\n"+c.Title+"\n"+c.Description+"\n"+c.Label+"\n"+who.Name), q)
}

// visible returns the cards of column i that pass the search and filters.
func (a *app) visible(i int) []Card {
	var out []Card
	for _, c := range a.cols[i].Cards {
		if a.matches(c) {
			out = append(out, c)
		}
	}
	return out
}

// open shows a dialog with the given field values, keeping Tab inside it.
func (a *app) open(ctx context.Context, dialog string, values map[string]string, scope ...string) error {
	a.dialog = dialog
	form := a.page.Form()
	form.SetFocusScope()
	if err := form.Focus(ctx, ""); err != nil {
		return err
	}
	// The controls exist only after a draw, and values are kept by ID.
	if err := a.redraw(ctx); err != nil {
		return err
	}
	for id, value := range values {
		form.SetFormValue(id, value)
	}
	form.SetFocusScope(scope...)
	return a.redraw(ctx)
}

func (a *app) closeDialog(ctx context.Context) error {
	a.dialog, a.editing = "", ""
	a.page.Form().SetFocusScope()
	if err := a.page.Form().Focus(ctx, ""); err != nil {
		return err
	}
	a.save()
	return a.redraw(ctx)
}

func (a *app) openCreate(ctx context.Context, columnID string) error {
	a.draft, a.draftCol, a.invalid = Card{Type: "story", Priority: 2}, columnID, false
	// Start from the filters, so the new issue shows on the filtered board.
	if a.kind != "" {
		a.draft.Type = a.kind
	}
	if a.prio != 0 {
		a.draft.Priority = a.prio
	}
	if len(a.who) == 1 {
		for id := range a.who {
			if id != nobody {
				a.draft.Assignee = id
			}
		}
	}
	err := a.open(ctx, dialogCreate, map[string]string{"c-title": "", "c-desc": "", "c-label": ""},
		"c-title", "c-desc", "c-label", "cancel", "create-ok")
	if err != nil {
		return err
	}
	a.page.Form().RequestFocus("c-title")
	return a.redraw(ctx)
}

func (a *app) openCard(ctx context.Context, id string) error {
	c, _, ok := a.findCard(id)
	if !ok {
		return nil
	}
	a.editing = id
	return a.open(ctx, dialogIssue, map[string]string{"f-title": c.Title, "f-desc": c.Description, "f-label": c.Label},
		"f-title", "f-desc", "f-label", "del", "close")
}

// create adds the drafted issue, or marks the summary when it is missing.
func (a *app) create(ctx context.Context) error {
	form := a.page.Form()
	title := strings.TrimSpace(form.FormValue("c-title"))
	if title == "" {
		a.invalid = true
		return a.redraw(ctx)
	}
	c, err := a.store.AddCard(a.draftCol, title)
	if err == nil {
		c.Type, c.Priority, c.Points = a.draft.Type, a.draft.Priority, a.draft.Points
		c.Assignee = a.draft.Assignee
		c.Description, c.Label = form.FormValue("c-desc"), strings.TrimSpace(form.FormValue("c-label"))
		err = a.store.UpdateCard(c)
	}
	a.commit(err)
	if err == nil {
		a.reveal(c)
	}
	return a.closeDialog(ctx)
}

// reveal keeps a new card from looking lost: it drops filters that hide the
// card and scrolls its column to the end, where the card is.
func (a *app) reveal(c Card) {
	if !a.matches(c) {
		a.clearFilters()
	}
	if _, i, ok := a.findCard(c.ID); ok {
		a.scroll[i] = math.MaxInt32 // the layout clamps it
	}
}

func (a *app) clearFilters() {
	a.query, a.kind, a.prio = "", "", 0
	clear(a.who)
	a.page.Form().SetFormValue("search", "")
}

func (a *app) onClick(ctx context.Context, box ownframe.Box) error {
	id := box.ID
	arg := func(prefix string) (string, bool) { return strings.CutPrefix(id, prefix) }
	number := func(v string) int {
		n, _ := strconv.Atoi(v) // the ids are written by the renderer
		return n
	}
	if a.menu != nil {
		return a.runMenu(ctx, id)
	}
	if strings.HasPrefix(id, "who-") || id == "f-type" || id == "f-prio" {
		return a.clickFilter(ctx, id)
	}
	if v, ok := arg("card-"); ok {
		return a.openCard(ctx, v)
	}
	if v, ok := arg("add-"); ok {
		return a.openCreate(ctx, v)
	}
	// The same buttons edit the draft in Create and the card in an issue.
	for prefix, change := range map[string]func(*Card, string){
		"set-type-":   func(c *Card, v string) { c.Type = v },
		"set-prio-":   func(c *Card, v string) { c.Priority = number(v) },
		"set-points-": func(c *Card, v string) { c.Points = number(v) },
		"set-who-": func(c *Card, v string) {
			if v == nobody {
				v = ""
			}
			c.Assignee = v
		},
	} {
		if v, ok := arg(prefix); ok {
			if a.dialog == dialogCreate {
				change(&a.draft, v)
				return a.redraw(ctx)
			}
			return a.editCard(ctx, func(c *Card) { change(c, v) })
		}
	}
	if v, ok := arg("set-col-"); ok {
		if a.dialog == dialogCreate {
			a.draftCol = v
		} else if _, from, found := a.findCard(a.editing); found && a.cols[from].ID != v {
			if to := a.columnIndex(v); to >= 0 {
				a.commit(a.store.MoveCard(a.editing, v, len(a.cols[to].Cards)))
			}
		}
		return a.redraw(ctx)
	}
	switch id {
	case "create":
		if len(a.cols) > 0 {
			return a.openCreate(ctx, a.cols[0].ID)
		}
	case "create-ok":
		return a.create(ctx)
	case "cancel", "close", "dialog-x", "scrim":
		return a.closeDialog(ctx)
	case "del":
		a.dialog, a.fromMenu = dialogDelete, false
		return a.redraw(ctx)
	case "keep":
		if a.fromMenu {
			return a.closeDialog(ctx)
		}
		a.dialog = dialogIssue
		return a.redraw(ctx)
	case "del-ok":
		a.commit(a.store.DeleteCard(a.editing))
		return a.closeDialog(ctx)
	case "complete":
		return a.open(ctx, dialogSprint, nil, "cancel", "complete-ok")
	case "complete-ok":
		a.commit(a.store.CompleteSprint(time.Now().Round(0)))
		clear(a.scroll)
		return a.closeDialog(ctx)
	case "nav-board", "nav-reports":
		a.view, a.reportScroll = strings.TrimPrefix(id, "nav-"), 0
		return a.redraw(ctx)
	case "clear":
		a.clearFilters()
		clear(a.scroll)
		return a.redraw(ctx)
	}
	return nil
}

// editCard applies change to the open card, saves, and redraws.
func (a *app) editCard(ctx context.Context, change func(*Card)) error {
	c, _, ok := a.findCard(a.editing)
	if !ok {
		return nil
	}
	change(&c)
	a.commit(a.store.UpdateCard(c))
	return a.redraw(ctx)
}

// onChange runs on every keystroke. Text edits are saved after a short pause.
func (a *app) onChange(ctx context.Context, box ownframe.Box) error {
	value := a.page.Form().FormValue(box.ID)
	// The summary wraps, but Enter still finishes the issue.
	if box.ID == "f-title" && strings.Contains(value, "\n") {
		value = strings.ReplaceAll(value, "\n", "")
		a.page.Form().SetFormValue(box.ID, value)
		if err := a.onChange(ctx, box); err != nil {
			return err
		}
		return a.closeDialog(ctx)
	}
	switch box.ID {
	case "c-title":
		if !a.invalid || strings.TrimSpace(value) == "" {
			return nil
		}
		a.invalid = false
		return a.redraw(ctx)
	case "search":
		a.query, a.view, a.menu = value, viewBoard, nil
		clear(a.scroll)
	case "f-title", "f-desc", "f-label":
		c, _, ok := a.findCard(a.editing)
		if !ok {
			return nil
		}
		switch box.ID {
		case "f-title":
			if strings.TrimSpace(value) == "" {
				return nil // a card keeps its last title
			}
			c.Title = value
		case "f-desc":
			c.Description = value
		default:
			c.Label = strings.TrimSpace(value)
		}
		if err := a.store.UpdateCard(c); err != nil {
			a.status = err.Error()
			return nil
		}
		a.reload()
		a.saveAt = time.Now().Add(saveDelay)
		a.page.WantFrameAt(a.saveAt)
	default:
		return nil
	}
	a.page.SetData(a)
	return nil
}

func (a *app) onSubmit(ctx context.Context) error {
	switch a.page.Form().FocusID() {
	case "c-title", "c-label":
		return a.create(ctx)
	case "f-label":
		return a.closeDialog(ctx)
	}
	return nil
}

func (a *app) onKeyDown(ctx context.Context, key string) error {
	if key != "escape" {
		return nil
	}
	switch {
	case a.drag != nil:
		a.drag = nil
	case a.menu != nil:
		a.menu = nil
	case a.dialog == dialogDelete && !a.fromMenu:
		a.dialog = dialogIssue
	case a.dialog != "":
		return a.closeDialog(ctx)
	case a.filtered():
		a.clearFilters()
	default:
		return nil
	}
	return a.redraw(ctx)
}

// onKeyUp holds the letter shortcuts. On release the key's character has
// already been delivered, so it cannot land in the field a shortcut focuses.
func (a *app) onKeyUp(ctx context.Context, key string) error {
	if a.dialog != "" || a.drag != nil || a.menu != nil || a.page.Edit().FocusedField() != "" {
		return nil
	}
	switch key {
	case "c":
		if len(a.cols) > 0 {
			return a.openCreate(ctx, a.cols[0].ID)
		}
	case "slash":
		return a.page.Form().Focus(ctx, "search")
	}
	return nil
}

func (a *app) onWheel(ctx context.Context, x, y, _, dy float64) (bool, error) {
	if a.dialog != "" {
		return true, nil
	}
	if a.menu != nil {
		a.menu = nil
		return true, a.redraw(ctx)
	}
	b := a.layout()
	step := int(dy * float64(b.px(60)))
	if a.view == viewReports {
		a.reportScroll = max(0, min(a.reportScroll-step, a.reportHeight(b)-(b.H-b.px(navHeight))))
		return true, a.redraw(ctx)
	}
	i := b.columnAt(x)
	if i < 0 || y < float64(b.cols[i].Y) {
		return false, nil
	}
	a.scroll[i] = max(0, min(a.scroll[i]-step, b.cols[i].MaxScroll))
	if a.drag != nil {
		a.retarget()
	}
	return true, a.redraw(ctx)
}

// onTick saves typed text after a pause and scrolls a column while a card is
// held against its edge.
func (a *app) onTick(ctx context.Context) error {
	// The layout is computed in Go, so a resized window needs a redraw.
	if w, h := a.page.Size(); w != a.drawnW || h != a.drawnH {
		a.menu = nil // its position belongs to the old size
		return a.redraw(ctx)
	}
	if !a.saveAt.IsZero() {
		if time.Now().Before(a.saveAt) {
			a.page.WantFrameAt(a.saveAt)
		} else {
			a.save()
			return a.redraw(ctx)
		}
	}
	if a.autoScroll() {
		a.page.WantFrameIn(time.Second / 60)
		return a.redraw(ctx)
	}
	return nil
}

func run() error {
	def, err := DefaultPath()
	if err != nil {
		return err
	}
	data := flag.String("data", def, "board file")
	web := flag.Bool("web", false, "serve OwnBoard in a browser")
	flag.BoolVar(web, "v", false, "stay running without a window (same as -web)")
	addr := flag.String("addr", "127.0.0.1:8199", "web preview address")
	flag.Parse()

	a, err := newApp(*data)
	if err != nil {
		return err
	}
	ctx := context.Background()
	if *web {
		// Ctrl+C and kill stop the server cleanly, so the board is still saved.
		ctx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
		defer stop()
		err = webui.Serve(ctx, webConfig(a), *addr)
	} else {
		err = ownframe.RunWithOptions(ctx, a.page, ownframe.WindowOptions{NoAudio: true})
	}
	if ferr := a.store.Flush(); ferr != nil {
		err = errors.Join(err, fmt.Errorf("save board: %w", ferr))
	}
	return err
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
