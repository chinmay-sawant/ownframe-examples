package main

import "strings"

// Keep each section in normal scrolling flow. The renderer otherwise snaps
// multicolumn rows to viewport boundaries, leaving gaps below the masthead.
func (p *press) articleBody(blocks []Block) string {
	var b strings.Builder
	spec := p.spec()
	if p.Vertical() {
		return p.tokyoBody(blocks)
	}
	if spec.Cols == 1 || p.article().RTL {
		for _, block := range blocks {
			b.WriteString(block.HTML)
		}
		return b.String()
	}
	for len(blocks) > 0 {
		n := 0
		for _, block := range blocks {
			if block.Kind == "h2" || block.Kind == "table" || strings.Contains(block.HTML, `class="fig wide"`) {
				break
			}
			n++
		}
		if n == 0 {
			b.WriteString(blocks[0].HTML)
			blocks = blocks[1:]
			continue
		}
		writeColumns(&b, blocks[:n], spec)
		blocks = blocks[n:]
	}
	return b.String()
}

// Balance contiguous runs by estimated line count. Keep a round illustration
// with the paragraph that wraps around it.
func writeColumns(b *strings.Builder, blocks []Block, spec PageSpec) {
	remaining := 0
	for _, block := range blocks {
		remaining += blockWeight(block, spec)
	}
	b.WriteString(`<div class="columns">`)
	for cols := min(spec.Cols, len(blocks)); len(blocks) > 0; cols-- {
		b.WriteString(`<div class="column">`)
		target := remaining / cols
		used := 0
		for len(blocks) > 0 {
			weight := blockWeight(blocks[0], spec)
			if cols > 1 && used > 0 && (len(blocks) < cols || used+weight/2 > target) {
				break
			}
			b.WriteString(blocks[0].HTML)
			used += weight
			wrap := strings.Contains(blocks[0].HTML, `class="fig round"`)
			blocks = blocks[1:]
			if wrap && len(blocks) > 0 {
				b.WriteString(blocks[0].HTML)
				used += blockWeight(blocks[0], spec)
				blocks = blocks[1:]
			}
		}
		remaining -= used
		b.WriteString("</div>")
	}
	b.WriteString("</div>")
}
