# Insights improvements

Today the Insights tab is text lines plus one bar chart (`ui/insights.go`, `gitcli/scope.go`).
Screenshot: [screens/04-insights-commit.png](screens/04-insights-commit.png).

## Problems seen
- The "Selected" and "Languages" lines clip at the right edge.
- No cards or sections beyond one heading; the numbers are hard to scan.
- It takes about 15 seconds to appear on this repo, with a blank pane meanwhile.
- No way to save or share what it shows.

## Styling
- Card per topic: Scope, Size, Languages, Where it changed, Authors.
- One bar style and one number format everywhere.
- Text wraps or truncates with an ellipsis, never runs off the pane.
- Loading state with a short message.

## New data
- Report export: Markdown file of the current scope.
- Weekly trend: commits and lines changed per week.
- Churn hotspots: files changed most often.
- Bus factor: files mostly written by one author.
- Commit size distribution and time-of-day pattern.
- Test-to-code ratio over time.

## Rules
- Built on `ScopeStats`; add fields rather than a second query path.
- Tests use temporary repositories, no mocks of git.
