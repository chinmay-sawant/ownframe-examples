# OwnSlides

Build animated 16:9 slide decks with **Professional** and **Casual** preset themes, custom backgrounds, embedded PNG logos/artwork, live 3D CSS animations, fullscreen presenter mode, offline HTML/CSS export, and **FFmpeg MP4 video export**.

## Run & test

Run from the repository root:

```sh
# Desktop window (default Executive Obsidian theme)
go run ./own-slides

# Pick a starter preset theme
go run ./own-slides -theme pro-light
go run ./own-slides -theme casual-warm
go run ./own-slides -theme casual-mint

# Serve in browser preview
go run ./own-slides -web -addr 127.0.0.1:8198

# Headless exports
go run ./own-slides -export-html /tmp/deck.html
go run ./own-slides -export-video /tmp/deck.mp4 -fps 18

# Regenerate template & run tests
go generate ./own-slides
go vet ./own-slides
go test -v -count=1 ./own-slides
```

## Presets & templates

Open **Presets** in the toolbar to choose a starter deck. This replaces the entire deck. **Undo** restores the previous deck. Click the zoom percentage to resume automatic fitting after manual zoom. Use `-dev` to enable developer tools.

- **Professional**: `Executive Obsidian` (`pro-dark`), `Editorial Light` (`pro-light`), `Deep Tide` (`pro-tide`), `Copper Paper` (`pro-paper`)
- **Casual**: `Studio Peach` (`casual-warm`), `Fresh Mint` (`casual-mint`), `Wild Iris` (`casual-iris`), `Blue Hour` (`casual-sky`)
- **Slide templates**: `Title`, `Chart`, `Table`, `Split`, `Quote`, `Closing`
- Every template ships with embedded default PNG logo and hero frame artwork generated in pure Go, plus rich CSS properties (`perspective`, `backface-visibility`, `linear-gradient`, `radial-gradient`, `box-shadow`, `text-shadow`, `border-radius`, `backdrop-filter`, `letter-spacing`, `transform`, `offset-path`, `offset-distance`, `animation`).

## Charts and playback

Select a chart on the canvas to edit its title and values in **Design**. Bars use percentages from 0 to 100. The donut converts nonnegative weights to percentages and highlights the largest category.

Use **Motion** to choose an entrance, motion path, emphasis or exit. Click or drag the timeline to inspect a frame. **Reduce motion** keeps the slide settled and blocks playback until you turn it off.

## Custom logo, images & backgrounds

- **Custom logo / PNG drop**: Drag and drop any `.png`, `.jpg`, or `.jpeg` file onto the window to embed it as a data URI on the active slide. Use **Media → Apply to All** to propagate it across every slide.
- **Custom backgrounds**: Open the **Master** tab to pick preset gradients (`Obsidian`, `Aurora`, `Sunset`, `Ivory`, `Mint`, `Peach`) or type any custom CSS background value.
- **700+ CSS properties**: Every selected element exposes an **Extra CSS** field in the **Design** tab for custom OwnFrame-supported CSS declarations.

## FFmpeg video export (WSL2)

Clicking **Export MP4** (or running with `-export-video`) renders deterministic animated PNG frames for every slide via OwnFrame and pipes them into **FFmpeg** (`libx264`, `yuv420p`, `+faststart`).

If `ffmpeg` is not yet installed in your WSL2 machine:

```sh
sudo apt update && sudo apt install -y ffmpeg
ffmpeg -version
```

OwnSlides checks both `PATH` and `~/.local/bin/ffmpeg` automatically.

## Keyboard shortcuts in Presenter mode

- `ArrowRight` / `Space` / `PageDown` — Next slide
- `ArrowLeft` / `PageUp` — Previous slide
- `N` — Toggle separate presenter notes surface
- `Escape` — Return to editor

## Known fallback

OwnFrame's software PNG renderer rejects `perspective()` on `<img>` elements during offscreen capture. During FFmpeg PNG frame rendering, `ScrubTransformCSS` automatically falls back to `scaleX`/`scaleY`/`translateY` for `image`/`logo` elements while keeping full `perspective(900px)` CSS in standalone HTML exports and non-image elements.
