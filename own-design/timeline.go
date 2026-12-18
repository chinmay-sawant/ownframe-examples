package main

import (
	"context"
	"fmt"
	"strings"
	"time"
)

// The timeline is a scrubber for the preview. The engine has no seek call, so
// seeking is done in CSS: each animation gets a negative delay equal to the
// playhead time and, while scrubbing, is held paused on that frame.

const (
	timelineWidth = 340.0 // px; matches #tl-track in studio.html
	minLength     = 1000  // ms; shortest timeline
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
		return
	}
	s.Seeked, s.clock = 0, time.Now()
	if s.Playing { // resume from the parked frame
		s.Seeked = s.At
	}
	s.Playing, s.Paused = true, false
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
	track, ok := s.page.BoxByID("tl-track")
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
	shifted := make([]string, 0, 2)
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
		return fmt.Sprintf("transform:translateX(%.1fpx);", s.frac()*timelineWidth)
	}
	return fmt.Sprintf("animation:own-tlhead %dms linear %dms infinite normal both;", s.Length(), -s.Seeked)
}

// FillCSS animates the filled part of the track.
func (s *studio) FillCSS() string {
	switch {
	case !s.Playing:
		return ""
	case s.Paused:
		return fmt.Sprintf("transform:scaleX(%.3f);", max(0.01, s.frac()))
	}
	return fmt.Sprintf("animation:own-tlfill %dms linear %dms infinite normal both;", s.Length(), -s.Seeked)
}

// frac is the parked playhead as a share of the timeline.
func (s *studio) frac() float64 { return float64(s.playhead()) / float64(s.Length()) }

// Clock shows the playhead time when parked, and the length while it runs.
func (s *studio) Clock() string {
	if s.Playing && !s.Paused {
		return fmt.Sprintf("%.1fs loop", float64(s.Length())/1000)
	}
	return fmt.Sprintf("%.1fs / %.1fs", float64(s.playhead())/1000, float64(s.Length())/1000)
}

// TimelineText is the label of the timeline's play button.
func (s *studio) TimelineText() string {
	if s.Playing && !s.Paused {
		return "❚❚"
	}
	return "▶"
}
