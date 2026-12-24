# OwnSolarSystem

The Sun and eight planets over an animated star field. Run from the repository root.

```sh
go run ./own-solar-system
go run ./own-solar-system -web -addr 127.0.0.1:8198
go run ./own-solar-system -dev -perf   # DevTools dock + frame timings
```

## Use

- Click a planet (or its button on the right) to read about it.
- **Play/Pause**, the speed slider (0.5 to 200 simulated days per second) and
  the time slider (10 years either side of today) control the clock.
- **Follow planet** centres the camera on the selected planet and zooms in.
- **Reduced motion** stops every animation; the sliders still work.
- Keys: space play/pause, left/right planet, up/down speed, `f` follow,
  `r` reduced motion, Esc leaves follow.

## What is real

Orbital periods are to scale with each other, and starting positions come from
each planet's mean longitude. Orbits are drawn as tilted circles, so positions
are approximate. Distances and sizes are compressed for legibility. Planet
facts are rounded NASA fact-sheet values; moon counts are those confirmed as of
2025.

## How it moves

Each planet is a CSS keyframe animation of `transform: translate`, which the
engine composites without a new layout. The page is rendered again twice a
second to update the date, and on changes of speed, selection or window size.
A paused or reduced-motion page has no animations and requests no frames.
Planet clicks are hit-tested from the simulation in Go, because composited
motion does not move layout boxes.

## Verify

```sh
GOWORK=off go vet ./own-solar-system
GOWORK=off go test -count=1 ./own-solar-system
```
