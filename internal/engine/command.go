package engine

import (
	"fmt"
	"path/filepath"
	"sort"
	"stashmaid/internal/model"
	"strings"
)

// BuildCommand constructs the binary path and CLI argument slice for the active
// engine and current capture settings.
func BuildCommand(s *model.AppState, urlOverride string, engineOverride model.EngineKind, sourceKeyOverride string) (string, []string) {
	c := s.Capture
	eng := c.Engine
	if engineOverride != "" {
		eng = engineOverride
	}
	rawURL := strings.TrimSpace(c.URL)
	if urlOverride != "" {
		rawURL = strings.TrimSpace(urlOverride)
	}
	if rawURL == "" {
		rawURL = "<URL>"
	}
	sourceKey := c.SourceKey
	if sourceKeyOverride != "" {
		sourceKey = sourceKeyOverride
	}

	var args []string
	var bin string

	if eng == model.EngineYTDLP {
		bin = nonEmpty(s.Settings.YTDLPPath, "yt-dlp")
		if b, ok := s.Binaries["yt-dlp"]; ok && b.Found && b.Path != "" {
			bin = b.Path
		}
		if c.YTFormat != "" {
			if c.YTFormat == "bestaudio/best" {
				args = append(args, "-x", "--audio-format", "opus", "-f", c.YTFormat)
			} else {
				args = append(args, "-f", c.YTFormat)
				if c.YTContainer != "" {
					args = append(args, "--merge-output-format", c.YTContainer)
				}
			}
		}
		if c.SubMode != "off" && len(c.SubLangs) > 0 {
			var langs []string
			hasAuto := false
			for k, on := range c.SubLangs {
				if !on {
					continue
				}
				if k == "auto" {
					hasAuto = true
				} else {
					langs = append(langs, k)
				}
			}
			sort.Strings(langs)
			if len(langs) == 0 && hasAuto {
				langs = []string{"en"}
			}
			if len(langs) > 0 {
				args = append(args, "--write-subs", "--sub-langs", strings.Join(langs, ","))
				if hasAuto {
					args = append(args, "--write-auto-subs")
				}
				if c.SubMode == "embed" {
					args = append(args, "--embed-subs")
				}
			}
		}
		if c.EmbedThumb {
			args = append(args, "--embed-thumbnail")
		}
		if c.EmbedMeta {
			args = append(args, "--embed-metadata")
		}
		if c.SponsorBlk {
			args = append(args, "--sponsorblock-remove", "default")
		}
		switch c.YTPlaylistMode {
		case "yes":
			args = append(args, "--yes-playlist")
		case "no":
			args = append(args, "--no-playlist")
		}
		if items := strings.TrimSpace(c.YTPlaylistItems); items != "" {
			args = append(args, "--playlist-items", items)
		}
		if c.YTPlaylistReverse {
			args = append(args, "--playlist-reverse")
		}
		if c.ArchiveEnabled {
			arch := ArchiveFilePath(s.Settings.ArchiveDir, c.ArchiveScope, model.EngineYTDLP, sourceKey)
			args = append(args, "--download-archive", arch)
		}
		tpl := nonEmpty(c.YTTpl, "%(uploader)s/%(upload_date)s - %(title)s [%(id)s].%(ext)s")
		if s.Settings.DownloadDir != "" {
			args = append(args, "-P", s.Settings.DownloadDir)
		}
		args = append(args, "-o", tpl, "--newline")
	} else {
		bin = nonEmpty(s.Settings.GalleryDLPath, "gallery-dl")
		if b, ok := s.Binaries["gallery-dl"]; ok && b.Found && b.Path != "" {
			bin = b.Path
		}
		if cfg := strings.TrimSpace(s.Settings.GalleryDLConfigPath); cfg != "" {
			args = append(args, "--config", cfg)
		}
		if c.GDLUgoira {
			args = append(args, "--ugoira-conv", "mp4")
		}
		if c.GDLJSON {
			args = append(args, "--write-metadata")
		}
		if strings.TrimSpace(c.GDLRange) != "" {
			args = append(args, "--range", strings.TrimSpace(c.GDLRange))
		}
		if strings.TrimSpace(c.GDLFilter) != "" {
			args = append(args, "--filter", strings.TrimSpace(c.GDLFilter))
		}
		if c.ArchiveEnabled {
			arch := ArchiveFilePath(s.Settings.ArchiveDir, c.ArchiveScope, model.EngineGalleryDL, sourceKey)
			args = append(args, "--download-archive", arch)
		}
		if s.Settings.DownloadDir != "" {
			args = append(args, "-d", s.Settings.DownloadDir)
		}
		if tpl := strings.TrimSpace(c.GDLTpl); tpl != "" {
			dir := filepath.ToSlash(filepath.Dir(tpl))
			base := filepath.Base(tpl)
			if dir != "." && dir != "" {
				args = append(args, "-o", "directory="+fmt.Sprintf(`["%s"]`, strings.ReplaceAll(dir, "/", `","`)))
			}
			args = append(args, "-o", "filename="+base)
		}
	}

	if ff, ok := s.Binaries["ffmpeg"]; ok && ff.Found && ff.Path != "" {
		if eng == model.EngineYTDLP {
			args = append(args, "--ffmpeg-location", ff.Path)
		}
	}
	switch strings.TrimSpace(c.Cookies) {
	case "file":
		if cf := strings.TrimSpace(c.CookiesFile); cf != "" {
			args = append(args, "--cookies", cf)
		}
	case "":
		// no cookies
	default:
		args = append(args, "--cookies-from-browser", strings.TrimSpace(c.Cookies))
	}
	if strings.TrimSpace(c.Proxy) != "" {
		args = append(args, "--proxy", strings.TrimSpace(c.Proxy))
	}
	if strings.TrimSpace(c.ExtraArgs) != "" {
		args = append(args, SplitCLIArgs(c.ExtraArgs)...)
	}
	args = append(args, rawURL)
	return bin, args
}

// SplitCLIArgs splits space-separated CLI flags while preserving single- or double-quoted segments.
func SplitCLIArgs(raw string) []string {
	var out []string
	var cur strings.Builder
	var quote rune
	inToken := false

	for _, r := range raw {
		switch {
		case quote != 0:
			if r == quote {
				quote = 0
			} else {
				cur.WriteRune(r)
			}
		case r == '"' || r == '\'':
			quote = r
			inToken = true
		case r == ' ' || r == '\t' || r == '\n' || r == '\r':
			if inToken {
				out = append(out, cur.String())
				cur.Reset()
				inToken = false
			}
		default:
			cur.WriteRune(r)
			inToken = true
		}
	}
	if inToken {
		out = append(out, cur.String())
	}
	return out
}

// FormatCLIPreview formats the CLI command cleanly for display.
func FormatCLIPreview(s *model.AppState) string {
	bin, args := BuildCommand(s, "", "", "")
	quoted := make([]string, 0, len(args)+1)
	quoted = append(quoted, filepath.Base(bin))
	for _, a := range args {
		if strings.ContainsAny(a, " \t\"") {
			quoted = append(quoted, fmt.Sprintf(`"%s"`, a))
		} else {
			quoted = append(quoted, a)
		}
	}
	return strings.Join(quoted, " ")
}

// ResolvePathPreview renders a realistic sample output path from the active template.
func ResolvePathPreview(s *model.AppState) string {
	root := filepath.ToSlash(nonEmpty(s.Settings.DownloadDir, `D:/Downloads/StashMaid`))
	root = strings.TrimRight(root, "/")
	if s.Capture.Engine == model.EngineYTDLP {
		ext := nonEmpty(s.Capture.YTContainer, "mkv")
		if s.Capture.YTFormat == "bestaudio/best" {
			ext = "opus"
		}
		r := strings.NewReplacer(
			"%(uploader)s", "Kurzgesagt",
			"%(upload_date)s", "20261114",
			"%(title)s", "Black Holes Explained",
			"%(id)s", "dQw4w9WgXcQ",
			"%(playlist_title&{}/|)s", "Space Documentaries/",
			"%(playlist_index&{:03d} - |)s", "001 - ",
			"%(playlist_title)s", "Space Documentaries",
			"%(playlist_index)03d", "001",
			"%(playlist_index)s", "1",
			"%(playlist_autonumber)03d", "001",
			"%(ext)s", ext,
		)
		return root + "/" + r.Replace(nonEmpty(s.Capture.YTTpl, "%(title)s.%(ext)s"))
	}
	r := strings.NewReplacer(
		"{category}", "pixiv",
		"{user[name]}", "Miv4t",
		"{id}", "124908112",
		"{title}", "Sunset",
		"{date:%Y-%m-%d}", "2026-11-14",
		"{num:>02}", "01",
		"{extension}", "png",
	)
	return root + "/" + r.Replace(nonEmpty(s.Capture.GDLTpl, "{category}/{id}.{extension}"))
}

func nonEmpty(v, fallback string) string {
	if strings.TrimSpace(v) == "" {
		return fallback
	}
	return v
}
