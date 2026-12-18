# OwnDesign — phase checklist

> **Status** — Planning. All tasks open.

## Overview

Build a poster editor where the artboard, inspector and exported HTML share one layer model.

Mark a task complete only after adding evidence beside its ID. Record the test
or capture, viewport and engine versions for rendering claims. Keep unverified
behavior open and document any fallback.

## HTML and CSS example

This fixture describes the intended result. Verify it in OwnFrame during implementation.

```html
<style>
  .poster { position: relative; width: 400px; height: 500px; overflow: hidden; }
  .sun { position: absolute; left: 80px; top: 90px; width: 240px;
         height: 240px; background: linear-gradient(#ffce61, #f64b34);
         border-radius: 50%; opacity: .9; }
</style>
<article class="poster"><div class="sun"></div></article>
```

## Phase 1 — Artboard and selection

- [ ] `DESIGN-01` Render a starter poster with independently positioned HTML layers and a layer list.
- [ ] `DESIGN-02` Select from the list or canvas and identify the active layer in both views.
- [ ] `DESIGN-03` Click overlapping layers and verify the top visible object receives the click.

## Phase 2 — Live inspector

- [ ] `DESIGN-04` Edit coordinates, rotation, opacity and fill. Show the selected element and CSS from the same values.
- [ ] `DESIGN-05` Verify edits change rendered pixels, survive selection changes and reset to defaults.
- [ ] `DESIGN-06` Add editable text, font, weight, spacing, dimensions, radius and transform origin.

## Phase 3 — Direct manipulation

- [ ] `DESIGN-07` Drag, resize and rotate with handles. Convert pointer coordinates through pan and zoom.
- [ ] `DESIGN-08` Add snapping, alignment, aspect locks, keyboard nudging and layer reorder, lock and hide.
- [ ] `DESIGN-09` Test undo and redo across a drag and a subsequent inspector edit.

## Phase 4 — Painting and motion

- [ ] `DESIGN-10` Add gradient stops, shadows, masks, clipping, filters, blending and backdrop effects.
- [ ] `DESIGN-11` Import an image and adjust cropping with object-fit and object-position.
- [ ] `DESIGN-12` Preview keyframes and easing with play, pause and reduced motion controls.

## Phase 5 — Documents and export

- [ ] `DESIGN-13` Support multiple artboards, save and reopen a document and preserve stacking order.
- [ ] `DESIGN-14` Export standalone HTML and CSS without editor controls. Escape user text and compare a reopened export with the artboard.
- [ ] `DESIGN-15` Check narrow and wide windows, keyboard focus and a large document redraw profile.
