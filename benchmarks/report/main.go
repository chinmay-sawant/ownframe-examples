// Command report turns benchmarks/out/results.tsv into markdown tables: the
// median of each metric per toolkit and row count, the winner and the ratio.
package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"slices"
	"strconv"
	"strings"
)

type key struct {
	toolkit string
	rows    int
}

const (
	argCount  = 2
	bigNumber = 100
	midNumber = 10
)

//nolint:gochecknoglobals // fixed table of the reported metrics, read-only
var metrics = []struct {
	name, title, unit string
	div               float64
}{
	{"build_ms", "First build and layout (cold, first thing the process does)", "ms", 1},
	{"warm_ms", "Second build and layout in the same process (warm)", "ms", 1},
	{"click_ms", "Select a row and rebuild the view (per click)", "ms", 1},
	{"click_bytes", "Memory allocated per click", "KiB", 1024},
	{"rss_kb", "Peak RSS of the whole process", "MiB", 1024},
}

func main() {
	if len(os.Args) != argCount {
		log.Fatal("usage: report results.tsv")
	}
	f, err := os.Open(os.Args[1]) //nolint:gosec // the path is the results file the operator passes on purpose
	if err != nil {
		log.Fatal(err)
	}
	defer func() { _ = f.Close() }()

	data := map[key]map[string][]float64{}
	seen := map[int]bool{}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		k := key{}
		vals := map[string]float64{}
		for _, field := range strings.Fields(sc.Text()) {
			name, val, ok := strings.Cut(field, "=")
			if !ok {
				continue
			}
			switch name {
			case "toolkit":
				k.toolkit = val
			case "rows":
				k.rows, _ = strconv.Atoi(val)
			default:
				vals[name], _ = strconv.ParseFloat(val, 64)
			}
		}
		if data[k] == nil {
			data[k] = map[string][]float64{}
		}
		for n, v := range vals {
			data[k][n] = append(data[k][n], v)
		}
		seen[k.rows] = true
	}
	var rowSets []int
	for r := range seen {
		rowSets = append(rowSets, r)
	}
	slices.Sort(rowSets)

	for _, m := range metrics {
		fmt.Printf("### %s\n\n| Rows | ownframe | ownframe, direct patch | MyGo | Faster (ownframe vs MyGo) | By |\n|---:|---:|---:|---:|---|---:|\n", m.title)
		for _, r := range rowSets {
			o := median(data[key{"ownframe", r}][m.name]) / m.div
			g := median(data[key{"mygo", r}][m.name]) / m.div
			p := median(data[key{"ownframe-patch", r}][m.name]) / m.div
			win, ratio := "ownframe", g/o
			if g < o {
				win, ratio = "MyGo", o/g
			}
			pcell := num(p) + " " + m.unit
			if m.name == "rss_kb" || m.name == "click_bytes" && false {
				pcell = num(p) + " " + m.unit
			}
			fmt.Printf("| %d | %s %s | %s | %s %s | %s | %.2fx |\n", r, num(o), m.unit, pcell, num(g), m.unit, win, ratio)
		}
		fmt.Println()
	}
}

func median(v []float64) float64 {
	if len(v) == 0 {
		return 0
	}
	s := slices.Clone(v)
	slices.Sort(s)
	return s[len(s)/2]
}

func num(v float64) string {
	switch {
	case v >= bigNumber:
		return fmt.Sprintf("%.0f", v)
	case v >= midNumber:
		return fmt.Sprintf("%.1f", v)
	}
	return fmt.Sprintf("%.2f", v)
}
