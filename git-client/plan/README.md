# git-client plan

A desktop Git client built as one ownframe page. It drives the real `git`
binary, so it works on any repository. The focus is visualization: a
commit graph, staged and unstaged change lists, and readable diffs in a
light and a dark theme.

Read next: [features.md](features.md), [themes.md](themes.md),
[architecture.md](architecture.md).

## Rules for this folder

- Examples use the public `ownframe` API only.
- Every phase ends with its tests green, `gofmt` clean, and one commit pushed
  to `feat/git-client`.
- Tick a box only when the work is done and checked, not when it is started.
- No mocks of git. Tests create throwaway repositories with `git init` in
  `t.TempDir()`.

## Phase checklist

### Phase 0: plan and pin

- [x] Branch `feat/git-client` in ownframe-examples
- [x] ownframe pseudo-version pinned to master `69199b9e`
- [x] Features, dark and light themes, and architecture written down
- [x] Plan committed and pushed

### Phase 1: git layer (`gitcli`)

- [x] Runner: `git` with a timeout, fixed `LC_ALL=C`, no pager, no prompts
- [x] Status: branch line, ahead and behind, staged, unstaged, untracked, renames
- [x] Log: hash, parents, refs, author, date, subject, with a page size
- [x] Branches and tags: local, remote, current, upstream
- [x] Diff: unified diff parsed to files, hunks and lines with old and new numbers
- [x] Write operations: stage, unstage, discard, commit, checkout
- [x] Hunk staging through `git apply --cached`
- [x] Tests on temporary repositories, including a merge, a rename and a binary file

### Phase 2: graph (`graph`)

- [x] Lane assignment from parent links, newest first
- [x] Stable colors per lane, merge and fork edges
- [x] Row output that the view turns into inline SVG
- [x] Tests: linear, fork, merge, octopus, many branches

### Phase 3: shell and themes (`ui`)

- [x] Page template with toolbar, sidebar, commit list, detail pane and status bar
- [x] Light and dark sheets through custom properties and `SetTheme`
- [x] Theme choice kept between runs
- [x] Commit list windowed to the viewport
- [x] Click and keyboard navigation (j, k, Enter, Ctrl+T for theme)

### Phase 4: commit detail and diff

- [x] Commit detail: message, author, stats, changed files
- [x] Diff view with line numbers, added and removed colors, hunk headers
- [x] Word-level highlight inside changed lines
- [x] File list with a status icon per file

### Phase 5: working tree and staging

- [x] Unstaged and staged lists with counts
- [x] Stage and unstage a file, a hunk, or everything
- [x] Commit box with subject length hint
- [x] Discard with a confirm step
- [x] Refresh when the working tree changes

### Phase 6: visualizations

- [x] Commit graph with colored lanes and ref badges
- [x] Activity heatmap of commits per day
- [x] Diff stat bars per file
- [x] Contributors bar chart for the loaded history

### Phase 7: optimization, accessibility, release

- [x] `-perf`, `-debug-addr`, `-no-animations`, `-cull` and `-retain` flags wired
- [x] Keyboard-only use of every action
- [x] Accessibility names for rows, buttons and diff lines
- [x] Benchmarks for status, log parse and graph on a large history
- [x] README with run steps and flags
- [x] Listed in `maintenance.json` and the root `readme.md`
- [x] `go vet`, `golangci-lint` and tests green in CI

### Phase 8: screenshot review and diff readability

Evidence: [screens/](screens/), findings in [ui-improvements.md](ui-improvements.md).

- [x] Diff lines scroll sideways instead of wrapping mid-token
- [x] Wrapped or clipped diff lines keep their line-number gutter
- [x] Changed-file names get the width; the stat text moves under or shrinks
- [x] Commit title, hash and hunk header wrap or truncate with an ellipsis, never run off the pane
- [x] Ref badges truncate with a tooltip; author column gets a sensible minimum
- [x] Sidebar file list shows the last rows fully and truncates paths from the left
- [x] Re-take the screenshots in dark and light and compare
- [x] Tests green, `gofmt` clean, one commit

### Phase 9: insights polish

Details in [insights.md](insights.md).

- [x] Insights lines no longer clip at the pane edge
- [x] Card layout with clear headings, one bar style, consistent spacing
- [x] Insights opens fast or shows a progress state; no blank pane while it loads
- [x] Tests green, `gofmt` clean, one commit

### Phase 10: insights report and trends

- [x] Report export: Markdown summary of the current scope, saved to a file
- [x] Weekly trend chart: commits and churn per week
- [x] Churn hotspots and bus-factor list
- [x] Commit size distribution and time-of-day pattern
- [x] Tests on temporary repositories, `gofmt` clean, one commit

### Phase 11: new git features

Each item is one feature, one commit. Pick the order with the owner.

- [x] Stash manager: list, apply, pop and drop
- [x] Blame view beside a file diff
- [x] File history: log of one file, jump to a commit
- [x] Branch compare: commits and combined diff between two refs
- [x] Cherry-pick and revert from the commit detail
- [x] Search commits by content added or removed
- [x] Tag create and delete
- [x] Side-by-side diff mode
- [x] Copy a patch or save a commit as `.patch`
