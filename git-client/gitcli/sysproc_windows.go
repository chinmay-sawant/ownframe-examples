//go:build windows

package gitcli

import (
	"os/exec"
	"syscall"
)

const createNoWindow = 0x08000000

// configureCommand keeps git child processes from opening console windows on
// Windows. The app polls git in the background, so a visible console would
// flash on every refresh.
func configureCommand(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow:    true,
		CreationFlags: createNoWindow,
	}
}
