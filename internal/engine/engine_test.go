package engine

import (
	"os"
	"path/filepath"
	"stashmaid/internal/model"
	"strings"
	"testing"
)

func TestRouteURL(t *testing.T) {
	cases := []struct {
		url      string
		wantEng  model.EngineKind
		wantDual bool
	}{
		{"https://www.youtube.com/watch?v=dQw4w9WgXcQ", model.EngineYTDLP, false},
		{"https://www.pixiv.net/users/12345678", model.EngineGalleryDL, false},
		{"https://x.com/baboratory/media", model.EngineGalleryDL, true},
		{"https://x.com/user/status/123456", model.EngineYTDLP, true},
		{"https://www.bilibili.com/video/BV1xx411c7mD", model.EngineYTDLP, true},
	}
	for _, tc := range cases {
		got := RouteURL(tc.url)
		if got.Engine != tc.wantEng || got.DualSupported != tc.wantDual {
			t.Errorf("RouteURL(%q) = (%s, dual=%v), want (%s, dual=%v)",
				tc.url, got.Engine, got.DualSupported, tc.wantEng, tc.wantDual)
		}
		if got.SourceKey == "" {
			t.Errorf("RouteURL(%q) returned empty SourceKey", tc.url)
		}
	}
}

func TestBuildCommandYTDLP(t *testing.T) {
	s := model.NewDefaultState()
	s.ApplyPreset("p1")
	s.Capture.URL = "https://www.youtube.com/watch?v=dQw4w9WgXcQ"
	s.Capture.SourceKey = "yt_dQw4w9WgXcQ"
	s.Capture.SponsorBlk = true

	bin, args := BuildCommand(s, "", "", "")
	if !strings.Contains(bin, "yt-dlp") {
		t.Fatalf("unexpected bin %q", bin)
	}
	joined := strings.Join(args, " ")
	for _, must := range []string{
		"--merge-output-format mkv",
		"--write-subs",
		"--embed-subs",
		"--embed-thumbnail",
		"--embed-metadata",
		"--sponsorblock-remove default",
		"--download-archive",
		"yt_yt_dQw4w9WgXcQ.txt",
	} {
		if !strings.Contains(joined, must) {
			t.Errorf("yt-dlp args %q missing %q", joined, must)
		}
	}
}

func TestBuildCommandGalleryDL(t *testing.T) {
	s := model.NewDefaultState()
	s.ApplyPreset("p3")
	s.Capture.URL = "https://www.pixiv.net/users/12345678"
	s.Capture.SourceKey = "pixiv_users_12345678"
	s.Capture.GDLRange = "1-20"
	s.Capture.GDLJSON = true

	bin, args := BuildCommand(s, "", "", "")
	if !strings.Contains(bin, "gallery-dl") {
		t.Fatalf("unexpected bin %q", bin)
	}
	joined := strings.Join(args, " ")
	for _, must := range []string{
		"--ugoira-conv mp4",
		"--write-metadata",
		"--range 1-20",
		"--download-archive",
		"gdl_pixiv_users_12345678.sqlite",
	} {
		if !strings.Contains(joined, must) {
			t.Errorf("gallery-dl args %q missing %q", joined, must)
		}
	}
}

func TestCountTextArchive(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "yt.txt")
	if err := os.WriteFile(p, []byte("youtube abc\nyoutube def\n\nyoutube ghi\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := CountArchive(p, model.EngineYTDLP); got != 3 {
		t.Fatalf("CountArchive = %d, want 3", got)
	}
}

func TestRouteURLPlaylist(t *testing.T) {
	cases := []struct {
		url      string
		wantKey  string
		wantList bool
	}{
		{"https://www.youtube.com/playlist?list=PL1234567890", "youtube_pl_pl1234567890", true},
		{"https://www.youtube.com/watch?v=abc123&list=PL123", "youtube_pl_pl123", true},
		{"https://www.bilibili.com/medialist/play/ml12345", "bilibili_medialist", true},
		{"https://www.youtube.com/watch?v=dQw4w9WgXcQ", "youtube_v_dqw4w9wgxcq", false},
	}
	for _, tc := range cases {
		got := RouteURL(tc.url)
		if got.IsPlaylist != tc.wantList {
			t.Errorf("RouteURL(%q).IsPlaylist = %v, want %v", tc.url, got.IsPlaylist, tc.wantList)
		}
		if got.SourceKey != tc.wantKey {
			t.Errorf("RouteURL(%q).SourceKey = %q, want %q", tc.url, got.SourceKey, tc.wantKey)
		}
	}
}

func TestBuildCommandPlaylistPreset(t *testing.T) {
	s := model.NewDefaultState()
	s.ApplyPreset("p5")
	s.Capture.URL = "https://www.youtube.com/playlist?list=PL123"
	s.Capture.SourceKey = "youtube_pl_pl123"
	s.Capture.YTPlaylistItems = "1-10"
	s.Capture.YTPlaylistReverse = true

	_, args := BuildCommand(s, "", "", "")
	joined := strings.Join(args, " ")
	for _, must := range []string{
		"--yes-playlist",
		"--playlist-items 1-10",
		"--playlist-reverse",
		"-o %(playlist_title)s/%(playlist_index)03d - %(title)s [%(id)s].%(ext)s",
	} {
		if !strings.Contains(joined, must) {
			t.Errorf("playlist args %q missing %q", joined, must)
		}
	}
}

func TestResolvePathPreview(t *testing.T) {
	s := model.NewDefaultState()
	s.Settings.DownloadDir = `D:\Downloads\StashMaid`
	s.Capture.Engine = model.EngineYTDLP
	s.Capture.YTContainer = "mkv"
	p := ResolvePathPreview(s)
	if !strings.HasSuffix(p, ".mkv") || !strings.Contains(p, "Kurzgesagt") {
		t.Fatalf("unexpected path preview: %q", p)
	}

	s.Capture.YTTpl = model.DefaultYTPlaylistTpl
	pl := ResolvePathPreview(s)
	wantSuffix := "Space Documentaries/001 - Black Holes Explained [dQw4w9WgXcQ].mkv"
	if !strings.HasSuffix(pl, wantSuffix) {
		t.Fatalf("playlist path preview = %q, want suffix %q", pl, wantSuffix)
	}
}

func TestBuildCommandCredentialsAndExtraArgs(t *testing.T) {
	s := model.NewDefaultState()
	s.ApplyPreset("p3")
	s.Capture.URL = "https://www.pixiv.net/users/12345678"
	s.Capture.Cookies = "file"
	s.Capture.CookiesFile = `D:\Auth\cookies.txt`
	s.Settings.GalleryDLConfigPath = `D:\Auth\gallery-dl.conf`
	s.Capture.ExtraArgs = `--sleep-interval 2 --user-agent "Mozilla/5.0 Custom"`

	_, args := BuildCommand(s, "", "", "")
	joined := strings.Join(args, " ")
	for _, must := range []string{
		`--config D:\Auth\gallery-dl.conf`,
		`--cookies D:\Auth\cookies.txt`,
		`--sleep-interval 2`,
		`--user-agent Mozilla/5.0 Custom`,
	} {
		if !strings.Contains(joined, must) {
			t.Errorf("args %q missing %q", joined, must)
		}
	}
	if strings.Contains(joined, "--cookies-from-browser") {
		t.Errorf("did not expect --cookies-from-browser when Cookies=file: %q", joined)
	}
	if args[len(args)-1] != s.Capture.URL {
		t.Errorf("expected URL as last arg, got %q", args[len(args)-1])
	}
}
