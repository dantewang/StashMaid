//go:build !windows

package engine

import (
	"fmt"
	"os/exec"
	"time"
)

func hideWindow(cmd *exec.Cmd) {}

func configureCancel(cmd *exec.Cmd) {
	cmd.WaitDelay = 3 * time.Second
}

func LaunchPixivOAuth(bin string) error {
	return fmt.Errorf("请手动在终端中运行 %s oauth:pixiv", bin)
}
