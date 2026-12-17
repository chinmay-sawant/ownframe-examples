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

- [ ] Commit graph with colored lanes and ref badges
- [ ] Activity heatmap of commits per day
- [ ] Diff stat bars per file
- [ ] Contributors bar chart for the loaded history

### Phase 7: optimization, accessibility, release

- [ ] `-perf`, `-debug-addr`, `-no-animations`, `-cull` and `-retain` flags wired
- [ ] Keyboard-only use of every action
- [ ] Accessibility names for rows, buttons and diff lines
- [ ] Benchmarks for status, log parse and graph on a large history
- [ ] README with run steps and flags
- [ ] Listed in `maintenance.json` and the root `readme.md`
- [ ] `go vet`, `golangci-lint` and tests green in CI
