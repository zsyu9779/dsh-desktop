//go:build !windows

package main

import (
	"os/exec"
	"syscall"
)

// configureUpdateHelper detaches the update helper into its own session so it
// survives this process exiting.
func configureUpdateHelper(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
}
