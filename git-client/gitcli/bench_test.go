package gitcli

import (
	"fmt"
	"strings"
	"testing"
)

const (
	benchLogCommits  = 20000
	benchStatusFiles = 5000
)

func benchLogOutput(n int) string {
	var b strings.Builder
	b.Grow(n * 160)

	for i := 0; i < n; i++ {
		fmt.Fprintf(&b, "%040x\x1f%040x\x1fAda\x1fada@example.com\x1f1700000000\x1fHEAD -> refs/heads/main\x1fcommit subject %d\x1e\n",
			i, i+1, i)
	}

	return b.String()
}

func benchStatusOutput(n int) string {
	var b strings.Builder
	b.Grow(n * 80)
	b.WriteString("# branch.oid 0123456789012345678901234567890123456789\x00")
	b.WriteString("# branch.head main\x00")

	for i := 0; i < n; i++ {
		fmt.Fprintf(&b, "1 .M N... 100644 100644 100644 aaa bbb file-%05d.go\x00", i)
	}

	return b.String()
}

func BenchmarkParseLogLarge(b *testing.B) {
	out := benchLogOutput(benchLogCommits)
	if got := len(ParseLog(out)); got != benchLogCommits {
		b.Fatalf("fixture parsed %d commits, want %d", got, benchLogCommits)
	}

	b.ReportAllocs()
	b.SetBytes(int64(len(out)))
	b.ResetTimer()

	for b.Loop() {
		_ = ParseLog(out)
	}
}

func BenchmarkParseStatusLarge(b *testing.B) {
	out := benchStatusOutput(benchStatusFiles)
	if got := len(ParseStatus(out).Files); got != benchStatusFiles {
		b.Fatalf("fixture parsed %d files, want %d", got, benchStatusFiles)
	}

	b.ReportAllocs()
	b.SetBytes(int64(len(out)))
	b.ResetTimer()

	for b.Loop() {
		_ = ParseStatus(out)
	}
}
