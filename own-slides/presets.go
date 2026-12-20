//go:build !js

package main

import (
	"fmt"
)

// ThemePreset defines a selectable deck visual style (professional or casual).
type ThemePreset struct {
	ID         string
	Name       string
	Tag        string // Professional / Casual
	Background string
	Accent     string
	Accent2    string
	Ink        string
	Muted      string
	CardBg     string
	CardBorder string
	HeroC1     string
	HeroC2     string
	HeroC3     string
	FontFamily string
}

var themePresets = []ThemePreset{
	{
		ID:         "pro-dark",
		Name:       "Executive Obsidian",
		Tag:        "Professional",
		Background: "radial-gradient(circle at 82% 20%, rgba(45,140,235,0.14), transparent 48%), linear-gradient(145deg, #0b0f17 0%, #121826 55%, #182032 100%)",
		Accent:     "#6366f1",
		Accent2:    "#38bdf8",
		Ink:        "#f8fafc",
		Muted:      "#94a3b8",
		CardBg:     "rgba(30,41,59,0.68)",
		CardBorder: "rgba(148,163,184,0.22)",
		HeroC1:     "#0f172a",
		HeroC2:     "#4f46e5",
		HeroC3:     "#06b6d4",
		FontFamily: "sans-serif",
	},
	{
		ID:         "pro-light",
		Name:       "Editorial Light",
		Tag:        "Professional",
		Background: "linear-gradient(145deg, #ffffff 0%, #f1f5f9 58%, #e0e7ff 100%)",
		Accent:     "#2563eb",
		Accent2:    "#0f172a",
		Ink:        "#0f172a",
		Muted:      "#475569",
		CardBg:     "rgba(255,255,255,0.88)",
		CardBorder: "rgba(15,23,42,0.12)",
		HeroC1:     "#1e3a8a",
		HeroC2:     "#3b82f6",
		HeroC3:     "#93c5fd",
		FontFamily: "sans-serif",
	},
	{
		ID:         "casual-warm",
		Name:       "Studio Peach",
		Tag:        "Casual",
		Background: "radial-gradient(circle at 18% 82%, rgba(251,146,60,0.32), transparent 50%), linear-gradient(135deg, #fff7ed 0%, #ffedd5 55%, #fef3c7 100%)",
		Accent:     "#ea580c",
		Accent2:    "#d97706",
		Ink:        "#431407",
		Muted:      "#9a3412",
		CardBg:     "rgba(255,255,255,0.84)",
		CardBorder: "rgba(234,88,12,0.20)",
		HeroC1:     "#c2410c",
		HeroC2:     "#fb923c",
		HeroC3:     "#facc15",
		FontFamily: "sans-serif",
	},
	{
		ID:         "casual-mint",
		Name:       "Fresh Mint",
		Tag:        "Casual",
		Background: "radial-gradient(circle at 86% 80%, rgba(20,184,166,0.26), transparent 48%), linear-gradient(135deg, #ecfdf5 0%, #f0fdfa 54%, #e0f2fe 100%)",
		Accent:     "#0d9488",
		Accent2:    "#f43f5e",
		Ink:        "#042f2e",
		Muted:      "#0f766e",
		CardBg:     "rgba(255,255,255,0.86)",
		CardBorder: "rgba(13,148,136,0.20)",
		HeroC1:     "#0f766e",
		HeroC2:     "#14b8a6",
		HeroC3:     "#fb7185",
		FontFamily: "sans-serif",
	},
	{ID: "pro-tide", Name: "Deep Tide", Tag: "Professional",
		Background: "linear-gradient(135deg, #08242e, #103f4d)",
		Accent:     "#087e83", Accent2: "#64ebd5", Ink: "#f1fffc", Muted: "#a5caca", CardBg: "#123743", CardBorder: "#33606a", HeroC1: "#06303e", HeroC2: "#138e99", HeroC3: "#a4ffe2", FontFamily: "sans-serif"},
	{ID: "pro-paper", Name: "Copper Paper", Tag: "Professional",
		Background: "linear-gradient(135deg, #fffaf1, #f2e5cf)",
		Accent:     "#ae4824", Accent2: "#733619", Ink: "#36261f", Muted: "#775644", CardBg: "#fffdf8", CardBorder: "#d8c3ab", HeroC1: "#572420", HeroC2: "#cc6233", HeroC3: "#ffd084", FontFamily: "sans-serif"},
	{ID: "casual-iris", Name: "Wild Iris", Tag: "Casual",
		Background: "linear-gradient(135deg, #221534, #412356)",
		Accent:     "#9950cc", Accent2: "#ffa0da", Ink: "#fff5ff", Muted: "#d4b8e8", CardBg: "#412853", CardBorder: "#724989", HeroC1: "#311950", HeroC2: "#a956e6", HeroC3: "#ffacc7", FontFamily: "sans-serif"},
	{ID: "casual-sky", Name: "Blue Hour", Tag: "Casual",
		Background: "linear-gradient(135deg, #edf7ff, #c9e5ff)",
		Accent:     "#2357ba", Accent2: "#083a83", Ink: "#102955", Muted: "#41628a", CardBg: "#f7fbff", CardBorder: "#abc9ef", HeroC1: "#142d71", HeroC2: "#387bea", HeroC3: "#96f5ff", FontFamily: "sans-serif"},
}

// bgPreset offers quick custom background choices in the inspector.
type bgPreset struct {
	ID    string
	Label string
	CSS   string
}

var backgroundPresets = []bgPreset{
	{"obsidian", "Obsidian", "linear-gradient(135deg, #0b1120 0%, #111827 52%, #1e1b4b 100%)"},
	{"aurora", "Aurora", "radial-gradient(circle at 20% 20%, rgba(56,189,248,0.38), transparent 45%), radial-gradient(circle at 80% 70%, rgba(168,85,247,0.38), transparent 50%), #090d16"},
	{"sunset", "Sunset", "linear-gradient(135deg, #431407 0%, #9a3412 48%, #f59e0b 100%)"},
	{"ivory", "Ivory", "linear-gradient(145deg, #ffffff 0%, #f1f5f9 60%, #e0e7ff 100%)"},
	{"mint", "Mint", "linear-gradient(135deg, #ecfdf5 0%, #ccfbf1 55%, #e0f2fe 100%)"},
	{"peach", "Peach", "linear-gradient(135deg, #fff7ed 0%, #ffedd5 55%, #fef3c7 100%)"},
}

func findTheme(id string) ThemePreset {
	for _, t := range themePresets {
		if t.ID == id {
			return t
		}
	}
	return themePresets[0]
}

func defaultMasters() []MasterLayout {
	t := themePresets[0]
	return mastersForTheme(t)
}

func mastersForTheme(t ThemePreset) []MasterLayout {
	return []MasterLayout{
		{
			ID: "title", Name: "Title", Background: t.Background,
			Accent: t.Accent, Accent2: t.Accent2, Ink: t.Ink, Muted: t.Muted,
			CardBg: t.CardBg, CardBorder: t.CardBorder, FooterText: "OwnSlides  •  Q4 Review", FontFamily: t.FontFamily,
		},
		{
			ID: "chart", Name: "Chart", Background: t.Background,
			Accent: t.Accent, Accent2: t.Accent2, Ink: t.Ink, Muted: t.Muted,
			CardBg: t.CardBg, CardBorder: t.CardBorder, FooterText: "OwnSlides  •  Metrics", FontFamily: t.FontFamily,
		},
		{
			ID: "table", Name: "Table", Background: t.Background,
			Accent: t.Accent, Accent2: t.Accent2, Ink: t.Ink, Muted: t.Muted,
			CardBg: t.CardBg, CardBorder: t.CardBorder, FooterText: "OwnSlides  •  Roadmap", FontFamily: t.FontFamily,
		},
		{
			ID: "split", Name: "Split", Background: t.Background,
			Accent: t.Accent, Accent2: t.Accent2, Ink: t.Ink, Muted: t.Muted,
			CardBg: t.CardBg, CardBorder: t.CardBorder, FooterText: "OwnSlides  •  Highlight", FontFamily: t.FontFamily,
		},
		{
			ID: "quote", Name: "Quote", Background: t.Background,
			Accent: t.Accent, Accent2: t.Accent2, Ink: t.Ink, Muted: t.Muted,
			CardBg: t.CardBg, CardBorder: t.CardBorder, FooterText: "OwnSlides  •  Perspective", FontFamily: t.FontFamily,
		},
		{
			ID: "closing", Name: "Closing", Background: t.Background,
			Accent: t.Accent, Accent2: t.Accent2, Ink: t.Ink, Muted: t.Muted,
			CardBg: t.CardBg, CardBorder: t.CardBorder, FooterText: "OwnSlides  •  Thank you", FontFamily: t.FontFamily,
		},
	}
}

// buildDeckFromTheme constructs a complete, polished multi-slide preset deck
// showcasing Title, Chart, Table, Split, Quote, and Closing templates, default
// embedded PNG hero artwork & logo, and 3D/CSS animations.
func buildDeckFromTheme(themeID string) Deck {
	t := findTheme(themeID)
	logo := generateDefaultLogoPNG(t.Accent, t.Accent2)
	hero := generateHeroFramePNG(t.HeroC1, t.HeroC2, t.HeroC3)

	d := Deck{
		Title:    fmt.Sprintf("Field Notes — %s", t.Name),
		ThemeID:  t.ID,
		Width:    stageWidth,
		Height:   stageHeight,
		LogoData: logo,
		LogoName: "ownslides-logo.png",
		Masters:  mastersForTheme(t),
	}

	d.Slides = []Slide{
		makeTitleSlide(d.NewSlideID(), t, logo, hero),
		makeChartSlide(d.NewSlideID(), t, logo),
		makeTableSlide(d.NewSlideID(), t, logo),
		makeSplitSlide(d.NewSlideID(), t, logo, hero),
		makeClosingSlide(d.NewSlideID(), t, logo),
	}
	return d
}

// NewTemplateSlide creates a fresh slide from one of the built-in templates.
func NewTemplateSlide(d *Deck, templateID string) Slide {
	t := findTheme(d.ThemeID)
	logo := d.LogoData
	if logo == "" {
		logo = generateDefaultLogoPNG(t.Accent, t.Accent2)
	}
	hero := generateHeroFramePNG(t.HeroC1, t.HeroC2, t.HeroC3)
	id := d.NewSlideID()
	switch templateID {
	case "chart":
		return makeChartSlide(id, t, logo)
	case "table":
		return makeTableSlide(id, t, logo)
	case "split":
		return makeSplitSlide(id, t, logo, hero)
	case "quote":
		return makeQuoteSlide(id, t, logo)
	case "closing":
		return makeClosingSlide(id, t, logo)
	default:
		return makeTitleSlide(id, t, logo, hero)
	}
}

func makeLogoElement(logoURI string) Element {
	return Element{
		ID: "logo", Name: "Brand Logo", Kind: KindLogo,
		Image: logoURI, Fit: "contain", ObjPos: "center",
		X: 868, Y: 28, W: 44, H: 44, Opacity: 100, Radius: 10,
		FromMaster:   true,
		AnimPreset:   "pop",
		AnimDelay:    80,
		AnimDuration: 520,
		AnimEasing:   "ease-out",
		AnimFill:     "both",
		AnimRepeat:   1,
	}
}

func makeFooterElement(t ThemePreset, text string) Element {
	return Element{
		ID: "footer", Name: "Footer", Kind: KindText,
		Text: text, Color: "transparent", Ink: t.Muted,
		Family: t.FontFamily, Weight: "600", Origin: "left center",
		X: 52, Y: 492, W: 640, H: 24, Size: 12, Spacing: 1, Opacity: 85,
		FromMaster: true,
	}
}

func makeTitleSlide(id string, t ThemePreset, logoURI, heroURI string) Slide {
	return Slide{
		ID:         id,
		Title:      "Field Notes",
		MasterID:   "title",
		Notes:      "Private presenter note: Welcome the audience, introduce the OwnSlides deck engine, and preview the Q4 milestones.",
		Background: t.Background,
		Transition: "flip",
		DurationMs: 2400,
		Elements: []Element{
			{
				ID: "accent-bar", Name: "Accent Bar", Kind: KindDivider,
				Color: fmt.Sprintf("linear-gradient(90deg, %s, %s)", t.Accent, t.Accent2),
				X:     52, Y: 96, W: 92, H: 6, Radius: 3, Opacity: 100, FromMaster: true,
				AnimPreset: "slideleft", AnimDelay: 60, AnimDuration: 500, AnimEasing: "ease-out", AnimFill: "both", AnimRepeat: 1,
			},
			{
				ID: "eyebrow", Name: "Eyebrow", Kind: KindBadge,
				Text: "Q4 REVIEW   /   2026", Color: t.Accent, Ink: "#ffffff",
				Family: t.FontFamily, Weight: "700", Origin: "center",
				X: 52, Y: 124, W: 196, H: 28, Size: 10, Spacing: 2, Radius: 14, Opacity: 100,
				Extra:      "display:flex;align-items:center;justify-content:center;padding:0 14px;line-height:1;box-shadow:0 8px 24px rgba(0,0,0,0.22);white-space:nowrap;",
				FromMaster: true,
				AnimPreset: "fade", AnimDelay: 120, AnimDuration: 500, AnimEasing: "ease-out", AnimFill: "both", AnimRepeat: 1,
			},
			{
				ID: "title", Name: "Title", Kind: KindText,
				Text: "Field Notes", Color: "transparent", Ink: t.Ink,
				Family: t.FontFamily, Weight: "800", Origin: "left center",
				X: 52, Y: 192, W: 450, H: 94, Size: 74, Spacing: -1, Opacity: 100,
				Extra:      "text-align:left;line-height:1.08;",
				FromMaster: true,
				AnimPreset: "fadeup", AnimDelay: 130, AnimDuration: 580, AnimEasing: "ease-out", AnimFill: "both", AnimRepeat: 1,
			},
			{
				ID: "subtitle", Name: "Subtitle", Kind: KindText,
				Text: "Design at speed\nA quarterly review of our creative tools.", Color: "transparent", Ink: t.Muted,
				Family: t.FontFamily, Weight: "400", Origin: "left center",
				X: 52, Y: 298, W: 450, H: 98, Size: 22, Spacing: 0, Opacity: 95,
				Extra:      "text-align:left;line-height:1.45;",
				AnimPreset: "fadeup", AnimDelay: 320, AnimDuration: 620, AnimEasing: "ease-out", AnimFill: "both", AnimRepeat: 1,
			},
			{
				ID: "hero-card", Name: "Hero Frame", Kind: KindImage,
				Image: heroURI, Fit: "cover", ObjPos: "center",
				Color: fmt.Sprintf("radial-gradient(circle at 72%% 32%%, %s, transparent 55%%), linear-gradient(135deg, %s 0%%, %s 100%%)", t.HeroC3, t.HeroC1, t.HeroC2),
				X:     524, Y: 84, W: 384, H: 396, Radius: 14, Opacity: 100,
				Extra:      fmt.Sprintf("border:1px solid %s;box-shadow:0 24px 60px rgba(0,0,0,0.32);overflow:hidden;", t.CardBorder),
				AnimPreset: "rise3d", AnimDelay: 220, AnimDuration: 720, AnimEasing: "ease-out", AnimFill: "both", AnimRepeat: 1,
			},
			{
				ID: "hero-chip", Name: "Frame Badge", Kind: KindBox,
				Text: "FIG. 01   /   DUSK", Color: "rgba(15,23,42,0.72)", Ink: "#f8fafc",
				Family: t.FontFamily, Weight: "600", Origin: "center",
				X: 544, Y: 418, W: 168, H: 34, Size: 12, Spacing: 1, Radius: 10, Opacity: 96,
				Extra:      fmt.Sprintf("border:1px solid %s;display:flex;align-items:center;justify-content:center;padding:0 14px;line-height:1;white-space:nowrap;", t.CardBorder),
				AnimPreset: "fadeup", AnimDelay: 510, AnimDuration: 480, AnimEasing: "ease-in-out", AnimFill: "both", AnimRepeat: 1,
			},
			makeLogoElement(logoURI),
			makeFooterElement(t, "OwnSlides  •  Q4 Review  •  Slide 1"),
		},
	}
}

func makeChartSlide(id string, t ThemePreset, logoURI string) Slide {
	return Slide{
		ID:         id,
		Title:      "Growth Metrics",
		MasterID:   "chart",
		Notes:      "Private presenter note: Compare Q1 at 42% with Q4 at 96% and mention that chart bars are driven directly by deck data.",
		Background: t.Background,
		Transition: "slide3d",
		DurationMs: 2400,
		Elements: []Element{
			{
				ID: "chart-kicker", Name: "Kicker", Kind: KindBadge,
				Text: "PERFORMANCE", Color: t.Accent, Ink: "#ffffff",
				Family: t.FontFamily, Weight: "700", Origin: "center",
				X: 52, Y: 40, W: 148, H: 26, Size: 10, Spacing: 2, Radius: 13, Opacity: 100,
				Extra: "display:flex;align-items:center;justify-content:center;padding:0 14px;line-height:1;white-space:nowrap;", FromMaster: true,
				AnimPreset: "fade", AnimDelay: 60, AnimDuration: 420, AnimEasing: "ease-out", AnimFill: "both", AnimRepeat: 1,
			},
			{
				ID: "chart-title", Name: "Heading", Kind: KindText,
				Text: "Quarterly performance", Color: "transparent", Ink: t.Ink,
				Family: t.FontFamily, Weight: "800", Origin: "left center",
				X: 52, Y: 76, W: 640, H: 54, Size: 34, Spacing: -1, Opacity: 100,
				FromMaster: true,
				AnimPreset: "fadeup", AnimDelay: 120, AnimDuration: 550, AnimEasing: "ease-out", AnimFill: "both", AnimRepeat: 1,
			},
			{
				ID: "main-chart", Name: "Bar Chart", Kind: KindChart,
				Text: "Render throughput vs. target", Color: t.CardBg, Ink: t.Ink,
				Family: t.FontFamily, Weight: "600", Origin: "bottom center",
				X: 52, Y: 152, W: 500, H: 304, Size: 15, Radius: 16, Opacity: 100,
				Extra: "box-shadow:0 8px 20px rgba(10,18,40,0.12);",
				ChartBars: []ChartBar{
					{Label: "Q1", Value: 42, Color: t.Accent},
					{Label: "Q2", Value: 64, Color: t.Accent2},
					{Label: "Q3", Value: 78, Color: t.Accent},
					{Label: "Q4", Value: 96, Color: t.Accent2},
				},
				AnimPreset: "fade", AnimDelay: 190, AnimDuration: 840, AnimEasing: "ease-out", AnimFill: "both", AnimRepeat: 1,
			},
			{
				ID: "donut-chart", Name: "Channel Mix", Kind: KindDonut,
				Text: "Export mix", Color: t.CardBg, Ink: t.Ink,
				Family: t.FontFamily, Weight: "600", Origin: "center",
				X: 576, Y: 152, W: 332, H: 304, Size: 14, Radius: 16, Opacity: 100,
				Extra: "box-shadow:0 8px 20px rgba(10,18,40,0.12);",
				ChartBars: []ChartBar{
					{Label: "Desktop", Value: 42, Color: "#6366f1"},
					{Label: "MP4 Video", Value: 28, Color: "#38bdf8"},
					{Label: "Offline HTML", Value: 19, Color: "#34d399"},
					{Label: "Web Preview", Value: 11, Color: "#f59e0b"},
				},
				AnimPreset: "fade", AnimDelay: 300, AnimDuration: 880, AnimEasing: "ease-out", AnimFill: "both", AnimRepeat: 1,
			},
			makeLogoElement(logoURI),
			makeFooterElement(t, "OwnSlides  •  Metrics  •  Slide 2"),
		},
	}
}

func makeTableSlide(id string, t ThemePreset, logoURI string) Slide {
	return Slide{
		ID:         id,
		Title:      "Release Roadmap",
		MasterID:   "table",
		Notes:      "Private presenter note: Walk through phases 1 to 4. Emphasize offline HTML export excludes these speaker notes.",
		Background: t.Background,
		Transition: "fade",
		DurationMs: 2200,
		Elements: []Element{
			{
				ID: "tbl-kicker", Name: "Kicker", Kind: KindBadge,
				Text: "ROADMAP", Color: t.Accent, Ink: "#ffffff",
				Family: t.FontFamily, Weight: "700", Origin: "center",
				X: 52, Y: 40, W: 124, H: 26, Size: 10, Spacing: 2, Radius: 13, Opacity: 100,
				Extra: "display:flex;align-items:center;justify-content:center;padding:0 14px;line-height:1;white-space:nowrap;", FromMaster: true,
				AnimPreset: "fade", AnimDelay: 60, AnimDuration: 420, AnimEasing: "ease-out", AnimFill: "both", AnimRepeat: 1,
			},
			{
				ID: "tbl-title", Name: "Heading", Kind: KindText,
				Text: "Release roadmap", Color: "transparent", Ink: t.Ink,
				Family: t.FontFamily, Weight: "800", Origin: "left center",
				X: 52, Y: 76, W: 640, H: 54, Size: 34, Spacing: -1, Opacity: 100,
				FromMaster: true,
				AnimPreset: "fadeup", AnimDelay: 120, AnimDuration: 520, AnimEasing: "ease-out", AnimFill: "both", AnimRepeat: 1,
			},
			{
				ID: "roadmap-table", Name: "Roadmap Table", Kind: KindTable,
				Text: "Milestones", Color: t.CardBg, Ink: t.Ink,
				Family: t.FontFamily, Weight: "500", Origin: "center",
				X: 52, Y: 162, W: 856, H: 242, Size: 15, Radius: 14, Opacity: 100,
				Extra: "box-shadow:0 8px 20px rgba(10,18,40,0.12);overflow:hidden;",
				TableRows: [][]string{
					{"Phase", "Capability", "Included features", "Status"},
					{"Phase 1", "Deck & Templates", "Stable IDs, Masters, Notes", "Ready"},
					{"Phase 2", "Stage Editing", "16:9 Drag, Resize, Snap, Undo", "Ready"},
					{"Phase 3", "Motion Timeline", "3D Flip, offset-path, Scrub", "Ready"},
					{"Phase 4", "Export & Present", "HTML/CSS + FFmpeg MP4 Video", "Ready"},
				},
				AnimPreset: "fade", AnimDelay: 180, AnimDuration: 830, AnimEasing: "ease-out", AnimFill: "both", AnimRepeat: 1,
			},
			makeLogoElement(logoURI),
			makeFooterElement(t, "OwnSlides  •  Roadmap  •  Slide 3"),
		},
	}
}

func makeSplitSlide(id string, t ThemePreset, logoURI, heroURI string) Slide {
	return Slide{
		ID:         id,
		Title:      "Brand & Media",
		MasterID:   "split",
		Notes:      "Private presenter note: Show how users can drop a custom PNG logo, swap backgrounds, and tweak object-fit.",
		Background: t.Background,
		Transition: "zoom",
		DurationMs: 2200,
		Elements: []Element{
			{
				ID: "split-img", Name: "Artwork Frame", Kind: KindImage,
				Image: heroURI, Fit: "cover", ObjPos: "center",
				Color: fmt.Sprintf("radial-gradient(circle at 28%% 34%%, %s, transparent 58%%), linear-gradient(135deg, %s 0%%, %s 100%%)", t.HeroC3, t.HeroC1, t.HeroC2),
				X:     52, Y: 88, W: 400, H: 364, Radius: 20, Opacity: 100,
				Extra:      fmt.Sprintf("border:1px solid %s;box-shadow:0 24px 52px rgba(0,0,0,0.28);overflow:hidden;", t.CardBorder),
				AnimPreset: "flipx", AnimDelay: 120, AnimDuration: 680, AnimEasing: "ease-out", AnimFill: "both", AnimRepeat: 1,
			},
			{
				ID: "split-badge", Name: "Badge", Kind: KindBadge,
				Text: "CUSTOM BRANDING", Color: t.Accent2, Ink: "#ffffff",
				Family: t.FontFamily, Weight: "700", Origin: "center",
				X: 492, Y: 108, W: 186, H: 28, Size: 10, Spacing: 2, Radius: 14, Opacity: 100,
				Extra:      "display:flex;align-items:center;justify-content:center;padding:0 14px;line-height:1;white-space:nowrap;",
				AnimPreset: "fade", AnimDelay: 200, AnimDuration: 450, AnimEasing: "ease-out", AnimFill: "both", AnimRepeat: 1,
			},
			{
				ID: "split-title", Name: "Heading", Kind: KindText,
				Text: "Your Logo, Colors &\nFrame Animations", Color: "transparent", Ink: t.Ink,
				Family: t.FontFamily, Weight: "800", Origin: "left center",
				X: 492, Y: 152, W: 416, H: 106, Size: 34, Spacing: -1, Opacity: 100,
				AnimPreset: "fadeup", AnimDelay: 260, AnimDuration: 580, AnimEasing: "ease-out", AnimFill: "both", AnimRepeat: 1,
			},
			{
				ID: "split-body", Name: "Body Copy", Kind: KindText,
				Text: "• Drop any PNG or JPEG logo directly onto the stage\n• Switch between Professional & Casual themes\n• Customize linear, radial, or solid backgrounds\n• Export animated MP4 video via FFmpeg in WSL2", Color: "transparent", Ink: t.Muted,
				Family: t.FontFamily, Weight: "500", Origin: "left center",
				X: 492, Y: 274, W: 416, H: 160, Size: 16, Spacing: 0, Opacity: 96,
				Extra:      "line-height:1.7;",
				AnimPreset: "fadeup", AnimDelay: 360, AnimDuration: 580, AnimEasing: "ease-out", AnimFill: "both", AnimRepeat: 1,
			},
			makeLogoElement(logoURI),
			makeFooterElement(t, "OwnSlides  •  Highlight  •  Slide 4"),
		},
	}
}

func makeQuoteSlide(id string, t ThemePreset, logoURI string) Slide {
	return Slide{
		ID:         id,
		Title:      "Key Quote",
		MasterID:   "quote",
		Notes:      "Private presenter note: Pause for 3 seconds after reading the quote.",
		Background: t.Background,
		Transition: "motion",
		DurationMs: 2000,
		Elements: []Element{
			{
				ID: "quote-mark", Name: "Quote Mark", Kind: KindText,
				Text: "“", Color: "transparent", Ink: t.Accent,
				Family: "serif", Weight: "800", Origin: "center",
				X: 90, Y: 90, W: 100, H: 110, Size: 120, Opacity: 65,
				AnimPreset: "pop", AnimDelay: 80, AnimDuration: 520, AnimEasing: "ease-out", AnimFill: "both", AnimRepeat: 1,
			},
			{
				ID: "quote-text", Name: "Quote", Kind: KindText,
				Text: "Every slide should feel crafted — not generated from a box template.", Color: "transparent", Ink: t.Ink,
				Family: t.FontFamily, Weight: "700", Origin: "center",
				X: 110, Y: 184, W: 740, H: 160, Size: 38, Spacing: -1, Opacity: 100,
				Extra:      "text-align:center;line-height:1.25;",
				AnimPreset: "fadeup", AnimDelay: 200, AnimDuration: 680, AnimEasing: "ease-out", AnimFill: "both", AnimRepeat: 1,
			},
			{
				ID: "quote-author", Name: "Author", Kind: KindText,
				Text: "— OwnSlides Design Studio", Color: "transparent", Ink: t.Muted,
				Family: t.FontFamily, Weight: "600", Origin: "center",
				X: 280, Y: 368, W: 400, H: 36, Size: 16, Spacing: 1, Opacity: 90,
				Extra:      "text-align:center;",
				AnimPreset: "fade", AnimDelay: 380, AnimDuration: 520, AnimEasing: "ease-out", AnimFill: "both", AnimRepeat: 1,
			},
			makeLogoElement(logoURI),
			makeFooterElement(t, "OwnSlides  •  Perspective"),
		},
	}
}

func makeClosingSlide(id string, t ThemePreset, logoURI string) Slide {
	return Slide{
		ID:         id,
		Title:      "Thank You",
		MasterID:   "closing",
		Notes:      "Private presenter note: Open Q&A and share the offline HTML deck link.",
		Background: t.Background,
		Transition: "flip",
		DurationMs: 2200,
		Elements: []Element{
			{
				ID: "close-ring", Name: "Glow Circle", Kind: KindCircle,
				Color: fmt.Sprintf("radial-gradient(circle, %s 0%%, transparent 72%%)", t.Accent),
				X:     310, Y: 96, W: 340, H: 340, Radius: 170, Opacity: 35,
				AnimPreset: "breathe", AnimDelay: 0, AnimDuration: 2600, AnimEasing: "ease-in-out", AnimFill: "both", AnimRepeat: 0,
			},
			{
				ID: "close-logo", Name: "Closing Logo", Kind: KindLogo,
				Image: logoURI, Fit: "contain", ObjPos: "center",
				X: 438, Y: 120, W: 84, H: 84, Radius: 18, Opacity: 100,
				Extra:      "box-shadow:0 16px 36px rgba(0,0,0,0.28);",
				AnimPreset: "pop", AnimDelay: 120, AnimDuration: 620, AnimEasing: "ease-out", AnimFill: "both", AnimRepeat: 1,
			},
			{
				ID: "close-title", Name: "Heading", Kind: KindText,
				Text: "Thank You", Color: "transparent", Ink: t.Ink,
				Family: t.FontFamily, Weight: "800", Origin: "center",
				X: 180, Y: 226, W: 600, H: 86, Size: 64, Spacing: -2, Opacity: 100,
				Extra:      "text-align:center;text-shadow:0 14px 36px rgba(0,0,0,0.22);",
				AnimPreset: "flip3d", AnimDelay: 220, AnimDuration: 720, AnimEasing: "ease-out", AnimFill: "both", AnimRepeat: 1,
			},
			{
				ID: "close-sub", Name: "Subtitle", Kind: KindText,
				Text: "Questions  •  Feedback  •  Next Steps", Color: "transparent", Ink: t.Muted,
				Family: t.FontFamily, Weight: "500", Origin: "center",
				X: 220, Y: 326, W: 520, H: 40, Size: 20, Spacing: 1, Opacity: 95,
				Extra:      "text-align:center;",
				AnimPreset: "fadeup", AnimDelay: 380, AnimDuration: 580, AnimEasing: "ease-out", AnimFill: "both", AnimRepeat: 1,
			},
			makeFooterElement(t, "OwnSlides  •  Thank you  •  End of Deck"),
		},
	}
}
