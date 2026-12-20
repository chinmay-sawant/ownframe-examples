//go:build !js

package main

import (
	"fmt"
	"slices"
	"strings"
)

// Layers are in paint order. A subtree is one contiguous span, starting at
// its parent and ending before the next sibling or ancestor.
const maxDepth = 12

func (a sheet) endOf(i int) int {
	j := i + 1
	for j < len(a.Layers) && a.Layers[j].Depth > a.Layers[i].Depth {
		j++
	}
	return j
}
func (a sheet) parent(i int) int {
	for j := i - 1; j >= 0; j-- {
		if a.Layers[j].Depth < a.Layers[i].Depth {
			return j
		}
	}
	return -1
}
func (a sheet) ancestorOffset(i int) (int, int) {
	x, y := 0, 0
	for j := a.parent(i); j >= 0; j = a.parent(j) {
		x += a.Layers[j].X
		y += a.Layers[j].Y
	}
	return x, y
}
func (a sheet) blocked(i int) bool {
	for j := a.parent(i); j >= 0; j = a.parent(j) {
		if a.Layers[j].Hidden || a.Layers[j].Locked {
			return true
		}
	}
	return false
}
func (a sheet) previous(i int) int {
	for j := i - 1; j >= 0; j-- {
		if a.Layers[j].Depth < a.Layers[i].Depth {
			break
		}
		if a.Layers[j].Depth == a.Layers[i].Depth {
			return j
		}
	}
	return -1
}
func (s *studio) reorder(up bool) {
	i := s.Selected
	end := s.endOf(i)
	first, last := s.previous(i), end
	if up {
		if end >= len(s.Layers) || s.Layers[end].Depth != s.Active().Depth {
			return
		}
		first = i
		i = end
		last = s.endOf(end)
	}
	if first < 0 {
		return
	}
	s.record()
	left := slices.Clone(s.Layers[first:i])
	n := copy(s.Layers[first:], s.Layers[i:last])
	copy(s.Layers[first+n:], left)
	if up {
		s.selectLayer(first + n)
	} else {
		s.selectLayer(first)
	}
}
func (s *studio) nest(action string) {
	i := s.Selected
	end := s.endOf(i)
	l := s.Active()
	if action != "outdent" {
		for _, v := range s.Layers[i:end] {
			if v.Depth >= maxDepth {
				s.Status = "Maximum group depth reached"
				return
			}
		}
	}
	switch action {
	case "wrap":
		s.record()
		group := shape(s.nextName("Group"), l.X, l.Y, l.W, l.H, "transparent")
		group.Group = true
		group.Depth = l.Depth
		s.Layers[i].X = 0
		s.Layers[i].Y = 0
		for j := i; j < end; j++ {
			s.Layers[j].Depth++
		}
		s.Layers = slices.Insert(s.Layers, i, group)
	case "indent":
		p := s.previous(i)
		if p < 0 || s.Layers[p].Image != "" || s.Layers[p].Locked {
			s.Status = "Choose a layer below a container"
			return
		}
		s.record()
		s.Layers[p].Group = true
		s.Layers[i].X -= s.Layers[p].X
		s.Layers[i].Y -= s.Layers[p].Y
		for j := i; j < end; j++ {
			s.Layers[j].Depth++
		}
	case "outdent":
		p := s.parent(i)
		if p < 0 {
			s.Status = "Already at sheet level"
			return
		}
		s.record()
		dest := s.endOf(p)
		block := slices.Clone(s.Layers[i:end])
		block[0].X += s.Layers[p].X
		block[0].Y += s.Layers[p].Y
		for j := range block {
			block[j].Depth--
		}
		copy(s.Layers[i:], s.Layers[end:dest])
		copy(s.Layers[dest-len(block):], block)
		s.selectLayer(dest - len(block))
	}
}
func (s *studio) copyTree() {
	s.record()
	i := s.Selected
	end := s.endOf(i)
	block := slices.Clone(s.Layers[i:end])
	block[0].X += duplicateOffset
	block[0].Y += duplicateOffset
	used := map[string]bool{}
	for _, v := range s.Layers {
		used[v.Name] = true
	}
	id := len(s.Layers)
	for j := range block {
		for {
			id++
			name := fmt.Sprintf("Copy%d", id)
			if !used[name] {
				block[j].Name = name
				used[name] = true
				break
			}
		}
	}
	s.Layers = slices.Insert(s.Layers, end, block...)
	s.selectLayer(end)
}
func (s *studio) sheetList() []choice {
	rows := []choice{}
	children := make(map[int][]int)
	for i, sh := range s.Sheets {
		children[sh.Parent] = append(children[sh.Parent], i)
	}
	var visit func(int, int)
	visit = func(parent, depth int) {
		for _, i := range children[parent] {
			class := "pick"
			if i == s.Index {
				class += " on"
			}
			rows = append(rows, choice{fmt.Sprintf("sheetpick-%d", i), strings.Repeat("› ", depth) + s.Sheets[i].Title, class})
			visit(i+1, depth+1)
		}
	}
	visit(0, 0)
	start := min(s.SheetOffset, len(rows))
	return rows[start:min(len(rows), start+sheetRows)]
}

const sheetRows = 4

func (s *studio) ManySheets() bool { return len(s.Sheets) > sheetRows }
