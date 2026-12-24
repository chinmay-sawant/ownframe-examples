# OwnAtomBuilder

Build atoms from protons, neutrons and electrons. Run from the repository root.

```sh
go run ./own-atom-builder
go run ./own-atom-builder -web -addr 127.0.0.1:8198
```

`-web` serves committed frames only, so the atom does not animate there.

## Use

- Change each count with its − / + buttons or by dragging its slider, or pick
  an element (1–20), an isotope or a preset atom.
- The card shows symbol, name, atomic and mass number, ion charge, and whether
  the nuclide is stable, radioactive (with half-life and decay mode) or not in
  the table. **Decay into …** applies one decay when the product is still in
  range.
- **Shells** draws electrons orbiting K–N; **Orbital cloud** draws probability
  dots for s, p and d orbitals.
- Keys: left/right element, up/down neutrons, +/- electrons, `o` view, `r`
  reduced motion.

The drawing is schematic and not to scale. All data is local, in `data.go`:
every stable isotope of elements 1–20, the longer-lived radioactive ones, and
abridged standard atomic weights. Half-lives are rounded. Ca-48 is listed as
radioactive (double beta decay).

## Verify

```sh
GOWORK=off go test -count=1 ./own-atom-builder
GOWORK=off go vet ./own-atom-builder
```
