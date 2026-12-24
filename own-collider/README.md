# OwnCollider

A particle accelerator prototype. **It is an illustrative model, not a physics
simulation**: masses, rates and track shapes are chosen to look right.

```sh
go run ./own-collider
go run ./own-collider -web -addr 127.0.0.1:8198   # still picture, no animation
```

## Use

- **Inject** fills the ring with two counter-rotating beams. The energy slider
  (20–200 GeV collision energy) sets their speed.
- **Collide** opens the detector view and bursts one event from the centre.
  **Collide ×100** records a batch and shows the last one. **Ring view** goes
  back. Keys: `i`, space, `r`.
- The **magnetic field** slider (0–4 T) bends charged tracks, tighter when
  stronger. Photons and neutral hadrons (dashed) stay straight.
- The histogram collects the invariant mass of every collision. A Z peak
  (91 GeV) appears from 91 GeV and a Higgs peak (125 GeV) from 125 GeV. Both
  rates are hugely exaggerated so the peaks show after a few hundred events.

## How it draws

Controls and histogram are HTML/CSS. The ring and trails are one Kage shader
(`scene.kage`) drawn into an offscreen image at most 1280 px wide, only when
something moves. The window wraps `ownframe.NewGame` and lays that image over
the page's `#stage` box, which avoids the readback and JPEG round trip that
`SetImage` needs. Without a GPU window (tests, `-web`) a plain CPU picture is
set with `SetImage` on each input.
