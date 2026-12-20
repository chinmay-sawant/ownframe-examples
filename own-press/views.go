package main

import (
	"fmt"
	"html"
	"strings"
)

// stepper is one −/value/+ row in the Typeset rail.
type stepper struct {
	key             string
	label           string
	min, max, step  int
	get             func(*press) *int
	show            func(*press) string
	editionDefaults bool
}

var steppers = []stepper{
	{key: "fs", label: "Size", min: 12, max: 26, step: 1, get: func(p *press) *int { return &p.FS }, show: func(p *press) string { return fmt.Sprintf("%d px", p.FS) }},
	{key: "lh", label: "Leading", min: 110, max: 220, step: 5, get: func(p *press) *int { return &p.LH }, show: func(p *press) string { return fmt.Sprintf("%.2f", p.lh()) }},
	{key: "measure", label: "Width", min: 360, max: 980, step: 40, get: func(p *press) *int { return &p.Measure }, show: func(p *press) string { return fmt.Sprintf("%d px", p.sheetWidth()) }},
	{key: "cols", label: "Columns", min: 1, max: 4, step: 1, get: func(p *press) *int { return &p.Cols }, show: func(p *press) string { return fmt.Sprintf("%d", p.cols()) }, editionDefaults: true},
	{key: "gap", label: "Gutter", min: 12, max: 64, step: 4, get: func(p *press) *int { return &p.Gap }, show: func(p *press) string { return fmt.Sprintf("%d px", p.Gap) }},
	{key: "indent", label: "Indent", min: 0, max: 30, step: 5, get: func(p *press) *int { return &p.Indent }, show: func(p *press) string { return fmt.Sprintf("%.1f em", float64(p.Indent)/10) }},
	{key: "track", label: "Tracking", min: -20, max: 100, step: 10, get: func(p *press) *int { return &p.Track }, show: func(p *press) string { return fmt.Sprintf("%+.2f em", float64(p.Track)/1000) }},
}

func stepperByKey(k string) *stepper {
	for i := range steppers {
		if steppers[i].key == k {
			return &steppers[i]
		}
	}
	return nil
}

// stepBy moves a stepper. Columns start from the edition's own count.
func (p *press) stepBy(s *stepper, dir int) {
	v := s.get(p)
	cur := *v
	if s.editionDefaults {
		cur = p.cols()
	}
	*v = clampInt(cur+dir*s.step, s.min, s.max)
	p.relayout()
}

func esc(s string) string { return html.EscapeString(s) }

func (p *press) fontName(idx int, own string) string {
	if idx < 0 {
		return own
	}
	fs := fontFamilies()
	if idx >= len(fs) {
		return own
	}
	return fs[idx].Name
}

// topbarHTML draws the wordmark, edition links, mode switch and reading control.
func (p *press) topbarHTML() string {
	var b strings.Builder
	b.WriteString(`<div class="brand"><span class="logo">Own</span><span class="logo2">Press</span></div>`)
	b.WriteString(`<nav class="editions">`)
	for i, e := range editions() {
		cls := "chip"
		if i == p.Edition {
			cls = "chip on"
		}
		fmt.Fprintf(&b, `<button id="pick-ed-%s" class="%s" title="%s">%s</button>`, e.ID, cls, esc(e.Tagline), esc(shortName(e)))
	}
	b.WriteString(`</nav><div class="seg">`)
	for _, m := range []struct{ id, label string }{{"scroll", "Scroll"}, {"pages", "Pages"}} {
		cls := "segb"
		if p.Mode == m.id {
			cls = "segb on"
		}
		fmt.Fprintf(&b, `<button id="mode-%s" class="%s">%s</button>`, m.id, cls, m.label)
	}
	label := "Read"
	if p.Focus {
		label = "Typeset"
	}
	fmt.Fprintf(&b, `</div><button id="focus-reader" class="focus">%s</button>`, label)
	return b.String()
}

// shortName is the chip label: the edition id in title case.
func shortName(e Edition) string {
	switch e.ID {
	case "tokyo":
		return "Tokyo"
	case "bidi":
		return "Bidi"
	}
	return strings.ToUpper(e.ID[:1]) + e.ID[1:]
}

// railHTML draws the Typeset panel.
func (p *press) railHTML() string {
	var b strings.Builder
	e := p.edition()
	fmt.Fprintf(&b, `<section class="card ed-card"><p class="eyebrow">Edition %02d / %02d</p><h2 class="edname">%s</h2></section>`, p.Edition+1, len(editions()), esc(e.Name))
	b.WriteString(`<section class="card"><p class="eyebrow">Paper</p><div class="themes">`)
	for i, t := range themes() {
		cls := "tdot t-" + t.ID
		if i == p.Theme {
			cls += " on"
		}
		fmt.Fprintf(&b, `<button id="pick-th-%s" class="%s">%s</button>`, t.ID, cls, esc(t.Name))
	}
	b.WriteString(`</div></section>`)
	b.WriteString(`<section class="card"><p class="eyebrow">Typeface</p>`)
	for _, f := range []struct {
		id, label string
		idx       int
		own       string
	}{
		{"body", "Body", p.BodyFont, e.BodyFont},
		{"head", "Title", p.HeadFont, "Edition"},
	} {
		name := p.fontName(f.idx, f.own)
		fmt.Fprintf(&b, `<div class="row"><span class="lab">%s</span><button id="font-%s-prev" class="mini">‹</button><span class="val fv">%s</span><button id="font-%s-next" class="mini">›</button></div>`,
			f.label, f.id, esc(name), f.id)
	}
	b.WriteString(`</section><section class="card"><p class="eyebrow">Typeset</p>`)
	for i := range steppers {
		s := &steppers[i]
		fmt.Fprintf(&b, `<div class="row"><span class="lab">%s</span><button id="st-%s-dec" class="mini">−</button><span class="val">%s</span><button id="st-%s-inc" class="mini">+</button></div>`,
			s.label, s.key, esc(s.show(p)), s.key)
	}
	b.WriteString(`</section><section class="card"><p class="eyebrow">Details</p><div class="toggles">`)
	for _, t := range []struct {
		id, label string
		off       bool
	}{
		{"drop", "Drop cap", p.NoDrop},
		{"shape", "Shaped wrap", p.NoShape},
		{"rule", "Column rules", p.NoRule},
		{"hyph", "Hyphenation", p.NoHyph},
	} {
		cls := "tog on"
		if t.off {
			cls = "tog"
		}
		fmt.Fprintf(&b, `<button id="tg-%s" class="%s">%s</button>`, t.id, cls, t.label)
	}
	b.WriteString(`</div></section>`)
	b.WriteString(`<section class="card keys"><p class="eyebrow">Shortcuts</p><p>[ ] Editions &nbsp; T Paper &nbsp; M Mode &nbsp; F Read</p></section>`)
	return b.String()
}

// pressVars is the inline custom-property list that drives every edition.
func (p *press) pressVars() string {
	var b strings.Builder
	fmt.Fprintf(&b, "--cols:%d;--fs:%dpx;--lh:%.2f;--measure:%dpx;--gap:%dpx;--indent:%.1f;--track:%.3fem;--vh:%dpx;",
		p.cols(), p.FS, p.lh(), p.sheetWidth(), p.Gap, float64(p.Indent)/10, float64(p.Track)/1000, PageFlowPx)
	if p.sheetWidth() < 820 {
		b.WriteString("--news-title:2.15em;")
	}
	if p.BodyFont >= 0 {
		b.WriteString("--body-font:" + fontFamilies()[p.BodyFont].Stack + ";")
	}
	if p.HeadFont >= 0 {
		b.WriteString("--head-font:" + fontFamilies()[p.HeadFont].Stack + ";")
	}
	return b.String()
}

func (p *press) pressClasses() string {
	c := "press ed-" + p.edition().ID + " th-" + p.theme().ID + " mode-" + p.Mode
	for _, f := range []struct {
		on  bool
		cls string
	}{{p.NoDrop, "no-drop"}, {p.NoShape, "no-shape"}, {p.NoRule, "no-rule"}, {p.NoHyph, "no-hyph"}} {
		if f.on {
			c += " " + f.cls
		}
	}
	return c
}

func mastheadHTML(a Article) string {
	return fmt.Sprintf(`<header class="masthead"><p class="kicker">%s</p><h1 class="headline">%s</h1><p class="deck">%s</p><p class="byline">%s</p></header>`,
		esc(a.Kicker), esc(a.Title), esc(a.Deck), esc(a.Byline))
}

// pressHTML draws the reading sheet for the current mode.
func (p *press) pressHTML() (markup string, audit string) {
	a := p.article()
	dir := ""
	if a.RTL {
		dir = ` dir="rtl"`
	}
	open := fmt.Sprintf(`<div id="press" class="%s" lang="%s"%s style="%s">`, p.pressClasses(), esc(a.Lang), dir, p.pressVars())
	var b strings.Builder
	b.WriteString(open)
	var body strings.Builder
	if p.Mode == "pages" {
		pages := p.paged()
		pg := clampPage(p.Pg, len(pages))
		b.WriteString(`<div class="sheet paged">`)
		var pageBlocks []Block
		for _, it := range pages[pg] {
			if it.Block == 0 {
				continue
			}
			blk := a.Blocks[it.Block-1]
			blk.HTML = pageItemHTML(blk, it)
			pageBlocks = append(pageBlocks, blk)
		}
		if pg == 0 {
			b.WriteString(mastheadHTML(a))
		}
		body.WriteString(p.articleBody(pageBlocks))
		b.WriteString(`<div class="flow continuous">`)
		b.WriteString(body.String())
		fmt.Fprintf(&b, `</div><footer class="folio"><span class="folio-l">%s</span><span class="folio-r">%d / %d</span></footer></div>`, esc(a.Title), pg+1, len(pages))
		b.WriteString(`</div>`)
		return b.String(), body.String()
	}
	b.WriteString(`<div class="sheet">` + mastheadHTML(a))
	if a.ID == "coast" {
		b.WriteString(`<img class="panorama" src="penhallow.svg" alt="A fishing boat leaving Penhallow at sunrise"/>`)
	}
	blocks := a.Blocks
	if a.ID == "coast" && len(blocks) > 0 {
		body.WriteString(`<div class="flow opening">` + blocks[0].HTML + `</div>`)
		blocks = blocks[1:]
	}
	body.WriteString(`<div class="flow continuous">`)
	body.WriteString(p.articleBody(blocks))
	b.WriteString(body.String())
	fmt.Fprintf(&b, `</div><footer class="folio"><span class="folio-l">%s</span><span class="folio-r">%s</span></footer></div></div>`, esc(a.Title), esc(a.Byline))
	return b.String(), body.String()
}

// pageItemHTML renders one block on a page. A paragraph that straddles two
// pages is cut at a word boundary; the head keeps the id, the tail is marked
// as a continuation so ids stay unique (PRESS-10).
func pageItemHTML(b Block, it PageItem) string {
	if it.Parts <= 1 || b.Kind != "p" {
		return b.HTML
	}
	return splitParagraph(b, it.Part, it.Parts)
}

// splitParagraph returns part n of k of a plain paragraph block.
func splitParagraph(b Block, part, parts int) string {
	open := strings.Index(b.HTML, ">")
	closeAt := strings.LastIndex(b.HTML, "</p>")
	if open < 0 || closeAt < open {
		return b.HTML
	}
	head, inner := b.HTML[:open+1], b.HTML[open+1:closeAt]
	cuts := splitPoints(inner, parts)
	from, to := 0, len(inner)
	if part > 0 {
		from = cuts[part-1]
	}
	if part < len(cuts) {
		to = cuts[part]
	}
	if part == 0 {
		return head + inner[from:to] + "</p>"
	}
	return `<p class="cont" data-of="` + b.ID + `">` + strings.TrimLeft(inner[from:to], " ") + "</p>"
}

// splitPoints finds parts-1 word boundaries outside any tag, near equal
// shares of the text.
func splitPoints(s string, parts int) []int {
	var cuts []int
	depth := 0
	next := 1
	for i := 0; i < len(s) && next < parts; i++ {
		switch {
		case s[i] == '<':
			if i+1 < len(s) && s[i+1] == '/' {
				depth--
			} else if !strings.HasPrefix(s[i:], "<br") {
				depth++
			}
		case s[i] == ' ' && depth <= 0 && i >= len(s)*next/parts:
			cuts = append(cuts, i)
			next++
		}
	}
	for len(cuts) < parts-1 {
		cuts = append(cuts, len(s))
	}
	return cuts
}

// pagerHTML is the page navigation bar, shown only in paged mode.
func (p *press) pagerHTML() string {
	if p.Mode != "pages" {
		return ""
	}
	n := p.pageCountNow()
	cur := clampPage(p.Pg, n)
	var b strings.Builder
	b.WriteString(`<nav class="pager" id="pager">`)
	b.WriteString(`<button id="pg-first" title="First page (Home)">«</button><button id="pg-prev" title="Previous page (←)">‹ Previous</button>`)
	last := -2
	for i := 0; i < n; i++ {
		if i != 0 && i != n-1 && (i < cur-2 || i > cur+2) {
			continue
		}
		if i-last > 1 {
			b.WriteString(`<span class="pgap">…</span>`)
		}
		cls := "pnum"
		if i == cur {
			cls = "pnum on"
		}
		fmt.Fprintf(&b, `<button id="pg-go-%d" class="%s">%d</button>`, i+1, cls, i+1)
		last = i
	}
	b.WriteString(`<button id="pg-next" title="Next page (→)">Next ›</button><button id="pg-last" title="Last page (End)">»</button>`)
	if p.Back >= 0 {
		b.WriteString(`<button id="pg-back" class="pback" title="Return to where you were (Backspace)">↩ Last spot</button>`)
	}
	b.WriteString(`</nav>`)
	return b.String()
}
