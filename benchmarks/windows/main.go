//go:build windows

// Command windows is the self-contained Windows run of the ownframe versus
// MyGo table benchmark.
//
// It embeds the two headless harnesses (built by build.sh), unpacks them into a
// folder under the user's Downloads, runs every case as its own process, writes
// one report to Downloads, and removes the unpacked files. It writes nothing
// outside Downloads. Each harness reads its own peak working set, so the report
// has the same columns as the Linux run.
package main

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"
)

//go:embed embed/ownframe-bench.exe embed/mygo-bench.exe
var harnesses embed.FS

const (
	reportName  = "ownframe-mygo-bench-results.txt"
	workDirName = "ownframe-mygo-bench"
	clicks      = "50"
	reps        = 7
	runTimeout  = 5 * time.Minute
	kib         = 1024.0
	fileMode    = 0o600
	dirMode     = 0o700
	exeMode     = 0o700
	msFastLimit = 10
	msSlowLimit = 100
)

func rowSizes() []int { return []int{100, 1000, 4000} }

type variant struct {
	name string
	exe  string
	args []string
}

func variants() []variant {
	return []variant{
		{"ownframe", "ownframe-bench.exe", nil},
		{"ownframe-patch", "ownframe-bench.exe", []string{"-patch"}},
		{"mygo", "mygo-bench.exe", nil},
	}
}

type metric struct{ key, title string }

func metrics() []metric {
	return []metric{
		{"build_ms", "First build and layout (cold, first work in the process)"},
		{"warm_ms", "Second build and layout in the same process (warm)"},
		{"click_ms", "Select a row and update the view (per click)"},
		{"click_bytes", "Memory allocated per click"},
		{"rss_kb", "Peak working set of the whole process"},
	}
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	home, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("find the home folder: %w", err)
	}

	downloads := filepath.Join(home, "Downloads")
	work := filepath.Join(downloads, workDirName)

	if err := os.MkdirAll(work, dirMode); err != nil {
		return fmt.Errorf("create the work folder: %w", err)
	}
	defer func() { _ = os.RemoveAll(work) }()

	for _, name := range []string{"ownframe-bench.exe", "mygo-bench.exe"} {
		data, err := harnesses.ReadFile("embed/" + name)
		if err != nil {
			return fmt.Errorf("read embedded %s: %w", name, err)
		}

		if err := os.WriteFile(filepath.Join(work, name), data, exeMode); err != nil {
			return fmt.Errorf("unpack %s: %w", name, err)
		}
	}

	started := time.Now()
	results := map[string][]map[string]float64{}
	var raw []string

	for rep := 1; rep <= reps; rep++ {
		for _, rows := range rowSizes() {
			for _, v := range variants() {
				line, err := runOne(work, v, rows)
				if err != nil {
					return err
				}

				raw = append(raw, v.name+" "+line)
				key := fmt.Sprintf("%s/%d", v.name, rows)
				results[key] = append(results[key], parseLine(line))
			}
		}
	}

	report := header(started) + tables(results) + "\nRaw lines (variant, then the harness output):\n" + strings.Join(raw, "\n") + "\n"

	out := filepath.Join(downloads, reportName)
	if err := os.WriteFile(out, []byte(report), fileMode); err != nil {
		return fmt.Errorf("write the report: %w", err)
	}

	fmt.Println("wrote", out)

	return nil
}

func runOne(work string, v variant, rows int) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), runTimeout)
	defer cancel()

	args := append([]string{"-rows", strconv.Itoa(rows), "-clicks", clicks}, v.args...)
	cmd := exec.CommandContext(ctx, filepath.Join(work, v.exe), args...) //nolint:gosec // the exe is the embedded harness this program just unpacked
	cmd.Dir = work

	out, err := cmd.Output()
	if err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			return "", fmt.Errorf("%s rows=%d: %w: %s", v.name, rows, err, exit.Stderr)
		}

		return "", fmt.Errorf("%s rows=%d: %w", v.name, rows, err)
	}

	return strings.TrimSpace(string(out)), nil
}

func parseLine(line string) map[string]float64 {
	values := map[string]float64{}

	for _, field := range strings.Fields(line) {
		name, val, ok := strings.Cut(field, "=")
		if !ok {
			continue
		}

		if number, err := strconv.ParseFloat(val, 64); err == nil {
			values[name] = number
		}
	}

	return values
}

func header(started time.Time) string {
	return fmt.Sprintf("ownframe versus MyGo, thousand-row table, Windows run\n"+
		"started: %s\nduration: %s\ngo: %s %s/%s, %d logical CPUs\n"+
		"each case is its own process; %d runs per case; the tables show the median\n\n",
		started.Format(time.RFC3339), time.Since(started).Round(time.Second),
		runtime.Version(), runtime.GOOS, runtime.GOARCH, runtime.NumCPU(), reps)
}

func tables(results map[string][]map[string]float64) string {
	var b strings.Builder

	for _, metric := range metrics() {
		fmt.Fprintf(&b, "### %s\n\n| Rows | ownframe | ownframe, direct patch | MyGo | Faster | By |\n|---:|---:|---:|---:|---|---:|\n", metric.title)

		for _, rows := range rowSizes() {
			o := median(results[fmt.Sprintf("ownframe/%d", rows)], metric.key)
			p := median(results[fmt.Sprintf("ownframe-patch/%d", rows)], metric.key)
			g := median(results[fmt.Sprintf("mygo/%d", rows)], metric.key)

			winner, ratio := "ownframe", g/o
			if g < o {
				winner, ratio = "MyGo", o/g
			}

			fmt.Fprintf(&b, "| %d | %s | %s | %s | **%s** | %.2fx |\n",
				rows, cell(metric.key, o), cell(metric.key, p), cell(metric.key, g), winner, ratio)
		}

		b.WriteString("\n")
	}

	return b.String()
}

func median(samples []map[string]float64, key string) float64 {
	values := make([]float64, 0, len(samples))
	for _, sample := range samples {
		values = append(values, sample[key])
	}

	if len(values) == 0 {
		return 0
	}

	slices.Sort(values)

	return values[len(values)/2]
}

func cell(key string, v float64) string {
	switch key {
	case "click_bytes":
		return fmt.Sprintf("%.1f KiB", v/kib)
	case "rss_kb":
		return fmt.Sprintf("%.1f MiB", v/kib)
	}

	switch {
	case v >= msSlowLimit:
		return fmt.Sprintf("%.0f ms", v)
	case v >= msFastLimit:
		return fmt.Sprintf("%.1f ms", v)
	}

	return fmt.Sprintf("%.2f ms", v)
}
