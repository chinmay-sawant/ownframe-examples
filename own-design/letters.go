//go:build !js

package main

import (
	"fmt"
	"math"
	"strings"
	"unicode"
)

// Advance widths in 1/1000 em for Arial-metric sans (the engine's default
// sans-serif), used to lay each character out at the same place it had in the
// unsplit text.
const (
	boldWidths  = " 278!333\"474#556$556%889&722'238(333)333*389+584,278-333.278/278:333;333<584=584>584?611@975A722B722C722D722E667F611G778H722I278J556K722L611M833N722O778P667Q778R722S667T611U722V667W944X667Y667Z611[333]333_556a556b611c556d611e556f333g611h611i278j278k556l278m889n611o611p611q611r389s556t333u611v556w778x556y556z500"
	plainWidths = " 278!278\"355#556$556%889&667'191(333)333*389+584,278-333.278/278:278;278<584=584>584?556@1015A667B667C722D722E667F611G778H722I278J500K667L556M833N722O778P667Q778R722S667T611U722V667W944X667Y667Z611[278]278_556a556b556c500d556e556f278g556h556i222j222k500l222m833n556o556p556q556r333s500t278u556v500w722x500y500z500"
)

var glyphTables = map[bool]map[rune]float64{false: parseWidths(plainWidths), true: parseWidths(boldWidths)}

func parseWidths(s string) map[rune]float64 {
	out := map[rune]float64{}
	r := []rune(s)
	for i := 0; i < len(r); {
		ch := r[i]
		i++
		n := 0
		for i < len(r) && unicode.IsDigit(r[i]) {
			n = n*10 + int(r[i]-'0') //nolint:mnd // decimal radix.
			i++
		}
		out[ch] = float64(n)
	}
	for c := '0'; c <= '9'; c++ {
		out[c] = 556
	}
	return out
}

func (l layer) bold() bool {
	switch strings.ToLower(l.Weight) {
	case "bold", "bolder", "600", "700", "800", "900":
		return true
	}
	return false
}

// advance is the width one character takes at the layer's font size.
func (l layer) advance(r rune) float64 {
	w, ok := glyphTables[l.bold()][r]
	if !ok {
		w = 600
	}
	return w * float64(l.Size) / glyphUnitsPerEm
}

const (
	waveRise        = 120 // ms between neighbouring letters
	letterPadding   = 4
	glyphUnitsPerEm = 1000 // glyph widths are in thousandths of the font size
)

// canSplit reports whether a layer is plain text that can become letters.
func (l layer) canSplit() bool {
	return !l.Group && l.Image == "" && strings.TrimSpace(l.Text) != "" && !strings.ContainsRune(l.Text, '\n') && len([]rune(l.Text)) <= 40
}

// splitLetters turns one text layer into a group with a child layer per
// character, each carrying the wave effect with a staggered delay. The group
// keeps the original box, effects and style; the first returned layer is the
// group. startDelay pushes the whole wave later, so an entrance effect on the
// group can finish first.
func splitLetters(l layer, used map[string]bool, startDelay int) []layer {
	group := l
	group.Group = true
	group.Text = ""
	out := []layer{group}
	x := 0.0
	n := 0
	for _, r := range l.Text {
		adv := l.advance(r)
		if r != ' ' {
			c := shape("", int(math.Round(x)), 0, int(math.Ceil(adv))+letterPadding, l.H, "transparent")
			c.Depth = l.Depth + 1
			c.Text = string(r)
			c.Ink, c.Family, c.Weight, c.Size = l.Ink, l.Family, l.Weight, l.Size
			c.Extra = l.textOnlyExtra()
			c.Anim, c.Speed, c.Delay = "wave", 1600, startDelay+n*waveRise
			for i := 1; ; i++ {
				name := fmt.Sprintf("%s%d", l.Name, i)
				if !used[name] {
					c.Name, used[name] = name, true
					break
				}
			}
			out = append(out, c)
			n++
		}
		x += adv + float64(l.Spacing)
	}
	return out
}

// splitSelected replaces the selected text layer with its letters.
func (s *studio) splitSelected() bool {
	if len(s.Layers) == 0 || s.Active().Locked || s.blocked(s.Selected) || !s.Active().canSplit() {
		return false
	}
	used := map[string]bool{}
	for _, l := range s.Layers {
		used[l.Name] = true
	}
	s.record()
	i := s.Selected
	block := splitLetters(s.Layers[i], used, 0)
	s.Layers = append(s.Layers[:i], append(block, s.Layers[i+1:]...)...)
	s.selectLayer(i)
	if !s.Reduced {
		s.play()
	}
	s.Status = fmt.Sprintf("Split into %d letters with a wave effect", len(block)-1)
	return true
}

// textOnlyExtra keeps the text styling a letter needs and drops box styling
// such as borders and padding, which belong to the group.
func (l layer) textOnlyExtra() string {
	var out strings.Builder
	for _, d := range strings.Split(l.Extra, ";") {
		if name, _, _ := strings.Cut(d, ":"); strings.TrimSpace(strings.ToLower(name)) == "text-shadow" || strings.TrimSpace(strings.ToLower(name)) == "text-decoration" {
			out.WriteString(strings.TrimSpace(d) + ";")
		}
	}
	return out.String()
}
