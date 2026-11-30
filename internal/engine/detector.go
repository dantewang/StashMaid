package engine

import (
	"context"
	"os/exec"
	"stashmaid/internal/model"
	"strings"
	"time"
)

// DetectBinaries probes locally installed CLI tools (yt-dlp, gallery-dl, ffmpeg, deno)
// using configured overrides or PATH lookup. Never installs missing tools.
func DetectBinaries(s model.Settings) map[string]model.BinaryInfo {
	specs := []struct {
		key  string
		cfg  string
		flag string
	}{
		{"yt-dlp", s.YTDLPPath, "--version"},
		{"gallery-dl", s.GalleryDLPath, "--version"},
		{"ffmpeg", s.FFmpegPath, "-version"},
		{"deno", s.DenoPath, "--version"},
	}

	out := make(map[string]model.BinaryInfo, len(specs))
	for _, sp := range specs {
		target := strings.TrimSpace(sp.cfg)
		if target == "" {
			target = sp.key
		}
		resolved, err := exec.LookPath(target)
		if err != nil {
			out[sp.key] = model.BinaryInfo{
				Name:    sp.key,
				Path:    target,
				Version: "未安装",
				Found:   false,
			}
			continue
		}

		ver := probeVersion(resolved, sp.flag)
		out[sp.key] = model.BinaryInfo{
			Name:    sp.key,
			Path:    resolved,
			Version: ver,
			Found:   true,
		}
	}
	return out
}

func probeVersion(bin, flag string) string {
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, bin, flag)
	hideWindow(cmd)
	raw, err := cmd.CombinedOutput()
	if err != nil && len(raw) == 0 {
		return "可用"
	}
	first := strings.TrimSpace(strings.Split(string(raw), "\n")[0])
	if first == "" {
		return "可用"
	}
	// Trim verbose prefixes such as "ffmpeg version 9.1-full_build..." or "deno 2.9.8 ..."
	fields := strings.Fields(first)
	if len(fields) >= 3 && fields[0] == "ffmpeg" && fields[1] == "version" {
		v := strings.Split(fields[2], "-")[0]
		return v
	}
	if len(fields) >= 2 && (fields[0] == "deno" || fields[0] == "gallery-dl") {
		return fields[1]
	}
	if len(fields) >= 1 {
		return fields[0]
	}
	return first
}
