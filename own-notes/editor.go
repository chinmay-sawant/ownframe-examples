//go:build !js

package main

import (
	"slices"
	"strings"
	"unicode"
)

const tabWidth = 4

// pos is a caret place: a line and a rune index in it.
// maxUndo bounds the history kept for each file.
const maxUndo = 500

type pos struct{ line, col int }

func (p pos) before(q pos) bool { return p.line < q.line || (p.line == q.line && p.col < q.col) }

// state is one undo step. Lines are never changed in place, so a step shares them.
type state struct {
	lines         [][]rune
	caret, anchor pos
	rev           int
}

// buffer is an editable text with a caret, a selection and history.
type buffer struct {
	state
	undo, redo []state
	saved      int // rev of the text on disk
	seq        int
	typing     bool // the last edit was typing, so the next joins its undo step
}

func newBuffer(text string) *buffer {
	b := &buffer{}
	for _, l := range strings.Split(text, "\n") {
		b.lines = append(b.lines, []rune(l))
	}
	return b
}

func (b *buffer) text() string {
	parts := make([]string, len(b.lines))
	for i, l := range b.lines {
		parts[i] = string(l)
	}
	return strings.Join(parts, "\n")
}

func (b *buffer) dirty() bool { return b.rev != b.saved }

func (b *buffer) clamp(p pos) pos {
	p.line = max(0, min(p.line, len(b.lines)-1))
	p.col = max(0, min(p.col, len(b.lines[p.line])))
	return p
}

// selection is the selected range in text order.
func (b *buffer) selection() (from, to pos) {
	if b.anchor.before(b.caret) {
		return b.anchor, b.caret
	}
	return b.caret, b.anchor
}

func (b *buffer) slice(from, to pos) string {
	if from.line == to.line {
		return string(b.lines[from.line][from.col:to.col])
	}
	parts := []string{string(b.lines[from.line][from.col:])}
	for i := from.line + 1; i < to.line; i++ {
		parts = append(parts, string(b.lines[i]))
	}
	return strings.Join(append(parts, string(b.lines[to.line][:to.col])), "\n")
}

func (b *buffer) selected() string { return b.slice(b.selection()) }

// move puts the caret at p; extend keeps the anchor, growing the selection.
func (b *buffer) move(p pos, extend bool) {
	b.caret = b.clamp(p)
	if !extend {
		b.anchor = b.caret
	}
	b.typing = false
}

func (b *buffer) snapshot() {
	b.undo = append(b.undo, state{slices.Clone(b.lines), b.caret, b.anchor, b.rev})
	if len(b.undo) > maxUndo {
		b.undo = b.undo[1:]
	}
	b.redo = nil
}

// replace puts text in place of from..to and leaves the caret after it.
func (b *buffer) replace(from, to pos, text string) {
	head := b.lines[from.line][:from.col]
	tail := b.lines[to.line][to.col:]
	parts := strings.Split(text, "\n")
	out := make([][]rune, len(parts))
	for i, part := range parts {
		out[i] = []rune(part)
	}
	end := pos{from.line + len(out) - 1, len(out[len(out)-1])}
	if len(out) == 1 {
		end.col += from.col
	}
	out[0] = slices.Concat(head, out[0])
	out[len(out)-1] = slices.Concat(out[len(out)-1], tail)
	b.lines = slices.Replace(b.lines, from.line, to.line+1, out...)
	b.caret, b.anchor = end, end
	b.seq++
	b.rev = b.seq
}

// insert replaces the selection as one undo step.
func (b *buffer) insert(text string) {
	text = strings.ReplaceAll(strings.ReplaceAll(text, "\r\n", "\n"), "\r", "\n")
	single := len([]rune(text)) == 1 && text != "\n" && b.caret == b.anchor
	if !single || !b.typing {
		b.snapshot()
	}
	from, to := b.selection()
	b.replace(from, to, text)
	b.typing = single && text != " "
}

func (b *buffer) delete(from, to pos) {
	if from == to {
		return
	}
	b.snapshot()
	b.replace(from, to, "")
	b.typing = false
}

func (b *buffer) left(p pos) pos {
	if p.col > 0 {
		return pos{p.line, p.col - 1}
	}
	if p.line > 0 {
		return pos{p.line - 1, len(b.lines[p.line-1])}
	}
	return p
}

func (b *buffer) right(p pos) pos {
	if p.col < len(b.lines[p.line]) {
		return pos{p.line, p.col + 1}
	}
	if p.line < len(b.lines)-1 {
		return pos{p.line + 1, 0}
	}
	return p
}

func wordRune(r rune) bool { return r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r) }

func (b *buffer) wordLeft(p pos) pos {
	if p.col == 0 {
		return b.left(p)
	}
	l := b.lines[p.line]
	for p.col > 0 && !wordRune(l[p.col-1]) {
		p.col--
	}
	for p.col > 0 && wordRune(l[p.col-1]) {
		p.col--
	}
	return p
}

func (b *buffer) wordRight(p pos) pos {
	l := b.lines[p.line]
	if p.col == len(l) {
		return b.right(p)
	}
	for p.col < len(l) && wordRune(l[p.col]) {
		p.col++
	}
	for p.col < len(l) && !wordRune(l[p.col]) {
		p.col++
	}
	return p
}

func (b *buffer) backspace() {
	from, to := b.selection()
	if from == to {
		from = b.left(from)
	}
	b.delete(from, to)
}

func (b *buffer) forwardDelete() {
	from, to := b.selection()
	if from == to {
		to = b.right(to)
	}
	b.delete(from, to)
}

// newline breaks the line and keeps its indentation.
func (b *buffer) newline() {
	from, _ := b.selection()
	l := b.lines[from.line]
	n := 0
	for n < from.col && (l[n] == ' ' || l[n] == '\t') {
		n++
	}
	b.insert("\n" + string(l[:n]))
}

// lineRange is the first and last line the selection touches.
func (b *buffer) lineRange() (int, int) {
	from, to := b.selection()
	last := to.line
	if last > from.line && to.col == 0 {
		last--
	}
	return from.line, last
}

// editLines rewrites the selected lines as one undo step and selects them.
func (b *buffer) editLines(edit func([]string) []string) {
	first, last := b.lineRange()
	var in []string
	for _, l := range b.lines[first : last+1] {
		in = append(in, string(l))
	}
	out := edit(in)
	b.snapshot()
	b.replace(pos{first, 0}, pos{last, len(b.lines[last])}, strings.Join(out, "\n"))
	b.anchor = pos{first, 0}
	b.typing = false
}

func (b *buffer) duplicate() {
	p := b.caret
	b.editLines(func(l []string) []string { return append(l, l...) })
	b.move(p, false)
}

func (b *buffer) deleteLines() {
	first, last := b.lineRange()
	switch {
	case last < len(b.lines)-1:
		b.delete(pos{first, 0}, pos{last + 1, 0})
	case first > 0:
		b.delete(pos{first - 1, len(b.lines[first-1])}, pos{last, len(b.lines[last])})
	default:
		b.delete(pos{}, pos{last, len(b.lines[last])})
	}
}

// moveLines swaps the selected lines with the one above (-1) or below (1).
func (b *buffer) moveLines(d int) {
	first, last := b.lineRange()
	if first+d < 0 || last+d >= len(b.lines) {
		return
	}
	caret, anchor := b.caret, b.anchor
	b.snapshot()
	block := slices.Clone(b.lines[first : last+1])
	b.lines = slices.Delete(b.lines, first, last+1)
	b.lines = slices.Insert(b.lines, first+d, block...)
	b.seq++
	b.rev = b.seq
	b.caret, b.anchor = pos{caret.line + d, caret.col}, pos{anchor.line + d, anchor.col}
	b.typing = false
}

func (b *buffer) indent(out bool) {
	b.editLines(func(lines []string) []string {
		for i, l := range lines {
			if !out {
				lines[i] = "\t" + l
				continue
			}
			if rest, ok := strings.CutPrefix(l, "\t"); ok {
				lines[i] = rest
				continue
			}
			n := 0
			for n < tabWidth && n < len(l) && l[n] == ' ' {
				n++
			}
			lines[i] = l[n:]
		}
		return lines
	})
}

// comment toggles a line comment on the selected lines.
func (b *buffer) comment(mark string) {
	if mark == "" {
		return
	}
	b.editLines(func(lines []string) []string {
		all := true
		for _, l := range lines {
			t := strings.TrimSpace(l)
			all = all && (t == "" || strings.HasPrefix(t, mark))
		}
		for i, l := range lines {
			indent := l[:len(l)-len(strings.TrimLeft(l, " \t"))]
			rest := l[len(indent):]
			switch {
			case rest == "":
			case all:
				rest = strings.TrimPrefix(strings.TrimPrefix(rest, mark), " ")
			default:
				rest = mark + " " + rest
			}
			lines[i] = indent + rest
		}
		return lines
	})
}

func (b *buffer) convertCase(up bool) {
	if from, to := b.selection(); from != to {
		text := b.selected()
		if up {
			text = strings.ToUpper(text)
		} else {
			text = strings.ToLower(text)
		}
		b.insert(text)
		b.anchor = from
	}
}

func (b *buffer) history(from, to *[]state) {
	if len(*from) == 0 {
		return
	}
	*to = append(*to, state{slices.Clone(b.lines), b.caret, b.anchor, b.rev})
	b.state = (*from)[len(*from)-1]
	*from = (*from)[:len(*from)-1]
	b.typing = false
}

func (b *buffer) undoStep() { b.history(&b.undo, &b.redo) }
func (b *buffer) redoStep() { b.history(&b.redo, &b.undo) }

// visual is the screen column of rune col in line, with tabs expanded.
func visual(line []rune, col int) int {
	v := 0
	for _, r := range line[:col] {
		if r == '\t' {
			v += tabWidth - v%tabWidth
		} else {
			v++
		}
	}
	return v
}

// runeAt is the rune index nearest to screen column v.
func runeAt(line []rune, v int) int {
	for i := range line {
		if visual(line, i+1) > v {
			return i
		}
	}
	return len(line)
}

// query is what Find looks for.
type query struct {
	text        string
	match, word bool
}

// matches are the places q occurs, in text order. A match stays on one line.
func (b *buffer) matches(q query) []pos {
	want := []rune(q.text)
	if len(want) == 0 {
		return nil
	}
	fold := func(r rune) rune {
		if q.match {
			return r
		}
		return unicode.ToLower(r)
	}
	var out []pos
	for n, l := range b.lines {
		for i := 0; i+len(want) <= len(l); i++ {
			j := 0
			for j < len(want) && fold(l[i+j]) == fold(want[j]) {
				j++
			}
			end := i + len(want)
			if j < len(want) || (q.word && ((i > 0 && wordRune(l[i-1])) || (end < len(l) && wordRune(l[end])))) {
				continue
			}
			out = append(out, pos{n, i})
			i = end - 1
		}
	}
	return out
}

// find selects the next (or previous) match, wrapping around.
func (b *buffer) find(q query, back bool) bool {
	all := b.matches(q)
	if len(all) == 0 {
		return false
	}
	from, to := b.selection()
	pick := all[0]
	if back {
		pick = all[len(all)-1]
		for _, m := range all {
			if m.before(from) {
				pick = m
			}
		}
	} else {
		for _, m := range all {
			if !m.before(to) {
				pick = m
				break
			}
		}
	}
	b.move(pick, false)
	b.move(pos{pick.line, pick.col + len([]rune(q.text))}, true)
	return true
}

// replaceAll returns how many matches it replaced.
func (b *buffer) replaceAll(q query, with string) int {
	all := b.matches(q)
	if len(all) == 0 {
		return 0
	}
	b.snapshot()
	n := len([]rune(q.text))
	for i := len(all) - 1; i >= 0; i-- {
		b.replace(all[i], pos{all[i].line, all[i].col + n}, with)
	}
	b.typing = false
	return len(all)
}
