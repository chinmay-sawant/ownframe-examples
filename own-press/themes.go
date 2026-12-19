package main

import "sync"

// themes returns the four colour themes. Each only sets custom properties and
// a few surface rules, so it works under any edition.
var (
	themesOnce  sync.Once
	themesCache []Theme
)

func themes() []Theme {
	themesOnce.Do(func() { themesCache = buildThemes() })
	return themesCache
}

func buildThemes() []Theme {
	return []Theme{
		{ID: "light", Name: "Light", CSS: `.th-light{--ink:#16181d;--paper:#ffffff;--accent:#b3261e;--muted:#5d6470;--rule:#c9ced6;--card:#f2f4f7;background:var(--paper);color:var(--ink)}
.th-light .sheet{background:var(--paper);color:var(--ink)}
.th-light figure,.th-light .fig{background:var(--card)}
.th-light table.data{background:var(--paper);color:var(--ink);border-color:var(--rule)}
.th-light table.data tr:nth-child(even) td{background:var(--card)}
`},
		{ID: "dark", Name: "Dark", CSS: `.th-dark{--ink:#eadfcf;--paper:#0f141d;--accent:#f0a35e;--muted:#93a0b5;--rule:#2b3647;--card:#182130;background:var(--paper);color:var(--ink)}
.th-dark .sheet{background:var(--paper);color:var(--ink)}
.th-dark figure,.th-dark .fig{background:var(--card)}
.th-dark table.data{background:var(--paper);color:var(--ink);border-color:var(--rule)}
.th-dark table.data tr:nth-child(even) td{background:var(--card)}
`},
		{ID: "sepia", Name: "Sepia", CSS: `.th-sepia{--ink:#3b2a1a;--paper:#f1e4c8;--accent:#9a4a1c;--muted:#7a6347;--rule:#cdb68c;--card:#e6d4af;background:var(--paper);color:var(--ink)}
.th-sepia .sheet{background:var(--paper);color:var(--ink)}
.th-sepia figure,.th-sepia .fig{background:var(--card)}
.th-sepia table.data{background:var(--paper);color:var(--ink);border-color:var(--rule)}
.th-sepia table.data tr:nth-child(even) td{background:var(--card)}
`},
		{ID: "paper", Name: "Paper", CSS: `.th-paper{--ink:#26231f;--paper:#f7f4ec;--accent:#2f5d8a;--muted:#6b665c;--rule:#d6d0c2;--card:#efeadd;background-color:var(--paper);background-image:radial-gradient(rgba(120,100,60,.07) 1px,transparent 1.5px),linear-gradient(180deg,rgba(255,255,255,.55),rgba(0,0,0,.03));background-size:5px 5px,100% 100%;color:var(--ink)}
.th-paper .sheet{background-color:var(--paper);background-image:radial-gradient(rgba(120,100,60,.07) 1px,transparent 1.5px),linear-gradient(180deg,rgba(255,255,255,.55),rgba(0,0,0,.03));background-size:5px 5px,100% 100%;color:var(--ink)}
.th-paper figure,.th-paper .fig{background:var(--card)}
.th-paper table.data{color:var(--ink);border-color:var(--rule)}
.th-paper table.data tr:nth-child(even) td{background:var(--card)}
`},
	}
}

// themeByID returns the theme with the given id, or the light theme.
func themeByID(id string) Theme {
	all := themes()
	for _, t := range all {
		if t.ID == id {
			return t
		}
	}
	return all[0]
}
