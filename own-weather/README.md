# OwnWeather

Run the native app from the repository root.

```sh
go run ./own-weather
go run ./own-weather -web -addr 127.0.0.1:8197
go run ./own-weather -dev -perf   # DevTools dock (on by default; F12 toggles) + frame timings
go run ./own-weather -dev=false   # disable DevTools (F12 unavailable by engine design)
```

A Windows build is at `Downloads/OwnWeather/own-weather.exe` in the Acer
user profile on this machine (`C:\Users\Acer\Downloads\OwnWeather\`).

OwnWeather shows the same deterministic fixture forecast against animated
sky and condition scenes for five cities (Pune, London, Reykjavik, Stockholm, Moscow). There
is no network access: hourly and daily readings, sunrise and sunset times,
and the stale/offline states come from local fixtures in `fixtures.go`.

## Use

- City buttons switch city; the hour strip switches hour. Left/right arrow
  keys step the hour (wrapping past midnight), up/down switch city, Home/End
  jump to 00:00/23:00, `u` toggles °C/°F, `r` toggles reduced motion, and
  the space key plays/pauses animation.
- The sky follows local time: night stars and moon phase, dawn and dusk
  gradients, and day sun with rotating rays. Rain, snow, fog, clouds and
  thunderstorms layer over the sky; lightning flashes only during storm
  playback.
- **Reduced motion** stops CSS animation and playback. Changing city, hour
  or condition restarts the scene epoch and stops playback while reduced.
- Panels show hourly and daily strips, a past-heat-map of today so far
  (filled cells are past hours, hatched/muted cells are later today, `—`
  is the missing hour), a precipitation chart, a sunrise to sunset arc,
  and wind direction, humidity, UV index and air quality with text labels
  (a missing reading shows `—` and a "No reading" note).
- Panels use solid dark glass normally. In snow the engine's liquid
  glass appears only in the hero — `backdrop-filter: blur(6px)
  saturate(1.5) refract(8px)` over an icy translucent fill with dark
  text on the forecast pill and badge — while panels stay solid dark.
  Night scenes add a twinkling star field and a periodic shooting
  star; the sun follows its arc across the hero band as a full disc.
- London's fixture is stale and Reykjavik's is offline; the badge above the
  forecast names the state and its update time.

- On viewports 1200 px tall or more the dashboard grows its rows, type and
  widgets. The sun path and world map are drawn at their measured size
  (`layout.go`). Map outlines are Natural Earth 1:110m (public domain).
- Snow falls in three depth layers; Reykjavik and Stockholm show aurora on
  clear or cloudy nights. London's winter fixture includes snow hours.

## Verify

```sh
GOWORK=off go generate ./own-weather
GOWORK=off go test -count=1 -bench . -benchmem ./own-weather
GOWORK=off go vet ./own-weather
```

Set `OWN_WEATHER_PREVIEW=/tmp/weather.png` under `xvfb-run` to save a
capture from `TestWeatherApp`.

## Limitations

Fixtures are fixed data, not a live forecast service. Scene colours,
glass-panel contrast and motion are CSS over the fixture state; durations
are not simulated frame-by-frame in tests. Idle and animation costs are
measured separately by `BenchmarkWeatherIdle` and
`BenchmarkWeatherAnimation`.
