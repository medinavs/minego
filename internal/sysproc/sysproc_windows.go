// Package sysproc hides child-process console windows so a GUI app doesn't flash
// a terminal when it spawns java, the playit agent, or installer jars.
package sysproc

import (
	"os/exec"
	"syscall"
)

const createNoWindow = 0x08000000 // CREATE_NO_WINDOW

// Hide configures cmd to run without creating a console window (Windows).
func Hide(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: createNoWindow}
}
