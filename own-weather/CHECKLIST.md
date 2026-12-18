# OwnWeather — phase checklist

> **Status** — Planning. All tasks open.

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

- [ ] `WEATHER-01` Use deterministic hourly and daily fixtures with location, time zone, units, sunrise and sunset.
- [ ] `WEATHER-02` Switch city, hour and units. Verify midnight rollover, missing readings and unit rounding.

## Phase 2 — Sky and conditions

- [ ] `WEATHER-03` Render sunny rays, sunset gradients, night stars and moon phases from local time.
- [ ] `WEATHER-04` Layer rain, snow, fog masks and thunderstorm clouds with optional lightning.
- [ ] `WEATHER-05` Provide a static reduced motion mode and verify condition changes stop previous animations.

## Phase 3 — Forecast details

- [ ] `WEATHER-06` Add hourly and daily strips, precipitation charts and sunrise and sunset arcs.
- [ ] `WEATHER-07` Show wind direction, air quality, humidity and UV index with text equivalents.
- [ ] `WEATHER-08` Inspect glass panels and contrast in every scene at compact and wide sizes.

## Phase 4 — Validation

- [ ] `WEATHER-09` Capture every condition at fixed times and check transitions across dawn and dusk.
- [ ] `WEATHER-10` Test keyboard access, stale data and offline fixtures. Measure idle and animation frame costs separately.
