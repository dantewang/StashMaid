package engine

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// HasPixivAuth checks locally (without making network requests) whether
// gallery-dl already has a Pixiv OAuth refresh-token configured in JSON
// config files or cached in gallery-dl's SQLite cache database.
func HasPixivAuth(extraConfigPath string) bool {
	cfgPaths, cachePaths := defaultGalleryDLAuthPaths(extraConfigPath)
	return hasPixivAuthInPaths(cfgPaths, cachePaths)
}

func defaultGalleryDLAuthPaths(extraConfigPath string) (configPaths []string, cachePaths []string) {
	if p := strings.TrimSpace(extraConfigPath); p != "" {
		configPaths = append(configPaths, expandUserPath(p))
	}
	home, _ := os.UserHomeDir()
	if runtime.GOOS == "windows" {
		if appData := strings.TrimSpace(os.Getenv("APPDATA")); appData != "" {
			configPaths = append(configPaths, filepath.Join(appData, "gallery-dl", "config.json"))
			cachePaths = append(cachePaths, filepath.Join(appData, "gallery-dl", "cache.sqlite3"))
		}
		if home != "" {
			configPaths = append(configPaths,
				filepath.Join(home, "gallery-dl", "config.json"),
				filepath.Join(home, "gallery-dl.conf"),
			)
		}
		return configPaths, cachePaths
	}

	if xdgCfg := strings.TrimSpace(os.Getenv("XDG_CONFIG_HOME")); xdgCfg != "" {
		configPaths = append(configPaths, filepath.Join(xdgCfg, "gallery-dl", "config.json"))
	} else if home != "" {
		configPaths = append(configPaths, filepath.Join(home, ".config", "gallery-dl", "config.json"))
	}
	if home != "" {
		configPaths = append(configPaths, filepath.Join(home, ".gallery-dl.conf"))
	}
	if xdgCache := strings.TrimSpace(os.Getenv("XDG_CACHE_HOME")); xdgCache != "" {
		cachePaths = append(cachePaths, filepath.Join(xdgCache, "gallery-dl", "cache.sqlite3"))
	} else if home != "" {
		cachePaths = append(cachePaths, filepath.Join(home, ".cache", "gallery-dl", "cache.sqlite3"))
	}
	return configPaths, cachePaths
}

func hasPixivAuthInPaths(configPaths, cachePaths []string) bool {
	extraCaches := make([]string, 0)
	for _, path := range configPaths {
		if strings.TrimSpace(path) == "" {
			continue
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		var doc map[string]any
		if err := json.Unmarshal(raw, &doc); err != nil {
			continue
		}
		if ext, ok := doc["extractor"].(map[string]any); ok {
			if pixiv, ok := ext["pixiv"].(map[string]any); ok {
				if tok, ok := pixiv["refresh-token"].(string); ok {
					tok = strings.TrimSpace(tok)
					if tok != "" && tok != "cache" {
						return true
					}
				}
			}
		}
		if cacheCfg, ok := doc["cache"].(map[string]any); ok {
			if f, ok := cacheCfg["file"].(string); ok && strings.TrimSpace(f) != "" {
				extraCaches = append(extraCaches, expandUserPath(f))
			}
		}
	}

	allCaches := append(extraCaches, cachePaths...)
	for _, path := range allCaches {
		if strings.TrimSpace(path) == "" {
			continue
		}
		data, err := os.ReadFile(path)
		if err != nil || len(data) < 100 {
			continue
		}
		if !bytes.HasPrefix(data, []byte("SQLite format 3\x00")) {
			continue
		}
		if bytes.Contains(data, []byte("_refresh_token_cache")) {
			return true
		}
	}
	return false
}

func expandUserPath(p string) string {
	p = strings.TrimSpace(p)
	p = os.ExpandEnv(p)
	if strings.HasPrefix(p, "~/") || strings.HasPrefix(p, `~\`) {
		if home, err := os.UserHomeDir(); err == nil && home != "" {
			p = filepath.Join(home, p[2:])
		}
	}
	return p
}
