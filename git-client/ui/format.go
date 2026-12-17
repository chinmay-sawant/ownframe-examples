package ui

import (
	"fmt"
	"strings"
	"time"

	"github.com/chinmay-sawant/ownframe-examples/git-client/gitcli"
)

const (
	hoursPerDay  = 24
	daysPerWeek  = 7
	daysPerYear  = 365
	dateLayout   = "2006-01-02 15:04 UTC"
	monthDay     = "Jan 2"
	yearLayout   = "2006"
	statusJoiner = " · "
)

// relativeTime prints a short age like "2h" or a date for older commits.
func relativeTime(t, now time.Time) string {
	if t.IsZero() {
		return ""
	}

	d := now.Sub(t)
	if d < 0 {
		d = 0
	}

	switch {
	case d < time.Minute:
		return "now"
	case d < time.Hour:
		return fmt.Sprintf("%dm", int(d/time.Minute))
	case d < hoursPerDay*time.Hour:
		return fmt.Sprintf("%dh", int(d/time.Hour))
	case d < daysPerWeek*hoursPerDay*time.Hour:
		return fmt.Sprintf("%dd", int(d/(hoursPerDay*time.Hour)))
	case d < daysPerYear*hoursPerDay*time.Hour:
		return t.UTC().Format(monthDay)
	default:
		return t.UTC().Format(yearLayout)
	}
}

// formatDate prints a full UTC timestamp for the detail pane.
func formatDate(t time.Time) string {
	if t.IsZero() {
		return ""
	}

	return t.UTC().Format(dateLayout)
}

// commitCount prints the loaded commit count.
func commitCount(n int) string {
	if n == 1 {
		return "1 commit"
	}

	return fmt.Sprintf("%d commits", n)
}

// branchLabel returns the branch shown in the toolbar and status bar.
func branchLabel(st gitcli.Status) string {
	if st.Detached || st.Branch == "(detached)" {
		return "detached"
	}

	if st.Branch == "" {
		return "no branch"
	}

	return st.Branch
}

// joinStatus builds the status bar text from its non-empty parts.
func joinStatus(parts ...string) string {
	kept := make([]string, 0, len(parts))
	for _, part := range parts {
		if part != "" {
			kept = append(kept, part)
		}
	}

	return strings.Join(kept, statusJoiner)
}
