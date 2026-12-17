package gitcli

// Field counts of the formats this package asks git for. They are named so a
// change to a format and to its parser stay together.
const (
	branchFields    = 5  // branchFormat
	logFields       = 7  // logFormat
	showFields      = 10 // Show's format: logFormat fields plus committer, time and body
	statusOrdinary  = 9  // "1 XY sub mH mI mW hH hI path"
	statusRenamed   = 10 // "2 XY sub mH mI mW hH hI Xscore path"
	statusUnmerged  = 11 // "u XY sub m1 m2 m3 mW h1 h2 h3 path"
	statusCodeWidth = 2  // the XY pair
	hunkHeaderWords = 3  // "@@", "-a,b", "+c,d"
	numstatFields   = 3  // "added<TAB>removed<TAB>path"
	decimal         = 10
)
