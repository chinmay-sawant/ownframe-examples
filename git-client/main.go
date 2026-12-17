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
	flag.Parse()

	ctx := context.Background()

	repo, err := gitcli.Open(ctx, *repoDir)
	if err != nil {
		log.Fatal(err)
	}

	app, err := ui.New(ctx, ui.Options{Repo: repo, Theme: *theme})
	if err != nil {
		log.Fatal(err)
	}

	err = ownframe.Run(ctx, app.Page())
	if cerr := app.Close(); cerr != nil && err == nil {
		err = cerr
	}

	if err != nil && !errors.Is(err, context.Canceled) {
		log.Fatal(err)
	}
}
