//go:build !js

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/chinmay-sawant/ownframe"
)

// exportDirPerm and exportFilePerm keep saved decks and exports owner-only
// (gosec G301/G306); exported files are local single-user outputs.
const (
	exportDirPerm  = 0o750
	exportFilePerm = 0o600
)

// SaveDeckJSON persists the deck (including stable slide IDs and private speaker notes).
func SaveDeckJSON(path string, d Deck) error {
	data, err := json.MarshalIndent(d, "", "  ")
	if err != nil {
		return err
	}
	if dir := filepath.Dir(path); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, exportDirPerm); err != nil {
			return err
		}
	}
	return os.WriteFile(path, data, exportFilePerm)
}

// LoadDeckJSON loads a saved deck JSON file.
func LoadDeckJSON(path string) (Deck, error) {
	data, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		return Deck{}, err
	}
	var d Deck
	if err := json.Unmarshal(data, &d); err != nil {
		return Deck{}, err
	}
	if d.Width <= 0 {
		d.Width = stageWidth
	}
	if d.Height <= 0 {
		d.Height = stageHeight
	}
	if len(d.Masters) == 0 {
		d.Masters = defaultMasters()
	}
	if len(d.Slides) == 0 {
		return Deck{}, errors.New("deck contains no slides")
	}
	return d, nil
}

// renderElementHTML outputs pure HTML+CSS for one slide element.
// When scrubMs >= 0, deterministic inline CSS overrides replace @keyframes so
// scrubbing and FFmpeg frame rendering produce exact frame-accurate visuals.
func renderElementHTML(e Element, zoom, scrubMs int, reducedMotion bool) string {
	if e.Hidden {
		return ""
	}
	style := e.StyleAtScale(zoom)
	if scrubMs >= 0 {
		style += ScrubTransformCSS(e, scrubMs, reducedMotion)
	} else {
		style += elementAnimationCSS(e, reducedMotion)
	}

	switch e.Kind {
	case KindImage, KindLogo:
		fit := e.Fit
		if fit == "" {
			fit = "contain"
		}
		pos := e.ObjPos
		if pos == "" {
			pos = "center"
		}
		if e.Image == "" {
			return fmt.Sprintf(`<div style="%sdisplay:flex;align-items:center;justify-content:center;font-size:12px;opacity:0.7;">No image</div>`, style)
		}
		return fmt.Sprintf(`<div style="%soverflow:hidden;"><img src="%s" alt="%s" style="width:100%%;height:100%%;object-fit:%s;object-position:%s;display:block;"/></div>`,
			style, html.EscapeString(e.Image), html.EscapeString(e.Name), html.EscapeString(fit), html.EscapeString(pos))

	case KindChart, KindDonut, KindTable:
		return fmt.Sprintf(`<div style="%soverflow:hidden;">%s</div>`, html.EscapeString(style), dataView{e, zoom, scrubMs, reducedMotion}.content())
	default:
		return fmt.Sprintf(`<div style="%s">%s</div>`, style, e.SafeText())
	}
}

// RenderSlideStageHTML renders a single slide frame as a self-contained HTML page
// of exact size (w x h) for OwnFrame offscreen PNG capture.
func RenderSlideStageHTML(s Slide, w, h, scrubMs int, reducedMotion bool) string {
	var els strings.Builder
	for _, el := range s.Elements {
		els.WriteString(renderElementHTML(el, fullScale, scrubMs, reducedMotion))
		els.WriteByte('\n')
	}
	return fmt.Sprintf(`<!doctype html>
<html>
<head>
<meta charset="utf-8"/>
<style>
  html,body{margin:0;padding:0;width:%dpx;height:%dpx;overflow:hidden;background:#0b1120;font-family:sans-serif;}
  .stage{position:relative;width:%dpx;height:%dpx;overflow:hidden;background:%s;}
  .slide{position:relative;width:%dpx;height:%dpx;backface-visibility:hidden;}
  %s
</style>
</head>
<body>
<main class="stage"><section class="slide">
%s
</section></main>
</body>
</html>`, w, h, w, h, s.Background, w, h, buildKeyframesCSS(), els.String())
}

// ExportHTML generates a standalone offline HTML+CSS presentation.
// Private speaker notes and editor controls are NEVER included.
func ExportHTML(d Deck) string {
	var slidesBuf strings.Builder
	for i, s := range d.Slides {
		active := ""
		if i == 0 {
			active = " active"
		}
		var els strings.Builder
		for _, el := range s.Elements {
			els.WriteString(renderElementHTML(el, fullScale, -1, false))
			els.WriteByte('\n')
		}
		transCSS := slideTransitionCSS(s.Transition, false)
		fmt.Fprintf(&slidesBuf,
			`<section class="slide%s" data-slide-id="%s" style="background:%s;%s">%s</section>`+"\n",
			active, html.EscapeString(s.ID), s.Background, transCSS, els.String())
	}

	return fmt.Sprintf(`<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8"/>
<meta name="viewport" content="width=device-width,initial-scale=1"/>
<title>%s</title>
<style>
  *{box-sizing:border-box;}
  html,body{margin:0;padding:0;width:100%%;height:100%%;background:#060913;color:#f8fafc;font-family:sans-serif;overflow:hidden;}
  .deck-shell{display:flex;align-items:center;justify-content:center;width:100vw;height:100vh;}
  .stage{position:relative;width:%dpx;height:%dpx;perspective:900px;border-radius:16px;overflow:hidden;box-shadow:0 30px 90px rgba(0,0,0,0.65);}
  .slide{display:none;position:absolute;inset:0;width:%dpx;height:%dpx;backface-visibility:hidden;}
  .slide.active{display:block;}
  .hud{position:fixed;bottom:16px;right:20px;font-size:12px;color:rgba(248,250,252,0.55);letter-spacing:1px;user-select:none;}
  @media (prefers-reduced-motion: reduce){ .slide, .slide *{animation:none !important;transition:none !important;} }
  %s
</style>
</head>
<body>
<div class="deck-shell">
  <main class="stage">
%s
  </main>
</div>
<div class="hud" id="hud">1 / %d</div>
<script>
  const slides = Array.from(document.querySelectorAll('.slide'));
  const hud = document.getElementById('hud');
  let idx = 0;
  function show(n){
    idx = (n + slides.length) %% slides.length;
    slides.forEach((s, i) => s.classList.toggle('active', i === idx));
    hud.textContent = (idx + 1) + ' / ' + slides.length;
  }
  window.addEventListener('keydown', (e) => {
    if (e.key === 'ArrowRight' || e.key === ' ' || e.key === 'PageDown') show(idx + 1);
    else if (e.key === 'ArrowLeft' || e.key === 'PageUp') show(idx - 1);
    else if (e.key === 'Home') show(0);
    else if (e.key === 'End') show(slides.length - 1);
  });
</script>
</body>
</html>`,
		html.EscapeString(d.Title),
		stageWidth, stageHeight,
		stageWidth, stageHeight,
		buildKeyframesCSS(),
		slidesBuf.String(),
		len(d.Slides),
	)
}

// FindFFmpeg locates the ffmpeg executable in PATH or ~/.local/bin/ffmpeg (WSL2 friendly).
func FindFFmpeg() (string, error) {
	if p, err := exec.LookPath("ffmpeg"); err == nil {
		return p, nil
	}
	if home, err := os.UserHomeDir(); err == nil {
		local := filepath.Join(home, ".local", "bin", "ffmpeg")
		if info, err := os.Stat(local); err == nil && !info.IsDir() {
			return local, nil
		}
	}
	return "", errors.New("ffmpeg not found. Install in WSL2 with: sudo apt update && sudo apt install -y ffmpeg")
}

// VideoExportOptions configures FFmpeg MP4 rendering.
type VideoExportOptions struct {
	OutputPath    string
	FPS           int
	HoldMs        int  // extra hold duration after animations settle on each slide
	ReducedMotion bool // disable motion animations when true
	MaxSlides     int  // 0 = all slides
}

// ExportVideo renders deterministic animated PNG frames of every slide using
// OwnFrame and encodes them to an H.264 MP4 video using FFmpeg.
func ExportVideo(ctx context.Context, d Deck, opts VideoExportOptions) (int, error) {
	ffmpegPath, err := FindFFmpeg()
	if err != nil {
		return 0, err
	}
	fps := opts.FPS
	if fps <= 0 {
		fps = defaultFPS
	}
	holdMs := opts.HoldMs
	if holdMs < 0 {
		holdMs = 0
	}
	if holdMs == 0 {
		holdMs = 900
	}
	if opts.OutputPath == "" {
		return 0, errors.New("output video path is required")
	}
	if dir := filepath.Dir(opts.OutputPath); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, exportDirPerm); err != nil {
			return 0, err
		}
	}

	// Build an offscreen OwnFrame page matching the exact 16:9 slide stage.
	page, err := ownframe.New(ownframe.Config{
		Title:  "OwnSlides Video Frame",
		Width:  stageWidth,
		Height: stageHeight,
		Render: func(w io.Writer, data any) error {
			htmlStr, _ := data.(string)
			_, err := io.WriteString(w, htmlStr)
			return err
		},
	})
	if err != nil {
		return 0, fmt.Errorf("create frame renderer: %w", err)
	}

	cmd := exec.CommandContext(ctx, ffmpegPath, //nolint:gosec // reason: ffmpegPath is FindFFmpeg's LookPath result, the remaining args are fixed flags, no shell.
		"-y",
		"-f", "image2pipe",
		"-vcodec", "png",
		"-framerate", fmt.Sprintf("%d", fps),
		"-i", "-",
		"-c:v", "libx264",
		"-pix_fmt", "yuv420p",
		"-movflags", "+faststart",
		opts.OutputPath,
	)
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return 0, err
	}
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Start(); err != nil {
		return 0, fmt.Errorf("start ffmpeg: %w", err)
	}

	frameCount := 0
	stepMs := max(1, 1000/fps)
	slides := d.Slides
	if opts.MaxSlides > 0 && opts.MaxSlides < len(slides) {
		slides = slides[:opts.MaxSlides]
	}

	writeErr := func() (err error) {
		defer func() {
			if cerr := stdin.Close(); cerr != nil && err == nil {
				err = cerr
			}
		}()
		for _, s := range slides {
			animDur := SlideTotalDurationMs(s)
			if opts.ReducedMotion {
				animDur = 0
			}
			totalMs := animDur + holdMs
			for tMs := 0; tMs <= totalMs; tMs += stepMs {
				if err := ctx.Err(); err != nil {
					return err
				}
				htmlStr := RenderSlideStageHTML(s, stageWidth, stageHeight, tMs, opts.ReducedMotion)
				page.SetData(htmlStr)
				if err := page.Redraw(ctx); err != nil {
					return fmt.Errorf("render frame %d: %w", frameCount, err)
				}
				pngBytes := page.Probe().PNG()
				if len(pngBytes) == 0 {
					return fmt.Errorf("empty PNG frame at slide %s t=%dms", s.ID, tMs)
				}
				if _, err := stdin.Write(pngBytes); err != nil {
					return fmt.Errorf("write frame %d to ffmpeg: %w", frameCount, err)
				}
				frameCount++
			}
		}
		return nil
	}()

	waitErr := cmd.Wait()
	if writeErr != nil {
		return frameCount, writeErr
	}
	if waitErr != nil {
		return frameCount, fmt.Errorf("ffmpeg failed: %w: %s", waitErr, stderr.String())
	}
	return frameCount, nil
}
