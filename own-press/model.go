package main

import (
	"fmt"
	"html"
	"regexp"
	"strings"

	"github.com/chinmay-sawant/ownframe"
)

// Window and page geometry. The engine cannot measure text, so pagination
// is planned from these numbers (see paginate.go) and the sheet grows when
// a section takes more space than the estimate.
const (
	windowWidth   = 1280
	windowHeight  = 820
	minimumWidth  = 1000
	minimumHeight = 720
	topbarPx      = 60
	railPx        = 264
	statusPx      = 30
	stagePad      = 26
	// PageFlowPx is the target height of the multicol flow on one printed page.
	PageFlowPx = 470
)

// stage is the reading area the sheet lives in.
func (p *press) stageWidth() int {
	w := windowWidth
	if p.page != nil {
		if width, _ := p.page.Size(); width > 0 {
			w = width
		}
	}
	if !p.Focus {
		w -= railPx
	}
	return max(360, w-2*stagePad)
}

// press holds every piece of reader state.
type press struct {
	page          *ownframe.Page
	Focus         bool
	pending       *int
	restoreNotice func(*ownframe.Display)
	localFonts    map[string]string
	closeFonts    func() error

	Edition int    // index into editions()
	Theme   int    // index into themes()
	Mode    string // "scroll" or "pages"
	Pos     int    // reading position: index into the article's blocks
	Pg      int    // current page in paged mode
	Back    int    // last position before a jump (PRESS-11), -1 when none

	BodyFont int // index into fontFamilies(), -1 = the edition's own
	HeadFont int

	FS      int // body size, px
	LH      int // line height x100
	Measure int // reading width, px
	Cols    int // 0 = the edition's default
	Gap     int // column gap, px
	Indent  int // first-line indent, tenths of an em
	Track   int // letter-spacing, thousandths of an em

	NoDrop, NoShape, NoRule, NoHyph bool

	pagesKey string
	pages    [][]PageItem
	blocks   []Block // article blocks plus the masthead phantom at index 0
}

func newPressState() *press {
	return &press{
		Edition: 0, Theme: 0, Mode: "scroll", Back: -1,
		BodyFont: -1, HeadFont: -1,
		FS: 17, LH: 150, Measure: 900, Gap: 32, Indent: 0, Track: 0,
	}
}

func (p *press) edition() Edition { return editions()[p.Edition] }
func (p *press) theme() Theme     { return themes()[p.Theme] }
func (p *press) article() Article { return articleByID(p.edition().Article) }

func (p *press) cols() int {
	if p.Vertical() {
		return 1
	}
	if p.Cols > 0 {
		return p.Cols
	}
	return p.edition().Cols
}

// Vertical reports whether the active edition sets vertical text.
func (p *press) Vertical() bool { return p.edition().Vertical }

func (p *press) lh() float64 { return float64(p.LH) / 100 }

// sheetWidth is the used reading width, clamped to the stage.
func (p *press) sheetWidth() int {
	w := p.Measure
	if sw := p.stageWidth(); w > sw {
		w = sw
	}
	return w
}

func clampInt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// workBlocks is the article plus a masthead phantom at index 0, so the
// first printed page pays for its headline.
func (p *press) workBlocks() []Block {
	a := p.article()
	if len(p.blocks) == len(a.Blocks)+1 && p.blocks[1].ID == firstID(a) {
		return p.blocks
	}
	out := make([]Block, 0, len(a.Blocks)+1)
	out = append(out, Block{ID: "m-000", Kind: "h2", Lines: 9})
	out = append(out, a.Blocks...)
	p.blocks = out
	return out
}

func firstID(a Article) string {
	if len(a.Blocks) == 0 {
		return ""
	}
	return a.Blocks[0].ID
}

func (p *press) spec() PageSpec {
	return PageSpec{
		Cols: p.cols(), FontPx: float64(p.FS), LineHeight: p.lh(),
		MeasurePx: p.sheetWidth(), PageHeightPx: PageFlowPx,
	}
}

// paged returns the cached pagination for the current typesetting.
func (p *press) paged() [][]PageItem {
	s := p.spec()
	key := fmt.Sprintf("%s|%v", p.article().ID, s)
	if key != p.pagesKey || p.pages == nil {
		if p.Vertical() {
			p.pages = p.verticalPages()
		} else {
			p.pages = paginate(p.workBlocks(), s)
		}
		p.pagesKey = key
	}
	return p.pages
}

// pageCountNow is the number of printed pages for the current settings.
func (p *press) pageCountNow() int { return len(p.paged()) }

// relayout keeps the reading position when the typesetting changed.
func (p *press) relayout() {
	if p.Mode == "pages" {
		pages := p.paged()
		if pg := pageOfBlock(pages, p.Pos); pg >= 0 {
			p.Pg = pg
		}
		p.Pg = clampPage(p.Pg, len(pages))
	}
}

// goPage moves to page n and records the new reading position.
func (p *press) goPage(n int) {
	pages := p.paged()
	n = clampPage(n, len(pages))
	if len(pages[n]) > 0 {
		p.Pos = pages[n][0].Block
	}
	p.Pg = n
}

// jump moves to a page and remembers where the reader was (PRESS-11).
func (p *press) jump(n int) {
	p.Back = p.Pos
	p.goPage(n)
}

func (p *press) returnToLast() {
	if p.Back < 0 {
		return
	}
	pos := p.Back
	p.Back = p.Pos
	p.Pos = pos
	p.relayout()
}

// ---- reading position in scroll mode -----------------------------------

// blockOffsets estimates the y offset of every block in scroll mode, from
// the block weights. It is only used to carry a position between modes.
func (p *press) blockOffsets() ([]float64, float64) {
	blocks := p.workBlocks()
	s := p.spec()
	lineH := s.FontPx * s.LineHeight
	offs := make([]float64, len(blocks))
	y := 0.0
	cols := float64(p.cols())
	for i, b := range blocks {
		offs[i] = y
		y += float64(blockWeight(b, s)) * lineH / cols
	}
	return offs, y
}

func (p *press) scrollYForPos() int {
	offs, _ := p.blockOffsets()
	if p.Pos <= 0 || p.Pos >= len(offs) {
		return 0
	}
	return int(offs[p.Pos]) + 40
}

func (p *press) posForScrollY(y int) int {
	offs, _ := p.blockOffsets()
	pos := 0
	for i, o := range offs {
		if o+40 <= float64(y)+1 {
			pos = i
		}
	}
	return pos
}

// ---- rendered-markup audit (PRESS-10) ------------------------------------

var idPattern = regexp.MustCompile(`id="([a-z]-\d{3})"`)

// auditIDs counts block ids in rendered markup against the article.
func auditIDs(markup string, want []Block) (missing, duplicate []string) {
	seen := map[string]int{}
	for _, m := range idPattern.FindAllStringSubmatch(markup, -1) {
		seen[m[1]]++
	}
	for _, b := range want {
		switch n := seen[b.ID]; {
		case n == 0:
			missing = append(missing, b.ID)
		case n > 1:
			duplicate = append(duplicate, b.ID)
		}
	}
	return missing, duplicate
}

// wordCount counts words in the visible text of the article.
func wordCount(a Article) int {
	n := 0
	for _, b := range a.Blocks {
		n += len(strings.Fields(stripTags(b.HTML)))
	}
	return n
}

var tagPattern = regexp.MustCompile(`<[^>]*>`)

func stripTags(s string) string { return html.UnescapeString(tagPattern.ReplaceAllString(s, " ")) }
