//go:build !js

package main

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"flag"
	"fmt"
	"html/template"
	"io"
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/chinmay-sawant/ownframe"
	"github.com/chinmay-sawant/ownframe-examples/own-slides/components"
)

//go:generate go generate ./components
//go:generate go run github.com/chinmay-sawant/ownframe/cmd/ownframegen -in studio.html -out studio_gen.go -pkg main -bind slidesView -func RenderSlides

type stageElemRow struct {
	ID, Class, Style string
	IsText           bool
	Text             string
	IsImage          bool
	ImgSrc           string
	ImgAlt           string
	ImgStyle         string
	DataHTML         template.HTML
}

type motionGroup struct {
	Label   string
	Buttons []components.Button
}

type slidesView struct {
	*Studio
	ComponentCSS string
	Keyframes    string

	// Top bar components (typed structs from own-slides/components)
	Themes        []themeCard
	IsPresets     bool
	ThemeName     string
	UndoBtn       components.Button
	RedoBtn       components.Button
	ZoomOutBtn    components.Button
	ZoomFitBtn    components.Button
	ZoomInBtn     components.Button
	FFmpegBadge   components.Badge
	SaveBtn       components.Button
	ExportHTMLBtn components.Button
	ExportMP4Btn  components.Button
	PresentBtn    components.Button

	// Sidebar components
	CanvasTitle string
	SlideOps    []components.Button
	AddTmpls    []components.Button
	Thumbs      []components.Thumb

	// Stage & presenter
	StageBg         string
	TransitionStyle string
	TimelinePercent int
	ScrubStops      []string
	GridStep        int
	ChartFields     []components.Field
	PresW           int
	PresH           int
	StageElems      []stageElemRow
	HasSel          bool
	HandleRX        int
	HandleRY        int
	HandleRotX      int
	HandleRotY      int
	SlideNotes      string

	// Inspector tabs & components
	NotPresenting bool
	Tabs          []components.Tab
	IsDesign      bool
	IsMaster      bool
	IsMotion      bool
	IsData        bool
	InsertBtns    []components.Button
	GuideBtns     []components.Button
	AlignBtns     []components.Button
	HasElem       bool
	ElemHdr       string
	DesignFields  []components.Field
	DesignRowA    []components.Field
	DesignRowB    []components.Field
	DesignRowC    []components.Field
	DesignRowD    []components.Field
	DesignStyle   []components.Field
	ElemOps       []components.Button
	MasterTitle   components.Field
	Masters       []components.Button
	BgPresets     []components.Button
	BgField       components.Field
	Transitions   []components.Button
	MotionGroups  []motionGroup
	MotionRowA    []components.Field
	MotionEasing  components.Field
	MotionRowB    []components.Field
	MotionComp    components.Field
	LogoOps       []components.Button
	MediaFields   []components.Field
	Exports       []ExportRecord
	HasExports    bool
	HasToast      bool
	ToastMsg      string
	ToastPath     string

	// Timeline bar components
	TLPlayBtn    components.Button
	TLReplayBtn  components.Button
	TLStartBtn   components.Button
	TLMidBtn     components.Button
	TLEndBtn     components.Button
	TLReducedBtn components.Button

	// Presenter HUD
	PresPrevBtn  components.Button
	PresNextBtn  components.Button
	PresNotesBtn components.Button
	PresExitBtn  components.Button
}

type themeCard struct {
	ID, Name, Tag, Style, Class string
}

func renderView(w io.Writer, data any) error {
	s, ok := data.(*Studio)
	if !ok || s == nil {
		return nil
	}
	sl := s.ActiveSlide()
	if s.AutoFit && s.page != nil {
		s.Zoom = fitZoom(s.page.Size())
	}

	var themes []themeCard
	if s.InspectorTab == "presets" {
		for _, t := range themePresets {
			cls := "preset"
			if s.Deck.ThemeID == t.ID {
				cls += " current"
			}
			themes = append(themes, themeCard{"theme-" + t.ID, t.Name, t.Tag, fmt.Sprintf("background:%s;color:%s;border-left:8px solid %s;", t.Background, t.Ink, t.Accent), cls})
		}
	}

	// FFmpeg status badge
	ffTone, ffLabel := "warn", "FFmpeg missing"
	if s.FFmpegReady {
		ffTone, ffLabel = "ok", "FFmpeg ready"
	}

	// Slide thumbnails with real miniature content preview
	t := findTheme(s.Deck.ThemeID)
	thumbs := make([]components.Thumb, 0, len(s.Deck.Slides))
	for i, slide := range s.Deck.Slides {
		th := components.NewThumb(
			fmt.Sprintf("slide-thumb-%d", i),
			strconv.Itoa(i+1),
			slide.Title,
			slide.Transition,
			slide.Background,
			i == s.SlideIdx,
		)
		th.Accent = t.Accent
		th.Ink = t.Ink
		th.Muted = t.Muted
		th.Subline = slide.MasterID + " slide"
		// Extract the first real headline/text for the miniature preview
		for _, el := range slide.Elements {
			if el.Kind == KindText && el.ID != "footer" && el.Text != "" {
				th.Preview = strings.Split(el.Text, "\n")[0]
				break
			}
		}
		switch slide.MasterID {
		case "chart":
			th.Subline = "Bar + Donut charts"
		case "table":
			th.Subline = "5-row matrix"
		case "split":
			th.Subline = "Media + copy"
		case "closing":
			th.Subline = "Closing slide"
		}
		thumbs = append(thumbs, th)
	}

	// Inspector tabs
	tabs := []components.Tab{
		components.NewTab("tab-design", "Design", s.InspectorTab == "design"),
		components.NewTab("tab-master", "Master", s.InspectorTab == "master"),
		components.NewTab("tab-motion", "Motion", s.InspectorTab == "motion"),
		components.NewTab("tab-data", "Media", s.InspectorTab == "data"),
	}

	v := slidesView{
		Studio:       s,
		ComponentCSS: components.Stylesheet(),
		Keyframes:    buildKeyframesCSS(),
		Themes:       themes, IsPresets: s.InspectorTab == "presets", ThemeName: t.Name,
		UndoBtn:       components.NewButton("undo", "Undo", "ghost", false, true),
		RedoBtn:       components.NewButton("redo", "Redo", "ghost", false, true),
		ZoomOutBtn:    components.NewButton("zoom-out", "−", "ghost", false, true),
		ZoomFitBtn:    components.NewButton("zoom-fit", fmt.Sprintf("%d%%", s.Zoom), "ghost", false, true),
		ZoomInBtn:     components.NewButton("zoom-in", "+", "ghost", false, true),
		FFmpegBadge:   components.NewBadge("ffmpeg-badge", ffLabel, ffTone),
		SaveBtn:       components.NewButton("save-deck", "Save", "ghost", false, true),
		ExportHTMLBtn: components.NewButton("export-html", "Export HTML", "ghost", false, true),
		ExportMP4Btn:  components.NewButton("export-video", "Export MP4", "secondary", false, true),
		PresentBtn:    components.NewButton("present-start", "Present", "primary", false, true),

		CanvasTitle: sl.Title,
		SlideOps: []components.Button{
			components.NewButton("slide-dup", "Duplicate", "secondary", false, true),
			components.NewButton("slide-del", "Delete", "danger", false, true),
			components.NewButton("slide-up", "Move up", "secondary", false, true),
			components.NewButton("slide-down", "Move down", "secondary", false, true),
		},
		AddTmpls: []components.Button{
			components.NewButton("add-slide-title", "Title", "chip", false, true),
			components.NewButton("add-slide-chart", "Chart", "chip", false, true),
			components.NewButton("add-slide-table", "Table", "chip", false, true),
			components.NewButton("add-slide-split", "Split", "chip", false, true),
			components.NewButton("add-slide-quote", "Quote", "chip", false, true),
			components.NewButton("add-slide-closing", "Closing", "chip", false, true),
		},
		Thumbs: thumbs,

		StageBg: sl.Background, TransitionStyle: slideTransitionCSS(sl.Transition, s.ReducedMotion), GridStep: max(1, s.Zoom*snapStep/fullScale), TimelinePercent: min(100, max(0, s.DisplayScrubMs()*100/s.TotalAnimMs())),
		SlideNotes:    sl.Notes,
		NotPresenting: !s.Presenting,

		Tabs:     tabs,
		IsDesign: s.InspectorTab == "design",
		IsMaster: s.InspectorTab == "master",
		IsMotion: s.InspectorTab == "motion",
		IsData:   s.InspectorTab == "data",

		InsertBtns: []components.Button{
			components.NewButton("add-el-text", "Text", "chip", false, true),
			components.NewButton("add-el-box", "Box", "chip", false, true),
			components.NewButton("add-el-circle", "Circle", "chip", false, true),
			components.NewButton("add-el-chart", "Chart", "chip", false, true),
			components.NewButton("add-el-table", "Table", "chip", false, true),
			components.NewButton("add-el-logo", "Logo", "chip", false, true),
		},
		GuideBtns: []components.Button{
			components.NewButton("toggle-snap", "Snap", "ghost", s.SnapEnabled, true),
			components.NewButton("toggle-grid", "Grid", "ghost", s.GridVisible, true),
		},
		AlignBtns: []components.Button{
			components.NewButton("align-left", "Left", "secondary", false, true),
			components.NewButton("align-center", "Center", "secondary", false, true),
			components.NewButton("align-right", "Right", "secondary", false, true),
			components.NewButton("align-middle", "Middle", "secondary", false, true),
		},
		LogoOps: []components.Button{
			components.NewButton("add-el-logo", "Insert Logo", "chip", false, true),
			components.NewButton("apply-logo-all", "Apply to All", "primary", false, true),
		},

		TLPlayBtn:    components.NewButton("tl-play", "Play", "primary", s.Playing, true),
		TLReplayBtn:  components.NewButton("tl-replay", "Replay", "ghost", false, true),
		TLStartBtn:   components.NewButton("tl-start", "Start", "ghost", s.ScrubMs == 0, true),
		TLMidBtn:     components.NewButton("tl-mid", "Middle", "ghost", s.ScrubMs == SlideTotalDurationMs(*sl)/2, true),
		TLEndBtn:     components.NewButton("tl-end", "End", "ghost", s.ScrubMs == SlideTotalDurationMs(*sl), true),
		TLReducedBtn: components.NewButton("toggle-reduced", "Reduce motion", "ghost", s.ReducedMotion, true),

		PresPrevBtn:  components.NewButton("present-prev", "Previous", "secondary", false, true),
		PresNextBtn:  components.NewButton("present-next", "Next", "secondary", false, true),
		PresNotesBtn: components.NewButton("present-notes", "Notes (N)", "ghost", s.ShowNotes, true),
		PresExitBtn:  components.NewButton("present-exit", "Exit (Esc)", "secondary", false, true),
		Exports:      s.Exports,
		HasExports:   len(s.Exports) > 0,
		HasToast:     s.ToastMsg != "",
		ToastMsg:     s.ToastMsg,
		ToastPath:    s.ToastPath,
	}

	// Master tab data
	v.MasterTitle = components.NewField("slide-title-input", "Title", sl.Title, "Slide title", false)
	for _, m := range s.Deck.Masters {
		v.Masters = append(v.Masters, components.NewButton("master-"+m.ID, m.Name, "chip", sl.MasterID == m.ID, true))
	}
	for _, bp := range backgroundPresets {
		v.BgPresets = append(v.BgPresets, components.NewButton("bg-preset-"+bp.ID, bp.Label, "chip", sl.Background == bp.CSS, true))
	}
	v.BgField = components.NewField("bg-css-input", "Custom Background CSS", sl.Background, "linear-gradient(...)", true)

	// Motion tab data
	for _, tr := range transitionOptions {
		v.Transitions = append(v.Transitions, components.NewButton("trans-"+tr, map[string]string{"flip": "Flip", "slide3d": "3D slide", "fade": "Fade", "zoom": "Zoom", "motion": "Glide"}[tr], "chip", sl.Transition == tr, true))
	}
	activeAnim := ""
	if el := s.ActiveElement(); el != nil {
		activeAnim = el.AnimPreset
		v.HasElem = true
		v.ElemHdr = el.Name
		v.DesignFields = []components.Field{
			components.NewField("el-text", "Text", el.Text, "Element text", false),
		}
		if el.Kind == KindChart || el.Kind == KindDonut {
			v.DesignFields[0].Label = "Chart title"
			for i, bar := range el.ChartBars {
				label := bar.Label + " (%)"
				if el.Kind == KindDonut {
					label = bar.Label + " (weight)"
				}
				v.ChartFields = append(v.ChartFields, components.NewField(fmt.Sprintf("datum-%d", i), label, strconv.Itoa(bar.Value), "0", false))
			}
		}
		v.DesignRowA = []components.Field{
			components.NewField("el-x", "Left (px)", strconv.Itoa(el.X), "", false),
			components.NewField("el-y", "Top (px)", strconv.Itoa(el.Y), "", false),
		}
		v.DesignRowB = []components.Field{
			components.NewField("el-w", "Width (px)", strconv.Itoa(el.W), "", false),
			components.NewField("el-h", "Height (px)", strconv.Itoa(el.H), "", false),
		}
		v.DesignRowC = []components.Field{
			components.NewField("el-angle", "Rotation (°)", strconv.Itoa(el.Angle), "", false),
			components.NewField("el-opacity", "Opacity (%)", strconv.Itoa(el.Opacity), "", false),
		}
		v.DesignRowD = []components.Field{
			components.NewField("el-radius", "Corners (px)", strconv.Itoa(el.Radius), "", false),
			components.NewField("el-size", "Type size (px)", strconv.Itoa(el.Size), "", false),
		}
		v.DesignStyle = []components.Field{
			components.NewField("el-color", "Fill", el.Color, "transparent / #hex / gradient", true),
			components.NewField("el-ink", "Text color", el.Ink, "#f8fafc", true),
			components.NewField("el-extra", "Custom CSS", el.Extra, "box-shadow:...;filter:...;", true),
		}
		v.ElemOps = []components.Button{
			components.NewButton("el-lock", "Lock", "secondary", el.Locked, true),
			components.NewButton("el-hide", "Hide", "secondary", el.Hidden, true),
			components.NewButton("el-delete", "Delete", "danger", false, true),
		}
		v.MotionRowA = []components.Field{
			components.NewField("el-anim-delay", "Delay (ms)", strconv.Itoa(el.AnimDelay), "", false),
			components.NewField("el-anim-duration", "Duration (ms)", strconv.Itoa(el.AnimDuration), "", false),
		}
		v.MotionEasing = components.NewField("el-anim-easing", "Easing", el.AnimEasing, "ease-out / steps(4, end)", true)
		v.MotionRowB = []components.Field{
			components.NewField("el-anim-dir", "Direction", el.AnimDirection, "normal", false),
			components.NewField("el-anim-fill", "Fill Mode", el.AnimFill, "both", false),
		}
		v.MotionComp = components.NewField("el-anim-comp", "Composition", el.AnimComposition, "replace / add / accumulate", false)
		v.MediaFields = []components.Field{
			components.NewField("el-fit", "object-fit", el.Fit, "cover / contain", false),
			components.NewField("el-objpos", "object-position", el.ObjPos, "center", false),
		}
	}
	if s.InspectorTab == "motion" {
		for _, group := range []struct{ category, label string }{{"entrance", "Entrance"}, {"motion", "Motion paths"}, {"emphasis", "Emphasis"}, {"exit", "Exit"}} {
			g := motionGroup{Label: group.label}
			for _, a := range animPresets {
				if a.Category == group.category {
					g.Buttons = append(g.Buttons, components.NewButton("anim-"+a.ID, a.Label, "chip", activeAnim == a.ID, true))
				}
			}
			v.MotionGroups = append(v.MotionGroups, g)
		}
	}
	for i := 0; i <= scrubIntervals; i++ {
		v.ScrubStops = append(v.ScrubStops, fmt.Sprintf("seek-%d", i))
	}
	if s.Playing {
		v.TLPlayBtn.Label = "Pause"
	}
	if el := s.ActiveElement(); el != nil {
		if el.Locked {
			v.ElemOps[0].Label = "Unlock"
		}
		if el.Hidden {
			v.ElemOps[1].Label = "Show"
		}
	}

	// Stage elements rendered as REAL typed DOM nodes (no escaped HTML!)
	z := s.Zoom
	presW, presH := stageWidth, stageHeight
	if s.Presenting {
		ww, wh := s.page.Size()
		if ww < stageWidth {
			ww = windowWidth
		}
		if wh < stageHeight {
			wh = windowHeight
		}
		zw := (ww - 48) * fullScale / stageWidth
		zh := (wh - 92) * fullScale / stageHeight
		z = max(100, min(zw, zh))
		presW = stageWidth * z / fullScale
		presH = stageHeight * z / fullScale
	}
	v.PresW = presW
	v.PresH = presH
	for i, el := range sl.Elements {
		if el.Hidden {
			continue
		}
		cls := "stage-el"
		if !s.Presenting && !s.Playing && s.isSelected(i) {
			cls = "stage-el selected"
		}
		style := el.StyleAtScale(z)
		if s.ScrubMs >= 0 {
			style += ScrubTransformCSS(el, s.ScrubMs, s.ReducedMotion)
		} else if s.Presenting {
			style += elementAnimationCSS(el, s.ReducedMotion)
		}
		row := stageElemRow{ID: fmt.Sprintf("el-%d", i), Class: cls, Style: style}
		switch el.Kind {
		case KindImage, KindLogo:
			fit := el.Fit
			if fit == "" {
				fit = "contain"
			}
			pos := el.ObjPos
			if pos == "" {
				pos = "center"
			}
			row.Style += "overflow:hidden;"
			if el.Image != "" {
				row.IsImage = true
				src := el.Image
				if comma := strings.IndexByte(el.Image, ','); comma > 0 && s.page != nil {
					key := fmt.Sprintf("slide-image-%x", sha256.Sum256([]byte(el.Image)))
					if s.cachedImgs == nil {
						s.cachedImgs = map[string]bool{}
					}
					if !s.cachedImgs[key] {
						if raw, err := base64.StdEncoding.DecodeString(el.Image[comma+1:]); err == nil {
							s.page.SetImage(key, raw)
							s.cachedImgs[key] = true
						}
					}
					src = key
				}
				row.ImgSrc = src
				row.ImgAlt = el.Name
				row.ImgStyle = fmt.Sprintf("width:100%%;height:100%%;object-fit:%s;object-position:%s;display:block;", fit, pos)
			} else {
				row.IsText = true
				row.Text = "No image"
			}
		case KindChart, KindDonut, KindTable:
			row.Style += "overflow:hidden;"
			row.DataHTML = template.HTML(dataView{el, z, s.ScrubMs, s.ReducedMotion || (!s.Presenting && s.ScrubMs < 0)}.content()) //nolint:gosec // reason: content() builds the chart markup internally and escapes every user value it prints; the generated renderer writes template.HTML raw and escapes plain strings, so the type is required.
		default:
			row.IsText = true
			row.Text = el.Text
		}
		v.StageElems = append(v.StageElems, row)
	}

	if el := s.ActiveElement(); el != nil {
		v.HasSel = !el.Hidden && !el.Locked && !s.Playing
		v.HandleRX = el.X*z/fullScale + el.W*z/fullScale - 7
		v.HandleRY = el.Y*z/fullScale + el.H*z/fullScale - 7
		v.HandleRotX = el.X*z/fullScale + (el.W*z/fullScale)/2 - 7
		v.HandleRotY = max(2, el.Y*z/fullScale-24)
	}

	if s.page != nil && !s.Presenting {
		v.syncControls(s.page.Form())
	}
	return RenderSlides(w, &v)
}

// OwnFrame retains form values by ID when the inspector changes targets.
func (v *slidesView) syncControls(form ownframe.Form) {
	focus := form.FocusID()
	syncValue := func(id, value string) {
		if id != "" && id != focus && form.FormValue(id) != value {
			form.SetFormValue(id, value)
		}
	}

	syncValue("notes-input", v.SlideNotes)
	var groups [][]components.Field
	switch {
	case v.IsDesign:
		groups = [][]components.Field{v.DesignFields, v.ChartFields, v.DesignRowA, v.DesignRowB, v.DesignRowC, v.DesignRowD, v.DesignStyle}
	case v.IsMaster:
		groups = [][]components.Field{{v.MasterTitle, v.BgField}}
	case v.IsMotion:
		groups = [][]components.Field{v.MotionRowA, v.MotionRowB, {v.MotionEasing, v.MotionComp}}
	case v.IsData:
		groups = [][]components.Field{v.MediaFields}
	}
	for _, group := range groups {
		for _, field := range group {
			syncValue(field.ID, field.Value)
		}
	}
}

func main() {
	web := flag.Bool("web", false, "serve OwnSlides in a browser")
	addr := flag.String("addr", "127.0.0.1:8198", "web preview address")
	theme := flag.String("theme", "pro-dark", "starter preset ID (see OwnSlides README)")
	deckFile := flag.String("deck", "", "open an existing OwnSlides JSON deck")
	exportHTMLPath := flag.String("export-html", "", "export standalone offline HTML and exit")
	exportVideoPath := flag.String("export-video", "", "export animated MP4 video via FFmpeg and exit")
	fps := flag.Int("fps", 18, "frames per second for -export-video")
	devtools := flag.Bool("dev", false, "enable the developer tools dock")
	flag.Parse()

	s, err := newStudioOpts(*devtools)
	if err != nil {
		log.Fatal(err)
	}

	if *deckFile != "" {
		loaded, err := LoadDeckJSON(*deckFile)
		if err != nil {
			log.Fatalf("load deck: %v", err)
		}
		s.Deck = loaded
		s.DeckPath = *deckFile
	} else if *theme != "pro-dark" {
		s.Deck = buildDeckFromTheme(*theme)
	}

	ctx := context.Background()

	if *exportHTMLPath != "" {
		out := ExportHTML(s.Deck)
		if err := os.WriteFile(*exportHTMLPath, []byte(out), exportFilePerm); err != nil {
			log.Fatalf("export html: %v", err)
		}
		fmt.Printf("Exported standalone HTML (no speaker notes): %s\n", *exportHTMLPath)
		return
	}

	if *exportVideoPath != "" {
		frames, err := ExportVideo(ctx, s.Deck, VideoExportOptions{
			OutputPath: *exportVideoPath,
			FPS:        *fps,
			HoldMs:     700,
		})
		if err != nil {
			log.Fatalf("export video: %v", err)
		}
		fmt.Printf("Exported MP4 video (%d frames at %d FPS) via FFmpeg: %s\n", frames, *fps, *exportVideoPath)
		return
	}

	if *web {
		err = ownframe.Serve(ctx, s.page, *addr)
	} else {
		err = ownframe.RunWithOptions(ctx, s.page, ownframe.WindowOptions{NoAudio: true})
	}
	if err != nil {
		log.Fatal(err)
	}
}
