//go:build windows

package engine

import (
	"os/exec"
	"strconv"
	"strings"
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

// LaunchGalleryDLOAuth opens a visible terminal window running `gallery-dl oauth:<site>`
// so the user can complete OAuth login directly via gallery-dl's prompt.
func LaunchGalleryDLOAuth(bin, site string) error {
	if bin == "" {
		bin = "gallery-dl"
	}
	site = normalizeOAuthSite(site)
	return exec.Command("cmd", "/c", "start", "", "cmd", "/k", bin, "oauth:"+site).Start()
}

// LaunchPixivOAuth opens a visible terminal window running `gallery-dl oauth:pixiv`
// so the user can complete Pixiv OAuth login directly via gallery-dl's prompt.
func LaunchPixivOAuth(bin string) error {
	return LaunchGalleryDLOAuth(bin, "pixiv")
}

func normalizeOAuthSite(site string) string {
	s := strings.ToLower(strings.TrimSpace(site))
	for _, allowed := range GalleryDLOAuthSites {
		if s == allowed {
			return s
		}
	}
	return "pixiv"
}

// OpenFile opens a file (such as a task log) with the OS default handler.
func OpenFile(path string) {
	if strings.TrimSpace(path) == "" {
		return
	}
	cmd := exec.Command("cmd", "/c", "start", "", path)
	hideWindow(cmd)
	_ = cmd.Start()
}
