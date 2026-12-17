# Dark and light themes

One template, two sheets. The template reads every color through
`var(--name)`. A theme sheet sets the names. Geometry lives in the template,
so switching theme changes paint and never moves a box (see
`documentation/theming.md` in ownframe).

Rules:

- No color literal in the template. Colors come from the variables below.
- The same variable names in both sheets.
- Lane colors are a fixed list of eight, tuned per theme for contrast on the
  background.
- Text and its background keep a contrast ratio of at least 4.5 to 1.
- The state is never color alone: added and removed lines also carry `+` and
  `-`, file status has a letter.

## Variables

- `--bg` window, `--panel` sidebar and detail, `--row` and `--row-alt` list rows
- `--sel` selected row, `--hover` hovered row
- `--fg` text, `--muted` secondary text, `--line` dividers
- `--accent` links and focus, `--btn` and `--btn-line` buttons
- `--add-bg` `--add-fg` `--del-bg` `--del-fg` `--hunk-bg` diff colors
- `--add-word` `--del-word` word-level highlight inside a line
- `--lane0` to `--lane7` graph colors
- `--heat0` to `--heat4` heatmap steps

## Light sheet

```css
:root {
  --bg:#f6f8fa; --panel:#ffffff; --row:#ffffff; --row-alt:#f6f8fa;
  --sel:#ddf4ff; --hover:#eaeef2;
  --fg:#1f2328; --muted:#59636e; --line:#d1d9e0;
  --accent:#0969da; --btn:#f6f8fa; --btn-line:#d1d9e0;
  --add-bg:#e6ffec; --add-fg:#116329; --add-word:#abf2bc;
  --del-bg:#ffebe9; --del-fg:#82071e; --del-word:#ffc1ba;
  --hunk-bg:#ddf4ff;
  --lane0:#0969da; --lane1:#1a7f37; --lane2:#bf3989; --lane3:#9a6700;
  --lane4:#8250df; --lane5:#cf222e; --lane6:#0a7e8c; --lane7:#6e7781;
  --heat0:#ebedf0; --heat1:#9be9a8; --heat2:#40c463; --heat3:#30a14e; --heat4:#216e39;
}
```

## Dark sheet

```css
:root {
  --bg:#0d1117; --panel:#151b23; --row:#0d1117; --row-alt:#121820;
  --sel:#1f3a5f; --hover:#1c2330;
  --fg:#e6edf3; --muted:#9198a1; --line:#30363d;
  --accent:#4493f8; --btn:#212830; --btn-line:#3d444d;
  --add-bg:#12261e; --add-fg:#7ee787; --add-word:#1f6f3a;
  --del-bg:#2d1618; --del-fg:#ffa198; --del-word:#8e2a30;
  --hunk-bg:#16283f;
  --lane0:#58a6ff; --lane1:#56d364; --lane2:#f778ba; --lane3:#e3b341;
  --lane4:#bc8cff; --lane5:#ff7b72; --lane6:#39c5cf; --lane7:#8b949e;
  --heat0:#161b22; --heat1:#0e4429; --heat2:#006d32; --heat3:#26a641; --heat4:#39d353;
}
```

The sheets are Go strings passed to `Config.Theme` and `Page.SetTheme`.
`prefers-color-scheme` never matches in the engine, so the app picks the
sheet itself and stores the choice.

## Page skeleton

```html
<body>
  <div class="toolbar">
    <span class="repo">ownframe</span>
    <span class="branch">master</span>
    <button data-action="fetch">Fetch</button>
    <button data-action="refresh">Refresh</button>
    <button data-action="theme">Dark</button>
  </div>
  <div class="main">
    <aside class="sidebar">…</aside>
    <section class="history">…</section>
    <section class="detail">…</section>
  </div>
  <div class="status">/home/me/ownframe · 1,204 commits · git status 18 ms</div>
</body>
```

## Commit row

```html
<div class="row sel" data-action="commit:69199b9e" id="c-69199b9e">
  <svg class="lane" width="96" height="28">
    <line x1="12" y1="0" x2="12" y2="28" stroke="var(--lane0)" stroke-width="2"/>
    <circle cx="12" cy="14" r="4" fill="var(--lane0)"/>
  </svg>
  <span class="badge head">master</span>
  <span class="badge remote">origin/master</span>
  <span class="subject">chore: drop example path rules</span>
  <span class="author">Chinmay</span>
  <span class="hash">69199b9</span>
  <span class="when">2h</span>
</div>
```

## Changes list

```html
<div class="group">Staged <span class="count">2</span></div>
<div class="file" data-action="unstage:go.mod">
  <span class="st m">M</span><span class="name">go.mod</span>
  <span class="stat"><i class="add" style="width:6px"></i><i class="del" style="width:2px"></i></span>
</div>
<div class="group">Unstaged <span class="count">1</span></div>
<div class="file" data-action="stage:readme.md">
  <span class="st u">?</span><span class="name">readme.md</span>
</div>
```

## Diff

```html
<div class="hunk">@@ -8,7 +8,7 @@ require (</div>
<div class="line ctx"><i class="no">8</i><i class="no">8</i><span> </span><code>	github.com/hajimehoshi/ebiten/v2 v2.10.4</code></div>
<div class="line del"><i class="no">11</i><i class="no"></i><span>-</span><code>	github.com/chinmay-sawant/ownframe <b class="w">v0.0.17-0.20261217074851-5d97f9bb7afa</b></code></div>
<div class="line add"><i class="no"></i><i class="no">11</i><span>+</span><code>	github.com/chinmay-sawant/ownframe <b class="w">v0.0.17-0.20261217095610-69199b9e99e8</b></code></div>
```

```css
.line.add{background:var(--add-bg);color:var(--add-fg)}
.line.del{background:var(--del-bg);color:var(--del-fg)}
.line.add .w{background:var(--add-word)}
.line.del .w{background:var(--del-word)}
.hunk{background:var(--hunk-bg);color:var(--muted)}
```

## Heatmap cell

```html
<svg class="heat" width="700" height="110">
  <rect x="0" y="0" width="11" height="11" rx="2" fill="var(--heat3)"/>
</svg>
```
