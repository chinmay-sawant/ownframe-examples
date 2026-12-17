# Contributing

1. Fork, branch, and open a pull request against `master`.
2. Keep each example in its own top-level folder (or under `builder/` for apps written with the Go `ui` builder). Retired apps go in `backup/`.
3. Build from the public ownframe API only. Do not copy code from `ownframe/internal/`; ask for an export instead.
4. Add the folder to `maintenance.json` (`experimental` unless it teaches one library capability). Run `python3 scripts/check-examples.py`.
5. Run `golangci-lint run ./<folder>/...` (v2.15.0, config in `.golangci.yml`), `go vet -p 1 ./<folder>/...` and `go test -p 1 ./<folder>/...` before pushing. Do not run `go build ./...`: it links every example and drops binaries in the working tree.
6. To test against an unreleased library change, use the local `go.work` described in the README.
