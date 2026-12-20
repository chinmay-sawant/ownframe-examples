# OwnPress

Read one story in nine publication styles and watch typography change its
flow. Everything on screen is plain HTML and CSS rendered by ownframe: no
JavaScript, no Chromium. Go owns the state and writes the markup.

```sh
go run ./own-press                       # native window
go run ./own-press -web -addr 127.0.0.1:8212
go run ./own-press -dev                  # enable the DevTools dock
go generate ./own-press                  # rebuild press_gen.go from press.html
```

Plans and evidence live in [CHECKLIST.md](CHECKLIST.md).

## Use

- **Editions** (top bar, or `[` and `]`): Newspaper, Fashion, Travel,
  Science, Sports, Architecture, Retro, Tokyo (vertical Japanese) and Bidi
  (Arabic with Latin and Hebrew runs). Switching keeps the story and your
  reading position.
- **Read** (or `F`) hides the typesetting panel and status bar. **Typeset** brings them back.
- **Scroll / Pages** (or `M`): continuous scrolling, or planned pages with
  `←` `→`, `Home`, `End`. `Backspace` returns to where you were before a
  jump.
- **Themes**: light, dark, sepia, paper (or `T`).
- **Typeset rail**: body and headline face, size, leading, reading width,
  columns, gutter, indent and tracking. Toggles switch off the drop cap,
  shaped wrapping around the round figure, column rules and hyphenation.
- The status line audits paragraph ids: in scroll mode it counts ids in the
  rendered markup; in paged mode it checks that the page plan holds every
  block exactly once.

## How it is built

| File | Role |
| --- | --- |
| `press.html` | Screen skeleton, compiled by `ownframegen` into `press_gen.go` |
| `main.go` | Window, input handlers, view assembly |
| `model.go`, `views.go`, `chrome.go` | Reader state, markup builders, studio chrome |
| `columns.go`, `harbour.svg` | Section layout and the embedded coastal illustration |
| `content.go` | The English, Japanese and Arabic articles with stable block ids |
| `paginate.go` | Page planner: break rules, widows, orphans, page checks |
| `editions.go`, `themes.go`, `fonts.go` | Publication styles, colour themes, `@font-face` |

The engine cannot measure laid-out text from Go, so pagination is a plan
from estimated line weights, and each page can grow to fit the actual content. A
paragraph that straddles two pages is cut at a word boundary; the tail is
marked `p.cont`, so ids stay unique.

## Fonts

All 25 faces are bundled in `fonts/`.
The renderer loads them from a read-only server on an ephemeral loopback
port. Switching editions and using the font picker work offline.
The bundled fonts are renamed static subsets of the upstream files listed
in `fonts.go`, with each license beside its font. FontTools froze variable
axes at their defaults and retained Latin, punctuation and the characters
used in the bundled stories. Regenerate the subsets when adding new scripts. The engine accepts TrueType outlines only and ignores
`font-weight` in `@font-face`, so each weight or italic is its own family
name.

## Known limits

- Tokyo uses upright glyphs in right-to-left columns. It does not implement
  full Japanese vertical punctuation substitution or grouped Latin numerals.
- Scroll position is carried between modes from estimated block heights,
  not measured ones.
