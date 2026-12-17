//go:build !windows

package gitcli

import "os/exec"

func configureCommand(*exec.Cmd) {}
