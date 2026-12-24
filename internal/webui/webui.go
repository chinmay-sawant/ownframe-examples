//go:build !js

// Package webui shows an ownframe app in a browser as real HTML: the browser
// renders the app's own markup and reports what was done to it. The app stays
// the only source of truth. ownframe.Serve sends no press, move, release or
// right click, never resizes the page and batches redraws inside a click, so
// dialogs and dragging broke. This server drives the page with the calls the
// window makes, in the window's order.
//
//nolint:mnd // limits and timings are written next to what they bound
package webui

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"log"
	"math"
	"net"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/chinmay-sawant/ownframe"
)

const (
	tickEvery = 16 * time.Millisecond
	stateWait = 25 * time.Second
	// MaxBody bounds one batch of events.
	MaxBody = 1 << 20
	// MaxSide bounds the page: a bigger one would only burn time and memory.
	MaxSide     = 4096
	dragSlop    = 8   // how far a press travels before it stops being a click
	scrollNotch = 100 // browser pixels in one wheel notch
)

// Config is the app being shown. Name, Page and Markup are required.
type Config struct {
	Name string
	Page *ownframe.Page
	// Markup is the app's page as it stands: the style sheet, then the body.
	// User text in the body must be escaped: the browser parses it.
	Markup func() (css, body string)
	// Shortcuts are the keys, besides A, C, V, X, Y and Z, the app wants with
	// Ctrl (or, for f3 and the like, on their own) instead of the browser.
	Shortcuts []string
	// Lift is the id of the element a press picked up. The browser then moves a
	// copy of it at its own speed, so the app need not draw it under the pointer.
	Lift func() (id string, ok bool)
	// CancelDrag drops a gesture without moving anything.
	CancelDrag func()
	// Menu shows the app's right-click menu at a page position.
	Menu  func(x, y int)
	Wheel func(ctx context.Context, x, y, dx, dy float64) (bool, error)
	// Modifiers reports the keys held with the event being applied.
	Modifiers func(ctrl, shift bool)
}

// Event is one thing that happened in the browser. X and Y are page pixels.
// The browser's text is not measured like the app's, so an event aimed at an
// element also names it, with the pointer's place inside it as fractions.
type Event struct {
	T      string  `json:"t"`
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
	ID     string  `json:"id"`
	FX     float64 `json:"fx"`
	FY     float64 `json:"fy"`
	DY     float64 `json:"dy"` // wheel, browser pixels, positive is down
	Key    string  `json:"key"`
	Ctrl   bool    `json:"ctrl"`
	Shift  bool    `json:"shift"`
	Text   string  `json:"text"`
	Width  int     `json:"w"`
	Height int     `json:"h"`
}

// State is what a browser shows: the markup, plus what the markup does not
// hold, which is the text of the fields and where the keyboard is.
type State struct {
	CSS    string            `json:"css"`
	HTML   string            `json:"html"`
	Fields map[string]string `json:"fields"`
	Focus  string            `json:"focus"`
}

// UI owns the page while the app runs in a browser. mu guards every field and
// every use of the app.
type UI struct {
	mu      sync.Mutex
	cfg     Config
	version uint64        // of state; a browser asks for one newer than its own
	state   []byte        // the State as sent
	gen     uint64        // page generation behind state
	changed chan struct{} // closed when version moves on
	stop    <-chan struct{}

	// The pointer gesture in progress, as the window tracks it.
	claimed, moved bool
	startX, startY float64
}

// New draws the page and returns the server state for it.
func New(ctx context.Context, cfg Config) (*UI, error) {
	if err := cfg.Page.Redraw(ctx); err != nil {
		return nil, err
	}
	u := &UI{cfg: cfg, changed: make(chan struct{}), stop: ctx.Done()}
	u.publish(true) // also drains the damage of the first draw
	return u, nil
}

// Version counts the states published so far.
func (u *UI) Version() uint64 {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.version
}

// fieldID finds the text fields in the markup. Escaped user text cannot match.
var fieldID = regexp.MustCompile(`<(?:input|textarea) id="([^"]+)"`)

func (u *UI) snapshot() []byte {
	css, body := u.cfg.Markup()
	// The app's generic families are the engine's Liberation fonts. These have the
	// same metrics, unlike a browser's own default fonts.
	fonts := strings.NewReplacer(
		"sans-serif", `"Liberation Sans",Arimo,Arial,Helvetica,sans-serif`,
		"monospace", `"Liberation Mono",Cousine,"Courier New",monospace`)
	form := u.cfg.Page.Form()
	s := State{CSS: fonts.Replace(css), HTML: body, Fields: map[string]string{}, Focus: form.FocusID()}
	for _, m := range fieldID.FindAllStringSubmatch(body, -1) {
		id := html.UnescapeString(m[1])
		s.Fields[id] = form.FormValue(id)
	}
	data, _ := json.Marshal(s) // strings cannot fail
	return data
}

// publish wakes waiting browsers when what they show changed. Unless always is
// set it only looks after the page drew something. mu is held.
func (u *UI) publish(always bool) {
	probe := u.cfg.Page.Probe()
	gen, dirty := probe.Generation(), probe.FrameDirty()
	probe.TakeDirty() // the window drains this; left alone, every tick looks dirty
	if !always && gen == u.gen && !dirty {
		return
	}
	u.gen = gen
	state := u.snapshot()
	if bytes.Equal(state, u.state) {
		return
	}
	u.state = state
	u.version++
	close(u.changed)
	u.changed = make(chan struct{})
}

// Tick runs one frame callback and publishes what it changed.
func (u *UI) Tick(ctx context.Context) {
	u.mu.Lock()
	defer u.mu.Unlock()
	if err := u.cfg.Page.Testing().Tick(ctx); err != nil {
		log.Print("tick: ", err)
	}
	u.publish(false)
}

// Handle applies one event and returns the text to put on the clipboard. The
// server calls it with the lock held.
func (u *UI) Handle(ctx context.Context, e Event) (string, error) {
	page := u.cfg.Page
	edit, probe := page.Edit(), page.Testing()
	if e.ID != "" && e.T != "value" {
		if box, ok := page.BoxByID(e.ID); ok && box.W > 0 && box.H > 0 {
			e.X, e.Y = box.X+min(max(e.FX, 0), 0.999)*box.W, box.Y+min(max(e.FY, 0), 0.999)*box.H
		}
	}
	if u.cfg.Modifiers != nil {
		switch e.T {
		case "down", "up", "menu", "keydown", "keyup", "wheel":
			u.cfg.Modifiers(e.Ctrl, e.Shift)
		}
	}
	switch e.T {
	case "down":
		u.cancel(ctx) // a release that never arrived, such as after a reload
		u.startX, u.startY, u.moved = e.X, e.Y, false
		claimed, err := probe.BeginDrag(ctx, e.X, e.Y)
		u.claimed = claimed
		if claimed || err != nil {
			return "", err
		}
		return "", u.press(ctx, e.X, e.Y)
	case "move":
		if !u.claimed {
			return "", edit.Hover(ctx, e.X, e.Y)
		}
		if math.Abs(e.X-u.startX) > dragSlop || math.Abs(e.Y-u.startY) > dragSlop {
			u.moved = true
		}
		return "", probe.MoveDrag(ctx, e.X, e.Y)
	case "up":
		if !u.claimed {
			return "", edit.Release(ctx)
		}
		u.claimed = false
		if err := probe.EndDrag(ctx); err != nil || u.moved {
			return "", err
		}
		// A press that stayed put was a click all along.
		if err := u.press(ctx, u.startX, u.startY); err != nil {
			return "", err
		}
		return "", edit.Release(ctx)
	case "cancel":
		u.cancel(ctx)
		return "", edit.Release(ctx)
	case "menu": // a right click
		u.cancel(ctx)
		if u.cfg.Menu != nil {
			u.cfg.Menu(int(e.X), int(e.Y))
		}
	case "wheel":
		if u.cfg.Wheel != nil {
			_, err := u.cfg.Wheel(ctx, e.X, e.Y, 0, -e.DY/scrollNotch)
			return "", err
		}
	case "resize":
		page.SetSize(min(e.Width, MaxSide), min(e.Height, MaxSide))
		return "", probe.Tick(ctx) // onTick redraws for a new size
	case "keydown":
		return u.keyDown(ctx, e)
	case "keyup":
		return "", edit.KeyUp(ctx, e.Key)
	case "text":
		return "", edit.Type(ctx, e.Text)
	case "paste":
		return "", edit.Paste(ctx, e.Text)
	case "value": // the browser edited a field; it sends the whole text
		return "", u.setValue(ctx, e.ID, e.Text)
	}
	return "", nil
}

// setValue puts text in a field the way typing does, so the app hears of it.
func (u *UI) setValue(ctx context.Context, id, text string) error {
	page := u.cfg.Page
	if _, ok := page.BoxByID(id); !ok {
		return nil // the field closed before the text arrived
	}
	form := page.Form()
	if form.FocusID() != id {
		if err := form.Focus(ctx, id); err != nil {
			return err
		}
	}
	n := utf8.RuneCountInString(text)
	return page.Testing().IMEReplace(ctx, 0, utf8.RuneCountInString(form.FormValue(id)), text, n)
}

// press is what the window does on a click: press, place the caret, click.
func (u *UI) press(ctx context.Context, x, y float64) error {
	page := u.cfg.Page
	if err := page.Edit().Press(ctx, x, y); err != nil {
		return err
	}
	if err := page.Testing().SelectAt(ctx, x, y); err != nil {
		return err
	}
	return page.Click(ctx, x, y)
}

// cancel abandons a gesture without moving anything.
func (u *UI) cancel(ctx context.Context) {
	if !u.claimed {
		return
	}
	u.claimed = false
	if u.cfg.CancelDrag != nil {
		u.cfg.CancelDrag()
	}
	if err := u.cfg.Page.Testing().EndDrag(ctx); err != nil {
		log.Print("cancel drag: ", err)
	}
	if err := u.cfg.Page.Redraw(ctx); err != nil {
		log.Print("cancel drag: ", err)
	}
}

func (u *UI) keyDown(ctx context.Context, e Event) (string, error) {
	page := u.cfg.Page
	edit := page.Edit()
	name := e.Key
	if e.Ctrl {
		switch name {
		case "a":
			return "", edit.SelectAll(ctx)
		case "c":
			text, _, err := edit.Copy(ctx)
			return text, err
		case "x":
			text, _, err := edit.Cut(ctx)
			return text, err
		case "z":
			if e.Shift {
				return "", edit.Redo(ctx)
			}
			return "", edit.Undo(ctx)
		case "y":
			return "", edit.Redo(ctx)
		}
	}
	switch name {
	case "tab":
		form := page.Form()
		move := form.FocusNext
		if e.Shift {
			move = form.FocusPrev
		}
		if err := move(ctx); err != nil || form.FocusID() != "" {
			return "", err
		}
	case "escape":
		// The window blurs before the app sees the key.
		if page.Form().FocusID() != "" {
			if err := page.Form().Focus(ctx, ""); err != nil {
				return "", err
			}
		}
	case "arrowleft", "arrowright", "arrowup", "arrowdown", "home", "end":
		if e.Shift {
			name = "shift+" + name
		}
		if e.Ctrl {
			name = "ctrl+" + name
		}
	case "enter", "numpadenter":
		if e.Ctrl {
			name = "ctrl+" + name
		}
	}
	if err := edit.KeyDown(ctx, name); err != nil {
		return "", err
	}
	switch e.Key {
	case "enter", "numpadenter":
		// The page ignores this when KeyDown already added a newline.
		return "", edit.Submit(ctx)
	case "backspace":
		if e.Ctrl {
			return "", edit.DeleteWord(ctx)
		}
		return "", edit.Backspace(ctx)
	}
	return "", nil
}

// reply is the answer to a browser. State is left out when it has that one.
type reply struct {
	V     uint64          `json:"v"`
	State json.RawMessage `json:"state,omitempty"`
	Copy  string          `json:"copy,omitempty"`
	Lift  string          `json:"lift,omitempty"`
}

// since adds the state when the browser's version is not the latest. mu is held.
func (u *UI) since(r *http.Request, to *reply) {
	have, _ := strconv.ParseUint(r.URL.Query().Get("v"), 10, 64)
	to.V = u.version
	if have != u.version {
		to.State = u.state
	}
}

func send(w http.ResponseWriter, to reply) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(to)
}

func (u *UI) events(w http.ResponseWriter, r *http.Request) {
	var batch []Event
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, MaxBody)).Decode(&batch); err != nil {
		code := http.StatusBadRequest
		if tooBig := new(http.MaxBytesError); errors.As(err, &tooBig) {
			code = http.StatusRequestEntityTooLarge
		}
		http.Error(w, "bad events", code)
		return
	}
	// A browser that goes away must not stop an event half way.
	ctx := context.WithoutCancel(r.Context())
	var to reply
	func() {
		u.mu.Lock()
		defer u.mu.Unlock()
		for _, e := range batch {
			text, err := u.Handle(ctx, e)
			if err != nil {
				log.Printf("%s: %v", e.T, err)
			}
			if text != "" {
				to.Copy = text
			}
			if e.T == "down" && u.claimed && u.cfg.Lift != nil {
				if id, ok := u.cfg.Lift(); ok {
					to.Lift = id
				}
			}
		}
		u.publish(true)
		u.since(r, &to)
	}()
	send(w, to)
}

// latest waits until there is a state the browser does not have, then sends it.
// Asking again only after it is shown keeps a slow link from falling behind.
func (u *UI) latest(w http.ResponseWriter, r *http.Request) {
	have, _ := strconv.ParseUint(r.URL.Query().Get("v"), 10, 64)
	timeout := time.NewTimer(stateWait)
	defer timeout.Stop()
	for {
		u.mu.Lock()
		if u.version != have {
			break
		}
		changed := u.changed
		u.mu.Unlock()
		select {
		case <-changed:
		case <-timeout.C:
			w.WriteHeader(http.StatusNoContent)
			return
		case <-u.stop:
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		case <-r.Context().Done():
			return
		}
	}
	var to reply
	u.since(r, &to)
	u.mu.Unlock() // locked by the loop above
	send(w, to)
}

// localHost reports whether a Host header names this machine. Any other name
// means a web page resolved its own domain to us (DNS rebinding).
func localHost(hostport string) bool {
	host, _, err := net.SplitHostPort(hostport)
	if err != nil {
		host = strings.Trim(hostport, "[]")
	}
	return slices.Contains([]string{"localhost", "127.0.0.1", "::1"}, strings.ToLower(host))
}

// Handler serves the page, its state and its events, to this machine only.
func (u *UI) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Frame-Options", "DENY")
		page := u.page()
		// Only this script may run, and nothing is loaded from elsewhere.
		_, script, _ := strings.Cut(page, "<script>")
		script, _, _ = strings.Cut(script, "</script>")
		sum := sha256.Sum256([]byte(script))
		w.Header().Set("Content-Security-Policy", "default-src 'none'; connect-src 'self'; style-src 'unsafe-inline'; script-src 'sha256-"+
			base64.StdEncoding.EncodeToString(sum[:])+"'")
		_, _ = io.WriteString(w, page)
	})
	mux.HandleFunc("GET /state", u.latest)
	mux.HandleFunc("POST /events", u.events)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !localHost(r.Host) {
			http.Error(w, "unknown host", http.StatusForbidden)
			return
		}
		if origin := r.Header.Get("Origin"); r.Method == http.MethodPost && origin != "" && origin != "http://"+r.Host {
			http.Error(w, "foreign origin", http.StatusForbidden)
			return
		}
		mux.ServeHTTP(w, r)
	})
}

func (u *UI) page() string {
	extra, _ := json.Marshal(append([]string{}, u.cfg.Shortcuts...)) // strings cannot fail
	return strings.NewReplacer("{{name}}", html.EscapeString(u.cfg.Name), "{{shortcuts}}", string(extra)).Replace(webPage)
}

// Serve shows the app at http://addr until ctx ends. There is no password, so
// only this machine may reach it.
func Serve(ctx context.Context, cfg Config, addr string) error {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return fmt.Errorf("address %q: %w", addr, err)
	}
	if ip := net.ParseIP(host); host != "localhost" && (ip == nil || !ip.IsLoopback()) {
		return fmt.Errorf("address %q: only loopback addresses such as 127.0.0.1 are allowed", addr)
	}
	ui, err := New(ctx, cfg)
	if err != nil {
		return err
	}
	listener, err := (&net.ListenConfig{}).Listen(ctx, "tcp", addr)
	if err != nil {
		return err
	}
	server := &http.Server{Handler: ui.Handler(), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 30 * time.Second}
	served := make(chan error, 1)
	go func() { served <- server.Serve(listener) }()
	fmt.Printf("%s is running at http://%s (Ctrl+C to stop)\n", cfg.Name, listener.Addr())

	ticker := time.NewTicker(tickEvery)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			ui.Tick(ctx)
		case err := <-served:
			return err
		case <-ctx.Done():
			stopping, done := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Second)
			defer done()
			if err := server.Shutdown(stopping); err != nil {
				_ = server.Close()
			}
			serveErr := <-served
			// Nothing may touch the store while the caller flushes it.
			ui.mu.Lock()
			defer ui.mu.Unlock()
			if errors.Is(serveErr, http.ErrServerClosed) {
				return nil
			}
			return serveErr
		}
	}
}

// webPage renders the app's markup and reports input. A hidden text box takes
// the keyboard when no field has it, so input methods and paste work as in any
// page.
const webPage = `<!doctype html>
<html lang="en">
<meta charset="utf-8">
<meta name="viewport" content="width=device-width">
<title>{{name}}</title>
<style>
html{height:100%;overflow:auto;background:#f4f5f7}
body{margin:0;overflow:visible!important}
input,textarea,button{font-family:inherit}
textarea{resize:none}
/* Text can be selected, except where dragging means something to the app. */
#view .app{user-select:text;overflow:hidden}
#view :is(button,.card,.editor,.menubar,.tabs,.side,.drop,.thumb,.btn,.x,.hit,.check,.dclose){user-select:none}
#view .editor{touch-action:none;font-variant-ligatures:none}
#view .card{touch-action:none}
#view .editor .line{letter-spacing:var(--ls,0)}
.dragcopy{position:fixed!important;margin:0;z-index:10;pointer-events:none;box-sizing:border-box;user-select:none}
/* The window shows where the keyboard is only when Tab moved it. */
body:not(.tabbing) #view button:focus{outline:none}
body.dragging,body.dragging *{cursor:grabbing!important}
#keys{position:fixed;left:0;top:0;width:1px;height:1px;opacity:0;border:0;padding:0}
#lost{position:fixed;left:50%;top:8px;transform:translateX(-50%);z-index:20;background:#b3261e;color:#fff;padding:6px 14px;border-radius:6px;font:14px sans-serif}
</style>
<div id="view"></div>
<textarea id="keys" aria-label="keyboard input" autocomplete="off" autocapitalize="off" spellcheck="false"></textarea>
<div id="lost" hidden>{{name}} is not running. Trying again…</div>
<script>
'use strict';
const shortcuts = {{shortcuts}};
const view = document.getElementById('view'), keys = document.getElementById('keys'), lost = document.getElementById('lost');
const isField = el => !!el && view.contains(el) && el.matches('input,textarea');

// Events go one request at a time, so they arrive in order. While one is in
// flight, moves, scrolls, resizes and field texts merge instead of piling up.
const queue = [];
let sending = false, composing = false;
let drawn = 0, have = 0; // versions on screen, and applied to the fields too
function send(ev) {
  const last = queue[queue.length - 1];
  if (last && last.t === ev.t && (ev.t === 'move' || ev.t === 'resize' || ev.t === 'wheel' || ev.t === 'value' && last.id === ev.id)) {
    if (ev.t === 'wheel') ev.dy += last.dy;
    queue[queue.length - 1] = ev;
  } else {
    queue.push(ev);
  }
  pump();
}
async function pump() {
  if (sending) return;
  sending = true;
  while (queue.length) {
    const batch = queue.splice(0);
    try {
      const r = await fetch('/events?v=' + have, {method: 'POST', headers: {'Content-Type': 'application/json'}, body: JSON.stringify(batch)});
      const reply = await r.json();
      apply(reply, !queue.length);
      if (reply.lift) liftCard(reply.lift);
      if (reply.copy) navigator.clipboard.writeText(reply.copy).catch(() => {});
    } catch (e) {
      queue.length = 0;
    }
    if (batch.some(ev => ev.t === 'up' || ev.t === 'cancel')) document.querySelectorAll('.dragcopy.dropped').forEach(el => el.remove());
  }
  sending = false;
}

// sync makes the children of parent equal to those of src, keeping the nodes it
// can, so that focus, selection and the caret survive.
function sync(parent, src) {
  let i = 0;
  for (const n of [...src.childNodes]) {
    let o = parent.childNodes[i];
    if (n.id && (!o || o.id !== n.id)) {
      const m = [...parent.children].find(c => c.id === n.id);
      if (m && [...parent.childNodes].indexOf(m) > i) {
        while (parent.childNodes[i] !== m) parent.childNodes[i].remove();
        o = m;
      } else {
        parent.insertBefore(n, o || null);
        i++;
        continue;
      }
    } else if (!n.id && o && o.id) {
      parent.insertBefore(n, o);
      i++;
      continue;
    }
    if (!o) parent.appendChild(n);
    else if (o.nodeName !== n.nodeName) o.replaceWith(n);
    else if (o.nodeType !== 1) { if (o.nodeValue !== n.nodeValue) o.nodeValue = n.nodeValue; }
    else {
      for (const a of [...o.attributes]) if (!n.hasAttribute(a.name)) o.removeAttribute(a.name);
      for (const a of n.attributes) if (o.getAttribute(a.name) !== a.value) o.setAttribute(a.name, a.value);
      if (o.nodeName !== 'TEXTAREA') sync(o, n);
    }
    i++;
  }
  while (parent.childNodes.length > i) parent.lastChild.remove();
}

// apply shows a state. While input is still on its way, the fields and the
// keyboard are left to the browser: the app has not heard it all yet.
function apply(reply, idle) {
  const state = reply.state;
  if (!state || reply.v < drawn) return;
  if (reply.v > drawn) {
    const t = document.createElement('template');
    t.innerHTML = '<style>' + state.css + '</style>' + state.html;
    sync(view, t.content);
    drawn = reply.v;
    fitText();
  }
  if (!idle || composing) return;
  for (const [id, value] of Object.entries(state.fields)) {
    const el = document.getElementById(id);
    if (el && el.value !== value) el.value = value;
  }
  const want = state.focus && document.getElementById(state.focus);
  if (want) {
    if (document.activeElement !== want) {
      want.focus({preventScroll: true});
      if (isField(want)) want.setSelectionRange(want.value.length, want.value.length);
    }
  } else if (view.contains(document.activeElement) || document.activeElement === document.body && !String(getSelection())) {
    keys.focus({preventScroll: true});
  }
  have = reply.v;
}

// The app places the editor's caret and selection by its own character width,
// six tenths of the font size. Spacing makes a fallback font agree with it.
const measure = document.createElement('canvas').getContext('2d');
function fitText() {
  const editor = view.querySelector('.editor');
  if (!editor) return;
  const style = getComputedStyle(editor), size = parseFloat(style.fontSize);
  measure.font = size + 'px ' + style.fontFamily;
  view.style.setProperty('--ls', size * .6 - measure.measureText('0'.repeat(100)).width / 100 + 'px');
}

async function states() {
  for (;;) {
    try {
      const r = await fetch('/state?v=' + drawn, {cache: 'no-store'});
      if (r.status === 200) apply(await r.json(), !sending && !queue.length);
      else if (r.status !== 204) throw new Error(r.status);
      if (!lost.hidden) { lost.hidden = true; resize(); }
    } catch (e) {
      lost.hidden = false;
      drawn = have = 0;
      await new Promise(done => setTimeout(done, 1000));
    }
  }
}

function resize() { send({t: 'resize', w: innerWidth, h: innerHeight}); }
addEventListener('resize', resize);
// With two tabs open, the one in use sets the size.
addEventListener('focus', resize);

// at is an event in page pixels; aim also names the element under the pointer.
function at(t, e) {
  const r = view.getBoundingClientRect();
  return {t: t, x: e.clientX - r.left, y: e.clientY - r.top, ctrl: e.ctrlKey || e.metaKey, shift: e.shiftKey};
}
function target(e) {
  const el = e.target instanceof Element && e.target.closest('[id]');
  return el && el !== view && view.contains(el) ? el : null;
}
function aim(t, e) {
  const ev = at(t, e), el = target(e);
  if (el) {
    const r = el.getBoundingClientRect();
    ev.id = el.id;
    ev.fx = (e.clientX - r.left) / r.width;
    ev.fy = (e.clientY - r.top) / r.height;
  }
  return ev;
}

let held = false, hovered = '';
// A lifted card: a copy of the pressed element, moved here so that it follows
// the pointer without waiting for the server.
let press = null, copy = null;
function liftCard(id) {
  if (!held || !press || press.id !== id) return;
  copy = press.clone;
  moveCopy(press.last);
}
function moveCopy(e) {
  press.last = {clientX: e.clientX, clientY: e.clientY};
  if (!copy) return;
  const dx = e.clientX - press.x, dy = e.clientY - press.y;
  // The same slop as the app: a wobbly click lifts nothing.
  if (!copy.isConnected) {
    if (Math.abs(dx) <= 8 && Math.abs(dy) <= 8) return;
    document.body.append(copy);
    document.body.classList.add('dragging');
  }
  copy.style.left = press.rect.left + dx + 'px';
  copy.style.top = press.rect.top + dy + 'px';
}
// Keep the copy until the card is drawn in its new place.
function release() {
  held = false;
  document.body.classList.remove('dragging');
  if (copy) copy.classList.add('dropped');
  copy = null;
}
view.addEventListener('pointerdown', e => {
  if (e.button !== 0) return;
  held = true;
  document.body.classList.remove('tabbing');
  // Where text can be selected, and in a field, the browser does its own part.
  const native = isField(e.target) || getComputedStyle(e.target).userSelect !== 'none';
  if (!native) {
    e.preventDefault();
    getSelection().removeAllRanges();
    view.setPointerCapture(e.pointerId);
    if (!view.contains(document.activeElement)) keys.focus({preventScroll: true});
  }
  press = null;
  const el = target(e);
  if (el) {
    const rect = el.getBoundingClientRect(), clone = el.cloneNode(true);
    clone.removeAttribute('id');
    clone.classList.add('dragcopy', 'lift');
    clone.style.width = rect.width + 'px';
    clone.style.height = rect.height + 'px';
    press = {id: el.id, clone: clone, rect: rect, x: e.clientX, y: e.clientY, last: e};
  }
  send(aim('down', e));
});
addEventListener('pointermove', e => {
  if (held) {
    if (press) moveCopy(e);
    if (!isField(e.target)) send(at('move', e));
    return;
  }
  // Only a change of element matters to the app, such as from menu to menu.
  const el = target(e), id = el ? el.id : '';
  if (id !== hovered) {
    hovered = id;
    send(aim('move', e));
  }
});
addEventListener('pointerup', e => {
  if (!held || e.button !== 0) return;
  send(at('up', e));
  release();
});
function cancel() {
  if (held) { release(); send({t: 'cancel'}); }
}
addEventListener('pointercancel', cancel);
addEventListener('blur', cancel);
view.addEventListener('dragstart', e => e.preventDefault());
view.addEventListener('contextmenu', e => {
  // Fields, and selected page text, keep the browser's own menu.
  if (isField(e.target) || String(getSelection())) return;
  e.preventDefault();
  send(aim('menu', e));
});
view.addEventListener('wheel', e => {
  if (e.ctrlKey) return; // browser zoom
  if (e.target.matches('textarea') && e.target.scrollHeight > e.target.clientHeight) return;
  e.preventDefault();
  const ev = aim('wheel', e);
  ev.dy = e.deltaY * (e.deltaMode === 1 ? 33 : e.deltaMode === 2 ? innerHeight : 1);
  send(ev);
}, {passive: false});

function changed(el) {
  if (isField(el)) send({t: 'value', id: el.id, text: el.value});
}
view.addEventListener('input', e => { if (!e.isComposing) changed(e.target); });
addEventListener('compositionstart', () => { composing = true; });
view.addEventListener('compositionend', e => { composing = false; changed(e.target); });

const down = new Set();
const editing = ['tab', 'escape', 'enter', 'numpadenter', 'backspace', 'delete', 'home', 'end', 'arrowleft', 'arrowright', 'arrowup', 'arrowdown'];
function keyName(e) {
  return e.code.replace(/^(Key|Digit)/, '').toLowerCase();
}
addEventListener('keydown', e => {
  composing = e.isComposing;
  if (e.isComposing || e.key === 'Process' || e.key === 'Dead') return;
  const name = keyName(e), ctrl = (e.ctrlKey || e.metaKey) && !e.getModifierState('AltGraph');
  if (!name) return;
  if (name === 'tab') document.body.classList.add('tabbing');
  const own = shortcuts.includes(name), active = document.activeElement;
  const ev = {t: 'keydown', key: name, ctrl: ctrl, shift: e.shiftKey};
  if (isField(active)) {
    // The field edits itself; only keys with a meaning to the app are sent.
    const enter = /enter$/.test(name) && (ctrl || active.nodeName === 'INPUT');
    if (name === 'tab' || name === 'escape' || enter || own && (ctrl || /^f\d+$/.test(name))) {
      e.preventDefault();
      send(ev);
    }
    return;
  }
  // Leave the browser its own shortcuts, and copying selected page text.
  if (ctrl && !own && !editing.includes(name) && !['a', 'c', 'x', 'y', 'z'].includes(name)) return;
  if (ctrl && name === 'c' && String(getSelection())) return;
  if (/^f\d+$/.test(name) && !own) return;
  if (ctrl || own && /^f\d+$/.test(name) || editing.includes(name)) e.preventDefault();
  if (e.repeat && ['escape', 'enter', 'numpadenter', 'c', 'slash'].includes(name)) return;
  if (name === 'escape' && held) cancel();
  if (!ctrl) down.add(name);
  send(ev);
  if (view.contains(active)) { // a button the app focused
    if (e.key === ' ') { e.preventDefault(); send({t: 'text', text: ' '}); }
  } else if (active !== keys && !ctrl && e.key.length === 1) {
    keys.focus({preventScroll: true});
  }
});
addEventListener('keyup', e => {
  const name = keyName(e);
  if (down.delete(name)) send({t: 'keyup', key: name, ctrl: e.ctrlKey || e.metaKey, shift: e.shiftKey});
});
function typed() {
  if (keys.value) send({t: 'text', text: keys.value.replace(/[\r\n]/g, '')});
  keys.value = '';
}
keys.addEventListener('input', e => { if (!e.isComposing) typed(); });
keys.addEventListener('compositionend', () => { composing = false; typed(); });
addEventListener('paste', e => {
  if (isField(e.target)) return;
  e.preventDefault();
  const text = e.clipboardData.getData('text/plain');
  if (text) send({t: 'paste', text: text});
});

keys.focus();
resize();
states();
</script>
</html>
`
