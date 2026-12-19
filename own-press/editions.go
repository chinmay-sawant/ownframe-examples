package main

import (
	"strings"
	"sync"
)

// Stylesheets are written with tokens that expand per edition:
//
//	&   -> .ed-<ID>
//	@H  -> headline font stack
//	@B  -> body font stack
//	@M  -> caption / mono font stack
//
// Every selector therefore starts with the edition's own class.

const (
	stDM       = `"DM Serif",Georgia,serif`
	stPlayfair = `"Playfair",Georgia,serif`
	stPlayI    = `"Playfair Italic",Georgia,serif`
	stSourceS  = `"Source Serif",Georgia,serif`
	stBodoni   = `"Bodoni",Georgia,serif`
	stCormo    = `"Cormorant",Georgia,serif`
	stCormoI   = `"Cormorant Italic",Georgia,serif`
	stFraunces = `"Fraunces",Georgia,serif`
	stLora     = `"Lora",Georgia,serif`
	stLoraI    = `"Lora Italic",Georgia,serif`
	stGrotesk  = `"Space Grotesk","Liberation Sans",sans-serif`
	stManrope  = `"Manrope","Liberation Sans",sans-serif`
	stPlexMono = `"Plex Mono","Liberation Mono",monospace`
	stPlexSerf = `"Plex Serif",Georgia,serif`
	stElite    = `"Special Elite","Plex Mono",monospace`
	stAbril    = `"Abril",Georgia,serif`
	stAnton    = `"Anton","Oswald","Liberation Sans",sans-serif`
	stBebas    = `"Bebas","Oswald","Liberation Sans",sans-serif`
	stOswald   = `"Oswald","Liberation Sans",sans-serif`
	stZenMin   = `"Zen Old Mincho","Zen Kaku",serif`
	stZenKaku  = `"Zen Kaku","Zen Old Mincho",sans-serif`
	stAmiri    = `"Amiri","Naskh",serif`
	stNaskh    = `"Naskh","Heebo","Amiri",serif`
)

type baseOpts struct {
	Body, Head, Mono string
	Cols             int
	Gap              string
	Rule             string
	Align            string
	Indent           string // default --indent value (em)
	PGap             string // margin between paragraphs
	Wide             bool   // .fig.wide spans all columns
	Drop             string // initial-letter value; "" = no drop cap
	LH               string
}

func baseCSS(o baseOpts) string {
	b := `&{font-family:var(--body-font,@B);font-size:var(--fs,17px);line-height:var(--lh,LH);letter-spacing:var(--track,0);color:var(--ink)}
& .sheet{padding:var(--pad,28px 32px 20px);box-sizing:border-box}
& .masthead{margin:0 0 22px}
& .kicker,& .byline{margin:0}
& .headline{margin:.15em 0 .2em;font-weight:400;font-family:var(--head-font,@H);line-height:1.08}
& .deck{margin:.3em 0 .5em}
& .flow{column-count:var(--cols,COLS);column-gap:var(--gap,GAP);column-rule:RULE;text-align:ALIGN;hyphens:auto;orphans:2;widows:2}
& .flow p{margin:0;orphans:2;widows:2}
& .flow p+p{margin-top:PGAP;text-indent:calc(var(--indent,INDENT)*1em)}
& .flow h2{font-family:var(--head-font,@H);font-weight:400;font-size:1.5em;line-height:1.15;margin:1em 0 .45em;text-indent:0;break-after:avoid;break-inside:avoid}
& .flow figure{margin:.4em 0 1em;padding:0;break-inside:avoid}
& .fig .art{min-height:110px}
& figcaption{font-size:.8em;line-height:1.35;color:var(--muted);margin-top:.4em;text-indent:0}
& .fig.round{float:left;width:112px;margin:4px 14px 6px 0;shape-outside:ellipse(64px 80px at 56px 68px);shape-margin:10px}
& .fig.round .art{width:112px;height:112px;min-height:0;border-radius:50%;overflow:hidden}
& .fig.round figcaption{width:112px;text-align:center;font-size:.7em;line-height:1.25}
& blockquote.pull{margin:.9em 0;padding:0;text-indent:0;break-inside:avoid}
& ul{margin:.6em 0 .8em;padding-left:1.3em}
& li{margin:.25em 0}
& ol.counted{list-style:none;margin:.8em 0;padding:0;counter-reset:n}
& ol.counted li{counter-increment:n;position:relative;padding-left:2.6em;margin:.5em 0;break-inside:avoid}
& ol.counted li::before{content:counter(n,decimal-leading-zero);position:absolute;left:0;top:0;font-family:var(--head-font,@H);color:var(--accent);font-variant-numeric:tabular-nums}
& table.data{width:100%;border-collapse:collapse;margin:.8em 0 1em;font-size:.85em;font-variant-numeric:tabular-nums;break-inside:avoid}
& table.data th,& table.data td{padding:.35em .5em;text-align:left;border-bottom:1px solid var(--rule)}
& .folio{display:flex;justify-content:space-between;margin-top:18px;padding-top:8px;border-top:1px solid var(--rule);font-size:.72em;color:var(--muted);letter-spacing:.12em;text-transform:uppercase}
`
	if o.Wide {
		b += "& .fig.wide{column-span:all}\n& .fig.wide .art{min-height:180px}\n"
	}
	if o.Drop != "" {
		b += "& .flow .dc{float:left;font-size:" + dropSize(o.Drop) + "em;line-height:.8;padding:.05em .08em 0 0;font-family:var(--head-font,@H);color:var(--accent)}\n"
	}
	return strings.NewReplacer(
		"COLS", itoa(o.Cols), "GAP", o.Gap, "RULE", o.Rule, "ALIGN", o.Align,
		"INDENT", o.Indent, "PGAP", o.PGap, "LH", o.LH,
	).Replace(b)
}

func itoa(n int) string { return string(rune('0' + n)) }

func buildCSS(id string, o baseOpts, extra string) string {
	css := baseCSS(o) + extra
	return strings.NewReplacer("&", ".ed-"+id, "@H", o.Head, "@B", o.Body, "@M", o.Mono).Replace(css)
}

var (
	editionsOnce  sync.Once
	editionsCache []Edition
)

// editions builds the nine publication styles once; the CSS strings are
// large, and every redraw asks for them.
func editions() []Edition {
	editionsOnce.Do(func() { editionsCache = buildEditions() })
	return editionsCache
}

func buildEditions() []Edition {
	return []Edition{
		{
			ID: "newspaper", Name: "The Daily Ledger", Tagline: "Dense justified columns, hard rules, a proper masthead.",
			Article: "coast", Cols: 3, BodyFont: "Source Serif", Vertical: false,
			Fonts:  []string{"Source Serif", "DM Serif", "Playfair Italic", "Oswald"},
			Swatch: [3]string{"#16181d", "#f4efe4", "#b3261e"},
			CSS:    buildCSS("newspaper", baseOpts{Body: stSourceS, Head: stDM, Mono: stOswald, Cols: 3, Gap: "28px", Rule: "1px solid var(--rule)", Align: "justify", Indent: "1", PGap: "0", Wide: true, Drop: "3", LH: "1.45"}, newspaperCSS),
		},
		{
			ID: "fashion", Name: "Maison Vogue", Tagline: "Hairlines, air, and a very large headline.",
			Article: "coast", Cols: 2, BodyFont: "Cormorant", Vertical: false,
			Fonts:  []string{"Cormorant", "Cormorant Italic", "Bodoni"},
			Swatch: [3]string{"#111111", "#efe9e1", "#a8323e"},
			CSS:    buildCSS("fashion", baseOpts{Body: stCormo, Head: stBodoni, Mono: stCormoI, Cols: 2, Gap: "64px", Rule: "1px solid var(--rule)", Align: "left", Indent: "0", PGap: ".9em", Wide: true, Drop: "4", LH: "1.75"}, fashionCSS),
		},
		{
			ID: "travel", Name: "Wanderlog", Tagline: "Warm serifs, polaroid frames, postcards from the road.",
			Article: "coast", Cols: 2, BodyFont: "Lora", Vertical: false,
			Fonts:  []string{"Lora", "Lora Italic", "Fraunces"},
			Swatch: [3]string{"#0e7c86", "#e8743b", "#fbf3e4"},
			CSS:    buildCSS("travel", baseOpts{Body: stLora, Head: stFraunces, Mono: stLoraI, Cols: 2, Gap: "36px", Rule: "2px dotted var(--rule)", Align: "left", Indent: "0", PGap: ".7em", Wide: true, Drop: "3", LH: "1.65"}, travelCSS),
		},
		{
			ID: "science", Name: "Annals of Observation", Tagline: "Numbered figures, hairline grids, monospaced captions.",
			Article: "coast", Cols: 2, BodyFont: "Source Serif", Vertical: false,
			Fonts:  []string{"Source Serif", "Space Grotesk", "Plex Mono"},
			Swatch: [3]string{"#12304f", "#2f6db5", "#e9f0f8"},
			CSS:    buildCSS("science", baseOpts{Body: stSourceS, Head: stGrotesk, Mono: stPlexMono, Cols: 2, Gap: "40px", Rule: "1px solid var(--rule)", Align: "left", Indent: "0", PGap: ".6em", Wide: true, Drop: "2", LH: "1.55"}, scienceCSS),
		},
		{
			ID: "sports", Name: "Full Time", Tagline: "Condensed capitals, colour blocks, skewed energy.",
			Article: "coast", Cols: 3, BodyFont: "Manrope", Vertical: false,
			Fonts:  []string{"Manrope", "Anton", "Bebas"},
			Swatch: [3]string{"#e11d2e", "#ffd400", "#111111"},
			CSS:    buildCSS("sports", baseOpts{Body: stManrope, Head: stAnton, Mono: stBebas, Cols: 3, Gap: "24px", Rule: "3px solid var(--ink)", Align: "left", Indent: "0", PGap: ".6em", Wide: true, Drop: "3", LH: "1.5"}, sportsCSS),
		},
		{
			ID: "architecture", Name: "Plan & Section", Tagline: "One wide column on a visible twelve-column grid.",
			Article: "coast", Cols: 1, BodyFont: "Manrope", Vertical: false,
			Fonts:  []string{"Manrope", "Space Grotesk"},
			Swatch: [3]string{"#2b2d2f", "#b9bbb6", "#e8e6e1"},
			CSS:    buildCSS("architecture", baseOpts{Body: stManrope, Head: stGrotesk, Mono: stGrotesk, Cols: 1, Gap: "0px", Rule: "none", Align: "left", Indent: "0", PGap: ".9em", Wide: false, Drop: "2", LH: "1.7"}, architectureCSS),
		},
		{
			ID: "retro", Name: "The Typewriter Times", Tagline: "Typewriter body, fat-face heads, halftone dots, duotone.",
			Article: "coast", Cols: 3, BodyFont: "Special Elite", Vertical: false,
			Fonts:  []string{"Special Elite", "Abril", "Plex Mono"},
			Swatch: [3]string{"#2a2118", "#e8a33d", "#c2410c"},
			CSS:    buildCSS("retro", baseOpts{Body: stElite, Head: stAbril, Mono: stPlexMono, Cols: 3, Gap: "26px", Rule: "3px double var(--ink)", Align: "left", Indent: "0", PGap: ".7em", Wide: true, Drop: "3", LH: "1.5"}, retroCSS),
		},
		{
			ID: "tokyo", Name: "東京文藝", Tagline: "Vertical Japanese typesetting, right to left.",
			Article: "kyoto", Cols: 1, BodyFont: "Zen Old Mincho", Vertical: true,
			Fonts:  []string{"Zen Old Mincho", "Zen Kaku"},
			Swatch: [3]string{"#1c1a17", "#c8321e", "#efe7d6"},
			CSS:    buildCSS("tokyo", baseOpts{Body: stZenMin, Head: stZenKaku, Mono: stZenKaku, Cols: 1, Gap: "0px", Rule: "none", Align: "justify", Indent: "1", PGap: "0", Wide: false, Drop: "", LH: "1.9"}, tokyoCSS),
		},
		{
			ID: "bidi", Name: "المجلة", Tagline: "Right-to-left Naskh columns with mirrored floats.",
			Article: "bidi", Cols: 2, BodyFont: "Naskh", Vertical: false,
			Fonts:  []string{"Naskh", "Amiri", "Heebo"},
			Swatch: [3]string{"#14352f", "#b8862d", "#f3ecdc"},
			CSS:    buildCSS("bidi", baseOpts{Body: stNaskh, Head: stAmiri, Mono: stNaskh, Cols: 2, Gap: "36px", Rule: "1px solid var(--rule)", Align: "justify", Indent: "0", PGap: ".7em", Wide: true, Drop: "", LH: "2"}, bidiCSS),
		},
	}
}

const newspaperCSS = `& .masthead{text-align:center;border-top:4px double var(--ink);border-bottom:1px solid var(--ink);padding:14px 0 12px}
& .kicker{font-family:@M;text-transform:uppercase;letter-spacing:.3em;font-size:.7em;color:var(--accent);padding-bottom:6px;border-bottom:1px solid var(--rule)}
& .headline{font-size:3.1em;letter-spacing:-.01em;margin-top:.25em}
& .deck{font-family:"Playfair Italic",Georgia,serif;font-size:1.2em;line-height:1.3;color:var(--muted);margin:.3em auto 0;max-width:36em}
& .byline{font-family:@M;text-transform:uppercase;letter-spacing:.2em;font-size:.68em;color:var(--muted);margin-top:.9em;padding-top:.6em;border-top:1px solid var(--rule)}
& .flow>p:first-of-type::first-line{font-variant-caps:small-caps;letter-spacing:.04em}
& .flow h2{column-span:all;font-size:1.7em;text-align:center;border-top:1px solid var(--ink);border-bottom:3px double var(--ink);padding:.25em 0;margin:.8em 0 .6em}
& figcaption{font-family:"Playfair Italic",Georgia,serif;font-size:.82em;border-top:1px solid var(--rule);padding-top:.3em}
& .fig .art{border:1px solid var(--ink)}
& blockquote.pull{font-family:"Playfair Italic",Georgia,serif;font-size:1.35em;line-height:1.25;text-align:center;border-top:3px solid var(--ink);border-bottom:1px solid var(--ink);padding:.5em .2em .6em;margin:.8em 0}
& blockquote.pull::before{content:"\201C";display:block;font-family:@H;font-size:2.4em;line-height:.6;height:.5em;color:var(--accent)}
& ul{list-style:square}
& ol.counted li::before{font-size:1.15em}
& table.data th{font-family:@M;text-transform:uppercase;letter-spacing:.12em;font-size:.82em;border-top:2px solid var(--ink);border-bottom:2px solid var(--ink)}
& .folio{font-family:@M;border-top:4px double var(--ink)}
`

const fashionCSS = `& .sheet{padding:var(--pad,44px 48px 28px)}
& .masthead{padding-left:16%;margin-bottom:44px}
& .kicker{text-transform:uppercase;letter-spacing:.42em;font-size:.68em;color:var(--accent);padding-bottom:1.2em}
& .headline{font-size:4.6em;line-height:.92;letter-spacing:-.02em;margin:.05em 0 .25em -.04em}
& .deck{font-family:"Cormorant Italic",Georgia,serif;font-size:1.45em;line-height:1.3;max-width:24em;color:var(--muted);padding-top:.8em;border-top:1px solid var(--ink);width:6em}
& .byline{text-transform:uppercase;letter-spacing:.3em;font-size:.62em;color:var(--muted);margin-top:1.6em}
& .flow{font-size:1.14em}
& .flow>p:first-of-type::first-line{text-transform:uppercase;letter-spacing:.12em;font-size:.88em}
& .flow h2{font-size:1.9em;font-style:normal;letter-spacing:.01em;margin:1.4em 0 .6em;padding-bottom:.4em;border-bottom:1px solid var(--rule)}
& .fig .art{filter:grayscale(1) contrast(1.06)}
& .fig.round .art{box-shadow:0 0 0 6px var(--paper),0 0 0 7px var(--ink)}
& figcaption{font-family:"Cormorant Italic",Georgia,serif;font-size:.92em;letter-spacing:.02em}
& .fig.wide{margin-left:-6%;margin-right:-6%}
& blockquote.pull{font-family:@H;font-size:1.7em;line-height:1.2;letter-spacing:-.01em;margin:1.2em 0 1.2em 0;padding-top:1em;position:relative}
& blockquote.pull::before{content:"";display:block;width:44px;height:1px;background:var(--accent);margin-bottom:.9em}
& ul{list-style:none;padding-left:0}
& ul li{padding-left:1.4em;position:relative}
& ul li::before{content:"\2014";position:absolute;left:0;color:var(--accent)}
& ol.counted li{padding-left:3.4em}
& ol.counted li::before{font-size:1.5em;line-height:1;top:-.05em;font-style:normal}
& table.data{font-size:.82em}
& table.data th{text-transform:uppercase;letter-spacing:.2em;font-size:.78em;border-bottom:1px solid var(--ink)}
& table.data td{border-bottom:1px solid var(--rule)}
& .folio{border-top:0;letter-spacing:.34em;font-size:.6em}
`

const travelCSS = `& {--tr-teal:#0e7c86;--tr-orange:#e8743b}
& .masthead{margin-bottom:26px}
& .kicker{display:inline-block;background:var(--tr-orange);color:#fff;padding:.25em .9em;border-radius:99px;font-size:.7em;letter-spacing:.18em;text-transform:uppercase}
& .headline{font-size:3.2em;color:var(--tr-teal);letter-spacing:-.015em;margin-top:.3em}
& .deck{font-family:"Lora Italic",Georgia,serif;font-size:1.2em;line-height:1.4;color:var(--muted)}
& .byline{font-size:.75em;letter-spacing:.14em;text-transform:uppercase;color:var(--tr-orange)}
& .flow .dc{color:var(--tr-orange)}
& .flow h2{color:var(--tr-teal);font-size:1.7em;margin-top:1.1em}
& .flow h2::after{content:"";display:block;width:56px;height:4px;border-radius:2px;background:var(--tr-orange);margin-top:.3em}
& figure.fig{background:#ffffff;padding:8px 8px 6px;border-radius:4px;box-shadow:0 3px 10px rgba(0,0,0,.22);transform:rotate(-1.5deg)}
& figure.fig+figure.fig{transform:rotate(1.2deg)}
& figure.fig.round{padding:0;background:transparent;box-shadow:none;transform:none}
& .fig.round .art{border:5px solid #fff;box-shadow:0 3px 10px rgba(0,0,0,.28)}
& .fig.round figcaption{font-family:"Lora Italic",Georgia,serif;color:var(--muted)}
& figcaption{font-family:"Lora Italic",Georgia,serif;font-size:.88em;color:#4a4a4a;text-align:center}
& .fig.round figcaption{color:var(--muted)}
& blockquote.pull{font-family:@H;font-size:1.3em;line-height:1.3;color:var(--tr-teal);background:var(--card);border-left:5px solid var(--tr-orange);border-radius:0 14px 14px 0;padding:.8em 1em}
& ul{list-style:disc}
& ul li::marker{color:var(--tr-orange)}
& ol.counted li::before{color:var(--tr-orange);font-size:1.2em}
& table.data{border-radius:10px;border:2px solid var(--tr-teal)}
& table.data th{background:var(--tr-teal);color:#fff;font-family:@H;letter-spacing:.04em}
& .folio{color:var(--tr-teal);border-top:2px dotted var(--tr-orange)}
`

const scienceCSS = `& .flow{counter-reset:fig sec}
& .masthead{padding:18px 18px 14px;border:1px solid var(--rule);border-top:3px solid var(--accent);background-image:linear-gradient(90deg,rgba(47,109,181,.10) 1px,transparent 1px),linear-gradient(rgba(47,109,181,.10) 1px,transparent 1px);background-size:24px 24px}
& .kicker{font-family:@M;text-transform:uppercase;letter-spacing:.2em;font-size:.7em;color:var(--accent)}
& .headline{font-size:2.5em;letter-spacing:-.02em;line-height:1.08}
& .deck{font-family:"Plex Serif",Georgia,serif;font-size:1.05em;line-height:1.45;color:var(--muted)}
& .byline{font-family:@M;font-size:.7em;letter-spacing:.06em;color:var(--muted)}
& .flow h2{font-size:1.2em;letter-spacing:-.005em;border-bottom:1px solid var(--ink);padding-bottom:.2em}
& .flow h2::before{counter-increment:sec;content:counter(sec) ".  ";font-family:@M;color:var(--accent)}
& figure.fig{counter-increment:fig;border:1px solid var(--rule);padding:6px;background:var(--card)}
& .fig.round{border:0;padding:0;background:transparent}
& figcaption{font-family:@M;font-size:.72em;line-height:1.4}
& figcaption::before{content:"Fig. " counter(fig) " \2014  ";color:var(--accent)}
& .fig.round figcaption::before{content:"Fig. " counter(fig) " "}
& blockquote.pull{font-family:@H;font-size:1.1em;line-height:1.35;border:1px solid var(--accent);padding:.7em .9em;background:var(--card)}
& blockquote.pull::before{content:"KEY FINDING";display:block;font-family:@M;font-size:.6em;letter-spacing:.22em;color:var(--accent);margin-bottom:.5em}
& ul{list-style:none;padding-left:0}
& ul li{padding-left:1.3em;position:relative}
& ul li::before{content:"\25AA";position:absolute;left:.1em;color:var(--accent)}
& ol.counted li::before{font-family:@M;font-size:.85em;top:.15em}
& table.data{font-family:@M;font-size:.76em;border:1px solid var(--ink)}
& table.data th{background:var(--card);border-bottom:2px solid var(--ink);text-transform:uppercase;letter-spacing:.06em}
& table.data th,& table.data td{border:1px solid var(--rule)}
& .folio{font-family:@M}
`

const sportsCSS = `& {--sp-red:#e11d2e;--sp-yellow:#ffd400}
& .masthead{position:relative;background:var(--sp-red);color:#fff;padding:20px 26px 18px;margin-bottom:22px;overflow:hidden}
& .masthead::after{content:"";position:absolute;right:-30px;top:0;bottom:0;width:120px;background:var(--sp-yellow);transform:skewX(-18deg)}
& .kicker{display:inline-block;font-family:@M;background:var(--sp-yellow);color:#111;padding:.1em .7em;font-size:1em;letter-spacing:.12em;text-transform:uppercase;transform:skewX(-10deg)}
& .headline{font-family:var(--head-font,@H);font-size:3.7em;line-height:.95;text-transform:uppercase;color:#fff;letter-spacing:.01em;margin-top:.15em}
& .deck{font-family:@M;font-size:1.35em;letter-spacing:.06em;text-transform:uppercase;color:#fff;margin:0}
& .byline{font-family:@M;letter-spacing:.2em;text-transform:uppercase;font-size:.95em;color:var(--sp-yellow)}
& .flow .dc{color:var(--sp-red)}
& .flow h2{column-span:all;font-size:2em;text-transform:uppercase;background:var(--ink);color:var(--paper);padding:.15em .5em;border-left:14px solid var(--sp-yellow);margin:.8em 0 .6em;transform:skewX(-4deg)}
& figure.fig{border:3px solid var(--ink);padding:0}
& .fig .art{border-bottom:6px solid var(--sp-red)}
& .fig.round{border:0}
& .fig.round .art{border:5px solid var(--sp-red)}
& figcaption{font-family:@M;font-size:.95em;letter-spacing:.08em;text-transform:uppercase;color:var(--ink);background:var(--sp-yellow);padding:.15em .6em;margin:0}
& .fig.round figcaption{font-size:.8em;padding:.1em .3em}
& blockquote.pull{font-family:@H;font-size:1.5em;line-height:1.12;text-transform:uppercase;color:var(--sp-red);border-left:8px solid var(--ink);padding-left:.6em}
& ul{list-style:none;padding-left:0}
& ul li{padding-left:1.2em;position:relative;font-weight:400}
& ul li::before{content:"";position:absolute;left:0;top:.5em;width:.55em;height:.55em;background:var(--sp-red);transform:skewX(-14deg)}
& ol.counted li{padding-left:2.8em;min-height:2em}
& ol.counted li::before{font-family:@H;font-size:2em;line-height:.9;color:var(--sp-red)}
& table.data{font-size:.9em}
& table.data th{background:var(--ink);color:var(--paper);font-family:@M;font-size:1.1em;letter-spacing:.1em;text-transform:uppercase}
& table.data td{border-bottom:2px solid var(--ink)}
& table.data td:first-child{font-family:@H;font-size:1.1em}
& .folio{font-family:@M;font-size:.9em;border-top:6px solid var(--sp-red)}
`

const architectureCSS = `& .sheet{padding:var(--pad,0 0 20px)}
& .masthead,& .flow{background-image:repeating-linear-gradient(90deg,var(--rule) 0,var(--rule) 1px,transparent 1px,transparent 8.3333%);border-right:1px solid var(--rule)}
& .masthead{border-top:10px solid var(--ink);padding:18px 0 28px 0;margin-bottom:0}
& .kicker{font-family:@H;text-transform:uppercase;letter-spacing:.24em;font-size:.7em;color:var(--accent);margin-left:8.3333%}
& .headline{font-size:4.2em;line-height:.98;letter-spacing:-.035em;margin:.2em 0 .25em 8.3333%;max-width:80%}
& .deck{font-family:@B;font-size:1.15em;line-height:1.5;color:var(--muted);margin-left:33.3333%;margin-right:8.3333%}
& .byline{font-family:@H;text-transform:uppercase;letter-spacing:.18em;font-size:.68em;margin:1.4em 0 0 33.3333%;color:var(--muted)}
& .flow{counter-reset:idx;padding-top:28px;padding-bottom:12px}
& .flow>p{margin-left:33.3333%;margin-right:8.3333%}
& .flow>p+p{margin-top:.9em}
& .flow .dc{margin-right:.1em}
& .flow h2{margin:1.6em 0 .5em 8.3333%;font-size:1.9em;letter-spacing:-.02em}
& .flow h2::before{counter-increment:idx;content:counter(idx,decimal-leading-zero);display:block;font-size:2.6em;line-height:1;letter-spacing:-.04em;color:var(--accent);margin-bottom:.1em}
& figure.fig{margin-left:8.3333%;margin-right:8.3333%}
& .fig .art{filter:grayscale(.85) contrast(1.1);min-height:200px}
& .fig.round{float:left;margin:4px 18px 8px 8.3333%}
& .fig.round .art{min-height:0;filter:grayscale(1) contrast(1.15)}
& figcaption{font-family:@H;text-transform:uppercase;letter-spacing:.12em;font-size:.68em;border-top:2px solid var(--ink);padding-top:.4em}
& blockquote.pull{margin:1.4em 8.3333% 1.4em 8.3333%;font-family:@H;font-size:2em;line-height:1.1;letter-spacing:-.025em;border-left:10px solid var(--ink);padding-left:.6em}
& ul,& ol.counted{margin-left:33.3333%;margin-right:8.3333%}
& ul{list-style:none;padding-left:0}
& ul li{border-top:1px solid var(--rule);padding:.35em 0 .35em 1.4em;margin:0;position:relative}
& ul li::before{content:"+";position:absolute;left:0;color:var(--accent);font-family:@H}
& ol.counted li{border-top:1px solid var(--ink);padding-left:3.4em;margin:0;padding-top:.5em;padding-bottom:.5em}
& ol.counted li::before{font-size:1.9em;line-height:1;top:.18em;letter-spacing:-.04em}
& table.data{width:auto;margin-left:33.3333%;margin-right:8.3333%}
& table.data th{font-family:@H;text-transform:uppercase;letter-spacing:.14em;font-size:.76em;border-bottom:2px solid var(--ink)}
& .folio{margin:18px 8.3333% 0;font-family:@H}
`

const retroCSS = `& {--rt-rust:#c2410c;--rt-gold:#e8a33d}
& .masthead{text-align:center;border-top:6px double var(--ink);border-bottom:6px double var(--ink);padding:16px 8px 14px;background-image:radial-gradient(circle,rgba(0,0,0,.16) 1.2px,transparent 1.7px);background-size:7px 7px;margin-bottom:22px}
& .kicker{display:inline-block;font-family:@M;background:var(--ink);color:var(--paper);padding:.15em .9em;font-size:.72em;letter-spacing:.3em;text-transform:uppercase}
& .headline{font-size:3.5em;line-height:1;letter-spacing:.01em;text-shadow:3px 3px 0 var(--rt-gold);margin-top:.2em}
& .deck{font-size:1.05em;line-height:1.35;margin:.2em auto;max-width:34em;background:var(--paper);display:inline-block;padding:0 .6em}
& .byline{font-family:@M;font-size:.72em;letter-spacing:.18em;text-transform:uppercase;background:var(--paper);display:inline-block;padding:0 .6em}
& .flow .dc{color:var(--rt-rust)}
& .flow>p:first-of-type::first-line{text-transform:uppercase;letter-spacing:.06em}
& .flow h2{font-size:1.6em;text-align:center;border-top:3px double var(--ink);border-bottom:3px double var(--ink);padding:.2em 0;margin:.9em 0 .6em;column-span:all}
& figure.fig{background:var(--rt-gold);padding:6px;border:3px solid var(--ink);position:relative}
& .fig .art{filter:grayscale(1) contrast(1.35);mix-blend-mode:multiply}
& .fig.round{background:transparent;border:0;padding:0}
& .fig.round .art{border:3px solid var(--ink);background-color:var(--rt-gold)}
& figcaption{font-family:@M;font-size:.74em;color:var(--ink);text-transform:uppercase;letter-spacing:.05em;margin-top:.5em}
& blockquote.pull{font-family:@H;font-size:1.45em;line-height:1.18;text-align:center;border-top:4px double var(--ink);border-bottom:4px double var(--ink);padding:.5em .3em;background-image:radial-gradient(circle,rgba(194,65,12,.28) 1.1px,transparent 1.6px);background-size:6px 6px}
& ul{list-style:none;padding-left:0}
& ul li{padding-left:1.4em;position:relative}
& ul li::before{content:"\2605";position:absolute;left:0;color:var(--rt-rust)}
& ol.counted li{padding-left:2.8em}
& ol.counted li::before{width:1.9em;height:1.9em;line-height:1.9em;text-align:center;border-radius:50%;background:var(--rt-rust);color:#fff;font-size:.85em;top:-.1em}
& table.data{font-family:@M;border:3px double var(--ink);font-size:.8em}
& table.data th{background:var(--ink);color:var(--paper);text-transform:uppercase;letter-spacing:.1em}
& table.data td{border-bottom:1px dashed var(--ink)}
& .folio{font-family:@M;border-top:6px double var(--ink)}
`

const tokyoCSS = `& {--tk-red:#c8321e}
& .sheet{padding:var(--pad,32px 36px 22px)}
& .masthead{border-bottom:1px solid var(--rule);padding-bottom:14px;margin-bottom:18px}
& .kicker{font-family:@M;color:var(--tk-red);letter-spacing:.3em;font-size:.78em}
& .headline{font-size:2.5em;letter-spacing:.1em;line-height:1.25}
& .deck{font-size:1.05em;line-height:1.7;color:var(--muted);letter-spacing:.04em}
& .byline{font-family:@M;font-size:.8em;letter-spacing:.2em;color:var(--muted)}
& .byline::before{content:"\5370";display:inline-block;background:var(--tk-red);color:#fff;font-size:.8em;padding:.1em .3em;margin-right:.8em;letter-spacing:0}
& .flow{writing-mode:vertical-rl;text-orientation:mixed;column-count:1;column-gap:0;column-rule:none;height:var(--vh,420px);line-break:strict;font-variant-east-asian:proportional-width;text-autospace:normal;hyphens:manual;text-align:justify;letter-spacing:.04em}
& .flow p{margin:0;text-indent:calc(var(--indent,1)*1em)}
& .flow p+p{margin:0;text-indent:calc(var(--indent,1)*1em)}
& .flow h2{font-family:@H;font-size:1.25em;letter-spacing:.2em;margin:0 1.6em 0 .6em;padding:0;color:var(--tk-red);border:0;text-indent:0}
& .flow h2::before{content:"\25A0";font-size:.6em;margin-bottom:.6em;display:block}
& figure.fig{margin:0 1.4em;padding:0}
& .fig.round{float:none;width:auto;shape-outside:none;margin:0 1.4em}
& .fig .art{width:160px;height:160px;min-height:0}
& .fig.round .art{width:112px;height:112px}
& figcaption{font-family:@M;font-size:.78em;letter-spacing:.1em;color:var(--muted)}
& .fig.round figcaption{width:auto;text-align:left;font-size:.78em}
& blockquote.pull{margin:0 1.6em;padding:0 .8em 0 0;border-right:3px solid var(--tk-red);font-family:@H;font-size:1.15em;line-height:1.7;letter-spacing:.1em}
& ul,& ol.counted{margin:0 1.4em;padding:0}
& ul{list-style:none}
& ul li::before{content:"\30FB";color:var(--tk-red)}
& ol.counted li{padding-left:0;padding-top:2.4em;margin:0 .4em;break-inside:avoid}
& ol.counted li::before{left:0;top:0;font-size:.9em}
& table.data{width:auto;margin:0 1.4em;font-size:.82em}
& .folio{font-family:@M;letter-spacing:.2em}
`

const bidiCSS = `& {--bd-gold:#b8862d}
& .sheet{direction:rtl}
& .masthead{direction:rtl;text-align:right;border-top:5px solid var(--ink);border-bottom:1px solid var(--rule);padding:14px 0 12px;margin-bottom:20px;letter-spacing:0}
& .kicker{font-family:@H;font-size:1.05em;color:var(--bd-gold);letter-spacing:0;unicode-bidi:plaintext}
& .headline{font-size:3em;line-height:1.35;letter-spacing:0;unicode-bidi:plaintext}
& .deck{font-size:1.2em;line-height:1.7;color:var(--muted);unicode-bidi:plaintext}
& .byline{font-size:.9em;letter-spacing:0;color:var(--muted);unicode-bidi:plaintext}
& .flow{direction:rtl;font-size:1.12em;letter-spacing:0;column-fill:balance}
& .flow p{unicode-bidi:plaintext;text-indent:0}
& .flow p+p{text-indent:calc(var(--indent,0)*1em)}
& .flow h2{font-size:1.7em;line-height:1.4;color:var(--bd-gold);unicode-bidi:plaintext;border-right:5px solid var(--bd-gold);padding-right:.5em}
& .fig.round{float:right;margin:4px 0 6px 14px}
& .fig.round figcaption{font-size:.78em}
& .fig .art{border:1px solid var(--rule)}
& figcaption{letter-spacing:0;text-align:right;unicode-bidi:plaintext}
& blockquote.pull{font-family:@H;font-size:1.5em;line-height:1.6;border-right:4px solid var(--bd-gold);border-left:0;padding-right:.8em;color:var(--ink);unicode-bidi:plaintext}
& blockquote.pull::before{content:"\201D";font-size:2em;line-height:.5;color:var(--bd-gold);display:block}
& ul{padding-left:0;padding-right:1.3em}
& ol.counted li{padding-left:0;padding-right:2.6em}
& ol.counted li::before{left:auto;right:0;color:var(--bd-gold)}
& table.data{direction:rtl}
& table.data th,& table.data td{text-align:right;letter-spacing:0}
& table.data th{border-bottom:2px solid var(--bd-gold)}
& .folio{direction:rtl;letter-spacing:0}
`

// dropSize maps a drop-cap line count to a font size in em.
func dropSize(lines string) string {
	switch lines {
	case "2":
		return "2.3"
	case "4":
		return "4.4"
	}
	return "3.3"
}
