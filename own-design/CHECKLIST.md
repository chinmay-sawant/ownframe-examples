# OwnDesign — phase checklist

> **Status** — 15 of 15 scoped checks verified locally. See [usage and limitations](README.md) for the supported HTML format and interaction boundaries.

## Overview

Build a poster editor where the artboard, inspector and exported HTML share one layer model.

Mark a task complete only after adding evidence beside its ID. Keep unverified
behavior open and document any fallback. Test evidence below records the command
and the actual assertions; it does not claim unmeasured viewport or engine coverage.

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

- [x] `DESIGN-01` Render a starter poster with independently positioned HTML layers and a layer list. Evidence: `GOWORK=off OWN_DESIGN_PREVIEW=/tmp/design.png xvfb-run -a go test ./own-design` passed `TestPoster`, which redraws the generated view; the test saved `/tmp/design.png`.
- [x] `DESIGN-02` Select from the list or canvas and identify the active layer in both views. Evidence: `TestPoster` selects `Moon` via `pick-Moon`, later selects via `art-Moon`, and verifies the active layer state.
- [x] `DESIGN-03` Click overlapping layers and verify the top visible object receives the click. Evidence: `TestPoster` clicks `art-Sun` at its center, where Orbit overlaps it, and asserts Orbit becomes active.

## Phase 2 — Live inspector

- [x] `DESIGN-04` Edit coordinates, rotation, opacity and fill. Show the selected element and CSS from the same values. Evidence: `TestPoster` applies position, rotation, opacity, and palette controls; `TestPanelLayout` verifies the HTML preview and `TestTyping` exercises the CSS editor.
- [x] `DESIGN-05` Verify edits change rendered pixels, survive selection changes and reset to defaults. Evidence: `TestPoster` compares PNGs and a Moon pixel after edits, changes selection and verifies state persists, resets Moon, then compares the original rendered PNG.
- [x] `DESIGN-06` Add editable text, font, weight, spacing, dimensions, radius and transform origin. Evidence — The generated inspector and `TestTyping` cover live text and CSS. `TestCSSEffects` verifies dimensions, font, spacing, weight, origin and radius.

## Phase 3 — Direct manipulation

- [x] `DESIGN-07` Drag, resize and rotate with handles. Convert pointer coordinates through pan and zoom. Evidence — `TestDragAndSheets` drives OwnFrame drag events and verifies dimensions and angle. `TestPanZoomAndInspector` checks a drop at 90% zoom after panning.
- [x] `DESIGN-08` Add snapping, alignment, aspect locks, keyboard nudging and layer reorder, lock and hide. Evidence — `TestPanZoomAndInspector` checks lock, hide, reorder and snapping. `TestPanelLayout` verifies keyboard movement, centering and aspect lock.
- [x] `DESIGN-09` Test undo and redo across a drag and a subsequent inspector edit. Evidence — `TestDragAndSheets` undoes and redoes a move followed by an X step.

## Phase 4 — Painting and motion

- [x] `DESIGN-10` Add gradient stops, shadows, masks, clipping, filters, blending and backdrop effects. Evidence — `TestEffectRendering` checks artboard pixel changes and the native blur group. A native Xvfb capture showed blur after editing the exported Sun. The PNG probe alone missed this compositor effect.
- [x] `DESIGN-11` Import an image and adjust cropping with object-fit and object-position. Evidence — `TestMediaAndMock` drops a two-color PNG, checks red and blue crop pixels and verifies the reloaded image.
- [x] `DESIGN-12` Preview keyframes and easing with play, pause and reduced motion controls. Evidence — `TestPreview` checks pause and reduced motion. Native Xvfb sampling showed the pulse changing color and then holding the same pixel on consecutive paused samples.

## Phase 5 — Documents and export

- [x] `DESIGN-13` Support multiple artboards, save and reopen a document and preserve stacking order. Evidence — `TestDocument` and `TestTreeAndReload` verify multiple sheets, nested groups, order, external edits and conflicts.
- [x] `DESIGN-14` Export standalone HTML and CSS without editor controls. Escape user text and compare a reopened export with the artboard. Evidence — `TestDocument` checks escaping and editor exclusion. `TestReopenPoster` compares every artboard pixel after reopening.
- [x] `DESIGN-15` Check narrow and wide windows, keyboard focus and a large document redraw profile. Evidence — `TestPanelLayout` checks 1000 × 780 and 1600 × 900. `TestTyping` uses focused fields. `BenchmarkLargeSheet` measured 1.67 ms and 983 KB per 106-layer redraw on the i7-13700HX with GOWORK=off. This is a redraw benchmark, not native FPS.


## Verification environment

The standalone module pins OwnFrame `8bd65973d1d6` and Blinkless
`efcbd426a788`. Focused gates run from the examples root.

```sh
GOWORK=off go generate ./own-design
GOWORK=off go test -count=1 -bench . -benchmem ./own-design
GOWORK=off go vet ./own-design
GOWORK=off golangci-lint run ./own-design/...
```

Native checks used a 1280 × 820 page in an Xvfb window. Advanced effects,
rotated ancestors and arbitrary HTML beyond the documented subset remain
outside these checks.

## Project folders

- [x] `PROJECT-01` Open a project at startup and preserve the starter file on later launches. `TestDefaultProject` reopens a modified design in an isolated home directory.
- [x] `PROJECT-02` Create nested folders, blank designs and copies. `TestProjectFolders` verifies duplicate names, unsaved edits, independent history and active-file reload. A native xdotool run created `Brand/Icons/badge.html` and opened its blank sheet.
- [x] `PROJECT-03` Search nested paths and page results. `TestProjectSearch` uses 700 temporary documents, opens item 699 and checks the drawer at 1000 × 780 and 1280 × 820.
- [x] `PROJECT-04` Open a dropped directory and reject invalid names and unsupported document markup. `TestProjectChange` uses the public drop handler and temporary directories.
- [x] `PROJECT-05` Switch between open projects in Explorer. `TestProjectSessions` verifies independent edits, undo, zoom, collapse, duplicate prevention and close protection. `TestProjectOverlay` covers dialogs and drawer visibility. Native xdotool checks opened a second project through File and switched back with Layers visible.
- [x] `PROJECT-06` Check disk changes on return. `TestProjectWatchOnReturn` verifies a clean reload and a conflict that preserves local edits.
