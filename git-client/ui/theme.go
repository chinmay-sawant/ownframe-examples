package ui

// The theme names stored in the preference file and accepted by -theme.
const (
	themeLightName = "light"
	themeDarkName  = "dark"
)

// lightTheme and darkTheme are the two sheets from plan/themes.md. Each sets
// every custom property the template reads, and neither sets geometry, so a
// switch changes paint and moves no box.
const lightTheme = `
:root {
  --bg:#f6f8fa; --panel:#ffffff; --row:#ffffff; --row-alt:#f6f8fa;
  --sel:#ddf4ff; --hover:#eaeef2;
  --fg:#1f2328; --muted:#59636e; --line:#d1d9e0;
  --accent:#0969da; --btn:#f6f8fa; --btn-line:#d1d9e0;
  --add-bg:#e6ffec; --add-fg:#116329; --add-word:#abf2bc;
  --del-bg:#ffebe9; --del-fg:#82071e; --del-word:#ffc1ba;
  --hunk-bg:#ddf4ff;
  --lane0:#0969da; --lane1:#1a7f37; --lane2:#bf3989; --lane3:#9a6700;
  --lane4:#8250df; --lane5:#cf222e; --lane6:#0a7e8c; --lane7:#6e7781;
  --heat0:#ebedf0; --heat1:#9be9a8; --heat2:#40c463; --heat3:#30a14e; --heat4:#216e39;
}
`

const darkTheme = `
:root {
  --bg:#0d1117; --panel:#151b23; --row:#0d1117; --row-alt:#121820;
  --sel:#1f3a5f; --hover:#1c2330;
  --fg:#e6edf3; --muted:#9198a1; --line:#30363d;
  --accent:#4493f8; --btn:#212830; --btn-line:#3d444d;
  --add-bg:#12261e; --add-fg:#7ee787; --add-word:#1f6f3a;
  --del-bg:#2d1618; --del-fg:#ffa198; --del-word:#8e2a30;
  --hunk-bg:#16283f;
  --lane0:#58a6ff; --lane1:#56d364; --lane2:#f778ba; --lane3:#e3b341;
  --lane4:#bc8cff; --lane5:#ff7b72; --lane6:#39c5cf; --lane7:#8b949e;
  --heat0:#161b22; --heat1:#0e4429; --heat2:#006d32; --heat3:#26a641; --heat4:#39d353;
}
`

// themeName is the stored and printed theme name.
func (a *App) themeName() string {
	if a.dark {
		return themeDarkName
	}

	return themeLightName
}

// toggleTheme switches the light and dark sheets and persists the choice.
func (a *App) toggleTheme() {
	next := !a.dark
	sheet := lightTheme
	if next {
		sheet = darkTheme
	}

	if err := a.page.SetTheme(sheet); err != nil {
		a.statusErr = err.Error()

		return
	}

	a.dark = next
	a.statusErr = ""

	if err := writeTheme(a.prefsPath, a.themeName()); err != nil {
		a.statusErr = "theme save: " + err.Error()
	}
}
