//go:build !js

package main

import (
	"context"
	"fmt"
	"strings"
)

const (
	defaultSpeed = 1200
	speedStep    = 200
	minSpeed     = 200
	maxSpeed     = 4000
	cornerStep   = 4
)

// presets run roughly most-used first (entrances, then attention seekers, then exits).
// preset is one ready-made animation. The keyframes live in studio.html for
// the live preview and in animationSheet for the exported document.
type preset struct{ ID, Label, Frames, Ease string }

var presets = []preset{
	{"fade", "Fade in", "0%{opacity:0}100%{opacity:1}", "ease-out"},
	{"fadeup", "Fade up", "0%{opacity:0;transform:translateY(24px)}100%{opacity:1;transform:translateY(0px)}", "ease-out"},
	{"slide", "Slide in left", "0%{transform:translateX(-40px);opacity:0}100%{transform:translateX(0px);opacity:1}", "ease-out"},
	{"slideright", "Slide in right", "0%{transform:translateX(40px);opacity:0}100%{transform:translateX(0px);opacity:1}", "ease-out"},
	{"slideup", "Slide up", "0%{transform:translateY(40px);opacity:0}100%{transform:translateY(0px);opacity:1}", "ease-out"},
	{"slidedown", "Slide down", "0%{transform:translateY(-40px);opacity:0}100%{transform:translateY(0px);opacity:1}", "ease-out"},
	{"zoomin", "Zoom in", "0%{transform:scale(0.2);opacity:0}100%{transform:scale(1);opacity:1}", "ease-out"},
	{"pop", "Pop", "0%{transform:scale(0.6)}70%{transform:scale(1.1)}100%{transform:scale(1)}", "ease-out"},
	{"pulse", "Pulse", "0%{opacity:1}50%{opacity:0.35}100%{opacity:1}", "ease-in-out"},
	{"bounce", "Bounce", "0%{transform:translateY(0px)}40%{transform:translateY(-24px)}70%{transform:translateY(0px)}85%{transform:translateY(-6px)}100%{transform:translateY(0px)}", "ease-out"},
	{"float", "Float", "0%{transform:translateY(0px)}50%{transform:translateY(-12px)}100%{transform:translateY(0px)}", "ease-in-out"},
	{"spin", "Spin", "0%{transform:rotate(0deg)}100%{transform:rotate(360deg)}", "linear"},
	{"shake", "Shake", "0%{transform:translateX(0px)}25%{transform:translateX(-8px)}75%{transform:translateX(8px)}100%{transform:translateX(0px)}", "ease-in-out"},
	{"heartbeat", "Heartbeat", "0%{transform:scale(1)}14%{transform:scale(1.2)}28%{transform:scale(1)}42%{transform:scale(1.2)}70%{transform:scale(1)}100%{transform:scale(1)}", "ease-in-out"},
	{"blink", "Blink", "0%{opacity:1}49%{opacity:1}50%{opacity:0}100%{opacity:0}", "linear"},
	{"flash", "Flash", "0%{opacity:1}25%{opacity:0}50%{opacity:1}75%{opacity:0}100%{opacity:1}", "linear"},
	{"wobble", "Wobble", "0%{transform:translateX(0px) rotate(0deg)}15%{transform:translateX(-20px) rotate(-5deg)}30%{transform:translateX(14px) rotate(3deg)}45%{transform:translateX(-10px) rotate(-3deg)}60%{transform:translateX(6px) rotate(2deg)}75%{transform:translateX(-3px) rotate(-1deg)}100%{transform:translateX(0px) rotate(0deg)}", "ease-in-out"},
	{"swing", "Swing", "0%{transform:rotate(0deg)}20%{transform:rotate(15deg)}40%{transform:rotate(-10deg)}60%{transform:rotate(5deg)}80%{transform:rotate(-5deg)}100%{transform:rotate(0deg)}", "ease-in-out"},
	{"tada", "Tada", "0%{transform:scale(1) rotate(0deg)}10%{transform:scale(0.9) rotate(-3deg)}30%{transform:scale(1.1) rotate(3deg)}50%{transform:scale(1.1) rotate(-3deg)}70%{transform:scale(1.1) rotate(3deg)}100%{transform:scale(1) rotate(0deg)}", "ease-in-out"},
	{"rubber", "Rubber band", "0%{transform:scale(1)}30%{transform:scale(1.25)}40%{transform:scale(0.75)}60%{transform:scale(1.15)}80%{transform:scale(0.95)}100%{transform:scale(1)}", "ease-out"},
	{"zoomout", "Zoom out", "0%{transform:scale(1);opacity:1}100%{transform:scale(0.2);opacity:0}", "ease-in"},
	{"fadeout", "Fade out", "0%{opacity:1}100%{opacity:0}", "ease-in"},
}

func findPreset(id string) (preset, bool) {
	for _, p := range presets {
		if p.ID == id {
			return p, true
		}
	}
	return preset{}, false
}

func (l layer) speed() int {
	if l.Speed < minSpeed || l.Speed > maxSpeed {
		return defaultSpeed
	}
	return l.Speed
}

// animationCSS is the animation shorthand for a layer, or "" when it has none.
func (l layer) animationCSS() string {
	p, ok := findPreset(l.Anim)
	if !ok {
		return ""
	}
	count := "infinite"
	if l.Once {
		count = "1"
	}
	return fmt.Sprintf("animation:own-%s %dms %s 0s %s both;", p.ID, l.speed(), p.Ease, count)
}

// animationSheet writes the keyframes the exported document needs.
func animationSheet(used map[string]bool) string {
	var b strings.Builder
	for _, p := range presets {
		if used[p.ID] {
			fmt.Fprintf(&b, "@keyframes own-%s{%s}\n", p.ID, p.Frames)
		}
	}
	return b.String()
}

func keyframeCSS() string {
	var b strings.Builder
	for _, p := range presets {
		fmt.Fprintf(&b, "@keyframes own-%s{%s}\n", p.ID, p.Frames)
	}
	return b.String()
}

type motionRow struct{ ID, Label, Class string }

const animRows = 8

func (s *studio) allPresets() []motionRow {
	rows := []motionRow{{"anim-none", "None", ""}}
	for _, p := range presets {
		rows = append(rows, motionRow{"anim-" + p.ID, p.Label, ""})
	}
	for i := range rows {
		if rows[i].ID == "anim-"+s.Active().Anim || (s.Active().Anim == "" && rows[i].ID == "anim-none") {
			rows[i].Class = "on"
		}
	}
	return rows
}

// Presets returns the visible window of the preset list.
func (s *studio) Presets() []motionRow {
	all := s.allPresets()
	s.AnimOffset = max(0, min(s.AnimOffset, len(all)-animRows))
	return all[s.AnimOffset : s.AnimOffset+animRows]
}
func (s *studio) AnimInfo() string {
	n := len(presets) + 1
	return fmt.Sprintf("%d–%d of %d · scroll", s.AnimOffset+1, min(n, s.AnimOffset+animRows), n)
}

// scrollAnims moves the preset window by rows, clamped to the list.
func (s *studio) scrollAnims(rows int) {
	s.AnimOffset = max(0, min(s.AnimOffset+rows, len(presets)+1-animRows))
}

// wheel scrolls the preset list when the pointer is over it.
func (s *studio) wheel(_ context.Context, x, y, _, dy float64) (bool, error) {
	if !s.MotionPanel() || dy == 0 {
		return false, nil
	}
	b, ok := s.page.BoxByID("anims")
	if !ok || x < b.X || x > b.X+b.W || y < b.Y || y > b.Y+b.H {
		return false, nil
	}
	step := 1
	if dy < 0 {
		step = -1
	}
	s.scrollAnims(step)
	s.page.SetData(s)
	return true, nil
}

func (l layer) SpeedMS() int { return l.speed() }

// setExtra replaces one declaration in the free-form extra CSS.
func (l *layer) setExtra(name, value string) {
	var keep []string
	for _, d := range strings.Split(l.Extra, ";") {
		if k, _, _ := strings.Cut(d, ":"); strings.TrimSpace(d) != "" && strings.ToLower(strings.TrimSpace(k)) != name {
			keep = append(keep, strings.TrimSpace(d))
		}
	}
	if value != "" {
		keep = append(keep, name+":"+value)
	}
	l.Extra = ""
	if len(keep) > 0 {
		l.Extra = strings.Join(keep, ";") + ";"
	}
}

// effect applies an Effects-tab button to a layer. It reports false for an
// id it does not own.
func (l *layer) effect(id string) bool {
	switch id {
	case "anim-none":
		l.Anim = ""
	case "speed-dec":
		l.Speed = max(minSpeed, l.speed()-speedStep)
	case "speed-inc":
		l.Speed = min(maxSpeed, l.speed()+speedStep)
	case "loop":
		l.Once = !l.Once
	case "radius-dec":
		l.Radius = max(0, l.Radius-cornerStep)
	case "radius-inc":
		l.Radius = min(min(l.W, l.H)/half, l.Radius+cornerStep)
	case "radius-pill":
		l.Radius = min(l.W, l.H) / half
	case "radius-square":
		l.Radius = 0
	case "fx-none":
		l.setExtra("box-shadow", "")
	case "fx-soft":
		l.setExtra("box-shadow", "0 4px 14px #00000033")
	case "fx-lift":
		l.setExtra("box-shadow", "0 12px 28px #00000055")
	case "fx-hard":
		l.setExtra("box-shadow", "5px 6px 0 #191b36")
	default:
		name, ok := strings.CutPrefix(id, "anim-")
		if _, found := findPreset(name); !ok || !found {
			return false
		}
		l.Anim = name
	}
	return true
}
