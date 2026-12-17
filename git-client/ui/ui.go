// Package ui is the git client window. It renders one fixed, window-sized
// page with toolbar, sidebar, windowed commit list, windowed detail pane, and
// status bar. Git calls run on a worker goroutine; results are applied on the
// page loop.
package ui

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/chinmay-sawant/ownframe"
	"github.com/chinmay-sawant/ownframe-examples/git-client/gitcli"
	"github.com/chinmay-sawant/ownframe-examples/git-client/graph"
)

const (
	// shutdownBudget is how long Close waits for the worker to join.
	shutdownBudget = 2 * time.Second
	// autoPollEvery is how often the tick asks git for working tree changes.
	autoPollEvery = 2 * time.Second
	// commitSubjectLimit is the recommended subject length in columns.
	commitSubjectLimit = 72
)

// discardReq is a pending discard that needs a confirm click first.
type discardReq struct {
	file      bool
	path      string
	untracked bool
	hunk      int
	patch     string
	all       bool
	stashRef  string
	tag       string
}

// Options configures a new screen.
type Options struct {
	// Repo is the repository the window shows.
	Repo *gitcli.Repo
	// Title is the window title. Empty means "Git Client".
	Title string
	// Width and Height are the initial frame size in CSS pixels.
	Width  int
	Height int
	// Theme is "light" or "dark". Empty reads the stored choice.
	Theme string
	// DataDir holds the theme preference file. Empty uses the user config dir.
	DataDir string
	// DevTools opens the window devtools overlay at startup.
	DevTools bool
	// Perf records pipeline timing for devtools and -debug-addr.
	Perf bool
	// NoAnimations turns the CSS motion and transition drivers off.
	NoAnimations bool
	// DisableCull turns the Config.CullWindow optimization off.
	DisableCull bool
	// DisableRetain turns the Config.RetainState optimization off.
	DisableRetain bool
}

// App is one git client screen.
type App struct {
	page      *ownframe.Page
	repo      *gitcli.Repo
	opts      Options
	work      *worker
	cancel    context.CancelFunc
	prefsPath string

	commits   []gitcli.Commit
	graphRows []graph.Row
	branches  []gitcli.Branch
	status    gitcli.Status
	selIdx    int

	detail      *gitcli.Detail
	detailHash  string
	detailDiffs []gitcli.FileDiff
	detailFile  int
	// detailScrollX is how many runes of diff code are scrolled off to the left.
	detailScrollX int
	detailLoading bool
	detailPending string
	detailCache   []DetailLine
	detailCacheOK bool

	wtPath       string
	wtStaged     bool
	wtDiff       *gitcli.FileDiff
	wtLoaded     bool
	confirm      *discardReq
	commitSubj   string
	commitBody   string
	amend        bool
	showInsights bool
	scope        gitcli.ScopeStats
	scopeKey     string
	scopeLoading bool
	reportNote   string
	scopeGen     uint64

	showStash   bool
	stashes     []gitcli.Stash
	stashLoaded bool

	blameOn      bool
	blameReady   bool
	blameLoading bool
	blameRev     string
	blamePath    string
	blame        []gitcli.BlameLine
	splitDiff    bool

	histPath     string
	pickaxe      string
	pickaxeDraft string

	compareOn      bool
	compareLoading bool
	compareLeft    string
	compareRight   string
	compare        *gitcli.Compare
	compareFile    int

	tagName string

	listScroll   int
	sideScroll   int
	detailScroll int
	loadGen      uint64
	loading      bool
	loadingMore  bool
	loaded       bool
	noMore       bool

	dark      bool
	ctrl      bool
	shift     bool
	lastCmd   string
	lastMs    int64
	statusErr string

	view  View
	viewW int
	viewH int
	// sidebarW and detailW are dragged pane widths. Zero keeps the default.
	sidebarW int
	detailW  int

	splitID     string
	splitDX     float64
	splitSide   int
	splitDetail int

	now       func() time.Time
	pollEvery time.Duration
	lastPoll  time.Time
	closed    bool
}

// New builds the screen, installs handlers and the tick, draws once, and
// starts loading the repository on the worker.
func New(ctx context.Context, opts Options) (*App, error) {
	if opts.Repo == nil {
		return nil, errors.New("ui: nil repository")
	}

	if opts.Theme != "" && opts.Theme != themeLightName && opts.Theme != themeDarkName {
		return nil, fmt.Errorf("ui: unknown theme %q", opts.Theme)
	}

	title := opts.Title
	if title == "" {
		title = "Git Client"
	}

	width, height := opts.Width, opts.Height
	if width <= 0 {
		width = DefaultWidth
	}

	if height <= 0 {
		height = DefaultHeight
	}

	prefsPath := themePath(opts.DataDir)
	stored, hasPrefs := readPrefs(prefsPath)
	dark := false

	switch opts.Theme {
	case themeDarkName:
		dark = true
	case "":
		if hasPrefs && stored.Theme == themeDarkName {
			dark = true
		}
	}

	var sidebarW, detailW int
	if hasPrefs {
		if stored.SidebarW > 0 {
			sidebarW = stored.SidebarW
		}

		if stored.DetailW > 0 {
			detailW = stored.DetailW
		}
	}

	sheet := lightTheme
	if dark {
		sheet = darkTheme
	}

	p, err := ownframe.NewWithOptions(ownframe.Config{
		Title:       title,
		HTML:        pageHTML,
		Theme:       sheet,
		Width:       width,
		Height:      height,
		MinWidth:    MinWidth,
		MinHeight:   MinHeight,
		Scrollbar:   ownframe.ScrollbarHidden,
		CullWindow:  !opts.DisableCull,
		RetainState: !opts.DisableRetain,
		DevTools:    opts.DevTools,
	}, ownframe.WithPerf(opts.Perf))
	if err != nil {
		return nil, err
	}

	if opts.NoAnimations {
		p.Window().SetAnimations(false)
		p.Window().SetTransitions(false)
	}

	workCtx, cancel := context.WithCancel(ctx)
	a := &App{
		page:        p,
		repo:        opts.Repo,
		opts:        opts,
		cancel:      cancel,
		prefsPath:   prefsPath,
		dark:        dark,
		sidebarW:    sidebarW,
		detailW:     detailW,
		selIdx:      -1,
		detailFile:  -1,
		compareFile: -1,
		now:         time.Now,
		pollEvery:   autoPollEvery,
		lastPoll:    time.Now(),
		loading:     true,
	}
	a.work = newWorker(workCtx, opts.Repo)
	p.Handle(a.handlers())
	p.SetTick(a.tick)
	p.Scroll().SetAllowScroll(false)

	if err := a.Redraw(ctx); err != nil {
		_ = a.Close()

		return nil, err
	}

	a.startLoad(jobLoad)

	return a, nil
}

// Page returns the ownframe page Run displays.
func (a *App) Page() *ownframe.Page { return a.page }

// View returns the last built template data.
func (a *App) View() View { return a.view }

// refresh rebuilds the template data from the current state and frame size.
func (a *App) refresh() {
	a.view = a.buildView()
}

// layout is the current pane split, including widths the user has dragged.
func (a *App) layout() paneLayout {
	w, h := a.page.Size()

	return layoutForWidths(w, h, a.sidebarW, a.detailW)
}

// Redraw rebuilds the view and draws the page.
func (a *App) Redraw(ctx context.Context) error {
	a.refresh()
	a.page.SetData(&a.view)

	return a.page.Redraw(ctx)
}

// Close stops the worker and cancels in-flight git calls. It is safe to call
// twice.
func (a *App) Close() error {
	if a.closed {
		return nil
	}

	a.closed = true
	a.cancel()
	a.work.close(shutdownBudget)

	return nil
}

// selectedHash returns the hash of the selected commit, or "".
func (a *App) selectedHash() string {
	if a.selIdx < 0 || a.selIdx >= len(a.commits) {
		return ""
	}

	return a.commits[a.selIdx].Hash
}

// indexByHash finds a commit in the loaded history.
func (a *App) indexByHash(hash string) int {
	for i, c := range a.commits {
		if c.Hash == hash {
			return i
		}
	}

	return -1
}
