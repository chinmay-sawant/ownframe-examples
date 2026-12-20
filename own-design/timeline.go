package main

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// The timeline is a scrubber for the preview. The engine has no seek call, so
// seeking is done in CSS: each animation gets a negative delay equal to the
// playhead time and, while scrubbing, is held paused on that frame.

const (
	// The strip and the panel span 90% of the window. Around the track sit the
	// controls on the left and the clock on the right; the panel keeps its
	// layer names in the same left column so the tracks line up.
	tlLead    = 164 // left of the track: Layers, back and play buttons
	tlTrail   = 96  // right of the track: the clock
	tlShare   = 0.9 // of the window width
	minTrack  = 200
	tlRows    = 5    // layer rows shown at once when the timeline is expanded
	minLength = 1000 // ms; shortest timeline

	msPerSec     = 1000 // milliseconds in a second, for the clock label
	minFillScale = 0.01 // smallest filled-track scale that stays visible
	tlLabelMinW  = 90   // bar width that leaves room for the effect names
	tlAnimCap    = 2    // shifted animations buffered per layer
	tlMinBarW    = 3    // narrowest bar still drawn on the track
)

// Length is the span of the timeline in ms: the longest animation, with its
// delay, among all layers.
func (s *studio) Length() int {
	n := minLength
	for _, l := range s.Layers {
		if l.animationCSS() != "" {
			n = max(n, l.speed()+l.DelayMS())
		}
	}
	return n
}

// The engine cannot seek a running animation, and in the real window it keeps
// each animation's clock across repaints. So the preview has two modes. While
// running, the layers use real CSS animations. While parked or scrubbed, each
// layer is drawn with the exact pose for that time as plain CSS (see pose.go),
// which updates instantly and never needs the engine to seek.

// play starts or resumes the preview.
func (s *studio) play() {
	if s.Playing && !s.Paused {
		if s.clock.IsZero() { // opened already playing
			s.clock = time.Now()
		}
		return
	}
	s.Seeked, s.clock = 0, time.Now()
	if s.Playing { // resume from the parked frame
		s.Seeked = s.At
	}
	s.Playing, s.Paused = true, false
	s.TLBase = s.Seeked
}

// playhead is the current preview time in ms.
func (s *studio) playhead() int {
	if s.Paused {
		return max(0, min(s.At, s.Length()))
	}
	if s.clock.IsZero() {
		s.clock = time.Now()
	}
	at, n := s.Seeked+int(time.Since(s.clock).Milliseconds()), s.Length()
	if at > n {
		at %= n
	}
	return at
}

// togglePlay parks on the current frame, or resumes from it.
func (s *studio) togglePlay() {
	if s.Playing && !s.Paused {
		s.At, s.Paused = s.playhead(), true
		return
	}
	s.play()
}

// seek parks the preview on a frame.
func (s *studio) seek(ctx context.Context, ms int) error {
	if s.Reduced || !s.anyAnimated() {
		return nil
	}
	s.Playing, s.Paused = true, true
	s.At = max(0, min(ms, s.Length()))
	s.page.SetData(s)
	return s.page.Redraw(ctx)
}

// seekAt maps a pointer x to the track and seeks there.
func (s *studio) seekAt(ctx context.Context, x float64) error {
	id := rowTrack(s.drag.id)
	if s.drag.id == "tl-over" { // the line across the rows: use the first row's track
		id = fmt.Sprintf("tl-r%d", s.TLOffset)
	}
	track, ok := s.page.BoxByID(id)
	if !ok || track.W <= 0 {
		return nil
	}
	f := max(0, min(1, (x-track.X)/track.W))
	return s.seek(ctx, int(f*float64(s.Length())))
}

// animationAt is animationCSS shifted to start part way through, for resuming.
func (l layer) animationAt(ms int) string {
	css := l.animationCSS()
	if css == "" || ms <= 0 {
		return css
	}
	shifted := make([]string, 0, tlAnimCap)
	for _, id := range l.animIDs() {
		p, _ := findPreset(id)
		ease := p.Ease
		if l.Ease != "" {
			ease = l.Ease
		}
		count := "infinite"
		if l.Repeat > 0 {
			count = fmt.Sprint(l.Repeat)
		}
		dir := "normal"
		if l.Alt {
			dir = "alternate"
		}
		shifted = append(shifted, fmt.Sprintf("own-%s %dms %s %dms %s %s both", p.ID, l.speed(), ease, l.DelayMS()-ms, count, dir))
	}
	return "animation:" + strings.Join(shifted, ",") + ";"
}

// TimelineOn shows the timeline when something can be previewed.
func (s *studio) TimelineOn() bool { return s.Desktop && !s.Reduced && s.anyAnimated() }

// The playhead and the filled part of the track are animated by the engine
// while running, on the same clock as the effects. Repainting the page to move
// them would reset every animated layer to its first frame on each update.

// HeadCSS places and animates the playhead.
func (s *studio) HeadCSS() string {
	switch {
	case !s.Playing:
		return ""
	case s.Paused:
		return fmt.Sprintf("transform:translateX(%.1fpx);", s.frac()*float64(s.TrackW()))
	}
	return fmt.Sprintf("animation:own-tlhead %dms linear %dms infinite normal both;", s.Length(), -s.Seeked)
}

// FillCSS animates the filled part of the track.
func (s *studio) FillCSS() string {
	switch {
	case !s.Playing:
		return ""
	case s.Paused:
		return fmt.Sprintf("transform:scaleX(%.3f);", max(minFillScale, s.frac()))
	}
	return fmt.Sprintf("animation:own-tlfill %dms linear %dms infinite normal both;", s.Length(), -s.Seeked)
}

// frac is the parked playhead as a share of the timeline.
func (s *studio) frac() float64 { return float64(s.playhead()) / float64(s.Length()) }

// Clock shows the playhead time when parked, and the length while it runs.
func (s *studio) Clock() string {
	if s.Playing && !s.Paused {
		return fmt.Sprintf("%.1fs loop", float64(s.Length())/msPerSec)
	}
	return fmt.Sprintf("%.1fs / %.1fs", float64(s.playhead())/msPerSec, float64(s.Length())/msPerSec)
}

// TimelineText is the label of the timeline's play button.
func (s *studio) TimelineText() string {
	if s.Playing && !s.Paused {
		return "❚❚"
	}
	return "▶"
}

// tlRow is one layer in the expanded timeline.
type tlRow struct {
	N, TrackW       int
	Name, Label     string
	Class, BarStyle string
	Text            string
}

// bar is where a layer's effects run on the timeline: from its delay for as
// long as it plays, to the end of the timeline if it loops forever.
func (s *studio) bar(l layer) (left, width float64, ok bool) {
	if l.animationCSS() == "" {
		return 0, 0, false
	}
	n := float64(s.Length())
	end := n
	if l.Repeat > 0 {
		end = min(n, float64(l.DelayMS()+l.Repeat*l.speed()))
	}
	left = min(float64(l.DelayMS()), n) / n * float64(s.TrackW())
	return left, max(tlMinBarW, (end-float64(l.DelayMS()))/n*float64(s.TrackW())), true
}

// TLRows lists the visible layer rows, a window into the layer list.
func (s *studio) TLRows() []tlRow {
	s.clampTL()
	var rows []tlRow
	for i := s.TLOffset; i < min(len(s.Layers), s.TLOffset+tlRows); i++ {
		l := s.Layers[i]
		r := tlRow{N: i, TrackW: s.TrackW(), Name: l.Name, Label: strings.Repeat("› ", l.Depth) + l.Name, Class: "tlrow"}
		if i == s.Selected {
			r.Class += " on"
		}
		if l.Hidden || l.Locked {
			r.Class += " dim"
		}
		if left, width, ok := s.bar(l); ok {
			r.BarStyle = fmt.Sprintf("left:%.1fpx;width:%.1fpx;", left, width)
			if width >= tlLabelMinW { // room for the effect names
				r.Text = l.ActiveNames()
			}
		} else {
			r.BarStyle = "display:none;"
		}
		rows = append(rows, r)
	}
	return rows
}

func (s *studio) clampTL() { s.TLOffset = max(0, min(s.TLOffset, len(s.Layers)-tlRows)) }

// TLRange labels the scroll position, like "1-5 of 14".
func (s *studio) TLRange() string {
	s.clampTL()
	return fmt.Sprintf("%d-%d of %d", min(len(s.Layers), s.TLOffset+1), min(len(s.Layers), s.TLOffset+tlRows), len(s.Layers))
}

// TLToggleText labels the expand button.
func (s *studio) TLToggleText() string {
	if s.TLOpen {
		return "▼ Layers"
	}
	return "▲ Layers"
}

// rowTrack names the track a pointer id belongs to: "tl-r3" and "tl-r3-bar"
// are row 3's, anything else is the main track.
func rowTrack(id string) string {
	rest, ok := strings.CutPrefix(id, "tl-r")
	if !ok {
		return "tl-track"
	}
	n, _, _ := strings.Cut(rest, "-")
	if _, err := strconv.Atoi(n); err != nil {
		return "tl-track"
	}
	return "tl-r" + n
}

// scrollTL moves the layer window by rows.
func (s *studio) scrollTL(rows int) {
	s.TLOffset += rows
	s.clampTL()
}

// wheelTL scrolls the layer rows when the pointer is over the panel.
func (s *studio) wheelTL(ctx context.Context, x, y, dy float64) (bool, error) {
	b, ok := s.page.BoxByID("tl-panel")
	if !s.TLOpen || !ok || dy == 0 || x < b.X || x > b.X+b.W || y < b.Y || y > b.Y+b.H {
		return false, nil
	}
	// The window passes the raw wheel offset: scrolling down is negative.
	step := -1
	if dy < 0 {
		step = 1
	}
	s.scrollTL(step)
	s.page.SetData(s)
	return true, s.page.Redraw(ctx)
}

// OverCSS is the playhead line drawn across all layer rows. An engine animation
// adds a changed delay to the clock it already carries, so a running animation's
// delay must never change. This one is created once, starting from TLBase (the
// time it was created at), and keeps that delay for as long as it runs.
func (s *studio) OverCSS() string {
	switch {
	case !s.Playing:
		return ""
	case s.Paused:
		return fmt.Sprintf("transform:translateX(%.1fpx);", s.frac()*float64(s.TrackW()))
	}
	return fmt.Sprintf("animation:own-tlhead %dms linear %dms infinite normal both;", s.Length(), -s.TLBase)
}

// TrackW is the width of every track, sized so the strip is 90% of the window.
func (s *studio) TrackW() int {
	w, _ := s.page.Size()
	return max(minTrack, int(float64(w)*tlShare)-tlLead-tlTrail)
}

// StripW is the width of the strip and the layers panel.
func (s *studio) StripW() int { return s.TrackW() + tlLead + tlTrail }
