package engine

import (
	"fmt"
	"strings"
)

// DiagnoseAuthFailure inspects the recent output log lines of a failed task and
// returns a concise Chinese diagnostic hint alongside a recovery action tag:
//   - "oauth:<site>" -> prompt user to launch `gallery-dl oauth:<site>`
//   - "settings"     -> direct user to 05 SYS to configure Firefox or cookies.txt
//   - "", ""         -> failure is not recognized as an auth/cookie issue
func DiagnoseAuthFailure(logs []string) (hint string, action string) {
	if len(logs) == 0 {
		return "", ""
	}
	joined := strings.ToLower(strings.Join(logs, "\n"))

	// 1. Explicit gallery-dl OAuth hint or Pixiv OAuth errors.
	for _, site := range GalleryDLOAuthSites {
		if strings.Contains(joined, "oauth:"+site) {
			return fmt.Sprintf("该站点需要完成 %s 授权，请点击右侧按钮启动授权终端", site), "oauth:" + site
		}
	}
	if strings.Contains(joined, "pixiv") && (strings.Contains(joined, "refresh_token") ||
		strings.Contains(joined, "refresh token") ||
		strings.Contains(joined, "authenticationerror") ||
		strings.Contains(joined, "oauth")) {
		return "Pixiv 授权缺失或已过期，请启动 Pixiv 授权终端重新获取 Token", "oauth:pixiv"
	}

	// 2. Windows Chrome / Edge DPAPI / App-Bound cookie lock errors.
	hasBrowserName := strings.Contains(joined, "chrome") || strings.Contains(joined, "edge")
	if strings.Contains(joined, "app-bound") ||
		strings.Contains(joined, "dpapi") ||
		strings.Contains(joined, "could not copy chrome cookie database") ||
		(hasBrowserName && (strings.Contains(joined, "could not decrypt") ||
			strings.Contains(joined, "failed to decrypt") ||
			strings.Contains(joined, "cookie") && strings.Contains(joined, "permission denied"))) {
		return "Windows 下 Chrome / Edge Cookie 受应用加密锁保护，建议改用 Firefox 或导出 cookies.txt", "settings"
	}

	// 3. Generic login / cookie / 401 / 403 wall.
	authSignals := []string{
		"sign in to confirm",
		"use --cookies",
		"cookies-from-browser",
		"login required",
		"log in to continue",
		"please log in",
		"need to log in",
		"authentication required",
		"authenticationerror",
		"http error 401",
		"401 unauthorized",
		"http error 403",
		"403 forbidden",
		"members-only",
		"private video",
	}
	for _, sig := range authSignals {
		if strings.Contains(joined, sig) {
			return "目标站点需要登录或当前 Cookies 已失效，请到 05 SYS 配置 Firefox 或 cookies.txt", "settings"
		}
	}

	return "", ""
}
