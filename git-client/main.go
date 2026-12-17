// Command git-client opens a desktop Git client in a native window.
package main

import (
	"context"
	"errors"
	"flag"
	"log"

	"github.com/chinmay-sawant/ownframe"
	"github.com/chinmay-sawant/ownframe-examples/git-client/gitcli"
	"github.com/chinmay-sawant/ownframe-examples/git-client/ui"
)

func main() {
	repoDir := flag.String("repo", ".", "path to the git repository")
	theme := flag.String("theme", "", "light or dark (default the stored choice)")
	devTools := flag.Bool("dev", true, "open the developer tools dock at startup")
	perf := flag.Bool("perf", true, "record pipeline timing for devtools and -debug-addr")
	debugAddr := flag.String("debug-addr", "", "serve window profiling on this loopback address (needs -tags ownframe_debug)")
	noAnimations := flag.Bool("no-animations", false, "turn the CSS motion and transition drivers off")
	cull := flag.Bool("cull", true, "enable the vertical cull window on the commit list")
	retain := flag.Bool("retain", false, "keep retained layout state for element patches")
	flag.Parse()

	ctx := context.Background()

	repo, err := gitcli.Open(ctx, *repoDir)
	if err != nil {
		log.Fatal(err)
	}

	app, err := ui.New(ctx, ui.Options{
		Repo:          repo,
		Theme:         *theme,
		DevTools:      *devTools,
		Perf:          *perf,
		NoAnimations:  *noAnimations,
		DisableCull:   !*cull,
		DisableRetain: !*retain,
	})
	if err != nil {
		log.Fatal(err)
	}

	err = ownframe.RunWithOptions(ctx, app.Page(), ownframe.WindowOptions{
		Perf:      *perf,
		DebugAddr: *debugAddr,
	})
	if cerr := app.Close(); cerr != nil && err == nil {
		err = cerr
	}

	if err != nil && !errors.Is(err, context.Canceled) {
		log.Fatal(err)
	}
}
