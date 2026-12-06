//go:build windows

package window

import (
	"os/exec"
	"syscall"
)

// createNoWindow keeps a console program (wsl.exe, ssh) from opening a window of its own.
const createNoWindow = 0x08000000

// Hide keeps a console program from opening a window of its own.
func Hide(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: createNoWindow}
}
