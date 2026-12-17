# Architecture

```
git-client/
  main.go          flags, window
  gitcli/          runs git, parses output (no UI imports)
  graph/           lane layout for the commit graph (no git, no UI)
  ui/              ownframe page, state, view model, template
  plan/            these documents
```

Dependencies point one way: `ui` imports `gitcli` and `graph`. `graph`
takes plain commit data, so it is tested without git.

## gitcli

- `Run(ctx, dir, args...)` starts `git` with `LC_ALL=C`, `GIT_PAGER=cat`,
  `GIT_TERMINAL_PROMPT=0` and a timeout. Output is returned whole.
- Machine-readable formats only: `status --porcelain=v2 -z --branch`,
  `log` with a `%x1f` and `%x1e` separated format, `diff` unified.
- Every call takes a context, so the UI can cancel a stale request.
- A `Repo` value holds the directory and offers typed methods: `Status`,
  `Log`, `Branches`, `Diff`, `Stage`, `Unstage`, `Commit`, `Checkout`,
  `ApplyPatch`, `DiscardHunk`, `Fetch`.
- Parsers are pure functions on strings, so they are tested on fixtures and
  on real repositories created in a temp directory.

## graph

Input is commits in log order with parent hashes. Output is one `Row` per
commit: the lane of the commit, the lanes passing through, and the edges to
parents. A lane is a column index. Each lane keeps one color index for as long
as it lives, so a branch keeps its color down the page.

The algorithm keeps a list of open lanes, each waiting for a hash:

1. Find the lane waiting for this commit. If none, open a new lane.
2. The first parent takes over that lane. Other parents take a free lane or
   join a lane already waiting for them (a merge edge).
3. A lane with no parent closes.

## ui

- One `App` owns the page, the repo, and the state: selection, scroll
  window, active theme, loaded commits.
- Git calls run on a worker goroutine. Results are queued and applied on the
  page loop, because a `Page` is single-threaded.
- The view model is a plain struct. The template is `html/template` with no
  logic beyond loops and conditions.
- Rows have a fixed height, so `Config.CullWindow` skips layout for rows off
  screen.
- With `RetainState`, selecting a row, hover, and stage clicks use
  `PatchElement` on the one element that changed.
- The working tree lists sit in the sidebar above the commit box. The detail
  pane shows working file diffs with per-hunk actions, and the tick polls git
  for working tree changes.
- The graph is inline SVG per row, so each row is one op group and a scroll
  never rebuilds lanes. The Insights view draws the activity heatmap and
  contributors bar chart in the detail pane.

## Testing

- `gitcli`: real repositories in `t.TempDir()` built by a helper that runs
  `git init`, commits, branches and merges with fixed author and date.
- `graph`: table tests on hand-built commit lists.
- `ui`: headless pages. Click an action, then assert on
  `page.Probe().Display()` and on the repository state, not on text alone.
- A benchmark loads a generated 20,000 commit history and measures status,
  log parse, graph layout and first paint.

## Flags

- `-repo` path, default the current directory
- `-theme` light or dark, default the stored choice
- `-perf` records pipeline timing (`ownframe.WithPerf`)
- `-debug-addr` loopback profiling, needs `-tags ownframe_debug`
- `-no-animations` turns the CSS motion driver off
- `-cull` and `-retain` switch the two optimizations, both on by default
