//go:build !windows

package engine

import (
	"os/exec"
	"time"
)

func hideWindow(cmd *exec.Cmd) {}

func configureCancel(cmd *exec.Cmd) {
	cmd.WaitDelay = 3 * time.Second
}
