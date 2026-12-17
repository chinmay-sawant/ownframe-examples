package graph

import (
	"fmt"
	"testing"
)

func c(hash string, parents ...string) Commit { return Commit{Hash: hash, Parents: parents} }

func has(row Row, s Seg) bool {
	for _, g := range row.Segs {
		if g == s {
			return true
		}
	}

	return false
}

func TestLinearHistoryStaysInOneLane(t *testing.T) {
	rows := Layout([]Commit{c("c", "b"), c("b", "a"), c("a")})
	if len(rows) != 3 || MaxWidth(rows) != 1 {
		t.Fatalf("rows=%d width=%d", len(rows), MaxWidth(rows))
	}

	color := rows[0].Color

	for i, r := range rows {
		if r.Lane != 0 || r.Color != color {
			t.Fatalf("row %d = %+v", i, r)
		}
	}

	// The tip has no line above it, the root has none below.
	if has(rows[0], Seg{Top: 0, Bottom: None, Color: color}) {
		t.Fatal("tip has an incoming line")
	}

	if !has(rows[2], Seg{Top: 0, Bottom: None, Color: color}) || has(rows[2], Seg{Top: None, Bottom: 0, Color: color}) {
		t.Fatalf("root segs = %+v", rows[2].Segs)
	}
}

func TestForkOpensASecondLaneAndJoinsAtTheBase(t *testing.T) {
	// main tip m and feature tip f both descend from base b.
	rows := Layout([]Commit{c("m", "b"), c("f", "b"), c("b")})

	if rows[0].Lane != 0 || rows[1].Lane != 1 {
		t.Fatalf("lanes = %d, %d", rows[0].Lane, rows[1].Lane)
	}

	// Row 1: lane 0 passes through while f sits in lane 1.
	if !has(rows[1], Seg{Top: 0, Bottom: 0, Color: rows[0].Color}) {
		t.Fatalf("lane 0 does not pass row 1: %+v", rows[1].Segs)
	}

	// Row 2: the base takes lane 0 and lane 1 ends at its dot.
	if rows[2].Lane != 0 || !has(rows[2], Seg{Top: 1, Bottom: None, Color: rows[1].Color}) {
		t.Fatalf("base row = %+v", rows[2])
	}

	if rows[0].Color == rows[1].Color {
		t.Fatal("two live branches share a color")
	}
}

func TestMergeDrawsASecondParentEdge(t *testing.T) {
	// m merges a (first parent) and f (second); both descend from base.
	rows := Layout([]Commit{c("m", "a", "f"), c("a", "base"), c("f", "base"), c("base")})

	m := rows[0]
	if !m.Merge || m.Lane != 0 {
		t.Fatalf("merge row = %+v", m)
	}

	if !has(m, Seg{Top: None, Bottom: 0, Color: m.Color}) {
		t.Fatalf("first parent line missing: %+v", m.Segs)
	}

	var toLane1 bool

	for _, g := range m.Segs {
		toLane1 = toLane1 || (g.Top == None && g.Bottom == 1)
	}

	if !toLane1 {
		t.Fatalf("second parent line missing: %+v", m.Segs)
	}

	if rows[1].Lane != 0 || rows[2].Lane != 1 {
		t.Fatalf("a, f lanes = %d, %d", rows[1].Lane, rows[2].Lane)
	}

	if MaxWidth(rows) != 2 {
		t.Fatalf("width = %d, want 2", MaxWidth(rows))
	}
}

func TestOctopusUsesOneLanePerParent(t *testing.T) {
	rows := Layout([]Commit{c("o", "a", "b", "d"), c("a"), c("b"), c("d")})
	if MaxWidth(rows) != 3 {
		t.Fatalf("width = %d, want 3", MaxWidth(rows))
	}

	if rows[1].Lane != 0 || rows[2].Lane != 1 || rows[3].Lane != 2 {
		t.Fatalf("lanes = %d %d %d", rows[1].Lane, rows[2].Lane, rows[3].Lane)
	}
}

func TestSecondParentReusesAnOpenLane(t *testing.T) {
	// x and y both name base; y's second parent is a lane already waiting.
	rows := Layout([]Commit{c("x", "base"), c("y", "p", "base"), c("p", "base"), c("base")})
	if got := MaxWidth(rows); got > 3 {
		t.Fatalf("width = %d, lane reuse should keep it at 3 or fewer", got)
	}
}

func TestMissingParentKeepsItsLaneOpen(t *testing.T) {
	rows := Layout([]Commit{c("b", "a"), c("c", "a")})
	if len(rows) != 2 || rows[1].Lane != 1 {
		t.Fatalf("rows = %+v", rows)
	}
}

func TestEveryLaneStaysInsideTheReportedWidth(t *testing.T) {
	var commits []Commit

	// A ladder of 60 short branches that merge back one by one.
	prev := "m0"
	for i := 0; i < 60; i++ {
		f := fmt.Sprintf("f%d", i)
		m := fmt.Sprintf("m%d", i+1)
		commits = append(commits, c(m, prev, f), c(f, prev))
		prev = m
	}

	for i, r := range Layout(commits) {
		for _, g := range r.Segs {
			if g.Top >= r.Width || g.Bottom >= r.Width {
				t.Fatalf("row %d: seg %+v outside width %d", i, g, r.Width)
			}
		}
	}
}

func BenchmarkLayout20000(b *testing.B) {
	commits := make([]Commit, 20000)
	for i := range commits {
		commits[i] = c(fmt.Sprintf("h%d", i), fmt.Sprintf("h%d", i+1))
		if i%7 == 0 {
			commits[i].Parents = append(commits[i].Parents, fmt.Sprintf("h%d", i+3))
		}
	}

	b.ReportAllocs()

	for b.Loop() {
		_ = Layout(commits)
	}
}
