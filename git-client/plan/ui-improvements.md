# UI improvements

Found by running the app and clicking through it (dark theme, 1770 x 1194 window).
Screenshots live in [screens/](screens/). Light theme is not captured yet.

## Findings

### Diff (screens/03-file-diff.png)
- Long lines wrap mid-token (`eRow.DotX` split over two lines). Features say they should scroll sideways.
- A wrapped line shows its number only on the first row, so the gutter looks broken.
- The hunk header is cut off at the right edge.
- Impact: high. Effort: medium.

### Changed files (screens/02-commit-selected.png)
- Names are clipped to `git-client/R`, `git-client/m`, `git-client/ui`, so files look identical.
- The stat bar and "+4 added, -1 removed" take the width the name needs.
- Impact: high. Effort: low.

### Detail pane header
- Title, author email and hash run past the right edge.
- Impact: medium. Effort: low.

### History list (screens/01-loaded.png)
- Ref badges are cut (`origin/feat/git-clie`), and the author column is cut (`Chinmay Sawai`).
- Impact: medium. Effort: low.

### Sidebar
- The last file row is cut at the bottom of the list.
- Long paths clip on the right; the useful part (the file name) is lost.
- Impact: medium. Effort: low.

### Insights (screens/04-insights-commit.png)
- See [insights.md](insights.md).

## Order of work
1. Diff wrapping and gutter.
2. Changed-file names.
3. Header and badge clipping.
4. Sidebar paths.
5. Light theme pass.
