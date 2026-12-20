package main

import (
	"fmt"
	"strings"
)

// FontFamily is one entry the app's font picker offers.
type FontFamily struct {
	Name  string // display name
	Stack string // full CSS font-family value, ending in a Liberation-backed generic
	Kind  string // "serif", "sans", "display", "mono", "jp", "arabic"
}

// fontFile is one registered @font-face. The engine ignores font-weight and
// font-style inside @font-face, so each face is its own family alias.
// Only TrueType-outline .ttf files are used (no CFF, woff2 or data: URLs).
type fontFile struct {
	Alias string
	Path  string // under the google/fonts repo, already URL-escaped
}

const fontBase = "https://raw.githubusercontent.com/google/fonts/main/"

// All SIL OFL except Special Elite (Apache 2.0). Verified HTTP 200 and
// TrueType outlines with `file`.
var fontFiles = []fontFile{
	{"Playfair", "ofl/playfairdisplay/PlayfairDisplay%5Bwght%5D.ttf"},
	{"Playfair Italic", "ofl/playfairdisplay/PlayfairDisplay-Italic%5Bwght%5D.ttf"},
	{"DM Serif", "ofl/dmserifdisplay/DMSerifDisplay-Regular.ttf"},
	{"Baskerville", "ofl/librebaskerville/LibreBaskerville%5Bwght%5D.ttf"},
	{"Cormorant", "ofl/cormorantgaramond/CormorantGaramond%5Bwght%5D.ttf"},
	{"Cormorant Italic", "ofl/cormorantgaramond/CormorantGaramond-Italic%5Bwght%5D.ttf"},
	{"Bodoni", "ofl/bodonimoda/BodoniModa%5Bopsz,wght%5D.ttf"},
	{"Fraunces", "ofl/fraunces/Fraunces%5BSOFT,WONK,opsz,wght%5D.ttf"},
	{"Source Serif", "ofl/sourceserif4/SourceSerif4%5Bopsz,wght%5D.ttf"},
	{"Lora", "ofl/lora/Lora%5Bwght%5D.ttf"},
	{"Lora Italic", "ofl/lora/Lora-Italic%5Bwght%5D.ttf"},
	{"Manrope", "ofl/manrope/Manrope%5Bwght%5D.ttf"},
	{"Space Grotesk", "ofl/spacegrotesk/SpaceGrotesk%5Bwght%5D.ttf"},
	{"Plex Mono", "ofl/ibmplexmono/IBMPlexMono-Regular.ttf"},
	{"Plex Serif", "ofl/ibmplexserif/IBMPlexSerif-Regular.ttf"},
	{"Special Elite", "apache/specialelite/SpecialElite-Regular.ttf"},
	{"Abril", "ofl/abrilfatface/AbrilFatface-Regular.ttf"},
	{"Bebas", "ofl/bebasneue/BebasNeue-Regular.ttf"},
	{"Oswald", "ofl/oswald/Oswald%5Bwght%5D.ttf"},
	{"Anton", "ofl/anton/Anton-Regular.ttf"},
	{"Zen Old Mincho", "ofl/zenoldmincho/ZenOldMincho-Regular.ttf"},
	{"Zen Kaku", "ofl/zenkakugothicnew/ZenKakuGothicNew-Regular.ttf"},
	{"Amiri", "ofl/amiri/Amiri-Regular.ttf"},
	{"Naskh", "ofl/notonaskharabic/NotoNaskhArabic%5Bwght%5D.ttf"},
	{"Heebo", "ofl/heebo/Heebo%5Bwght%5D.ttf"},
}

// fontFaceFor returns @font-face rules only for the families the given CSS
// names. Sending all 25 on every redraw made each switch re-read a 5 MB
// Japanese face the page never used.
func (p *press) fontFaceFor(css string) string {
	var b strings.Builder
	for _, f := range fontFiles {
		if strings.Contains(css, `"`+f.Alias+`"`) {
			url := p.localFonts[f.Alias]
			if url == "" {
				continue
			}
			fmt.Fprintf(&b, "@font-face{font-family:\"%s\";src:url(\"%s\")}\n", f.Alias, url)
		}
	}
	return b.String()
}

// fontFaceCSS returns @font-face rules for every registered family.
func fontFaceCSS() string {
	var b strings.Builder
	for _, f := range fontFiles {
		fmt.Fprintf(&b, "@font-face{font-family:\"%s\";src:url(\"%s%s\")}\n", f.Alias, fontBase, f.Path)
	}
	return b.String()
}

// fontFamilies lists the stacks offered by the font picker.
func fontFamilies() []FontFamily {
	return []FontFamily{
		{"Playfair Display", `"Playfair", Georgia, serif`, "serif"},
		{"Libre Baskerville", `"Baskerville", Georgia, serif`, "serif"},
		{"Cormorant Garamond", `"Cormorant", Georgia, serif`, "serif"},
		{"Bodoni Moda", `"Bodoni", Georgia, serif`, "serif"},
		{"Fraunces", `"Fraunces", Georgia, serif`, "serif"},
		{"Source Serif 4", `"Source Serif", Georgia, serif`, "serif"},
		{"Lora", `"Lora", Georgia, serif`, "serif"},
		{"IBM Plex Serif", `"Plex Serif", Georgia, serif`, "serif"},
		{"Manrope", `"Manrope", "Liberation Sans", sans-serif`, "sans"},
		{"Space Grotesk", `"Space Grotesk", "Liberation Sans", sans-serif`, "sans"},
		{"DM Serif Display", `"DM Serif", Georgia, serif`, "display"},
		{"Abril Fatface", `"Abril", Georgia, serif`, "display"},
		{"Bebas Neue", `"Bebas", "Oswald", sans-serif`, "display"},
		{"Anton", `"Anton", "Oswald", sans-serif`, "display"},
		{"Oswald", `"Oswald", "Liberation Sans", sans-serif`, "display"},
		{"IBM Plex Mono", `"Plex Mono", "Liberation Mono", monospace`, "mono"},
		{"Special Elite", `"Special Elite", "Plex Mono", monospace`, "mono"},
		{"Zen Old Mincho", `"Zen Old Mincho", "Zen Kaku", serif`, "jp"},
		{"Zen Kaku Gothic New", `"Zen Kaku", sans-serif`, "jp"},
		{"Amiri", `"Amiri", "Naskh", serif`, "arabic"},
		{"Noto Naskh Arabic", `"Naskh", "Amiri", serif`, "arabic"},
		{"Heebo", `"Heebo", "Liberation Sans", sans-serif`, "sans"},
	}
}
