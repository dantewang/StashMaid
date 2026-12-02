package engine

import (
	"net/url"
	"regexp"
	"stashmaid/internal/model"
	"strings"
)

type RouteResult struct {
	Engine        model.EngineKind
	DualSupported bool
	IsPlaylist    bool
	IsPixiv       bool
	SourceKey     string
	Label         string
}

var nonSlugRe = regexp.MustCompile(`[^a-zA-Z0-9_-]+`)

var galleryOnlyHosts = []string{
	"pixiv.net",
	"danbooru.donmai.us",
	"gelbooru.com",
	"safebooru.org",
	"kemono.su",
	"kemono.party",
	"coomer.su",
	"fanbox.cc",
	"deviantart.com",
	"artstation.com",
	"sankakucomplex.com",
	"rule34.xxx",
	"e-hentai.org",
	"exhentai.org",
	"mangadex.org",
	"behance.net",
	"zerochan.net",
}

var dualHosts = []string{
	"x.com",
	"twitter.com",
	"bilibili.com",
	"b23.tv",
	"instagram.com",
	"reddit.com",
	"tumblr.com",
	"tiktok.com",
	"weibo.com",
	"bsky.app",
}

// RouteURL classifies a pasted URL into the default CLI engine, dual-engine
// support flag, and deterministic source key for per-source incremental archives.
func RouteURL(raw string) RouteResult {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return RouteResult{Engine: model.EngineYTDLP, SourceKey: "default", Label: "待输入"}
	}

	u, err := url.Parse(trimmed)
	if err != nil || u.Host == "" {
		if !strings.Contains(trimmed, "://") {
			u, err = url.Parse("https://" + trimmed)
		}
	}
	if err != nil || u == nil || u.Host == "" {
		return RouteResult{Engine: model.EngineYTDLP, SourceKey: sanitizeKey(trimmed), Label: trimmed}
	}

	host := strings.ToLower(strings.TrimPrefix(u.Hostname(), "www."))
	pathTrim := strings.Trim(u.Path, "/")
	parts := []string{}
	if pathTrim != "" {
		parts = strings.Split(pathTrim, "/")
	}
	isPlaylist := detectPlaylistURL(host, u.Path, u.RawQuery)
	isPixiv := host == "pixiv.net" || strings.HasSuffix(host, ".pixiv.net")

	for _, g := range galleryOnlyHosts {
		if host == g || strings.HasSuffix(host, "."+g) {
			key := buildSourceKey(host, parts, u.RawQuery)
			return RouteResult{
				Engine:        model.EngineGalleryDL,
				DualSupported: false,
				IsPlaylist:    isPlaylist,
				IsPixiv:       isPixiv,
				SourceKey:     key,
				Label:         buildLabel(host, parts),
			}
		}
	}

	for _, d := range dualHosts {
		if host == d || strings.HasSuffix(host, "."+d) {
			def := model.EngineYTDLP
			lowerPath := strings.ToLower(u.Path)
			if (host == "x.com" || host == "twitter.com") && !strings.Contains(lowerPath, "/status/") {
				def = model.EngineGalleryDL
			}
			if (host == "instagram.com" || host == "tumblr.com" || host == "bsky.app") && !strings.Contains(lowerPath, "/reel/") {
				def = model.EngineGalleryDL
			}
			key := buildSourceKey(host, parts, u.RawQuery)
			return RouteResult{
				Engine:        def,
				DualSupported: true,
				IsPlaylist:    isPlaylist,
				SourceKey:     key,
				Label:         buildLabel(host, parts),
			}
		}
	}

	key := buildSourceKey(host, parts, u.RawQuery)
	return RouteResult{
		Engine:        model.EngineYTDLP,
		DualSupported: false,
		IsPlaylist:    isPlaylist,
		SourceKey:     key,
		Label:         buildLabel(host, parts),
	}
}

func detectPlaylistURL(host, rawPath, rawQuery string) bool {
	lowerPath := strings.ToLower(rawPath)
	if host == "youtube.com" || strings.HasSuffix(host, ".youtube.com") || host == "youtu.be" {
		if strings.HasPrefix(lowerPath, "/playlist") {
			return true
		}
		if q, err := url.ParseQuery(rawQuery); err == nil && strings.TrimSpace(q.Get("list")) != "" {
			return true
		}
	}
	if host == "bilibili.com" || strings.HasSuffix(host, ".bilibili.com") || host == "b23.tv" {
		for _, seg := range []string{"/medialist/", "/favlist", "/collectiondetail", "/lists/"} {
			if strings.Contains(lowerPath, seg) {
				return true
			}
		}
	}
	return false
}

func buildSourceKey(host string, parts []string, rawQuery string) string {
	site := strings.Split(host, ".")[0]
	if site == "twitter" {
		site = "x"
	}
	if q, err := url.ParseQuery(rawQuery); err == nil {
		if listID := strings.TrimSpace(q.Get("list")); listID != "" {
			return sanitizeKey(site + "_pl_" + listID)
		}
	}
	if len(parts) >= 2 && (parts[0] == "users" || parts[0] == "channel" || parts[0] == "c") {
		return sanitizeKey(site + "_" + parts[0] + "_" + parts[1])
	}
	if len(parts) >= 1 && parts[0] != "" && parts[0] != "watch" {
		return sanitizeKey(site + "_" + parts[0])
	}
	if rawQuery != "" {
		return sanitizeKey(site + "_" + rawQuery)
	}
	return sanitizeKey(site)
}

func buildLabel(host string, parts []string) string {
	if len(parts) == 0 {
		return host
	}
	if len(parts) == 1 {
		return host + "/" + parts[0]
	}
	return host + "/" + parts[0] + "/" + parts[1]
}

func sanitizeKey(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = nonSlugRe.ReplaceAllString(s, "_")
	s = strings.Trim(s, "_")
	if s == "" {
		return "default"
	}
	if len(s) > 48 {
		s = s[:48]
	}
	return s
}
