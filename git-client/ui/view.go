package ui

import "html/template"

// View is the template data for one frame. Rows, sidebar items, and detail
// lines are already windowed to the visible panes.
type View struct {
	Dark        bool
	Width       int
	Height      int
	Toolbar     Rect
	Sidebar     Rect
	CommitBox   Rect
	History     Rect
	Detail      Rect
	Status      Rect
	SplitSide   Rect
	SplitDetail Rect
	RepoName    string
	Branch      string
	Buttons     []Button
	SideItems   []SideItem
	Rows        []RowView
	DetailLines []DetailLine
	Insights    *InsightsView
	Loading     bool
	Skeleton    []SkeletonRow
	StatusText  string
	StatusError bool

	CommitFieldW  int
	CommitBtnW    int
	AmendBtnX     int
	AmendBtnW     int
	CommitSubject string
	CommitBody    string
	SubjectHint   string
	SubjectWarn   bool
	Amend         bool
	Pickaxe       string
	PickaxeOn     bool
	ShowTag       bool
	TagTop        int
	TagW          int
	TagName       string
}

// SkeletonRow is one pulsing placeholder row shown during the first load.
type SkeletonRow struct {
	Top     int
	H       int
	Pct     int
	DelayMs int
}

// Button is one toolbar action.
type Button struct {
	ID     string
	Action template.URL
	Text   string
	Label  string
	Active bool
}

// SideItem is one visible sidebar row.
type SideItem struct {
	Top     int
	H       int
	ID      string
	Action  template.URL
	Label   string
	Hint    string
	Class   string
	Text    string
	File    bool
	Status  string
	StClass string
}

// RowView is one visible commit row.
type RowView struct {
	Hash      string
	Class     string
	Action    template.URL
	Label     string
	Top       int
	H         int
	GraphW    int
	DotX      int
	DotY      int
	DotLeft   int
	DotTop    int
	RingLeft  int
	RingTop   int
	InnerLeft int
	InnerTop  int
	Color     int
	Merge     bool
	DotShown  bool
	Compact   bool
	Segs      []GraphSeg
	Lines     []GraphLine
	Badges    []BadgeView
	Subject   string
	Author    string
	Short     string
	Added     int
	Removed   int
	When      string
}

// GraphSeg is one graph line inside a row, in row-local pixels.
type GraphSeg struct {
	X1    int
	Y1    int
	X2    int
	Y2    int
	Color int
}

// GraphLine is one CSS-drawn graph segment inside a row, in row-local pixels.
// Rotate marks a diagonal line whose Angle is in degrees.
type GraphLine struct {
	Left   float64
	Top    float64
	Width  float64
	Height float64
	Angle  float64
	Rotate bool
	Color  int
}

// BadgeView is one ref badge beside a commit subject.
type BadgeView struct {
	Class string
	Text  string
}

// DetailLine is one visible row of the detail pane. Plain text rows use Text;
// file rows use Status and the stat fields; diff rows use OldNo, NewNo, Sign,
// Parts, and CodeX.
type DetailLine struct {
	Top     int
	H       int
	ID      string
	Action  template.URL
	Label   string
	Class   string
	Text    string
	File    bool
	Status  string
	StClass string
	Added   int
	Removed int
	AddW    int
	DelW    int
	Diff    bool
	OldNo   string
	NewNo   string
	Sign    string
	Parts   []DiffPart
	CodeX   int
	// paired marks a changed line whose word highlight is computed only
	// when the line enters the window. pairText is the opposite line.
	paired   bool
	pairText string
	// Blame is the author and short hash shown beside a diff line.
	Blame string
	// Split marks a side-by-side row. Left is removed or context, right is
	// added or context. Unified rows leave Split false.
	Split     bool
	LeftNo    string
	RightNo   string
	LeftText  string
	RightText string
	LeftKind  string
	RightKind string
}

// DiffPart is one run of a diff line. Highlight marks a word-level change.
type DiffPart struct {
	Text      string
	Highlight bool
}

// act builds a data-action token from a computed string. The inputs are
// internal constants or git hashes, never user markup.
func act(s string) template.URL { return template.URL(s) } //nolint:gosec // reason: action strings are internal constants or git hashes, never user HTML
