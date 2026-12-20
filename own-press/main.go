//go:build !js

// Command own-press is a typography reader: one story, nine publication
// styles, four themes, scrolling or paged, rendered by ownframe from plain
// HTML and CSS.
package main

import (
	"context"
	_ "embed"
	"flag"
	"fmt"
	"io"
	"log"
	"strings"
	"unicode/utf8"

	"github.com/chinmay-sawant/ownframe"
)

//go:generate go run github.com/chinmay-sawant/ownframe/cmd/ownframegen -in press.html -out press_gen.go -pkg main -type PressView

//go:embed harbour.svg
var harbourArt []byte

// renderView builds the whole screen from the reader state.
func renderView(out io.Writer, data any) error {
	p, ok := data.(*press)
	if !ok || p == nil {
		return nil
	}
	v := p.view()
	return v.Render(out, v)
}

// view assembles the template fields.
func (p *press) view() *PressView {
	css := p.readerCSS()
	css = p.fontFaceFor(css+p.pressVars()) + css
	markup, body := p.pressHTML()
	markup += p.pagerHTML()
	a := p.article()
	check, cls := p.checkLine(body)
	pos := "Opening"
	if p.Pos > 0 && p.Pos <= len(a.Blocks) {
		pos = fmt.Sprintf("Block %d of %d", p.Pos, len(a.Blocks))
	}
	length := fmt.Sprintf("%d words", wordCount(a))
	if a.Vertical {
		count := 0
		for _, block := range a.Blocks {
			count += utf8.RuneCountInString(strings.TrimSpace(stripTags(block.HTML)))
		}
		length = fmt.Sprintf("%d characters", count)
	}
	return NewPressView().
		WithCSS(css).
		WithTopbarHTML(p.topbarHTML()).
		WithRailHTML(p.railHTML()).
		WithPressHTML(markup).
		WithStatusLeft(fmt.Sprintf("%s · %s · %s", p.edition().Name, strings.ToUpper(p.Mode[:1])+p.Mode[1:], length)).
		WithStatusCheck(check).
		WithCheckClass(cls).
		WithStatusRight(fmt.Sprintf("%d col · %d px · %s", p.cols(), p.sheetWidth(), pos))
}

// checkLine is the PRESS-10 readout: paragraph ids against the article.
func (p *press) checkLine(rendered string) (string, string) {
	a := p.article()
	if p.Mode == "pages" {
		pages := p.paged()
		c := verifyPages(p.workBlocks(), pages)
		// The ids on screen are one page; the plan covers the rest.
		msg := fmt.Sprintf("Page %d of %d · plan covers %d blocks · %d missing · %d duplicate", clampPage(p.Pg, len(pages))+1, len(pages), c.Blocks, c.Missing, c.Duplicates)
		if c.OK {
			return msg + " ✓", "ok"
		}
		return msg + " ✗", "bad"
	}
	miss, dup := auditIDs(rendered, a.Blocks)
	msg := fmt.Sprintf("%d blocks rendered · %d missing · %d duplicate", len(a.Blocks), len(miss), len(dup))
	if len(miss)+len(dup) == 0 {
		return msg + " ✓", "ok"
	}
	return msg + " ✗", "bad"
}

func newPress(devtools, perf bool) (*press, error) {
	pg, err := ownframe.New(ownframe.Config{
		Title:            "OwnPress",
		Render:           renderView,
		Width:            windowWidth,
		Height:           windowHeight,
		MinWidth:         minimumWidth,
		MinHeight:        minimumHeight,
		DevTools:         devtools,
		Perf:             perf,
		DisableKeyZoom:   true,
		DisableWheelZoom: true,
	})
	if err != nil {
		return nil, err
	}
	p := newPressState()
	if err := p.startFonts(); err != nil {
		return nil, fmt.Errorf("start embedded font service: %w", err)
	}
	pg.SetImage("penhallow.svg", harbourArt)
	p.page = pg
	pg.Handle(ownframe.Handlers{Click: p.click, KeyDown: p.key})
	pg.SetData(p)
	return p, nil
}

// syncPos records the scroll position as a block before anything changes
// the layout, so switching edition or mode keeps the reader's place.
func (p *press) syncPos() {
	if p.Mode != "scroll" {
		return
	}
	_, y := p.page.Scroll().ScrollOffset()
	if y > 0 || p.Pos == 0 {
		p.Pos = p.posForScrollY(y)
	}
}

// commit redraws and restores the scroll position in scroll mode.
func (p *press) commit() {
	p.page.SetData(p)
	if p.Mode == "scroll" {
		p.page.ScrollTo(0, p.scrollYForPos())
	} else {
		p.page.ScrollTo(0, 0)
	}
}

func (p *press) setEdition(i int) {
	n := len(editions())
	p.syncPos()
	p.Edition = (i%n + n) % n
	p.Cols, p.BodyFont, p.HeadFont = 0, -1, -1
	p.relayout()
}

func (p *press) toggleFocus() {
	p.Focus = !p.Focus
	p.relayout()
}

func (p *press) setMode(m string) {
	if m == p.Mode {
		return
	}
	p.syncPos()
	p.Mode = m
	p.relayout()
}

func (p *press) cycleFont(head bool, dir int) {
	n := len(fontFamilies())
	if n == 0 {
		return
	}
	idx := &p.BodyFont
	if head {
		idx = &p.HeadFont
	}
	// -1 is the edition's own face: it sits one step before index 0.
	cur := *idx + 1
	cur = ((cur+dir)%(n+1) + n + 1) % (n + 1)
	*idx = cur - 1
	p.relayout()
}

func (p *press) click(_ context.Context, b ownframe.Box) error {
	id := b.ID
	p.syncPos()
	switch {
	case strings.HasPrefix(id, "pick-ed-"):
		for i, e := range editions() {
			if "pick-ed-"+e.ID == id {
				return p.requestEdition(i)
			}
		}
	case strings.HasPrefix(id, "pick-th-"):
		for i, t := range themes() {
			if "pick-th-"+t.ID == id {
				p.Theme = i
			}
		}
	case id == "pg-prev":
		p.goPage(p.Pg - 1)
	case id == "pg-next":
		p.goPage(p.Pg + 1)
	case id == "pg-first":
		p.jump(0)
	case id == "pg-last":
		p.jump(p.pageCountNow() - 1)
	case id == "pg-back":
		p.returnToLast()
	case strings.HasPrefix(id, "pg-go-"):
		var n int
		if _, err := fmt.Sscanf(id, "pg-go-%d", &n); err == nil {
			p.goPage(n - 1)
		}
	case id == "focus-reader":
		p.toggleFocus()
	case id == "mode-scroll":
		p.setMode("scroll")
	case id == "mode-pages":
		p.setMode("pages")
	case id == "font-body-prev":
		p.cycleFont(false, -1)
	case id == "font-body-next":
		p.cycleFont(false, 1)
	case id == "font-head-prev":
		p.cycleFont(true, -1)
	case id == "font-head-next":
		p.cycleFont(true, 1)
	case strings.HasPrefix(id, "st-"):
		rest := strings.TrimPrefix(id, "st-")
		if k, dir, ok := splitStep(rest); ok {
			if s := stepperByKey(k); s != nil {
				p.stepBy(s, dir)
			}
		}
	case id == "tg-drop":
		p.NoDrop = !p.NoDrop
	case id == "tg-shape":
		p.NoShape = !p.NoShape
	case id == "tg-rule":
		p.NoRule = !p.NoRule
	case id == "tg-hyph":
		p.NoHyph = !p.NoHyph
	default:
		return nil
	}
	p.commit()
	return nil
}

func splitStep(s string) (key string, dir int, ok bool) {
	switch {
	case strings.HasSuffix(s, "-inc"):
		return strings.TrimSuffix(s, "-inc"), 1, true
	case strings.HasSuffix(s, "-dec"):
		return strings.TrimSuffix(s, "-dec"), -1, true
	}
	return "", 0, false
}

func (p *press) key(_ context.Context, key string) error {
	k := strings.ToLower(key)
	p.syncPos()
	switch k {
	case "f":
		p.toggleFocus()
	case "right", "pagedown", "space":
		if p.Mode == "pages" {
			p.goPage(p.Pg + 1)
		} else {
			p.page.ScrollBy(0, 480)
			return nil
		}
	case "left", "pageup":
		if p.Mode == "pages" {
			p.goPage(p.Pg - 1)
		} else {
			p.page.ScrollBy(0, -480)
			return nil
		}
	case "home":
		if p.Mode == "pages" {
			p.jump(0)
		} else {
			p.Back = p.Pos
			p.Pos = 0
		}
	case "end":
		if p.Mode == "pages" {
			p.jump(p.pageCountNow() - 1)
		} else {
			p.Back = p.Pos
			p.Pos = len(p.article().Blocks)
		}
	case "backspace":
		p.returnToLast()
	case "]":
		return p.requestEdition(p.targetEdition() + 1)
	case "[":
		return p.requestEdition(p.targetEdition() - 1)
	case "t":
		p.Theme = (p.Theme + 1) % len(themes())
	case "m":
		if p.Mode == "scroll" {
			p.setMode("pages")
		} else {
			p.setMode("scroll")
		}
	default:
		return nil
	}
	p.commit()
	return nil
}

func main() {
	web := flag.Bool("web", false, "serve in a browser")
	addr := flag.String("addr", "127.0.0.1:8212", "web address")
	devtools := flag.Bool("dev", false, "developer tools dock (F12 toggles); -dev=false disables F12 too")
	perf := flag.Bool("perf", false, "record pipeline and frame timings")
	flag.Parse()
	app, err := newPress(*devtools, *perf)
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	var runErr error
	if *web {
		runErr = ownframe.ServeWithOptions(ctx, app.page, *addr, ownframe.ServeOptions{InsecureAllowPprof: *perf})
	} else {
		runErr = ownframe.RunWithOptions(ctx, app.page, ownframe.WindowOptions{NoAudio: true})
	}
	if err := app.closeFonts(); err != nil {
		log.Printf("close embedded font service: %v", err)
	}
	if runErr != nil {
		log.Fatal(runErr)
	}
}
