package main

// Shared contract between the content/pagination, edition/theme/font and
// app files. Keep this file small: every other file builds to it.

// Block is one unit of article flow. ID is stable across editions, fonts,
// widths and page modes, so PRESS-10 can compare paragraph IDs.
type Block struct {
	ID   string // "p-001", "h-002", "f-003" ...
	Kind string // "p", "h2", "figure", "quote", "list", "olist", "table", "rule"
	HTML string // complete element markup, already escaped; carries id="<ID>"
	// Lines is a rough height weight in body lines at 1 column / 640px
	// measure, used by paginate to place blocks on pages.
	Lines int
}

// Article is a whole story: masthead fields plus ordered blocks.
type Article struct {
	ID       string // "coast", "kyoto", "bidi"
	Kicker   string
	Title    string
	Deck     string
	Byline   string
	Lang     string // BCP-47, "en", "ja", "ar"
	Vertical bool   // vertical-rl reading (Japanese edition)
	RTL      bool   // article-level direction is right-to-left
	Blocks   []Block
}

// Edition is a publication style: type, rules, image treatment.
type Edition struct {
	ID       string // "newspaper", "fashion", "travel", "science", "sports", "architecture", "retro", "tokyo", "bidi"
	Name     string // "The Daily Ledger"
	Tagline  string
	Article  string // Article.ID this edition shows by default
	Cols     int    // default column count
	CSS      string // all rules scoped under .ed-<ID>; uses the CSS variables below
	BodyFont string // default body family name (as registered in fonts.go)
	Fonts    []string
	Vertical bool
	Swatch   [3]string // three hex colours for the picker chip
}

// Theme recolours any edition. CSS is scoped under .th-<ID> and only sets
// custom properties plus a few surface rules.
type Theme struct {
	ID   string // "light", "dark", "sepia", "paper"
	Name string
	CSS  string
}

// DOM and CSS-variable contract (editions/themes style this, press.html and
// content produce it).
//
//	<div id="press" class="press ed-ID th-ID" style="--cols:3;--fs:17px;...">
//	  <div class="sheet">                 one per page in paged mode, one in scroll mode
//	    <header class="masthead">
//	      <p class="kicker"> <h1 class="headline"> <p class="deck"> <p class="byline">
//	    </header>
//	    <div class="flow">                the multicol container (column-count: var(--cols))
//	      blocks: <p id="p-001">, <h2 id="h-002">, <figure class="fig round|wide" id="f-003">
//	              <div class="art art-NAME"></div><figcaption>..</figcaption></figure>,
//	              <blockquote class="pull" id=..>, <ul>, <ol class="counted">,
//	              <table class="data">
//	    </div>
//	    <footer class="folio"><span class="folio-l"></span><span class="folio-r"></span></footer>
//	  </div>
//	</div>
//
// Custom properties set inline on #press by the app (editions use them with
// fallbacks): --cols, --fs (body font size), --lh (unitless line height),
// --measure (max reading width in px), --gap (column gap px), --indent (em),
// --track (letter-spacing em), --body-font, --head-font (family stacks,
// optional override), --ink, --paper, --accent, --muted, --rule (set by
// themes; editions may add their own accents).
