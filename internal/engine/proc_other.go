//go:build !windows

package engine

import (
	"fmt"
	"os/exec"
	"runtime"
	"strings"
	"time"
)

func hideWindow(cmd *exec.Cmd) {}

func configureCancel(cmd *exec.Cmd) {
	cmd.WaitDelay = 3 * time.Second
}

func LaunchPixivOAuth(bin string) error {
	return fmt.Errorf("请手动在终端中运行 %s oauth:pixiv", bin)
}

func OpenFile(path string) {
	if strings.TrimSpace(path) == "" {
		return
	}
	opener := "xdg-open"
	if runtime.GOOS == "darwin" {
		opener = "open"
	}
	_ = exec.Command(opener, path).Start()
}
