package main

import (
	"io"
	"strings"
	"testing"

	"github.com/chinmay-sawant/ownframe"
)

func TestEditionReadingOrder(t *testing.T) {
	p := newPressState()
	for i, edition := range editions() {
		p.Edition = i
		for cols := 1; cols <= 4; cols++ {
			p.Cols = cols
			_, body := p.pressHTML()
			miss, dup := auditIDs(body, p.article().Blocks)
			if len(miss)+len(dup) > 0 {
				t.Fatalf("%s, %d columns: missing %v, duplicate %v", edition.ID, cols, miss, dup)
			}
			for _, blk := range p.article().Blocks {
				_, rest, ok := strings.Cut(body, `id="`+blk.ID+`"`)
				if !ok {
					t.Fatalf("%s: %s out of order", edition.ID, blk.ID)
				}
				body = rest
			}
		}
	}
}

func TestReaderLayout(t *testing.T) {
	p := newPressState()
	// Use the offline font stack so geometry checks never require the network.
	pg, err := ownframe.New(ownframe.Config{Title: "Reader", Width: windowWidth, Height: windowHeight, Render: func(w io.Writer, _ any) error {
		v := p.view()
		v.CSS = p.readerCSS()
		return v.Render(w, v)
	}})
	if err != nil {
		t.Fatal(err)
	}
	p.page = pg
	pg.SetImage("penhallow.svg", harbourArt)
	pg.Handle(ownframe.Handlers{Click: p.click, KeyDown: p.key})
	draw := func() {
		t.Helper()
		pg.SetData(p)
		if err := pg.Redraw(t.Context()); err != nil {
			t.Fatal(err)
		}
	}
	box := func(id string) ownframe.Box {
		t.Helper()
		b, ok := pg.BoxByID(id)
		if !ok || b.W <= 0 || b.H <= 0 {
			t.Fatalf("missing %s", id)
		}
		return b
	}
	for _, size := range [][2]int{{windowWidth, windowHeight}, {minimumWidth, minimumHeight}} {
		pg.SetSize(size[0], size[1])
		draw()
		a, b := box("p-001"), box("p-002")
		gap := b.Y - a.Y - a.H
		if gap < 0 || gap > 64 {
			t.Errorf("opening paragraph gap at %v = %v", size, gap)
		}
		right := 0.0
		for _, ed := range editions() {
			btn := box("pick-ed-" + ed.ID)
			if btn.X < right || btn.X+btn.W > float64(size[0]) {
				t.Errorf("%s overlaps at %v: %+v", ed.ID, size, btn)
			}
			right = btn.X + btn.W
		}
		if box("mode-scroll").X < right || box("press").X+box("press").W > float64(size[0]) {
			t.Errorf("overflow at %v", size)
		}
	}
	btn := box("focus-reader")
	if err := pg.Click(t.Context(), btn.X+btn.W/2, btn.Y+btn.H/2); err != nil {
		t.Fatal(err)
	}
	draw()
	if !p.Focus || box("press").X >= railPx {
		t.Fatal("reading mode did not reclaim the sidebar")
	}
	if err := p.key(t.Context(), "f"); err != nil {
		t.Fatal(err)
	}
	draw()
	if p.Focus || box("press").X < railPx {
		t.Fatal("typesetting panel did not return")
	}

	p.setMode("pages")
	draw()
	box("pg-next")
	if err := p.key(t.Context(), "right"); err != nil {
		t.Fatal(err)
	}
	draw()
	if p.Pg != 1 {
		t.Fatalf("expected second page, got %d", p.Pg+1)
	}
	box("pg-prev")
}

func TestLocalEditionSwitches(t *testing.T) {
	p, err := newPress(false, true)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = p.closeFonts() })
	for _, face := range fontFiles {
		if !strings.HasPrefix(p.localFonts[face.Alias], "http://127.0.0.1:") {
			t.Fatalf("missing bundled face %s", face.Alias)
		}
	}
	for i, e := range editions() {
		p.setEdition(i)
		id := e.ID
		css := p.fontFaceFor(p.readerCSS() + p.pressVars())
		if strings.Contains(css, fontBase) || !strings.Contains(css, "http://127.0.0.1:") {
			t.Fatalf("unexpected %s font sources: %s", id, css)
		}
		p.page.SetData(p)
		if err := p.page.Redraw(t.Context()); err != nil {
			t.Fatal(err)
		}
		if id == "tokyo" {
			display := p.page.Probe().Display()
			if display == nil {
				t.Fatal("Tokyo switched to bitmap fallback")
			}
			a, ok := p.page.BoxByID("p-001")
			b, found := p.page.BoxByID("p-002")
			if !ok || !found || b.X >= a.X || a.Y != b.Y {
				t.Fatalf("unexpected first two Tokyo paragraphs: %+v, %+v", a, b)
			}
		}
	}
}

func TestJapaneseReadingFlow(t *testing.T) {
	p := newPressState()
	for i, e := range editions() {
		if e.ID == "tokyo" {
			p.Edition = i
		}
	}
	for _, w := range []int{360, 624, 900} {
		p.Measure = w
		for _, size := range []int{12, 17, 26} {
			p.FS = size
			for _, mode := range []string{"scroll", "pages"} {
				p.Mode = mode
				var all strings.Builder
				count := 1
				if mode == "pages" {
					count = p.pageCountNow()
					if check := verifyPages(p.workBlocks(), p.paged()); !check.OK {
						t.Fatalf("Tokyo page coverage: %+v", check)
					}
				}
				for i := 0; i < count; i++ {
					p.Pg = i
					_, body := p.pressHTML()
					all.WriteString(body)
				}
				missing, dup := auditIDs(all.String(), p.article().Blocks)
				if len(missing)+len(dup) > 0 {
					t.Fatalf("%s width %d: missing %v duplicate %v", mode, w, missing, dup)
				}
				compact := func(s string) string { return strings.Join(strings.Fields(stripTags(s)), "") }
				var want strings.Builder
				for _, b := range p.article().Blocks {
					want.WriteString(compact(b.HTML))
				}
				if compact(all.String()) != want.String() {
					t.Fatalf("%s at width %d size %d lost or reordered text", mode, w, size)
				}
			}
		}
	}
}

func TestEditionLoading(t *testing.T) {
	p, err := newPress(false, false)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = p.closeFonts() })
	ctx := t.Context()
	if err := p.page.Redraw(ctx); err != nil {
		t.Fatal(err)
	}
	label := func(id string) string {
		t.Helper()
		tab, ok := p.page.BoxByID("pick-ed-" + id)
		if !ok {
			t.Fatal(id)
		}
		return ownframe.Text(p.page.Probe().Display(), tab).Text
	}
	click := func(id string) {
		t.Helper()
		if err := p.click(ctx, ownframe.Box{ID: "pick-ed-" + id}); err != nil {
			t.Fatal(err)
		}
	}
	click("fashion")
	if err := p.showNotice(ctx); err != nil {
		t.Fatal(err)
	}
	if label("fashion") != "•••" || p.edition().ID != "newspaper" {
		t.Fatal("loading should keep the current article")
	}
	click("newspaper")
	if label("fashion") != "Fashion" || p.pending != nil {
		t.Fatal("cancel left a stale loader")
	}
	click("fashion")
	if err := p.key(ctx, "]"); err != nil {
		t.Fatal(err)
	}
	if editions()[p.targetEdition()].ID != "travel" {
		t.Fatal("keyboard ignored pending edition")
	}
	click("sports")
	if err := p.showNotice(ctx); err != nil {
		t.Fatal(err)
	}
	if err := p.finishEdition(ctx); err != nil {
		t.Fatal(err)
	}
	if label("sports") != "Sports" || p.edition().ID != "sports" || p.pending != nil {
		t.Fatal("last selection did not win")
	}
}
