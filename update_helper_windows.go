//go:build windows

package main

import (
	"os/exec"
	"syscall"
)

// detachedProcess is CREATE_PROCESS without an attached console.
const detachedProcess = 0x00000008

// configureUpdateHelper detaches the update helper so it survives this process
// exiting and can still replace the exe.
func configureUpdateHelper(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: detachedProcess}
}
