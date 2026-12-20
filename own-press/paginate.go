package main

import "math"

// Pagination model
//
// The engine cannot measure text, so pages are estimated in "lines".
//   - A page has rows = floor(PageHeightPx / (FontPx*LineHeight)) text rows per
//     column, and Cols columns, so capacity = rows*Cols lines.
//   - Block.Lines is calibrated for 1 column at 640px and a 17px font. A block's
//     weight scales with how many characters fit on a line: narrower columns or
//     bigger fonts mean more lines. Column width = (MeasurePx - 24*(Cols-1))/Cols.
//   - Text (p, quote) scales fully with that ratio; figures and tables scale
//     only partly; headings and figures carry extra spacing lines.

// PageSpec describes the page geometry used for estimation.
type PageSpec struct {
	Cols         int
	FontPx       float64
	LineHeight   float64
	MeasurePx    int // total flow width in px
	PageHeightPx int // usable flow height in px
}

// PageItem places a block (or one part of a straddling paragraph) on a page.
// Lines is the estimated line count of this part.
type PageItem struct {
	Block int
	Part  int
	Parts int
	Lines int
}

const (
	refMeasure = 640.0
	refFont    = 17.0
	colGap     = 24.0
)

func normSpec(s PageSpec) PageSpec {
	if s.Cols < 1 {
		s.Cols = 1
	}
	if s.FontPx < 6 {
		s.FontPx = 17
	}
	if s.LineHeight < 0.8 {
		s.LineHeight = 1.5
	}
	if s.MeasurePx < 80 {
		s.MeasurePx = 640
	}
	if s.PageHeightPx < 1 {
		s.PageHeightPx = 700
	}
	return s
}

// linesPerPage is rows-per-column times columns (at least 1).
func linesPerPage(s PageSpec) int {
	s = normSpec(s)
	rows := int(math.Floor(float64(s.PageHeightPx) / (s.FontPx * s.LineHeight)))
	n := rows * s.Cols
	if n < 1 {
		n = 1
	}
	return n
}

// blockWeight returns the lines a block consumes under the spec (>= 1).
func blockWeight(b Block, s PageSpec) int {
	s = normSpec(s)
	colW := (float64(s.MeasurePx) - colGap*float64(s.Cols-1)) / float64(s.Cols)
	if colW < 40 {
		colW = 40
	}
	scale := (refMeasure / refFont) / (colW / s.FontPx) // >1 = fewer chars per line
	base := float64(b.Lines)
	if base < 1 {
		base = 1
	}
	var w float64
	switch b.Kind {
	case "p", "quote":
		w = base * scale
	case "h2":
		w = base*(1+(scale-1)*0.3) + 1
	case "figure":
		w = base*(1+(scale-1)*0.3) + 1
	case "table", "list", "olist":
		w = base * (1 + (scale-1)*0.5)
	default:
		w = base
	}
	n := int(math.Ceil(w - 1e-9))
	if n < 1 {
		n = 1
	}
	return n
}

// paginate greedily fills pages. Rules: headings keep with the next block
// (never last on a page); figures, tables, quotes and lists never split;
// paragraphs heavier than 12 lines may straddle pages keeping >=2 lines
// (orphans) before and >=2 (widows) after the break. Always makes progress.
func paginate(blocks []Block, s PageSpec) [][]PageItem {
	s = normSpec(s)
	cap := linesPerPage(s)
	var pages [][]PageItem
	var cur []PageItem
	used := 0
	keep := false // previous block on this page is a heading

	flush := func() {
		if len(cur) > 0 {
			pages = append(pages, cur)
		}
		cur, used, keep = nil, 0, false
	}
	place := func(i, part, parts, lines int) {
		cur = append(cur, PageItem{Block: i, Part: part, Parts: parts, Lines: lines})
		used += lines
	}
	splittable := func(b Block, w int) bool { return b.Kind == "p" && w > 12 && cap >= 6 }

	for i, b := range blocks {
		w := blockWeight(b, s)
		if b.Kind == "h2" {
			minNext := 0
			if i+1 < len(blocks) {
				nb := blocks[i+1]
				nw := blockWeight(nb, s)
				if splittable(nb, nw) {
					minNext = 3
				} else {
					minNext = nw
				}
			}
			if len(cur) > 0 && used+w+minNext > cap {
				flush()
			}
			place(i, 0, 1, w)
			keep = true
			continue
		}
		avail := cap - used
		if w <= avail {
			place(i, 0, 1, w)
			keep = false
			continue
		}
		if splittable(b, w) {
			if avail < 3 && !keep {
				flush()
				avail = cap
			}
			if avail >= 3 {
				// plan segments: the first uses the room left, the rest full pages
				var parts []int
				rest := w
				for rest > 0 {
					take := rest
					if take > avail {
						take = avail
					}
					if rest-take == 1 { // keep a widow pair
						take--
					}
					parts = append(parts, take)
					rest -= take
					avail = cap
				}
				for k, sg := range parts {
					if k > 0 {
						flush()
					}
					place(i, k, len(parts), sg)
				}
				keep = false
				continue
			}
		}
		// whole-block placement
		if !keep {
			flush()
		}
		place(i, 0, 1, w)
		keep = false
	}
	flush()
	return pages
}

// PageCheck is the PRESS-10 report.
type PageCheck struct {
	Pages, Blocks, Missing, Duplicates int
	MissingIDs, DuplicateIDs           []string
	OK                                 bool
}

// verifyPages checks every block appears exactly once (a straddling block
// must appear as parts 0..Parts-1 on consecutive pages, counted once).
func verifyPages(blocks []Block, pages [][]PageItem) PageCheck {
	type seen struct{ page, part, parts int }
	rec := make([][]seen, len(blocks))
	pc := PageCheck{Pages: len(pages), Blocks: len(blocks)}
	for pi, pg := range pages {
		for _, it := range pg {
			if it.Block < 0 || it.Block >= len(blocks) {
				pc.Duplicates++
				pc.DuplicateIDs = append(pc.DuplicateIDs, "?")
				continue
			}
			rec[it.Block] = append(rec[it.Block], seen{pi, it.Part, it.Parts})
		}
	}
	for i, r := range rec {
		id := blocks[i].ID
		if len(r) == 0 {
			pc.Missing++
			pc.MissingIDs = append(pc.MissingIDs, id)
			continue
		}
		total := r[0].parts
		bad := total < 1 || len(r) != total
		if !bad {
			for k, x := range r {
				if x.parts != total || x.part != k || x.page != r[0].page+k {
					bad = true
					break
				}
			}
		}
		if bad {
			pc.Duplicates++
			pc.DuplicateIDs = append(pc.DuplicateIDs, id)
		}
	}
	pc.OK = pc.Missing == 0 && pc.Duplicates == 0
	return pc
}

func pageCount(blocks []Block, s PageSpec) int { return len(paginate(blocks, s)) }

// clampPage limits p to [0, n-1] (0 when n <= 0).
func clampPage(p, n int) int {
	if n <= 0 || p < 0 {
		return 0
	}
	if p > n-1 {
		return n - 1
	}
	return p
}

// pageOfBlock returns the first page containing blockIdx, or -1.
func pageOfBlock(pages [][]PageItem, blockIdx int) int {
	for pi, pg := range pages {
		for _, it := range pg {
			if it.Block == blockIdx {
				return pi
			}
		}
	}
	return -1
}
