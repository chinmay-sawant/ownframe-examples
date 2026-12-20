# OwnPress — phase checklist

> **Status** — Planning. All tasks open.

## Overview

Read the same story in contrasting publications and inspect how typography changes its flow.

Mark a task complete only after adding evidence beside its ID. Record the test
or capture, viewport and engine versions for rendering claims. Keep unverified
behavior open and document any fallback.

## HTML and CSS example

This fixture describes the intended result. Verify it in OwnFrame during implementation.

```html
<style>
  article { column-count: 2; column-gap: 32px; column-rule: 1px solid #999; }
  h1 { column-span: all; }
  img { float: left; width: 96px; shape-outside: circle(50%); shape-margin: 8px; }
</style>
<article><h1>Along the coast</h1><img src="bay.jpg" alt="Sheltered bay">
  <p>Fishing boats returned to the harbour before sunrise.</p></article>
```

## Phase 1 — Article structure

- [ ] `PRESS-01` Load a long local article with headings, figures, captions, blockquotes, lists and a data table.
- [ ] `PRESS-02` Create newspaper and fashion layouts. Verify switching preserves the article and reading position.

## Phase 2 — Typography and flow

- [ ] `PRESS-03` Adjust font family, variants, spacing, indentation, line height, reading width and column count.
- [ ] `PRESS-04` Exercise drop caps, floats, shaped wrapping, spanning headings, rules and generated counters.
- [ ] `PRESS-05` Check line breaks around a circular image and confirm no clipped captions at two widths.

## Phase 3 — Publication styles

- [ ] `PRESS-06` Add travel, science, sports, architecture and retro editions with distinct type and image treatments.
- [ ] `PRESS-07` Build a vertical Japanese edition and a bidirectional passage. Verify reading order and punctuation.
- [ ] `PRESS-08` Switch light, dark, sepia and paper themes and inspect the active HTML and CSS.

## Phase 4 — Pagination and verification

- [ ] `PRESS-09` Switch continuous scroll to pages. Exercise break rules, widows and orphans.
- [ ] `PRESS-10` Compare paragraph IDs across pages for omissions or duplicates after resizing and changing fonts.
- [ ] `PRESS-11` Capture first, middle and final pages and test keyboard navigation and return to the last position.
