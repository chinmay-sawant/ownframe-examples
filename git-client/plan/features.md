# Features

The feature list, ordered by phase. Each item says what the user sees.

## History

- Commit list, newest first, 200 commits per page, more on scroll.
- One graph column with colored lanes, merge and fork curves, and a dot per
  commit. Merge commits get a ring.
- Ref badges beside the subject: branch, remote branch, tag, `HEAD`.
- Short hash, author, and relative date per row.
- Filter by branch, by author, or by text in the subject.
- Selecting a row opens its detail on the right.

## Commit detail

- Full message, author, committer, date, full hash with a copy button.
- Parent links that jump to the parent commit.
- Changed files with a status letter (A, M, D, R) and a stat bar.
- Click a file to open its diff.

## Diff

- Unified view with old and new line numbers.
- Added lines in green, removed lines in red, hunk headers in a muted band.
- Word-level highlight inside a changed line pair.
- Binary files show a size change, not content.
- Long lines scroll sideways inside the diff, not the page.

## Working tree

- Two lists: **Unstaged** and **Staged**, each with a count.
- Untracked files sit in Unstaged with a `?` mark.
- Stage or unstage a file, a hunk, or all files.
- Discard a file or a hunk after a confirm step.
- Commit box with a subject line and body. A counter warns past 72 columns.
- Amend the last commit.

## Branches

- Sidebar groups: Local, Remote, Tags.
- Current branch marked, with ahead and behind counts against its upstream.
- Check out a branch. Create a branch from a commit.
- A dirty tree blocks a checkout and says why.

## Visualizations

- Commit graph (the main one), drawn as inline SVG.
- Activity heatmap: 53 weeks by 7 days of commit counts.
- Contributors chart: top authors by commits in the loaded history.
- Diff stat bar per file: added and removed share of the change.

## Shell

- Toolbar: Fetch, Refresh, Theme, Search.
- Status bar: repository path, branch, last command and its time.
- Dark and light theme, kept between runs.
- Keyboard: `j` and `k` move, `Enter` opens, `s` stages, `u` unstages,
  `Ctrl+T` switches theme, `/` searches.

## Out of scope for the first release

Push and pull with credentials, rebase, stash, submodules, and merge
conflict resolution. These need prompts and long-running processes, so they
come after the core views are solid.

## ownframe features used

- `Config.CullWindow` for the commit list, so rows outside the viewport skip
  layout.
- `Config.RetainState` with `Page.PatchElement`, so selecting a row or hover
  changes one element instead of rebuilding the page.
- `Page.SetTheme` for the two sheets.
- `ownframe.WithPerf` behind `-perf`, and `-debug-addr` behind
  `-tags ownframe_debug`.
- `Window().SetAnimations(false)` behind `-no-animations`.
- Inline SVG for the graph, heatmap and charts.
- Handlers: `Click`, `KeyDown`, `Type`, `Backspace`, `Submit`, `Wheel`.
