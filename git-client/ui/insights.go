package ui

import (
	"fmt"
	"sort"
	"time"

	"github.com/chinmay-sawant/ownframe-examples/git-client/gitcli"
)

const (
	heatWeeks        = 53
	heatGap          = 1
	heatMinCell      = 3
	heatMaxCell      = 12
	heatLevelOne     = 1
	heatLevelTwo     = 2
	heatLevelThree   = 3
	heatLevelFour    = 4
	heatTwoMax       = 3
	heatThreeMax     = 6
	heatPad          = 12
	heatPadSides     = 2
	heatTitleY       = 10
	heatGridY        = 30
	heatGapY         = 18
	insightLabelMin  = 70
	insightLabelMax  = 96
	insightNarrowW   = 220
	insightLabelGap  = 8
	insightCountW    = 36
	insightRowH      = 22
	insightBarH      = 12
	insightBarTop    = 2
	insightBarMin    = 20
	insightFooterGap = 6
	insightBars      = 8
	insightStartY    = 20
)

// HeatCell is one heatmap square in detail-pane pixels.
type HeatCell struct {
	X     int
	Y     int
	W     int
	H     int
	Level int
}

// InsightBar is one contributor row in detail-pane pixels.
type InsightBar struct {
	Name   string
	NameX  int
	NameY  int
	NameW  int
	BarX   int
	BarY   int
	BarW   int
	BarH   int
	CountX int
	CountY int
	CountW int
	Count  int
}

// InsightsView is the activity heatmap and contributors chart.
type InsightsView struct {
	HeatTitleY    int
	HeatX         int
	HeatY         int
	HeatW         int
	HeatH         int
	Cells         []HeatCell
	ContribTitleY int
	Bars          []InsightBar
	FooterY       int
	Footer        string
}

// buildInsights lays out the activity heatmap and contributors bar chart.
func (a *App) buildInsights(lay paneLayout) *InsightsView {
	availW := lay.Detail.W - heatPadSides*heatPad
	cell := (availW - (heatWeeks-1)*heatGap) / heatWeeks
	if cell < heatMinCell {
		cell = heatMinCell
	}

	if cell > heatMaxCell {
		cell = heatMaxCell
	}

	heatW := heatWeeks*cell + (heatWeeks-1)*heatGap
	heatH := daysPerWeek*cell + (daysPerWeek-1)*heatGap
	v := &InsightsView{
		HeatTitleY: heatTitleY,
		HeatX:      heatPad,
		HeatY:      heatGridY,
		HeatW:      heatW,
		HeatH:      heatH,
	}

	endDate := time.Date(a.now().Year(), a.now().Month(), a.now().Day(), 0, 0, 0, 0, time.UTC)
	for endDate.Weekday() != time.Saturday {
		endDate = endDate.AddDate(0, 0, 1)
	}

	startDate := endDate.AddDate(0, 0, -(heatWeeks*daysPerWeek - 1))
	dayCounts := make([]int, heatWeeks*daysPerWeek)
	for _, c := range a.commits {
		day := time.Date(c.When.Year(), c.When.Month(), c.When.Day(), 0, 0, 0, 0, time.UTC)
		idx := int(day.Sub(startDate) / (time.Duration(hoursPerDay) * time.Hour))
		if idx >= 0 && idx < len(dayCounts) {
			dayCounts[idx]++
		}
	}

	v.Cells = make([]HeatCell, 0, len(dayCounts))
	for i, n := range dayCounts {
		col := i / daysPerWeek
		row := i % daysPerWeek
		v.Cells = append(v.Cells, HeatCell{
			X:     col * (cell + heatGap),
			Y:     row * (cell + heatGap),
			W:     cell,
			H:     cell,
			Level: heatLevel(n),
		})
	}

	v.ContribTitleY = v.HeatY + v.HeatH + heatGapY
	v.Bars = buildContributorBars(a.commits, lay.Detail.W, v.ContribTitleY+insightStartY)
	if len(v.Bars) == 0 {
		v.FooterY = v.ContribTitleY + insightStartY + insightRowH
	} else {
		v.FooterY = v.Bars[len(v.Bars)-1].NameY + insightRowH + insightFooterGap
	}

	v.Footer = fmt.Sprintf("Based on %d loaded commits", len(a.commits))

	return v
}

// heatLevel maps a day's commit count to one of the five theme steps.
func heatLevel(n int) int {
	switch {
	case n <= 0:
		return 0
	case n == heatLevelOne:
		return heatLevelOne
	case n <= heatTwoMax:
		return heatLevelTwo
	case n <= heatThreeMax:
		return heatLevelThree
	default:
		return heatLevelFour
	}
}

// buildContributorBars counts authors in the loaded history and lays out the
// top rows.
func buildContributorBars(commits []gitcli.Commit, detailW, startY int) []InsightBar {
	counts := map[string]int{}
	for _, c := range commits {
		name := c.Author
		if name == "" {
			name = "unknown"
		}

		counts[name]++
	}

	type authorCount struct {
		name  string
		count int
	}

	authors := make([]authorCount, 0, len(counts))
	for name, count := range counts {
		authors = append(authors, authorCount{name: name, count: count})
	}

	sort.Slice(authors, func(i, j int) bool {
		if authors[i].count != authors[j].count {
			return authors[i].count > authors[j].count
		}

		return authors[i].name < authors[j].name
	})

	if len(authors) > insightBars {
		authors = authors[:insightBars]
	}

	if len(authors) == 0 {
		return nil
	}

	availW := detailW - heatPadSides*heatPad
	labelW := insightLabelMax
	if availW < insightNarrowW {
		labelW = insightLabelMin
	}

	barX := heatPad + labelW + insightLabelGap
	countX := detailW - heatPad - insightCountW
	barMaxW := countX - insightLabelGap - barX
	if barMaxW < insightBarMin {
		barMaxW = insightBarMin
	}

	maxCount := authors[0].count
	bars := make([]InsightBar, 0, len(authors))
	for i, author := range authors {
		y := startY + i*insightRowH
		width := author.count * barMaxW / maxCount
		if width < 1 {
			width = 1
		}

		bars = append(bars, InsightBar{
			Name:   author.name,
			NameX:  heatPad,
			NameY:  y,
			NameW:  labelW,
			BarX:   barX,
			BarY:   y + insightBarTop,
			BarW:   width,
			BarH:   insightBarH,
			CountX: countX,
			CountY: y,
			CountW: insightCountW,
			Count:  author.count,
		})
	}

	return bars
}
