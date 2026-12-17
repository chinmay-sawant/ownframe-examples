# git-client

A desktop Git client built as one ownframe page. It runs the real `git` binary in the repository you point it at, so it works on any repository.

## Run

Run from the ownframe-examples root:

```sh
go run ./git-client -repo /path/to/repo
```

`-repo` defaults to the current directory.

## Flags

- `-repo path`: repository to open. Default `.`.
- `-theme light|dark`: override the stored theme choice.
- `-dev`: open the developer tools dock at startup. Default true, use `-dev=false` to hide it.
- `-perf`: record pipeline timing for devtools and `-debug-addr`. Default true, use `-perf=false` to turn it off.
- `-debug-addr host:port`: serve window profiling on a loopback address. Needs `-tags ownframe_debug`.
- `-no-animations`: turn the CSS motion and transition drivers off.
- `-cull`: enable the vertical cull window on the commit list. Default true, use `-cull=false` to turn off.
- `-retain`: keep retained layout state for element patches. Default false; the app redraws whole views rather than patching elements, so keeping it off saves memory.

The theme choice is stored in `ui.json` under `os.UserConfigDir()/ownframe/git-client/`.

Developer tools open at startup with `-dev=true` and `-perf=true`. `F12` or `Ctrl+Shift+I` toggles the devtools dock.

## Keyboard

- `j` / `k` or Arrow Down / Arrow Up move the commit selection.
- `Enter` opens the selected commit, or returns to its changed-file list from a file diff.
- `s` stages the open working file or all unstaged changes.
- `u` unstages the open working file or all staged changes.
- `d` asks to discard the open unstaged working file, then `Tab` to Confirm discard and `Enter`.
- `r` refreshes the repository snapshot.
- `f` fetches remote branches and tags.
- `i` toggles the insights charts.
- `Ctrl+T` switches the light and dark themes.
- `Escape` closes a confirm prompt, working file view, commit file diff, or the insights view.
- `Tab` and `Shift+Tab` move focus through toolbar, change, history, and detail buttons. `Space` or `Enter` activates the focused button. Form fields edit normally.

## Layout

The sidebar lists staged and unstaged files with counts, then local branches, remote branches, and tags. The commit box sits at the bottom of the sidebar. Its subject hint warns past 72 columns, and Enter in the subject commits or amends. Amend toggles amending. The history pane draws the commit graph with CSS lanes and dots, not per-row images, plus ref badges and each commit's `+added -removed` line counts beside its time. The detail pane shows commit metadata, message, explicit added/removed totals, changed files, and unified diffs with line numbers and word-level highlights. Merge commits show their change totals against the first parent. It also shows working tree file diffs with hunk actions and the Insights view with the 53-week activity heatmap and contributor bars.

Git calls run on a worker goroutine. The tick drains worker results, handles window resize, and polls `git status` every two seconds. A status-only poll that matches the loaded snapshot skips the history reload, layout, and redraw; only a real change reloads commits and branches. Detail rows are cached while scrolling, and large diffs compute word highlights only for visible rows.

## Test and lint

```sh
go test ./git-client/...
go test -race ./git-client/...
go vet ./git-client/...
golangci-lint run ./git-client/...
```

Benchmarks:

```sh
go test ./git-client/gitcli -run '^$' -bench .
go test ./git-client/graph -run '^$' -bench .
```

The plan and architecture notes are in [plan/README.md](plan/README.md).
