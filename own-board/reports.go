//go:build !js

//nolint:mnd // layout sizes are design values, written next to what they size
package main

import (
	"fmt"
	"slices"
	"strings"
	"time"
)

// The reports are plain positioned boxes: no canvas, SVG or images.
const (
	committedColor = "#2a78d6"
	completedColor = "#008300"
	velocityShown  = 6
)

func chartCSS(b boardLayout) string {
	return fmt.Sprintf(`.tick{position:absolute;text-align:right;font-size:%[1]dpx;color:#5e6c84;line-height:%[2]dpx}
.cat{position:absolute;text-align:center;font-size:%[1]dpx;color:#5e6c84;line-height:%[2]dpx;white-space:nowrap;overflow:hidden}
.val{position:absolute;text-align:center;font-size:%[3]dpx;color:#172b4d;line-height:%[2]dpx;white-space:nowrap}
.grid{position:absolute;height:1px;background:#ebecf0}
.mark{position:absolute;border-radius:%[4]dpx %[4]dpx 0 0}
.guide{position:absolute;height:2px;background:#6b778c}
.key-box{display:inline-block;width:%[5]dpx;height:%[5]dpx;margin:0 %[6]dpx 0 %[7]dpx}
`, b.px(12), b.px(16), b.px(11), b.px(2), b.px(10), b.px(6), b.px(16))
}

// recent is the sprints shown in the velocity chart, oldest first: the latest
// finished ones, then the current sprint as the board stands now.
func (a *app) recent() []SprintRecord {
	total, done := a.points()
	list := slices.Clone(a.history[max(0, len(a.history)-velocityShown+1):])
	return append(list, SprintRecord{Number: a.sprint.Number, Committed: total, Completed: done})
}

// averageVelocity is the mean of completed points over the sprints shown.
func (a *app) averageVelocity() int {
	list := a.recent()
	sum := 0
	for _, r := range list {
		sum += r.Completed
	}
	return (sum + len(list)/2) / len(list)
}

func (a *app) points() (total, done int) {
	for _, col := range a.cols {
		for _, c := range col.Cards {
			total += c.Points
			if col.ID == doneColumn {
				done += c.Points
			}
		}
	}
	return total, done
}

// burndown is the points left at the end of each sprint day, up to now.
func (a *app) burndown(now time.Time) []int {
	total, _ := a.points()
	var out []int
	for day := a.sprint.Start; !day.After(now) && len(out) <= sprintDays; day = day.AddDate(0, 0, 1) {
		end := day.AddDate(0, 0, 1)
		left := total
		for _, col := range a.cols {
			for _, c := range col.Cards {
				if col.ID == doneColumn && c.DoneAt.Before(end) {
					left -= c.Points
				}
			}
		}
		out = append(out, left)
	}
	return out
}

// reportHeight is the height of the whole reports page, below the top bar.
func (a *app) reportHeight(b boardLayout) int {
	return b.px(72+88+16) + a.chartHeight(b) + b.px(16+workloadHeight+16+190+24)
}

func (a *app) chartHeight(b boardLayout) int {
	return max(b.px(300), min(b.px(440), b.H-b.px(navHeight+72+88+16+16+190+24)))
}

func panel(s *strings.Builder, b boardLayout, r rect, title string) {
	fmt.Fprintf(s, `<div class="panel" style="%s"></div><h2 style="left:%dpx;top:%dpx">%s</h2>`, place(r), r.X+b.px(16), r.Y+b.px(14), title)
}

// niceMax rounds up to a multiple of four steps, so the gridlines are whole.
func niceMax(v int) int {
	step := 1
	for _, s := range []int{2, 5, 10, 15, 20, 25, 50, 100, 250} {
		if step*4 >= v {
			break
		}
		step = s
	}
	return max(step*4, v)
}

// axes draws the gridlines and their labels and returns the plot area.
func axes(s *strings.Builder, b boardLayout, r rect, top int) rect {
	plot := rect{r.X + b.px(52), r.Y + b.px(72), r.W - b.px(68), r.H - b.px(108)}
	for i := range 5 {
		y := plot.Y + plot.H - plot.H*i/4
		fmt.Fprintf(s, `<div class="grid" style="left:%dpx;top:%dpx;width:%dpx"></div><div class="tick" style="%s">%d</div>`,
			plot.X, y, plot.W, place(rect{r.X, y - b.px(8), b.px(44), b.px(16)}), top*i/4)
	}
	return plot
}

func legend(s *strings.Builder, b boardLayout, r rect, items ...choice) {
	fmt.Fprintf(s, `<div class="abs muted" style="%s">`, place(rect{r.X, r.Y + b.px(40), r.W, b.px(20)}))
	for _, it := range items {
		fmt.Fprintf(s, `<span class="key-box" style="background:%s"></span>%s`, it.color, it.name)
	}
	s.WriteString(`</div>`)
}

func mark(s *strings.Builder, x, w, value, top int, plot rect, color string) int {
	h := plot.H * value / max(1, top)
	fmt.Fprintf(s, `<div class="mark" style="%s;background:%s"></div>`, place(rect{x, plot.Y + plot.H - h, w, h}), color)
	return plot.Y + plot.H - h
}

func (a *app) velocityChart(s *strings.Builder, b boardLayout, r rect) {
	panel(s, b, r, "Velocity: points per sprint")
	legend(s, b, r, choice{name: "Committed", color: committedColor}, choice{name: "Completed", color: completedColor})
	list := a.recent()
	top := 0
	for _, v := range list {
		top = max(top, v.Committed, v.Completed)
	}
	top = niceMax(top)
	plot := axes(s, b, r, top)
	group := plot.W / len(list)
	w := min(b.px(28), (group-b.px(12))/2)
	for i, v := range list {
		x := plot.X + i*group + (group-2*w-2)/2
		name := fmt.Sprintf("S%d", v.Number)
		if i == len(list)-1 {
			name += " now"
			fmt.Fprintf(s, `<div class="abs" style="%s;background:#deebff"></div>`, place(rect{plot.X + i*group + 1, plot.Y + plot.H + b.px(6), group - 2, b.px(20)}))
		}
		for j, part := range []struct {
			value int
			color string
		}{{v.Committed, committedColor}, {v.Completed, completedColor}} {
			left := x + j*(w+2)
			y := mark(s, left, w, part.value, top, plot, part.color)
			fmt.Fprintf(s, `<div class="val" style="%s">%d</div>`, place(rect{left - b.px(4), y - b.px(18), w + b.px(8), b.px(16)}), part.value)
		}
		fmt.Fprintf(s, `<div class="cat" style="%s">%s</div>`, place(rect{plot.X + i*group, plot.Y + plot.H + b.px(8), group, b.px(16)}), name)
	}
}

func (a *app) burndownChart(s *strings.Builder, b boardLayout, r rect) {
	panel(s, b, r, fmt.Sprintf("Burndown: Sprint %d", a.sprint.Number))
	legend(s, b, r, choice{name: "Points remaining", color: committedColor}, choice{name: "Ideal", color: "#6b778c"})
	total, _ := a.points()
	top := niceMax(total)
	plot := axes(s, b, r, top)
	days := sprintDays + 1
	slot := plot.W / days
	left := a.burndown(time.Now())
	every := 2
	if slot < b.px(28) {
		every = 4 // narrow days: fewer dates, so they do not run together
	}
	for i := range days {
		x := plot.X + i*slot
		if i < len(left) {
			y := mark(s, x+slot/5, slot*3/5, left[i], top, plot, committedColor)
			if i == len(left)-1 {
				fmt.Fprintf(s, `<div class="val" style="%s">%d</div>`, place(rect{x - b.px(4), y - b.px(18), slot + b.px(8), b.px(16)}), left[i])
			}
		}
		ideal := total * (sprintDays - i) / sprintDays
		fmt.Fprintf(s, `<div class="guide" style="left:%dpx;top:%dpx;width:%dpx"></div>`, x+1, plot.Y+plot.H-plot.H*ideal/max(1, top)-1, slot-2)
		if i%every == 0 {
			fmt.Fprintf(s, `<div class="cat" style="%s">%s</div>`, place(rect{x - slot/2, plot.Y + plot.H + b.px(8), 2 * slot, b.px(16)}), a.sprint.Start.AddDate(0, 0, i).Format("2 Jan"))
		}
	}
}

// breakdown draws one labelled horizontal bar per group of the sprint's issues.
func (a *app) breakdown(s *strings.Builder, b boardLayout, r rect, title string, groups []choice, group func(Card, string) string) {
	panel(s, b, r, title)
	counts := map[string]int{}
	total := 0
	for _, col := range a.cols {
		for _, c := range col.Cards {
			counts[group(c, col.ID)]++
			total++
		}
	}
	name, track := b.px(96), r.W-b.px(96+16+16+40)
	for i, g := range groups {
		y := r.Y + b.px(52+i*40)
		n := counts[g.value]
		fmt.Fprintf(s, `<div class="abs muted" style="%s">%s</div>`, place(rect{r.X + b.px(16), y + b.px(2), name, b.px(18)}), esc(g.name))
		x := r.X + b.px(16) + name
		fmt.Fprintf(s, `<div class="abs" style="%s;background:#f4f5f7"></div>`, place(rect{x, y + b.px(4), track, b.px(12)}))
		fmt.Fprintf(s, `<div class="abs" style="%s;background:%s"></div>`, place(rect{x, y + b.px(4), track * n / max(1, total), b.px(12)}), committedColor)
		fmt.Fprintf(s, `<div class="val" style="%s">%d</div>`, place(rect{x + track + b.px(8), y + b.px(2), b.px(32), b.px(16)}), n)
	}
}

// workloadHeight holds a heading and one row per team member and Unassigned.
const workloadHeight = 56 + 6*32 + 8

// workload shows each person's issues and points, done against remaining.
func (a *app) workload(s *strings.Builder, b boardLayout, r rect) {
	panel(s, b, r, fmt.Sprintf("Work by assignee: Sprint %d", a.sprint.Number))
	legend(s, b, rect{r.X + r.W - b.px(216), r.Y - b.px(26), b.px(200), r.H},
		choice{name: "Done", color: completedColor}, choice{name: "Remaining", color: committedColor})
	type load struct{ issues, open, points, done int }
	loads, most := map[string]load{}, 0
	for _, col := range a.cols {
		for _, c := range col.Cards {
			id := personOf(c.Assignee).ID
			l := loads[id]
			l.issues, l.points = l.issues+1, l.points+c.Points
			if col.ID == doneColumn {
				l.done += c.Points
			} else {
				l.open++
			}
			loads[id] = l
			most = max(most, l.points)
		}
	}
	name, value := b.px(132), b.px(176)
	track := r.W - b.px(16+16+12) - name - value
	for i, p := range team() {
		y := r.Y + b.px(48+i*32)
		l := loads[p.ID]
		fmt.Fprintf(s, `<div class="abs person" style="%s">%s<span>%s</span></div>`,
			place(rect{r.X + b.px(16), y, name, b.px(24)}), avatar(p), esc(p.Name))
		x := r.X + b.px(16) + name
		done := track * l.done / max(1, most)
		all := track * l.points / max(1, most)
		for _, bar := range []struct {
			x, w  int
			color string
		}{{x, track, "#f4f5f7"}, {x, done, completedColor}, {x + done, all - done, committedColor}} {
			fmt.Fprintf(s, `<div class="abs" style="%s;background:%s"></div>`, place(rect{bar.x, y + b.px(6), bar.w, b.px(12)}), bar.color)
		}
		fmt.Fprintf(s, `<div class="abs muted" style="%s">%d open of %d · %d/%d pts</div>`,
			place(rect{x + track + b.px(12), y + b.px(4), value, b.px(18)}), l.open, l.issues, l.done, l.points)
	}
}

// unestimated counts the issues that the point charts cannot show.
func (a *app) unestimated() (n int) {
	for _, col := range a.cols {
		for _, c := range col.Cards {
			if c.Points == 0 {
				n++
			}
		}
	}
	return n
}

func (a *app) renderReports(s *strings.Builder, b boardLayout) {
	nav := b.px(navHeight)
	x, gap := b.px(sideWidth+32), b.px(16)
	width := b.W - x - b.px(24)
	y := nav - a.reportScroll
	fmt.Fprintf(s, `<div class="crumb" style="left:%dpx;top:%dpx">Projects / OwnBoard</div><h1 style="left:%dpx;top:%dpx">Reports</h1>`, x, y+b.px(16), x, y+b.px(36))
	y += b.px(72)

	total, done := a.points()
	committed := fmt.Sprintf("points in Sprint %d", a.sprint.Number)
	if n := a.unestimated(); n > 0 {
		committed = plural(n) + " unestimated"
	}
	tiles := []struct{ name, value, note string }{
		{"Average velocity", fmt.Sprint(a.averageVelocity()), "incl. current sprint"},
		{"Committed", fmt.Sprint(total), committed},
		{"Completed", fmt.Sprint(done), fmt.Sprintf("%d%% of committed", done*100/max(1, total))},
		{"Remaining", fmt.Sprint(total - done), "points to burn"},
	}
	tw := (width - 3*gap) / 4
	for i, t := range tiles {
		fmt.Fprintf(s, `<div class="panel" style="%s;padding:%dpx %dpx"><div class="muted">%s</div><div class="big">%s</div><div class="muted">%s</div></div>`,
			place(rect{x + i*(tw+gap), y, tw, b.px(88)}), b.px(10), b.px(16), t.name, t.value, t.note)
	}
	y += b.px(88) + gap

	ch := a.chartHeight(b)
	half := (width - gap) / 2
	a.velocityChart(s, b, rect{x, y, half, ch})
	a.burndownChart(s, b, rect{x + half + gap, y, half, ch})
	y += ch + gap

	a.workload(s, b, rect{x, y, width, b.px(workloadHeight)})
	y += b.px(workloadHeight) + gap

	third := (width - 2*gap) / 3
	a.breakdown(s, b, rect{x, y, third, b.px(190)}, "Issues by status", a.statusChoices(), func(_ Card, col string) string { return col })
	a.breakdown(s, b, rect{x + third + gap, y, third, b.px(190)}, "Issues by type", types(), func(c Card, _ string) string { return c.Type })
	a.breakdown(s, b, rect{x + 2*(third+gap), y, third, b.px(190)}, "Issues by priority", priorities(), func(c Card, _ string) string { return fmt.Sprint(c.Priority) })

	if view, page := b.H-nav, a.reportHeight(b); page > view {
		th := view * view / page
		fmt.Fprintf(s, `<div class="thumb" style="left:%dpx;top:%dpx;height:%dpx"></div>`, b.W-b.px(8), nav+(view-th)*a.reportScroll/(page-view), th)
	}
}
