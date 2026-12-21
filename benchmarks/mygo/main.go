// Command mygo is the headless MyGo side of the table benchmark.
//
// It builds an N-row styled table through the MyGo tester (no window), then
// clicks rows and prints one key=value line. benchmarks/run.sh wraps it with
// /usr/bin/time to get peak RSS, so each measurement is its own process.
package main

import (
	"flag"
	"fmt"
	"log"
	"runtime"
	"time"

	"github.com/egoist/mygo/ui"
)

const (
	width  = 800
	height = 600
	body   = "Lorem ipsum dolor sit amet, consectetur adipiscing elit."
)

type app struct {
	rows     int
	selected int
}

func (s *app) view(c *ui.Context) {
	t := c.Theme()
	white := ui.Hex("#ffffff")
	ui.Column(c).Fill().Children(func() {
		ui.Column(c).Gap(4).Padding(12).Children(func() {
			ui.Text(c, "Benchmark Table").FontSize(18).Bold()
			ui.Text(c, "mygo").FontSize(12).TextColor(t.TextMuted)
			ui.Text(c, s.selectedText()).FontSize(14)
		})
		ui.Row(c).Gap(12).Padding(8).Background(ui.Hex("#1c1915")).Children(func() {
			ui.Text(c, "Num").FontSize(13).Bold().Width(64).TextColor(white)
			ui.Text(c, "Title").FontSize(13).Bold().Width(200).TextColor(white)
			ui.Text(c, "Description").FontSize(13).Bold().TextColor(white)
		})
		ui.Scroll(c).Fill().Children(func() {
			for i := range s.rows {
				bg := ui.Hex("#ffffff")
				if i%2 == 1 {
					bg = ui.Hex("#f3f4f6")
				}
				if i == s.selected {
					bg = ui.Hex("#dbeafe")
				}
				row := ui.Row(c).Gap(12).Padding(8).Background(bg)
				row.Children(func() {
					ui.Text(c, "#"+fmt.Sprint(i+1)).FontSize(13).Width(64)
					ui.Text(c, "Item "+fmt.Sprint(i+1)).FontSize(14).Bold().Width(200)
					ui.Text(c, body).FontSize(13)
				})
				if row.Clicked() {
					s.selected = i
				}
			}
		})
	})
}

func (s *app) selectedText() string {
	if s.selected < 0 || s.selected >= s.rows {
		return "Selected: none"
	}
	return "Selected: Item " + fmt.Sprint(s.selected+1)
}

func main() {
	rows := flag.Int("rows", 1000, "table rows")
	clicks := flag.Int("clicks", 50, "row clicks after the first build")
	flag.Parse()

	s := &app{rows: *rows, selected: -1}
	start := time.Now()
	tt := ui.NewTester(s.view, width, height)
	if !tt.HasText(fmt.Sprintf("Item %d", *rows)) {
		log.Fatal("last row missing")
	}
	build := time.Since(start)

	runtime.GC()
	start = time.Now()
	ws := &app{rows: *rows, selected: -1}
	_ = ui.NewTester(ws.view, width, height)
	warm := time.Since(start)

	var before, after runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&before)
	start = time.Now()
	for i := range *clicks {
		// Rows 5 and 6 are inside the window; the tester only clicks visible rows.
		label := fmt.Sprintf("Item %d", 5+i%2)
		if err := tt.Click(label); err != nil {
			log.Fatal(err)
		}
	}
	click := time.Since(start)
	runtime.ReadMemStats(&after)
	if s.selected < 0 {
		log.Fatal("no row selected")
	}

	fmt.Printf("toolkit=mygo rows=%d build_ms=%.3f warm_ms=%.3f click_ms=%.3f click_bytes=%d%s\n",
		*rows, ms(build), ms(warm), ms(click)/float64(*clicks),
		(after.TotalAlloc-before.TotalAlloc)/uint64(*clicks), peakField())
}

func ms(d time.Duration) float64 { return float64(d.Nanoseconds()) / 1e6 }

// peakField is the rss_kb field of the output line on platforms that can read
// their own peak memory, and empty elsewhere.
func peakField() string {
	if kb := peakRSSKB(); kb > 0 {
		return fmt.Sprintf(" rss_kb=%d", kb)
	}

	return ""
}
