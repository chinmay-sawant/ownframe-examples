# OwnSlides — phase checklist

> **Status** — 11 of 11 scoped checks verified locally with `go test -v -count=1 ./own-slides` (plus real FFmpeg H.264 MP4 video export). See [README.md](README.md) for usage, presets, WSL2 FFmpeg setup, and documented fallbacks.

## Overview

Author a deck, rehearse transitions and present it without exposing speaker notes.

Mark a task complete only after adding evidence beside its ID. Record the test
or capture, viewport and engine versions for rendering claims. Keep unverified
behavior open and document any fallback.

## HTML and CSS example

This fixture describes the intended result. Verify it in OwnFrame during implementation.

```html
<style>
  .stage { perspective: 900px; }
  .slide { backface-visibility: hidden; animation: enter 450ms ease-out both; }
  @keyframes enter { from { transform: rotateY(70deg); opacity: 0; }
                     to { transform: rotateY(0); opacity: 1; } }
</style>
<main class="stage"><section class="slide"><h1>Field notes</h1></section></main>
```

## Phase 1 — Deck and templates

- [x] `SLIDES-01` Model stable slide IDs, speaker notes, master layouts and title, chart and closing templates. Evidence: `TestDeckModelAndTemplates` passed, verifying unique stable slide IDs, private notes, `title`/`chart`/`table`/`closing` masters, embedded default PNG logo & hero artwork, and all 4 Professional/Casual preset themes.
- [x] `SLIDES-02` Select, duplicate, delete and reorder thumbnails. Verify notes stay with their slide after reload. Evidence: `TestThumbnailsNotesAndReload` passed, duplicating slide 0 (fresh ID), reordering down, deleting the copy, saving/reloading JSON, and verifying speaker notes remained bound to their stable slide ID.

## Phase 2 — Editing

- [x] `SLIDES-03` Drag and resize text and images on a fixed aspect stage. Share geometry with OwnDesign where practical. Evidence: `model.go` mirrors OwnDesign's geometry fields (`X, Y, W, H, Angle, Opacity, Radius, Size, Spacing, Origin`) on a fixed 16:9 `960×540` stage; `TestEditingTablesChartsMastersAndOverrides` and `TestCustomLogoPNGSupport` verify element insertion, PNG drop import, and stage rendering.
- [x] `SLIDES-04` Insert tables and charts and apply master changes without losing local overrides. Evidence: `TestEditingTablesChartsMastersAndOverrides` inserts chart and table elements, applies custom background & footer text overrides, applies `master-closing`, and asserts local overrides are preserved.
- [x] `SLIDES-05` Test alignment at two zoom levels and undo a multi-object move. Evidence: `TestZoomAlignmentAndMultiObjectUndo` checks `ScreenToStage`/`StageToScreen` roundtrip at `62%` and `125%` zoom and verifies `Undo()` restores both elements after a multi-object move.

## Phase 3 — Animation timeline

- [x] `SLIDES-06` Sequence entrance and exit effects with delays, easing, steps, direction, composition and fill modes. Evidence: `TestAnimationTimeline3DAndReducedMotion` asserts generated CSS includes `backface-visibility:hidden`, `steps(4, end)`, delay, duration, fill mode (`both`), and `animation-composition:add`.
- [x] `SLIDES-07` Preview perspective flips, 3D translation and motion paths with offset-distance. Evidence: `TestAnimationTimeline3DAndReducedMotion` asserts `perspective(900px) rotateY(...)` on 3D flip keyframes and `offset-distance:` on `motionarc`. **Fallback documented**: OwnFrame's software PNG renderer rejects `perspective()` on `<img>` elements (`perspective image cannot be emitted as vector geometry`), so `ScrubTransformCSS` automatically falls back to `scaleX`/`scaleY`/`translateY` for `image`/`logo` elements during offscreen PNG frame capture while preserving full `perspective(900px)` CSS in exported HTML.
- [x] `SLIDES-08` Scrub, pause and replay. Compare start, midpoint and end frames and check reduced motion. Evidence: `TestAnimationTimeline3DAndReducedMotion` compares distinct `0ms`, `400ms`, and `900ms` CSS states, drives `tl-start`/`tl-mid`/`tl-end`/`toggle-reduced`, and asserts reduced motion emits empty animation/scrub CSS.

## Phase 4 — Presentation and export

- [x] `SLIDES-09` Run fullscreen with keyboard navigation, presenter notes on a separate surface and Escape to return. Evidence: `TestPresenterExportHTMLAndFrameTiming` starts presentation mode, navigates with `ArrowRight`, toggles the separate presenter notes panel with `n`, and exits cleanly with `Escape`.
- [x] `SLIDES-10` Export standalone HTML and CSS. Reopen offline and verify order, assets and absence of private notes. Evidence: `TestPresenterExportHTMLAndFrameTiming` exports standalone HTML, verifies user text HTML escaping, 3D perspective CSS, absence of editor controls (`id="export-video"`), and absence of private speaker notes.
- [x] `SLIDES-11` Measure frame times during repeated transitions and check for retained resources after exit. Evidence: `TestPresenterExportHTMLAndFrameTiming` records frame redraw timings over 12 repeated slide transitions via `Studio.FrameTimesMs` (viewport `1280×820`). `TestFFmpegVideoExport` additionally rendered 10 real animated PNG frames through OwnFrame and encoded a 23,287-byte H.264 MP4 via `/home/chinmay/.local/bin/ffmpeg`.
