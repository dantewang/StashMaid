package engine

import (
	"bufio"
	"fmt"
	"net"
	"net/url"
	"os"
	"sort"
	"strings"
)

// CookiesSummary holds parsed metadata from a Netscape cookies.txt file.
type CookiesSummary struct {
	Path        string
	Valid       bool
	CookieCount int
	DomainCount int
	Domains     []string // unique normalized domains ordered by cookie count desc, then name asc
	Err         string
}

// GalleryDLOAuthSites lists the extractors supported by `gallery-dl oauth:<site>`.
var GalleryDLOAuthSites = []string{
	"pixiv",
	"reddit",
	"deviantart",
	"tumblr",
	"flickr",
	"smugmug",
	"mastodon",
}

// InspectCookiesFile validates and summarizes a Netscape-format cookies.txt file.
func InspectCookiesFile(path string) CookiesSummary {
	path = strings.TrimSpace(path)
	summary := CookiesSummary{Path: path}
	if path == "" {
		summary.Err = "未选择 cookies.txt 文件"
		return summary
	}

	f, err := os.Open(path)
	if err != nil {
		summary.Err = "无法读取文件: " + err.Error()
		return summary
	}
	defer f.Close()

	counts := make(map[string]int)
	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	nonEmptyLines := 0
	hasNetscapeHeader := false

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		nonEmptyLines++
		if strings.HasPrefix(line, "#HttpOnly_") {
			line = strings.TrimPrefix(line, "#HttpOnly_")
		} else if strings.HasPrefix(line, "#") {
			if strings.Contains(strings.ToLower(line), "netscape http cookie file") {
				hasNetscapeHeader = true
			}
			continue
		}

		fields := strings.Split(line, "\t")
		if len(fields) < 7 {
			continue
		}
		dom := normalizeCookieDomain(fields[0])
		if dom == "" {
			continue
		}
		counts[dom]++
		summary.CookieCount++
	}
	if err := scanner.Err(); err != nil {
		summary.Err = "读取失败: " + err.Error()
		return summary
	}

	if summary.CookieCount == 0 {
		if nonEmptyLines > 0 && !hasNetscapeHeader {
			summary.Err = "格式无效：未找到 Netscape cookies.txt 条目"
		} else {
			summary.Valid = true
			summary.Err = "文件中没有有效 Cookie 条目"
		}
		return summary
	}

	domains := make([]string, 0, len(counts))
	for d := range counts {
		domains = append(domains, d)
	}
	sort.Slice(domains, func(i, j int) bool {
		if counts[domains[i]] != counts[domains[j]] {
			return counts[domains[i]] > counts[domains[j]]
		}
		return domains[i] < domains[j]
	})

	summary.Valid = true
	summary.Domains = domains
	summary.DomainCount = len(domains)
	return summary
}

// HasDomain reports whether any domain in the cookies summary matches the host of rawURL.
func (s CookiesSummary) HasDomain(rawURL string) bool {
	if !s.Valid || s.CookieCount == 0 {
		return false
	}
	host := extractURLHost(rawURL)
	if host == "" {
		return false
	}
	for _, dom := range s.Domains {
		if hostMatchesDomain(host, dom) {
			return true
		}
	}
	return false
}

// FormatSummary returns a compact Chinese status string for settings display.
func (s CookiesSummary) FormatSummary() string {
	if s.Path == "" {
		return "未配置 cookies.txt"
	}
	if !s.Valid || s.CookieCount == 0 {
		if s.Err != "" {
			return s.Err
		}
		return "未找到有效 Cookie"
	}
	limit := 4
	if len(s.Domains) < limit {
		limit = len(s.Domains)
	}
	preview := strings.Join(s.Domains[:limit], ", ")
	if len(s.Domains) > limit {
		preview += fmt.Sprintf(" +%d", len(s.Domains)-limit)
	}
	return fmt.Sprintf("已加载 %d 条 · 覆盖 %d 个站点 (%s)", s.CookieCount, s.DomainCount, preview)
}

func normalizeCookieDomain(raw string) string {
	d := strings.ToLower(strings.TrimSpace(raw))
	d = strings.TrimPrefix(d, ".")
	if h, _, err := net.SplitHostPort(d); err == nil {
		d = h
	}
	return d
}

func extractURLHost(rawURL string) string {
	rawURL = strings.TrimSpace(rawURL)
	if rawURL == "" {
		return ""
	}
	if !strings.Contains(rawURL, "://") {
		rawURL = "https://" + rawURL
	}
	u, err := url.Parse(rawURL)
	if err != nil {
		return ""
	}
	return normalizeCookieDomain(u.Hostname())
}

func hostMatchesDomain(host, dom string) bool {
	return host == dom || strings.HasSuffix(host, "."+dom) || strings.HasSuffix(dom, "."+host)
}
