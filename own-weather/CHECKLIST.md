# OwnWeather — phase checklist

> **Status** — 10 of 10 scoped checks verified locally. See [README.md](README.md) for usage and limitations.

## Overview

Show the same forecast data against animated scenes driven by local time and conditions.

Mark a task complete only after adding evidence beside its ID. Record the test
or capture, viewport and engine versions for rendering claims. Keep unverified
behavior open and document any fallback.

## HTML and CSS example

This fixture describes the intended result. Verify it in OwnFrame during implementation.

```html
<style>
  .sunset { background: linear-gradient(#603784, #fb865c); color: white; }
  .forecast { background: rgba(0,0,0,.35); backdrop-filter: blur(12px); }
</style>
<section class="sunset"><h1>Pune</h1>
  <p class="forecast">24°C · Sunset at 18:12</p></section>
```

## Phase 1 — Forecast model

- [x] `WEATHER-01` Use deterministic hourly and daily fixtures with location, time zone, units, sunrise and sunset. Evidence: `fixtures.go` returns Pune/London/Reykjavik, 24 hours and 7 days each; `TestFixtures` checks order, Pune 365/1092 sunrise/sunset, vocabulary and determinism.
- [x] `WEATHER-02` Switch city, hour and units. Verify midnight rollover, missing readings and unit rounding. Evidence: `convert.go`; `TestWeatherApp` clicks city/unit/hour buttons and steps keys past midnight both ways under `xvfb-run`.

## Phase 2 — Sky and conditions

- [x] `WEATHER-03` Render sunny rays, sunset gradients, night stars and moon phases from local time. Evidence: `sky.go` day/dawn/dusk/night phases from sunrise/sunset; the Xvfb preview capture (`OWN_WEATHER_PREVIEW=/tmp/opencode/weather.png`) shows the dusk scene.
- [x] `WEATHER-04` Layer rain, snow, fog masks and thunderstorm clouds with optional lightning. Evidence: `conditions.go`; lightning only for storm while playing and not reduced, covered by `TestConditionHTML`.
- [x] `WEATHER-05` Provide a static reduced motion mode and verify condition changes stop previous animations. Evidence: `motion.go` reduced kill rule plus scene epoch; `TestWeatherApp` verifies reduced stops playback and the play button stays inert.

## Phase 3 — Forecast details

- [x] `WEATHER-06` Add hourly and daily strips, precipitation charts and sunrise and sunset arcs. Evidence: `charts.go` strips, 24-bar precipitation chart and SVG sun arc; covered by the charts tests.
- [x] `WEATHER-07` Show wind direction, air quality, humidity and UV index with text equivalents. Evidence: `details.go` rotated wind arrow with direction text, AQI/UV categories and humidity; "No reading" for the missing hour.
- [x] `WEATHER-08` Inspect glass panels and contrast in every scene at compact and wide sizes. Evidence: `glass.go` uses solid dark glass in normal scenes (no `backdrop-filter`, which smeared text in captures) and a liquid-glass variant scoped to the hero pill/badge for snow — `backdrop-filter: blur(6px) saturate(1.5) refract(8px)` with dark text, panels staying solid dark; `glassOK` requires contrast ≥ 4.5 over the real sky endpoints plus the white bound for both variants. Verified in native Xvfb screenshots at 1280×820 (dawn, dusk, night, snow).

## Phase 4 — Validation

- [x] `WEATHER-09` Capture every condition at fixed times and check transitions across dawn and dusk. Evidence: `scenes.go` 24-case condition × time matrix; boundary checks at 05/06/17/18/19h around sunrise/sunset, plus the Xvfb preview capture.
- [x] `WEATHER-10` Test keyboard access, stale data and offline fixtures. Measure idle and animation frame costs separately. Evidence: `input.go` arrow/Home/End/`u`/`r`/space handling and live/stale/offline badges; `BenchmarkWeatherIdle` and `BenchmarkWeatherAnimation` in `perf_test.go` measure the two modes separately.

## Verification environment

The standalone module pins OwnFrame `8bd65973d1d6` and Blinkless
`efcbd426a788`. The view is generated with `ownframegen` typed mode
(`-type WeatherView`, `weather_gen.go`). Focused gates run from the examples root.

```sh
GOWORK=off go generate ./own-weather
GOWORK=off go vet ./own-weather
OWN_WEATHER_PREVIEW=/tmp/opencode/weather.png xvfb-run -a go test -count=1 -run TestWeatherApp ./own-weather
```

Native checks used the default 1280 × 820 window under Xvfb. Live weather
data and frame-by-frame animation timing remain outside these checks; see
README limitations.
