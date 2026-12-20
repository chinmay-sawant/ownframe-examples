package main

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// Japanese is set in upright runs because the renderer rotates an entire
// vertical-rl paragraph as one line. Each band reads from right to left.
func (p *press) tokyoBody(blocks []Block) string {
	var out strings.Builder
	pitch, capacity, advance, rows := p.verticalGrid()
	var band strings.Builder
	used, height := 0, 0
	flush := func() {
		if used == 0 {
			return
		}
		fmt.Fprintf(&out, `<div class="jp-band" style="height:%dpx;">%s</div>`, height, band.String())
		band.Reset()
		used, height = 0, 0
	}
	for _, blk := range blocks {
		if blk.Kind == "figure" {
			flush()
			out.WriteString(blk.HTML)
			continue
		}
		id := ` id="` + blk.ID + `"`
		if strings.Contains(blk.HTML, `data-of="`) {
			id = ` data-of="` + blk.ID + `"`
		}
		for _, line := range blockLines(blk, rows) {
			if used == capacity {
				flush()
			}
			fmt.Fprintf(&band, `<div%s class="jp-line jp-%s" style="right:%dpx;width:%dpx;line-height:%dpx;">%s</div>`, id, blk.Kind, used*pitch, pitch, advance, esc(strings.Join(strings.Split(line, ""), "\n")))
			id = ""
			used++
			height = max(height, utf8.RuneCountInString(line)*advance+8)
		}
	}
	flush()
	return out.String()
}

// Do not leave an opening bracket at the foot of a column or start the
// next column with punctuation or a small kana.
func japaneseLines(text string, rows int) []string {
	var lines []string
	r := []rune(text)
	rows = max(1, rows)
	for len(r) > 0 {
		n := min(len(r), rows)
		for n > 1 && n < len(r) && (strings.ContainsRune("「『（【", r[n-1]) || strings.ContainsRune("。、」』）】！？ーぁぃぅぇぉっゃゅょァィゥェォッャュョ", r[n])) {
			n--
		}
		lines = append(lines, string(r[:n]))
		r = r[n:]
	}
	return lines
}

func (p *press) verticalGrid() (pitch, capacity, advance, rows int) {
	pitch = max(p.FS+4, int(float64(p.FS)*p.lh()))
	capacity = max(1, (p.sheetWidth()-88)/pitch)
	advance = p.FS + 3
	height := PageFlowPx
	if p.Mode == "pages" {
		height -= 120
	}
	rows = max(10, height/advance)
	return
}

func blockLines(block Block, rows int) []string {
	text := strings.TrimSpace(stripTags(block.HTML))
	if block.Kind == "quote" {
		text = strings.ReplaceAll(text, "  ", "　")
	}
	return japaneseLines(text, rows)
}

// Pack whole paragraphs into the same grid that will draw them. A figure
// starts a new band, and a heading stays with its first paragraph.
func (p *press) verticalPages() [][]PageItem {
	_, capacity, _, rows := p.verticalGrid()
	blocks := p.workBlocks()
	var pages [][]PageItem
	page := []PageItem{{Block: 0, Parts: 1}}
	used := 0
	for i := 1; i < len(blocks); i++ {
		block := blocks[i]
		if block.Kind == "figure" {
			page = append(page, PageItem{Block: i, Parts: 1})
			used = capacity
			continue
		}
		n := len(blockLines(block, rows))
		need := n
		if block.Kind == "h2" && i+1 < len(blocks) {
			need += len(blockLines(blocks[i+1], rows))
		}
		keep := i > 1 && blocks[i-1].Kind == "h2"
		if used > 0 && used+need > capacity && !keep {
			pages = append(pages, page)
			page = nil
			used = 0
		}
		page = append(page, PageItem{Block: i, Parts: 1, Lines: n})
		used += n
	}
	return append(pages, page)
}
