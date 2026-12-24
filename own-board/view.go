//go:build !js

//nolint:mnd // layout sizes are design values, written next to what they size
package main

import (
	"fmt"
	"html"
	"io"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

type choice struct{ value, name, color string }

func types() []choice {
	return []choice{{"story", "Story", "#36873b"}, {"task", "Task", "#1b7fbd"}, {"bug", "Bug", "#d1352b"}}
}

func priorities() []choice {
	return []choice{{"1", "Low", "#2684ff"}, {"2", "Medium", "#e27c00"}, {"3", "High", "#d1352b"}}
}

func typeOf(value string) choice {
	i := slices.IndexFunc(types(), func(c choice) bool { return c.value == value })
	return types()[max(i, 0)]
}

func pointChoices() []int { return []int{0, 1, 2, 3, 5, 8, 13} }

func esc(s string) string { return html.EscapeString(s) }

func plural(n int) string {
	if n == 1 {
		return "1 issue"
	}
	return fmt.Sprintf("%d issues", n)
}

// css scales every "Npx" written as N~ with the window.
func css(b boardLayout) string {
	parts := strings.Split(baseCSS, "~")
	var out strings.Builder
	for i, part := range parts {
		if i == len(parts)-1 {
			out.WriteString(part)
			break
		}
		j := len(part)
		for j > 0 && part[j-1] >= '0' && part[j-1] <= '9' {
			j--
		}
		n, _ := strconv.Atoi(part[j:])
		fmt.Fprintf(&out, "%s%dpx", part[:j], b.px(n))
	}
	return out.String()
}

// The fields are styled by class: the engine lets its own input style beat a
// tag selector.
const baseCSS = `
*{box-sizing:border-box}
body{margin:0;font:14~ sans-serif;color:#172b4d;background:#fff;overflow:hidden}
.app{position:relative;overflow:hidden;user-select:none;background:#fff}
button{font:14~ sans-serif;margin:0;padding:0;border:0;background:transparent;color:#172b4d;cursor:pointer;min-width:0;min-height:0}
.abs{position:absolute;overflow:hidden}
.nav{position:absolute;left:0;top:0;display:flex;align-items:center;gap:16~;padding:0 16~;border-bottom:1px solid #dfe1e6;background:#fff}
.logo{width:24~;height:24~;border-radius:3~;background:#0052cc;color:#fff;font-weight:bold;display:flex;align-items:center;justify-content:center}
.brand{font-weight:bold;font-size:16~;color:#253858}
.spacer{flex:1}
.primary{height:32~;padding:0 12~;border-radius:3~;background:#0052cc;color:#fff;font-weight:bold;display:flex;align-items:center;justify-content:center;flex:none}
.primary:hover{background:#0065ff}
.danger{height:32~;padding:0 12~;border-radius:3~;background:#de350b;color:#fff;font-weight:bold;display:flex;align-items:center;justify-content:center;flex:none}
.subtle{height:32~;padding:0 12~;border-radius:3~;background:#f4f5f7;display:flex;align-items:center;justify-content:center;flex:none}
.subtle:hover{background:#ebecf0}
.subtle.on{background:#deebff;color:#0052cc}
.side{position:absolute;left:0;background:#fafbfc;border-right:1px solid #dfe1e6;padding:16~ 12~}
.project{display:flex;align-items:center;gap:12~;margin-bottom:20~;padding:0 4~}
.avatar{width:32~;height:32~;border-radius:3~;background:#6554c0;color:#fff;font-weight:bold;display:flex;align-items:center;justify-content:center}
.project b{display:block;font-size:14~;line-height:18~}
.muted{color:#5e6c84;font-size:12~;line-height:16~}
.item{width:100%;height:36~;padding:0 12~;border-radius:3~;display:flex;align-items:center;margin-bottom:2~;color:#42526e}
.item:hover{background:#ebecf0}
.item.on{background:#deebff;color:#0052cc;font-weight:bold}
.crumb{position:absolute;color:#5e6c84;font-size:13~;line-height:18~}
h1{position:absolute;margin:0;font-size:22~;line-height:28~;white-space:nowrap}
.col{position:absolute;border-radius:3~;background:#f4f5f7}
.col.over{background:#e9f2ff}
.col-head{position:absolute;display:flex;align-items:center;gap:8~;padding:0 12~;font-size:12~;font-weight:bold;color:#5e6c84;white-space:nowrap}
.card{position:absolute;overflow:hidden;border-radius:3~;background:#fff;border:1px solid #dfe1e6;box-shadow:0 1px 2px rgba(9,30,66,.2);padding:10~ 12~;cursor:pointer}
.card:hover{background:#f7f8fa}
.t{height:20~;line-height:20~;font-size:14~;white-space:nowrap;overflow:hidden}
.tags{margin-top:8~;height:18~;display:flex}
.tag{height:18~;padding:0 6~;border-radius:2~;background:#eae6ff;color:#403294;font-size:11~;font-weight:bold;display:flex;align-items:center}
.meta{margin-top:8~;height:20~;display:flex;align-items:center;gap:6~;font-size:12~;color:#5e6c84;white-space:nowrap;overflow:hidden}
.type{width:16~;height:16~;border-radius:2~;color:#fff;font-size:10~;font-weight:bold;display:flex;align-items:center;justify-content:center;flex:none}
.key{font-weight:bold}
.key.done{text-decoration:line-through}
.field.title{white-space:normal}
.who{width:20~;height:20~;border-radius:3~;color:#fff;font-size:10~;font-weight:bold;display:flex;align-items:center;justify-content:center;flex:none}
.who.nobody{color:#5e6c84}
.face{width:30~;height:30~;border-radius:3~;border:2px solid #fff;display:flex;align-items:center;justify-content:center;flex:none}
.face:hover{background:#ebecf0}
.face.on{border-color:#0052cc;background:#deebff}
.person{display:flex;align-items:center;gap:8~;font-size:12~;white-space:nowrap}
.menu{position:absolute;overflow:hidden;background:#fff;border:1px solid #dfe1e6;border-radius:3~;box-shadow:0 8~ 20~ rgba(9,30,66,.25);padding:4~ 0}
.mitem{display:flex;align-items:center;width:100%;height:28~;padding:0 12~;font-size:13~;white-space:nowrap}
.mitem:hover{background:#ebecf0}
.mitem.on{background:#deebff;color:#0052cc;font-weight:bold}
.mitem.red{color:#de350b}
.head{display:flex;align-items:center;gap:8~}
.points{min-width:24~;height:18~;padding:0 6~;border-radius:2~;background:#dfe1e6;color:#172b4d;font-weight:bold;display:flex;align-items:center;justify-content:center}
.ghost{position:absolute;border-radius:3~;border:2px dashed #4c9aff;background:#deebff}
.lift{box-shadow:0 8~ 20~ rgba(9,30,66,.3);border-color:#4c9aff}
.thumb{position:absolute;width:4~;border-radius:2~;background:#c1c7d0}
.empty{position:absolute;text-align:center;color:#7a869a;font-size:13~}
.add{position:absolute;height:32~;border-radius:3~;text-align:left;padding:0 8~;color:#5e6c84;display:flex;align-items:center}
.add:hover{background:#ebecf0;color:#172b4d}
.scrim{position:absolute;left:0;top:0;background:rgba(9,30,66,.55)}
.modal{position:absolute;overflow:hidden;background:#fff;border-radius:3~;box-shadow:0 8~ 32~ rgba(9,30,66,.4)}
.modal-head{height:56~;padding:0 24~;display:flex;align-items:center;justify-content:space-between;font-size:20~;font-weight:bold}
.x{width:32~;height:32~;border-radius:3~;font-size:20~;color:#5e6c84;display:flex;align-items:center;justify-content:center}
.x:hover{background:#ebecf0}
.modal-body{padding:0 24~}
.modal-foot{position:absolute;display:flex;align-items:center;gap:8~;justify-content:flex-end;border-top:1px solid #dfe1e6;padding:0 24~}
label{display:block;font-size:12~;font-weight:bold;color:#5e6c84;line-height:16~;margin:12~ 0 4~}
.field{display:block;width:100%;font-size:14~;line-height:20~;color:#172b4d;background:#fafbfc;border:2px solid #dfe1e6;border-radius:3~;padding:6~ 8~;outline:none;min-width:0;min-height:0;overflow:hidden}
.field:focus{outline:none;background:#fff;border-color:#4c9aff}
.field.line{height:36~;white-space:nowrap}
.field.bad{border-color:#de350b}
.error{color:#de350b;font-size:12~;line-height:16~;margin-top:4~}
.wrap{display:flex;flex-wrap:wrap;gap:4~}
.opt{height:28~;padding:0 10~;border-radius:3~;background:#f4f5f7;border:1px solid #f4f5f7;display:flex;align-items:center;gap:6~;font-size:13~}
.opt.on{background:#deebff;border-color:#0052cc;color:#0052cc;font-weight:bold}
.say{font-size:14~;line-height:22~;margin-bottom:8~}
.panel{position:absolute;overflow:hidden;background:#fff;border:1px solid #dfe1e6;border-radius:3~}
h2{position:absolute;margin:0;font-size:14~;line-height:20~;white-space:nowrap}
.big{font-size:28~;line-height:34~;font-weight:bold}
`

// render writes the page. User text is escaped with esc.
func (a *app) render(w io.Writer, _ any) error {
	b := a.layout()
	var s strings.Builder
	fmt.Fprintf(&s, `<!doctype html><style>%s%s</style><div class="app" style="width:%dpx;height:%dpx">`, css(b), chartCSS(b), b.W, b.H)
	if a.view == viewReports {
		a.renderReports(&s, b)
	} else {
		a.renderBoardHead(&s, b)
		for i := range b.cols {
			a.renderColumn(&s, b, i)
		}
		a.renderLifted(&s, b)
	}
	a.renderFrame(&s, b)
	a.renderDialog(&s, b)
	a.renderMenu(&s, b)
	s.WriteString(`</div>`)
	_, err := io.WriteString(w, s.String())
	return err
}

func on(active bool) string {
	if active {
		return " on"
	}
	return ""
}

func place(r rect) string {
	return fmt.Sprintf("left:%dpx;top:%dpx;width:%dpx;height:%dpx", r.X, r.Y, r.W, r.H)
}

// renderFrame draws the top bar and the sidebar, over the page content.
func (a *app) renderFrame(s *strings.Builder, b boardLayout) {
	nav := b.px(navHeight)
	fmt.Fprintf(s, `<div id="nav" class="nav" style="width:%dpx;height:%dpx"><div class="logo">O</div><div class="brand">OwnBoard</div><button id="create" class="primary">Create</button><div class="spacer"></div>`, b.W, nav)
	fmt.Fprintf(s, `<input id="search" class="field line" style="width:%dpx" type="text" placeholder="Search  ( / )" aria-label="Search issues"></div>`, b.px(240))
	fmt.Fprintf(s, `<div id="side" class="side" style="%s"><div class="project"><div class="avatar">OB</div><div><b>OwnBoard</b><div class="muted">Software project</div></div></div>`,
		place(rect{0, nav, b.px(sideWidth), b.H - nav}))
	fmt.Fprintf(s, `<button id="nav-board" class="item%s">Board</button><button id="nav-reports" class="item%s">Reports</button>`, on(a.view == viewBoard), on(a.view == viewReports))
	if a.status != "" {
		fmt.Fprintf(s, `<div class="error">%s</div>`, esc(a.status))
	}
	s.WriteString(`</div>`)
}

func (a *app) sprintDates() string {
	left := max(0, int(time.Until(a.sprint.End).Hours()/24+0.99))
	return fmt.Sprintf("%s – %s · %d days remaining", a.sprint.Start.Format("2 Jan"), a.sprint.End.Format("2 Jan"), left)
}

func (a *app) renderBoardHead(s *strings.Builder, b boardLayout) {
	x, nav := b.px(sideWidth+32), b.px(navHeight)
	fmt.Fprintf(s, `<div class="crumb" style="left:%dpx;top:%dpx">Projects / OwnBoard</div><h1 style="left:%dpx;top:%dpx">Sprint %d board</h1>`, x, nav+b.px(16), x, nav+b.px(36), a.sprint.Number)
	fmt.Fprintf(s, `<div class="abs" style="%s;display:flex;align-items:center;justify-content:flex-end;gap:%dpx"><span class="muted">%s</span><button id="complete" class="subtle">Complete sprint</button></div>`,
		place(rect{b.W - b.px(24+420), nav + b.px(34), b.px(420), b.px(32)}), b.px(16), a.sprintDates())
	a.renderFilters(s, b, rect{x, nav + b.px(78), b.W - x - b.px(24), b.px(32)})
}

// renderFilters draws the assignee toggles and the type and priority lists.
func (a *app) renderFilters(s *strings.Builder, b boardLayout, r rect) {
	fmt.Fprintf(s, `<div class="abs" style="%s;display:flex;align-items:center;gap:%dpx">`, place(r), b.px(2))
	for _, p := range team() {
		fmt.Fprintf(s, `<button id="who-%s" class="face%s" aria-label="%s" aria-pressed="%t">%s</button>`,
			p.ID, on(a.who[p.ID]), esc(p.Name), a.who[p.ID], avatar(p))
	}
	kind, prio := "All", "All"
	if a.kind != "" {
		kind = typeOf(a.kind).name
	}
	if a.prio > 0 {
		prio = priorities()[a.prio-1].name
	}
	fmt.Fprintf(s, `<div style="width:%dpx;flex:none"></div><button id="f-type" class="subtle%s">Type: %s</button>`, b.px(10), on(a.kind != ""), kind)
	fmt.Fprintf(s, `<div style="width:%dpx;flex:none"></div><button id="f-prio" class="subtle%s">Priority: %s</button>`, b.px(4), on(a.prio > 0), prio)
	if a.filtered() {
		fmt.Fprintf(s, `<div style="width:%dpx;flex:none"></div><button id="clear" class="subtle">Clear filters</button>`, b.px(4))
	}
	s.WriteString(`</div>`)
}

// clip shortens s to n characters. Text is cut here because OwnFrame did not
// draw an ellipsis for it.
func clip(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return strings.TrimSpace(string(r[:n-1])) + "…"
	}
	return s
}

func typeBadge(value string) string {
	t := typeOf(value)
	return fmt.Sprintf(`<span class="type" style="background:%s">%s</span>`, t.color, t.name[:1])
}

func (a *app) cardHTML(s *strings.Builder, box cardBox, id, class, style string, done bool) {
	c := box.Card
	if id != "" {
		id = ` id="` + esc(id) + `"`
	}
	fmt.Fprintf(s, `<div%s class="card%s" style="%s">`, id, class, style)
	for _, line := range box.Title {
		fmt.Fprintf(s, `<div class="t">%s</div>`, esc(clip(line, box.chars)))
	}
	if c.Label != "" {
		fmt.Fprintf(s, `<div class="tags"><span class="tag">%s</span></div>`, esc(clip(strings.ToUpper(c.Label), max(8, box.chars-6))))
	}
	struck := ""
	if done {
		struck = " done"
	}
	fmt.Fprintf(s, `<div class="meta">%s<span class="key%s">%s</span>`, typeBadge(c.Type), struck, key(c))
	if i := c.Priority - 1; i >= 0 && i < len(priorities()) {
		p := priorities()[i]
		fmt.Fprintf(s, `<span style="color:%s">%s</span>`, p.color, p.name)
	}
	s.WriteString(`<span class="spacer"></span>`)
	if c.Points > 0 {
		fmt.Fprintf(s, `<span class="points">%d</span>`, c.Points)
	}
	fmt.Fprintf(s, `%s</div></div>`, avatar(personOf(c.Assignee)))
}

// renderColumn draws the body before the header and footer, so a card scrolled
// past an edge never takes their clicks.
func (a *app) renderColumn(s *strings.Builder, b boardLayout, i int) {
	c := b.cols[i]
	col := a.cols[i]
	cls := "col"
	if a.drag != nil && a.drag.moved && a.drag.toCol == i {
		cls += " over"
	}
	fmt.Fprintf(s, `<div class="%s" style="%s"></div><div class="abs" style="%s">`, cls, place(c.rect), place(c.Body))
	pad, width := b.px(8), c.W-b.px(16)
	for _, box := range c.Cards {
		top := box.Y - c.Scroll
		if top+box.H < 0 || top > c.Body.H {
			continue
		}
		a.cardHTML(s, box, "card-"+box.Card.ID, "", place(rect{pad, top, width, box.H}), col.ID == doneColumn)
	}
	if c.Gap >= 0 {
		fmt.Fprintf(s, `<div class="ghost" style="%s"></div>`, place(rect{pad, c.GapY - c.Scroll, width, a.drag.h}))
	}
	if len(c.Cards) == 0 && c.Gap < 0 {
		msg := "No issues"
		if a.filtered() && c.Total > 0 {
			msg = "No matching issues"
		}
		fmt.Fprintf(s, `<div class="empty" style="%s">%s</div>`, place(rect{pad, b.px(24), width, b.px(20)}), msg)
	}
	if c.MaxScroll > 0 {
		th := max(b.px(32), c.Body.H*c.Body.H/c.Content)
		ty := (c.Body.H - th) * c.Scroll / c.MaxScroll
		fmt.Fprintf(s, `<div class="thumb" style="left:%dpx;top:%dpx;height:%dpx"></div>`, c.W-b.px(6), ty, th)
	}
	s.WriteString(`</div>`)

	count := plural(c.Total)
	if a.filtered() {
		count = fmt.Sprintf("%d of %d", c.Matching, c.Total)
	}
	points := 0
	for _, card := range col.Cards {
		points += card.Points
	}
	fmt.Fprintf(s, `<div class="col-head" style="%s"><span>%s</span><span>%s</span><div class="spacer"></div><span class="points">%d</span></div>`,
		place(rect{c.X, c.Y, c.W, b.px(columnHead)}), esc(strings.ToUpper(col.Title)), count, points)
	fmt.Fprintf(s, `<button id="add-%s" class="add" style="%s">+ Create issue</button>`,
		esc(col.ID), place(rect{c.X + pad, c.Body.Y + c.Body.H + b.px(6), width, b.px(32)}))
}

func (a *app) renderLifted(s *strings.Builder, b boardLayout) {
	d := a.drag
	if d == nil || !d.moved || a.ghost {
		return
	}
	c, col, ok := a.findCard(d.id)
	if !ok {
		return
	}
	box := b.card(c, b.lineChars(d.w))
	a.cardHTML(s, box, "", " lift", place(rect{int(d.x - d.grabX), int(d.y - d.grabY), d.w, d.h}), a.cols[col].ID == doneColumn)
}

// modal opens a centred dialog and returns its box. The title is HTML. The
// caller writes the body and then closes it with foot.
func modal(s *strings.Builder, b boardLayout, title string, width, height int) rect {
	r := rect{W: min(b.px(width), b.W-b.px(32)), H: min(b.px(height), b.H-b.px(16))}
	r.X, r.Y = (b.W-r.W)/2, (b.H-r.H)/2
	fmt.Fprintf(s, `<div id="scrim" class="scrim" style="width:%dpx;height:%dpx"></div><div id="modal" class="modal" style="%s"><div class="modal-head"><span class="head">%s</span><button id="dialog-x" class="x" aria-label="Close">×</button></div>`,
		b.W, b.H, place(r), title)
	return r
}

// foot is a sibling of the dialog body, so it stays at the bottom edge.
func foot(s *strings.Builder, b boardLayout, r rect, buttons string) {
	fmt.Fprintf(s, `</div></div><div class="modal-foot" style="%s">%s</div>`, place(rect{r.X, r.Y + r.H - b.px(56), r.W, b.px(56)}), buttons)
}

func options(s *strings.Builder, label, prefix string, list []choice, current string) {
	fmt.Fprintf(s, `<label>%s</label><div class="wrap">`, label)
	for _, c := range list {
		dot := ""
		if prefix == "set-type-" {
			dot = typeBadge(c.value)
		}
		fmt.Fprintf(s, `<button id="%s%s" class="opt%s">%s%s</button>`, prefix, esc(c.value), on(c.value == current), dot, esc(c.name))
	}
	s.WriteString(`</div>`)
}

func (a *app) statusChoices() []choice {
	out := make([]choice, len(a.cols))
	for i, col := range a.cols {
		out[i] = choice{value: col.ID, name: col.Title}
	}
	return out
}

func pointOptions() []choice {
	var out []choice
	for _, p := range pointChoices() {
		name := strconv.Itoa(p)
		if p == 0 {
			name = "None"
		}
		out = append(out, choice{value: strconv.Itoa(p), name: name})
	}
	return out
}

func (a *app) renderDialog(s *strings.Builder, b boardLayout) {
	switch a.dialog {
	case dialogCreate:
		a.renderCreate(s, b)
	case dialogIssue:
		a.renderIssue(s, b)
	case dialogDelete:
		c, _, ok := a.findCard(a.editing)
		if !ok {
			return
		}
		r := modal(s, b, "Delete "+key(c)+"?", 440, 220)
		fmt.Fprintf(s, `<div class="modal-body"><div class="say">“%s” will be removed for good. This cannot be undone.</div>`, esc(clip(c.Title, 60)))
		foot(s, b, r, `<button id="keep" class="subtle">Cancel</button><button id="del-ok" class="danger">Delete</button>`)
	case dialogSprint:
		a.renderComplete(s, b)
	}
}

// peopleOptions is the assignee picker.
func peopleOptions(s *strings.Builder, current string) {
	s.WriteString(`<label>Assignee</label><div class="wrap">`)
	current = personOf(current).ID
	for _, p := range team() {
		fmt.Fprintf(s, `<button id="set-who-%s" class="opt%s">%s%s</button>`, p.ID, on(p.ID == current), avatar(p), esc(p.Name))
	}
	s.WriteString(`</div>`)
}

// columns opens the two halves of the Create and issue dialogs and returns the
// width of the left one and the height for its description field.
func columns(s *strings.Builder, b boardLayout, r rect) (left, area int) {
	left = r.W * 55 / 100
	fmt.Fprintf(s, `<div class="modal-body" style="width:%dpx">`, left)
	return left, r.H - b.px(250)
}

// fields writes the right half: everything about an issue that is picked.
func (a *app) fields(s *strings.Builder, b boardLayout, r rect, left int, c Card, column, labelID string) {
	fmt.Fprintf(s, `<div class="abs" style="%s">`, place(rect{left, b.px(56), r.W - left - b.px(24), r.H - b.px(112)}))
	options(s, "Status", "set-col-", a.statusChoices(), column)
	options(s, "Issue type", "set-type-", types(), c.Type)
	options(s, "Priority", "set-prio-", priorities(), strconv.Itoa(c.Priority))
	options(s, "Story points", "set-points-", pointOptions(), strconv.Itoa(c.Points))
	peopleOptions(s, c.Assignee)
	// The values are in the markup: in a window a redraw inside a handler waits
	// for the next frame, so a new field is not there yet for SetFormValue.
	fmt.Fprintf(s, `<label>Label</label><input id="%s" class="field line" type="text" aria-label="Label" value="%s">`, labelID, esc(c.Label))
}

func (a *app) renderCreate(s *strings.Builder, b boardLayout) {
	r := modal(s, b, "Create issue", 920, 600)
	left, area := columns(s, b, r)
	bad := ""
	if a.invalid {
		bad = " bad"
	}
	fmt.Fprintf(s, `<label>Summary *</label><input id="c-title" class="field line%s" type="text" placeholder="What needs doing?" aria-label="Summary">`, bad)
	if a.invalid {
		s.WriteString(`<div class="error">Enter a summary for the issue.</div>`)
	}
	fmt.Fprintf(s, `<label>Description</label><textarea id="c-desc" class="field" style="height:%dpx" placeholder="Add a description" aria-label="Description"></textarea></div>`, area)
	a.fields(s, b, r, left, a.draft, a.draftCol, "c-label")
	foot(s, b, r, `<button id="cancel" class="subtle">Cancel</button><button id="create-ok" class="primary">Create</button>`)
}

func (a *app) renderIssue(s *strings.Builder, b boardLayout) {
	c, col, ok := a.findCard(a.editing)
	if !ok {
		return
	}
	r := modal(s, b, typeBadge(c.Type)+"<span>"+key(c)+"</span>", 920, 600)
	left, area := columns(s, b, r)
	// The summary wraps onto up to three lines, so a long one can be read.
	more := b.px(20 * min(2, max(0, utf8.RuneCountInString(c.Title)-1)/50))
	fmt.Fprintf(s, `<label>Summary</label><textarea id="f-title" class="field title" style="height:%dpx" aria-label="Summary">%s</textarea><label>Description</label><textarea id="f-desc" class="field" style="height:%dpx" placeholder="Add a description" aria-label="Description">%s</textarea>`,
		b.px(36)+more, esc(c.Title), area-more, esc(c.Description))
	fmt.Fprintf(s, `<div class="muted" style="margin-top:%dpx">Created %s · updated %s · changes save as you type</div></div>`,
		b.px(10), c.Created.Format("2 Jan 2006"), c.Updated.Format("2 Jan 15:04"))
	a.fields(s, b, r, left, c, a.cols[col].ID, "f-label")
	foot(s, b, r, `<button id="del" class="subtle">Delete issue</button><div class="spacer"></div><button id="close" class="primary">Done</button>`)
}

func (a *app) renderComplete(s *strings.Builder, b boardLayout) {
	done, open, donePoints, openPoints := 0, 0, 0, 0
	for _, col := range a.cols {
		for _, c := range col.Cards {
			if col.ID == doneColumn {
				done, donePoints = done+1, donePoints+c.Points
			} else {
				open, openPoints = open+1, openPoints+c.Points
			}
		}
	}
	r := modal(s, b, fmt.Sprintf("Complete Sprint %d", a.sprint.Number), 480, 280)
	if done+open == 0 {
		s.WriteString(`<div class="modal-body"><div class="say">This sprint has no issues. Create one before completing it.</div>`)
		foot(s, b, r, `<button id="cancel" class="primary">Close</button>`)
		return
	}
	note := "The sprint is added to the velocity report."
	if done == 0 {
		note = "<b>Nothing is done yet.</b> The sprint is recorded with a velocity of 0."
	}
	fmt.Fprintf(s, `<div class="modal-body"><div class="say"><b>%s</b> completed, worth %d points.</div><div class="say"><b>%s</b> still open, worth %d points. They move to Sprint %d.</div><div class="say">%s</div>`,
		plural(done), donePoints, plural(open), openPoints, a.sprint.Number+1, note)
	foot(s, b, r, `<button id="cancel" class="subtle">Cancel</button><button id="complete-ok" class="primary">Complete sprint</button>`)
}
