# OwnSlides — phase checklist

> **Status** — Planning. All tasks open.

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

- [ ] `SLIDES-01` Model stable slide IDs, speaker notes, master layouts and title, chart and closing templates.
- [ ] `SLIDES-02` Select, duplicate, delete and reorder thumbnails. Verify notes stay with their slide after reload.

## Phase 2 — Editing

- [ ] `SLIDES-03` Drag and resize text and images on a fixed aspect stage. Share geometry with OwnDesign where practical.
- [ ] `SLIDES-04` Insert tables and charts and apply master changes without losing local overrides.
- [ ] `SLIDES-05` Test alignment at two zoom levels and undo a multi-object move.

## Phase 3 — Animation timeline

- [ ] `SLIDES-06` Sequence entrance and exit effects with delays, easing, steps, direction, composition and fill modes.
- [ ] `SLIDES-07` Preview perspective flips, 3D translation and motion paths with offset-distance.
- [ ] `SLIDES-08` Scrub, pause and replay. Compare start, midpoint and end frames and check reduced motion.

## Phase 4 — Presentation and export

- [ ] `SLIDES-09` Run fullscreen with keyboard navigation, presenter notes on a separate surface and Escape to return.
- [ ] `SLIDES-10` Export standalone HTML and CSS. Reopen offline and verify order, assets and absence of private notes.
- [ ] `SLIDES-11` Measure frame times during repeated transitions and check for retained resources after exit.
