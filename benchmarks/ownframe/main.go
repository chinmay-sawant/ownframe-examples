// Command ownframe is the headless ownframe side of the table benchmark.
//
// It builds an N-row styled table with the UI builder, lays it out through
// blinkless (Redraw), then clicks rows through the page dispatcher and prints
// one key=value line. benchmarks/run.sh wraps it with /usr/bin/time to get
// peak RSS, so each measurement is its own process.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"runtime"
	"runtime/pprof"
	"strconv"
	"strings"
	"time"

	"github.com/chinmay-sawant/ownframe"
	"github.com/chinmay-sawant/ownframe/pagetest"
	"github.com/chinmay-sawant/ownframe/ui"
)

const (
	width         = 800
	height        = 600
	body          = "Lorem ipsum dolor sit amet, consectetur adipiscing elit."
	numColWidth   = 64
	titleColWidth = 200
	defaultRows   = 1000
	defaultClicks = 50
	// firstClickRow is row index 4 (Item 5). The click loop alternates it with
	// the next row, the same two rows the MyGo side clicks.
	firstClickRow = 4
	nsPerMs       = 1e6
)

type app struct {
	view     *ui.View
	rows     int
	selected int
	// patch makes a click edit only the changed elements through
	// Page.PatchElements instead of rebuilding the tree with View.Update.
	patch bool
}

func rowBackground(i int, selected bool) string {
	switch {
	case selected:
		return "#dbeafe"
	case i%2 == 1:
		return "#f3f4f6"
	}
	return "#ffffff"
}

// patchSelection moves the selection by editing three elements: the row that
// loses it, the row that gains it, and the readout text.
func (a *app) patchSelection(ctx context.Context, prev, next int) error {
	style := func(i int, sel bool) []ownframe.ElementEdit {
		return []ownframe.ElementEdit{{
			Attribute: "style",
			Value:     "background-color:" + rowBackground(i, sel) + ";display:flex;gap:12px;padding:8px;",
		}}
	}
	text := a.selectedText()
	patches := []ownframe.ElementPatch{{ID: "selected", Edits: []ownframe.ElementEdit{{Text: &text}}}}
	if prev >= 0 {
		patches = append(patches, ownframe.ElementPatch{ID: "row-" + strconv.Itoa(prev), Edits: style(prev, false)})
	}
	patches = append(patches, ownframe.ElementPatch{ID: "row-" + strconv.Itoa(next), Edits: style(next, true)})
	return a.view.Page.PatchElements(ctx, patches)
}

func (a *app) selectedText() string {
	if a.selected < 0 || a.selected >= a.rows {
		return "Selected: none"
	}
	return "Selected: Item " + strconv.Itoa(a.selected+1)
}

func headerCell(text string, w float64) *ui.Element {
	return ui.Text(text).Width(ui.Px(w)).FontSize(ui.Px(13)).
		FontWeight(ui.FontWeightBold).Color(ui.Hex("#ffffff"))
}

func (a *app) screen() *ui.Element {
	header := ui.Div().Display(ui.DisplayFlex).FlexDirection(ui.FlexDirectionColumn).
		Gap(ui.Px(4)).Padding(ui.Px(12)).Children(
		ui.Text("Benchmark Table").FontSize(ui.Px(18)).FontWeight(ui.FontWeightBold),
		ui.Text("ownframe").FontSize(ui.Px(12)).Color(ui.Hex("#6b7280")),
		ui.Text(a.selectedText()).ID("selected").FontSize(ui.Px(14)),
	)
	columns := ui.Div().Display(ui.DisplayFlex).Gap(ui.Px(12)).Padding(ui.Px(8)).
		BackgroundColor(ui.Hex("#1c1915")).Children(
		headerCell("Num", numColWidth),
		headerCell("Title", titleColWidth),
		ui.Text("Description").FontSize(ui.Px(13)).FontWeight(ui.FontWeightBold).Color(ui.Hex("#ffffff")),
	)
	rows := make([]*ui.Element, 0, a.rows)
	for i := range a.rows {
		bg := ui.Hex("#ffffff")
		if i%2 == 1 {
			bg = ui.Hex("#f3f4f6")
		}
		if i == a.selected {
			bg = ui.Hex("#dbeafe")
		}
		rows = append(rows, ui.Div().ID("row-"+strconv.Itoa(i)).
			Attr("data-action", "row:"+strconv.Itoa(i)).
			Display(ui.DisplayFlex).Gap(ui.Px(12)).Padding(ui.Px(8)).BackgroundColor(bg).
			Children(
				ui.Text("#"+strconv.Itoa(i+1)).Width(ui.Px(numColWidth)).FontSize(ui.Px(13)).Color(ui.Hex("#8a8578")),
				ui.Text("Item "+strconv.Itoa(i+1)).Width(ui.Px(titleColWidth)).FontSize(ui.Px(14)).FontWeight(ui.FontWeightBold),
				ui.Text(body).FontSize(ui.Px(13)).Color(ui.Hex("#4a463c")),
			))
	}
	return ui.Div().Display(ui.DisplayFlex).FlexDirection(ui.FlexDirectionColumn).
		Width(ui.Percent(100)).Children(header, columns, ui.Div().Children(rows...))
}

func (a *app) handleClick(ctx context.Context, box ownframe.Box) error {
	n, ok := strings.CutPrefix(box.Action, "row:")
	if !ok {
		return nil
	}
	i, err := strconv.Atoi(n)
	if err != nil || i < 0 || i >= a.rows {
		return nil
	}
	prev := a.selected
	a.selected = i
	if a.patch {
		return a.patchSelection(ctx, prev, i)
	}
	return a.view.Update(ctx, a.screen())
}

func newApp(ctx context.Context, rows int, patch bool) (*app, error) {
	a := &app{rows: rows, selected: -1, patch: patch}
	view, err := ui.Mount(ownframe.Config{Title: "Benchmark Table", Width: width, Height: height}, a.screen())
	if err != nil {
		return nil, fmt.Errorf("mount table: %w", err)
	}
	a.view = view
	view.Handle(ownframe.Handlers{Click: a.handleClick})
	if err := view.Page.Redraw(ctx); err != nil {
		return nil, fmt.Errorf("first redraw: %w", err)
	}
	return a, nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	rows := flag.Int("rows", defaultRows, "table rows")
	clicks := flag.Int("clicks", defaultClicks, "row clicks after the first build")
	patch := flag.Bool("patch", false, "click edits only the changed elements through Page.PatchElements")
	pprofFile := flag.String("cpuprofile", "", "write a CPU profile of the click loop to this file")
	flag.Parse()
	if *clicks < 1 {
		return errors.New("clicks must be at least 1")
	}
	ctx := context.Background()

	start := time.Now()
	a, err := newApp(ctx, *rows, *patch)
	if err != nil {
		return err
	}
	cold := time.Since(start)

	runtime.GC()
	start = time.Now()
	if _, err := newApp(ctx, *rows, *patch); err != nil {
		return err
	}
	warm := time.Since(start)

	if *pprofFile != "" {
		f, err := os.Create(*pprofFile)
		if err != nil {
			return fmt.Errorf("create profile: %w", err)
		}
		defer func() { _ = f.Close() }()
		if err := pprof.StartCPUProfile(f); err != nil {
			return fmt.Errorf("start profile: %w", err)
		}
		defer pprof.StopCPUProfile()
	}

	var before, after runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&before)
	start = time.Now()
	for i := range *clicks {
		if err := pagetest.ClickAction(ctx, a.view.Page, fmt.Sprintf("row:%d", firstClickRow+i%2)); err != nil {
			return fmt.Errorf("click: %w", err)
		}
	}
	click := time.Since(start)
	runtime.ReadMemStats(&after)
	if a.selected < 0 {
		return errors.New("no row selected")
	}

	name := "ownframe"
	if *patch {
		name = "ownframe-patch"
	}
	fmt.Printf("toolkit=%s rows=%d build_ms=%.3f warm_ms=%.3f click_ms=%.3f click_bytes=%d%s\n",
		name, *rows, ms(cold), ms(warm), ms(click)/float64(*clicks),
		(after.TotalAlloc-before.TotalAlloc)/uint64(*clicks), peakField())

	return nil
}

func ms(d time.Duration) float64 { return float64(d.Nanoseconds()) / nsPerMs }

// peakField is the rss_kb field of the output line on platforms that can read
// their own peak memory, and empty elsewhere.
func peakField() string {
	if kb := peakRSSKB(); kb > 0 {
		return fmt.Sprintf(" rss_kb=%d", kb)
	}

	return ""
}
