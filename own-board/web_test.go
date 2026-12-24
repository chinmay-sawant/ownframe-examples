//go:build !js

package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/chinmay-sawant/ownframe-examples/internal/webui"
)

type browser struct {
	t  *testing.T
	a  *app
	ui *webui.UI
	h  http.Handler
}

func openBrowser(t *testing.T) (*browser, string) {
	t.Helper()
	a, path := setup(t)
	ui, err := webui.New(t.Context(), webConfig(a))
	must(t, err)
	return &browser{t: t, a: a, ui: ui, h: ui.Handler()}, path
}

func (b *browser) request(method, target, body string, header ...string) *httptest.ResponseRecorder {
	b.t.Helper()
	r := httptest.NewRequestWithContext(b.t.Context(), method, target, strings.NewReader(body))
	r.Host = "localhost:8199"
	for i := 0; i+1 < len(header); i += 2 {
		if header[i] == "Host" {
			r.Host = header[i+1]
		} else {
			r.Header.Set(header[i], header[i+1])
		}
	}
	w := httptest.NewRecorder()
	b.h.ServeHTTP(w, r)
	return w
}

// send posts events the way the page's script does.
func (b *browser) send(events ...webui.Event) string {
	b.t.Helper()
	body, err := json.Marshal(events)
	must(b.t, err)
	w := b.request(http.MethodPost, "/events", string(body), "Origin", "http://localhost:8199")
	if w.Code != http.StatusOK {
		b.t.Fatal(w.Code, w.Body)
	}
	var reply struct{ Copy string }
	must(b.t, json.Unmarshal(w.Body.Bytes(), &reply))
	return reply.Copy
}

func (b *browser) centre(id string) (float64, float64) {
	b.t.Helper()
	box := boxOf(b.t, b.a, id)
	return box.X + box.W/2, box.Y + box.H/2
}

func (b *browser) clickAt(x, y float64) {
	b.t.Helper()
	b.send(webui.Event{T: "move", X: x, Y: y}, webui.Event{T: "down", X: x, Y: y})
	b.send(webui.Event{T: "up", X: x, Y: y})
}

func (b *browser) click(id string) {
	b.t.Helper()
	b.clickAt(b.centre(id))
}

func (b *browser) key(name string) {
	b.t.Helper()
	b.send(webui.Event{T: "keydown", Key: name})
	b.send(webui.Event{T: "keyup", Key: name})
}

// state is what a browser that has version have is sent.
func (b *browser) state(have uint64) (uint64, webui.State) {
	b.t.Helper()
	w := b.request(http.MethodGet, "/state?v="+strconv.FormatUint(have, 10), "")
	if w.Code != http.StatusOK {
		b.t.Fatal("no state", w.Code)
	}
	var reply struct {
		V     uint64
		State webui.State
	}
	must(b.t, json.Unmarshal(w.Body.Bytes(), &reply))
	return reply.V, reply.State
}

func TestWebDragToDone(t *testing.T) {
	b, path := openBrowser(t)
	card := b.a.cols[1].Cards[0]
	x, y := b.centre("card-" + card.ID)
	done := boxOf(t, b.a, "card-"+b.a.cols[2].Cards[0].ID)
	tx, ty := done.X+done.W/2, done.Y+4
	version, _ := b.state(0)
	b.send(webui.Event{T: "down", X: x, Y: y})
	b.send(webui.Event{T: "move", X: (x + tx) / 2, Y: (y + ty) / 2})
	if b.a.drag == nil || !b.a.drag.moved {
		t.Fatal("the card was not lifted")
	}
	// The browser draws the lifted card, so the page shows where it would go.
	if _, s := b.state(version); !strings.Contains(s.HTML, `class="ghost"`) || strings.Contains(s.HTML, `id="card-`+card.ID+`"`) {
		t.Fatal("no drop placeholder", s.HTML)
	}
	// The last moves merge in the browser and arrive with the release.
	b.send(webui.Event{T: "move", X: tx, Y: ty}, webui.Event{T: "up", X: tx, Y: ty})
	if _, col, _ := b.a.findCard(card.ID); col != 2 {
		t.Fatalf("card is in column %d, want Done", col)
	}
	if b.a.dialog != "" || b.a.drag != nil {
		t.Fatal("the drop also clicked the card")
	}
	store, err := OpenStore(path)
	must(t, err)
	if len(store.Columns()[2].Cards) != len(b.a.cols[2].Cards) {
		t.Fatal("the move was not saved")
	}
}

func TestWebLostReleaseAndCancel(t *testing.T) {
	b, _ := openBrowser(t)
	card := b.a.cols[1].Cards[0]
	x, y := b.centre("card-" + card.ID)
	b.send(webui.Event{T: "down", X: x, Y: y}, webui.Event{T: "move", X: x + 600, Y: y}, webui.Event{T: "cancel"})
	if _, col, _ := b.a.findCard(card.ID); col != 1 || b.a.drag != nil || b.a.dialog != "" {
		t.Fatal("a cancelled drag moved or opened the card")
	}
	// A reload mid-drag: the next press must not drop the old card.
	b.send(webui.Event{T: "down", X: x, Y: y}, webui.Event{T: "move", X: x + 600, Y: y})
	b.click("nav-reports")
	if _, col, _ := b.a.findCard(card.ID); col != 1 || b.a.view != viewReports {
		t.Fatal("a lost release left the board stuck")
	}
}

func TestWebOpenAndCloseIssue(t *testing.T) {
	b, _ := openBrowser(t)
	card := b.a.cols[0].Cards[0]
	open := func() {
		t.Helper()
		b.click("card-" + card.ID)
		form := b.a.page.Form()
		if b.a.dialog != dialogIssue || form.FormValue("f-title") != card.Title || form.FormValue("f-desc") != card.Description {
			t.Fatalf("dialog=%q title=%q desc=%q", b.a.dialog, form.FormValue("f-title"), form.FormValue("f-desc"))
		}
	}
	closed := func(how string) {
		t.Helper()
		if b.a.dialog != "" {
			t.Fatal("still open after " + how)
		}
	}
	open()
	b.click("dialog-x")
	closed("the × button")
	open()
	scrim := boxOf(t, b.a, "scrim")
	b.clickAt(scrim.X+10, scrim.Y+10)
	closed("a backdrop click")
	open()
	b.key("escape")
	closed("Escape")
	open()
	b.click("f-title") // Escape from inside a field closes too
	b.key("escape")
	closed("Escape in a field")
}

func TestWebCreateTypeAndCopy(t *testing.T) {
	b, _ := openBrowser(t)
	n := len(b.a.cols[0].Cards)
	b.key("c")
	if b.a.dialog != dialogCreate || b.a.page.Form().FocusID() != "c-title" {
		t.Fatalf("dialog=%q focus=%q", b.a.dialog, b.a.page.Form().FocusID())
	}
	// Letters that are also shortcuts must type.
	b.send(webui.Event{T: "keydown", Key: "c"}, webui.Event{T: "text", Text: "c"}, webui.Event{T: "keyup", Key: "c"})
	b.send(webui.Event{T: "text", Text: "ats"})
	b.send(webui.Event{T: "keydown", Key: "backspace"})
	b.send(webui.Event{T: "keydown", Key: "a", Ctrl: true})
	if got := b.send(webui.Event{T: "keydown", Key: "c", Ctrl: true}); got != "cat" {
		t.Fatalf("copied %q", got)
	}
	b.send(webui.Event{T: "keydown", Key: "end"}, webui.Event{T: "paste", Text: " food"})
	b.click("c-desc")
	b.send(webui.Event{T: "text", Text: "one"})
	b.key("enter")
	b.send(webui.Event{T: "text", Text: "two"})
	if got := b.a.page.Form().FormValue("c-desc"); got != "one\ntwo" || b.a.dialog != dialogCreate {
		t.Fatalf("desc=%q dialog=%q", got, b.a.dialog)
	}
	b.click("c-title")
	b.key("enter")
	if b.a.dialog != "" || len(b.a.cols[0].Cards) != n+1 {
		t.Fatalf("cards=%d dialog=%q", len(b.a.cols[0].Cards), b.a.dialog)
	}
	if c := b.a.cols[0].Cards[n]; c.Title != "cat food" || c.Description != "one\ntwo" {
		t.Fatalf("created %+v", c)
	}
}

func TestWebResizeAndWheel(t *testing.T) {
	b, _ := openBrowser(t)
	version, _ := b.state(0)
	b.send(webui.Event{T: "resize", Width: 1700, Height: 700})
	if _, s := b.state(version); !strings.Contains(s.HTML, "width:1700px;height:700px") {
		t.Fatal("not redrawn at the new size")
	}
	b.send(webui.Event{T: "resize", Width: 10, Height: 1 << 30})
	if w, height := b.a.page.Size(); w != minimumWidth || height != webui.MaxSide {
		t.Fatal("unclamped", w, height)
	}
	b.send(webui.Event{T: "resize", Width: 1400, Height: 640})
	x, y := b.centre("card-" + b.a.cols[0].Cards[0].ID)
	b.send(webui.Event{T: "wheel", X: x, Y: y, DY: 300})
	if b.a.scroll[0] == 0 {
		t.Fatal("the wheel did not scroll down")
	}
}

func TestWebRightClickMenu(t *testing.T) {
	b, _ := openBrowser(t)
	x, y := b.centre("card-" + b.a.cols[0].Cards[0].ID)
	b.send(webui.Event{T: "menu", X: x, Y: y})
	if b.a.menu == nil {
		t.Fatal("no menu")
	}
	b.click("ctx-0") // Open
	if b.a.menu != nil || b.a.dialog != dialogIssue {
		t.Fatalf("dialog=%q", b.a.dialog)
	}
}

// An idle board must not send anything.
func TestWebIdleTicksSendNothing(t *testing.T) {
	b, _ := openBrowser(t)
	before := b.ui.Version()
	for range 5 {
		b.ui.Tick(t.Context())
	}
	if b.ui.Version() != before {
		t.Fatal("an unchanged page was published", before, b.ui.Version())
	}
	ctx, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
	defer cancel()
	r := httptest.NewRequestWithContext(ctx, http.MethodGet, "/state?v="+strconv.FormatUint(before, 10), nil)
	r.Host = "127.0.0.1:8199"
	w := httptest.NewRecorder()
	b.h.ServeHTTP(w, r)
	if w.Body.Len() != 0 {
		t.Fatal("got a state without a change")
	}
}

func TestWebRefusesOutsiders(t *testing.T) {
	b, _ := openBrowser(t)
	for name, w := range map[string]*httptest.ResponseRecorder{
		"rebound host": b.request(http.MethodGet, "/state", "", "Host", "evil.example:8199"),
		"rebound page": b.request(http.MethodGet, "/", "", "Host", "127.0.0.1.evil.example"),
		"foreign post": b.request(http.MethodPost, "/events", "[]", "Origin", "http://evil.example"),
		"opaque post":  b.request(http.MethodPost, "/events", "[]", "Origin", "null"),
	} {
		if w.Code != http.StatusForbidden {
			t.Error(name, w.Code)
		}
	}
	for _, host := range []string{"127.0.0.1:8199", "[::1]:8199", "localhost"} {
		if w := b.request(http.MethodGet, "/", "", "Host", host); w.Code != http.StatusOK {
			t.Error(host, w.Code)
		}
	}
	big := `[{"t":"paste","text":"` + strings.Repeat("a", webui.MaxBody) + `"}]`
	if w := b.request(http.MethodPost, "/events", big); w.Code != http.StatusRequestEntityTooLarge {
		t.Error("big body", w.Code)
	}
	for _, addr := range []string{":8199", "0.0.0.0:8199", "192.168.1.5:8199", "example.com:80"} {
		if err := webui.Serve(t.Context(), webConfig(b.a), addr); err == nil {
			t.Error("listened on", addr)
		}
	}
}

// The page is real HTML: ids the browser can name, user text escaped.
func TestWebServesEscapedMarkup(t *testing.T) {
	b, _ := openBrowser(t)
	card := b.a.cols[0].Cards[0]
	card.Title = `<img src=x onerror=alert(1)>`
	b.a.commit(b.a.store.UpdateCard(card))
	must(t, b.a.redraw(t.Context()))
	b.ui.Tick(t.Context())
	_, s := b.state(0)
	if strings.Contains(s.HTML, "<img") || !strings.Contains(s.HTML, "&lt;img") {
		t.Fatal("unescaped title")
	}
	if !strings.Contains(s.CSS, "Liberation Sans") || !strings.Contains(s.HTML, `id="card-`+card.ID+`"`) {
		t.Fatal("not the board", s.CSS)
	}
	w := b.request(http.MethodGet, "/", "")
	if csp := w.Header().Get("Content-Security-Policy"); !strings.Contains(csp, "default-src 'none'") || !strings.Contains(csp, "script-src 'sha256-") {
		t.Fatal("policy", csp)
	}
}

// An element is named with the pointer's place in it, because the browser's
// text is not as wide as the app's.
func TestWebClickByElementAndFieldText(t *testing.T) {
	b, _ := openBrowser(t)
	card := b.a.cols[0].Cards[0]
	at := webui.Event{ID: "card-" + card.ID, FX: 0.5, FY: 0.5, X: 1, Y: 1}
	down, up := at, webui.Event{T: "up"}
	down.T = "down"
	b.send(down, up)
	if b.a.dialog != dialogIssue {
		t.Fatalf("dialog=%q", b.a.dialog)
	}
	b.send(webui.Event{T: "value", ID: "f-desc", Text: "typed <b>\nin the browser"})
	b.send(webui.Event{T: "value", ID: "f-title", Text: "New summary"})
	if c, _, _ := b.a.findCard(card.ID); c.Title != "New summary" || c.Description != "typed <b>\nin the browser" {
		t.Fatalf("saved %+v", c)
	}
	_, s := b.state(0)
	if s.Fields["f-title"] != "New summary" || s.Focus != "f-title" {
		t.Fatal("fields", s.Fields, s.Focus)
	}
	b.send(webui.Event{T: "value", ID: "f-title", Text: ""})
	b.send(webui.Event{T: "value", ID: "gone", Text: "x"})
	if got := b.a.page.Form().FormValue("f-title"); got != "" {
		t.Fatalf("title=%q", got)
	}
}
