# OwnPress

Read one story in nine publication styles and watch typography change its
flow. Everything on screen is plain HTML and CSS rendered by ownframe: no
JavaScript, no Chromium. Go owns the state and writes the markup.

```sh
go run ./own-press                       # native window
go run ./own-press -web -addr 127.0.0.1:8212
go run ./own-press -dev=false            # no DevTools dock (F12 off)
go generate ./own-press                  # rebuild press_gen.go from press.html
```

Plans and evidence live in [CHECKLIST.md](CHECKLIST.md).

## Use

- **Editions** (top bar, or `[` and `]`): Newspaper, Fashion, Travel,
  Science, Sports, Architecture, Retro, Tokyo (vertical Japanese) and Bidi
  (Arabic with Latin and Hebrew runs). Switching keeps the story and your
  reading position.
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
| `content.go` | The English, Japanese and Arabic articles with stable block ids |
| `paginate.go` | Page planner: break rules, widows, orphans, page checks |
| `editions.go`, `themes.go`, `fonts.go` | Publication styles, colour themes, `@font-face` |

The engine cannot measure laid-out text from Go, so pagination is a plan
from estimated line weights, and each page clips to its fixed height. A
paragraph that straddles two pages is cut at a word boundary; the tail is
marked `p.cont`, so ids stay unique.

## Fonts

Faces load over `https://` from the google/fonts repository (SIL Open Font
License). The engine accepts TrueType outlines only and ignores
`font-weight` in `@font-face`, so each weight or italic is its own family
name. With no network the stacks fall back to the bundled Liberation faces;
the layout still works, the type is plainer.

## Known limits

- Vertical text (Tokyo) is one column of lines: the engine rotates glyphs
  but does not wrap into further vertical columns.
- Scroll position is carried between modes from estimated block heights,
  not measured ones.
