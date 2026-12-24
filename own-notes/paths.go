//go:build !js

//nolint:mnd // reason: list limits sit next to what they bound.
package main

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"
)

// Paths from both sides of WSL, so a path copied from Windows opens inside WSL
// and the other way round.

var (
	drivePath = regexp.MustCompile(`^([A-Za-z]):([\\/].*)?$`)
	wslShare  = regexp.MustCompile(`(?i)^[\\/]{2}wsl(?:\.localhost|\$)[\\/]([^\\/]+)(.*)$`)
	mntPath   = regexp.MustCompile(`^/mnt/([a-z])(/.*)?$`)
)

// host is the system the app runs on. distro is the WSL distribution: the one
// we are in on Linux, the default one on Windows.
type host struct{ goos, distro string }

func thisHost() host {
	h := host{goos: runtime.GOOS, distro: os.Getenv("WSL_DISTRO_NAME")}
	if h.goos == "windows" {
		if all := distros(); len(all) > 0 {
			h.distro = all[0]
		}
	}
	return h
}

// distros asks Windows for the installed WSL distributions, default first.
func distros() []string {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "wsl.exe", "-l", "-q").Output()
	if err != nil {
		return nil // no WSL here
	}
	// wsl.exe writes UTF-16; the names are ASCII.
	return strings.Fields(string(bytes.ReplaceAll(bytes.ReplaceAll(out, []byte{0}, nil), []byte{0xff, 0xfe}, nil)))
}

// native turns what the user typed or pasted into a path of this system.
// A relative name is taken from dir.
func (h host) native(input, dir, home string) (string, error) {
	p := strings.Trim(strings.TrimSpace(input), `"`) // Explorer's "Copy as path" quotes
	if p == "~" || strings.HasPrefix(p, "~/") {
		p = home + p[1:]
	}
	if h.goos == "windows" {
		switch {
		case mntPath.MatchString(p):
			m := mntPath.FindStringSubmatch(p)
			return strings.ToUpper(m[1]) + `:\` + strings.ReplaceAll(strings.TrimPrefix(m[2], "/"), "/", `\`), nil
		case strings.HasPrefix(p, "/") && !strings.HasPrefix(p, "//") && h.distro != "":
			return `\\wsl.localhost\` + h.distro + strings.ReplaceAll(p, "/", `\`), nil
		}
	} else if m := drivePath.FindStringSubmatch(p); m != nil {
		return filepath.Clean("/mnt/" + strings.ToLower(m[1]) + "/" + strings.ReplaceAll(m[2], `\`, "/")), nil
	} else if m := wslShare.FindStringSubmatch(p); m != nil {
		if !strings.EqualFold(m[1], h.distro) {
			return "", errors.New("that file is in another WSL distribution: " + m[1])
		}
		return filepath.Clean("/" + strings.ReplaceAll(m[2], `\`, "/")), nil
	}
	if !filepath.IsAbs(p) {
		p = filepath.Join(dir, p)
	}
	return filepath.Clean(p), nil
}

// place is a shortcut in the file dialog. An empty path is the recent files.
type place struct{ label, path string }

func (h host) places(workspace, home string) []place {
	out := []place{{"Recent files", ""}, {"Workspace", workspace}, {"Home", home}}
	isDir := func(p string) bool {
		info, err := os.Stat(p)
		return err == nil && info.IsDir()
	}
	if h.goos == "windows" {
		for l := 'C'; l <= 'Z'; l++ {
			if p := string(l) + `:\`; isDir(p) {
				out = append(out, place{"Drive " + string(l) + ":", p})
			}
		}
		for _, d := range distros() {
			out = append(out, place{"WSL: " + d, `\\wsl.localhost\` + d + `\`})
		}
		return out
	}
	if h.distro != "" {
		for l := 'a'; l <= 'z'; l++ {
			if p := "/mnt/" + string(l); isDir(p) {
				out = append(out, place{"Windows " + strings.ToUpper(string(l)) + ":", p})
			}
		}
		if isDir("/mnt/c/Users") {
			out = append(out, place{"Windows users", "/mnt/c/Users"})
		}
		return append(out, place{"Linux (" + h.distro + ")", "/"})
	}
	return append(out, place{"Computer", "/"})
}
