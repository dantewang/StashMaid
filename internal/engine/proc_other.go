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

// LaunchGalleryDLOAuth returns a helpful instruction on non-Windows platforms.
func LaunchGalleryDLOAuth(bin, site string) error {
	if bin == "" {
		bin = "gallery-dl"
	}
	s := strings.ToLower(strings.TrimSpace(site))
	matched := "pixiv"
	for _, allowed := range GalleryDLOAuthSites {
		if s == allowed {
			matched = s
			break
		}
	}
	return fmt.Errorf("请手动在终端中运行 %s oauth:%s", bin, matched)
}

func LaunchPixivOAuth(bin string) error {
	return LaunchGalleryDLOAuth(bin, "pixiv")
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
