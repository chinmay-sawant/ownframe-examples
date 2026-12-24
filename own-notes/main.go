//go:build !js

// Command own-notes is a text editor in the style of Notepad++.
package main

import (
	"context"
	"errors"
	"flag"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/chinmay-sawant/ownframe"
	"github.com/chinmay-sawant/ownframe-examples/internal/webui"
	"github.com/hajimehoshi/ebiten/v2"
)

// keyDown reports whether the key with the engine's name is held right now.
func keyDown(name string) bool {
	for key := ebiten.Key(0); key <= ebiten.KeyMax; key++ {
		if strings.EqualFold(key.String(), name) {
			return ebiten.IsKeyPressed(key)
		}
	}
	return false
}

func main() {
	dir := flag.String("dir", "", "workspace folder (default: OwnNotes/files in the user config directory)")
	headless := flag.Bool("web", false, "serve OwnNotes in a browser")
	flag.BoolVar(headless, "v", false, "stay running without a window (same as -web)")
	addr := flag.String("addr", "127.0.0.1:8200", "address for -web")
	flag.Parse()
	if err := run(*dir, *headless, *addr); err != nil {
		log.Fatal(err)
	}
}

func run(dir string, headless bool, addr string) (err error) {
	named := dir != ""
	if !named {
		config, err := os.UserConfigDir()
		if err != nil {
			return err
		}
		dir = filepath.Join(config, "OwnNotes", "files")
	}
	if dir, err = filepath.Abs(dir); err != nil {
		return err
	}
	a, err := newApp(dir)
	if err != nil {
		return err
	}
	if named { // -dir says which folder to show, over the one used last
		a.setFolder(dir)
	}

	// Unsaved text goes to the session file on the way out.
	defer func() { err = errors.Join(err, a.flush()) }()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if headless {
		a.browser = true
		log.Printf("files in %s", a.dir)
		err = webui.Serve(ctx, webConfig(a), addr)
	} else {
		a.down = keyDown
		err = ownframe.RunWithOptions(ctx, a.page, ownframe.WindowOptions{NoAudio: true})
	}
	if errors.Is(err, context.Canceled) {
		err = nil
	}
	return err
}
