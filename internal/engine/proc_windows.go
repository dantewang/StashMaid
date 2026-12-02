//go:build windows

package engine

import (
	"os/exec"
	"strconv"
	"syscall"
	"time"
)

const createNoWindow = 0x08000000

func hideWindow(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow:    true,
		CreationFlags: createNoWindow,
	}
}

func configureCancel(cmd *exec.Cmd) {
	cmd.WaitDelay = 3 * time.Second
	cmd.Cancel = func() error {
		if cmd.Process == nil {
			return nil
		}
		killCmd := exec.Command("taskkill", "/T", "/F", "/PID", strconv.Itoa(cmd.Process.Pid))
		hideWindow(killCmd)
		if err := killCmd.Run(); err != nil {
			return cmd.Process.Kill()
		}
		return nil
	}
}

// LaunchPixivOAuth opens a visible terminal window running `gallery-dl oauth:pixiv`
// so the user can complete Pixiv OAuth login directly via gallery-dl's prompt.
func LaunchPixivOAuth(bin string) error {
	if bin == "" {
		bin = "gallery-dl"
	}
	return exec.Command("cmd", "/c", "start", "", "cmd", "/k", bin, "oauth:pixiv").Start()
}
