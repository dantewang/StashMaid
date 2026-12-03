package engine

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"stashmaid/internal/model"
	"strings"
	"testing"
	"time"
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
	s.Capture.GDLTpl = model.DefaultGDLSubdirTpl

	bin, args := BuildCommand(s, "", "", "")
	if !strings.Contains(bin, "gallery-dl") {
		t.Fatalf("unexpected bin %q", bin)
	}
	joined := strings.Join(args, " ")
	for _, must := range []string{
		"--config-json <auto:gallery-dl.json>",
		"--range 1-20",
	} {
		if !strings.Contains(joined, must) {
			t.Errorf("gallery-dl args %q missing %q", joined, must)
		}
	}
	for _, forbidden := range []string{"-o directory=", "--ugoira-conv", "--write-metadata", "--download-archive"} {
		if strings.Contains(joined, forbidden) {
			t.Errorf("gallery-dl args %q should not contain %q", joined, forbidden)
		}
	}

	rawCfg, err := BuildGalleryDLConfig(s, s.Capture.SourceKey)
	if err != nil {
		t.Fatalf("BuildGalleryDLConfig failed: %v", err)
	}
	var parsed struct {
		Extractor struct {
			BaseDir        string           `json:"base-directory"`
			Directory      []string         `json:"directory"`
			Filename       string           `json:"filename"`
			Archive        string           `json:"archive"`
			Ugoira         string           `json:"ugoira"`
			Postprocessors []map[string]any `json:"postprocessors"`
		} `json:"extractor"`
		Output map[string]string `json:"output"`
	}
	if err := json.Unmarshal(rawCfg, &parsed); err != nil {
		t.Fatalf("invalid gallery-dl JSON config: %v\n%s", err, rawCfg)
	}
	wantDir := []string{"{category}", "{user[name]}", "{id} - {title}"}
	if len(parsed.Extractor.Directory) != len(wantDir) {
		t.Fatalf("directory = %v, want %v", parsed.Extractor.Directory, wantDir)
	}
	for i := range wantDir {
		if parsed.Extractor.Directory[i] != wantDir[i] {
			t.Fatalf("directory[%d] = %q, want %q", i, parsed.Extractor.Directory[i], wantDir[i])
		}
	}
	if parsed.Extractor.Filename != "{num:>02}.{extension}" {
		t.Fatalf("filename = %q, want {num:>02}.{extension}", parsed.Extractor.Filename)
	}
	if !strings.Contains(parsed.Extractor.Archive, "gdl_pixiv_users_12345678.sqlite") {
		t.Fatalf("archive = %q, missing expected sqlite filename", parsed.Extractor.Archive)
	}
	if parsed.Extractor.Ugoira != "original" {
		t.Fatalf("ugoira = %q, want original", parsed.Extractor.Ugoira)
	}
	if len(parsed.Extractor.Postprocessors) != 2 {
		t.Fatalf("expected 2 postprocessors (ugoira + metadata), got %d", len(parsed.Extractor.Postprocessors))
	}
	if parsed.Extractor.Postprocessors[0]["name"] != "ugoira" || parsed.Extractor.Postprocessors[0]["extension"] != "mp4" {
		t.Fatalf("unexpected ugoira postprocessor: %+v", parsed.Extractor.Postprocessors[0])
	}
	if parsed.Extractor.Postprocessors[1]["name"] != "metadata" || parsed.Extractor.Postprocessors[1]["mode"] != "json" {
		t.Fatalf("unexpected metadata postprocessor: %+v", parsed.Extractor.Postprocessors[1])
	}
	if parsed.Output["stdout"] != "utf-8" || parsed.Output["stderr"] != "utf-8" {
		t.Fatalf("expected utf-8 output streams in gallery-dl config, got %+v", parsed.Output)
	}
}

func TestPrepareCommandGalleryDLWritesAndCleansTempConfig(t *testing.T) {
	s := model.NewDefaultState()
	s.ApplyPreset("p3")
	s.Capture.URL = "https://www.pixiv.net/users/12345678"
	s.Capture.SourceKey = "pixiv_users_12345678"

	_, args, cleanup, err := PrepareCommand(s, "", "", "")
	if err != nil {
		t.Fatalf("PrepareCommand failed: %v", err)
	}
	var cfgPath string
	for i := 0; i+1 < len(args); i++ {
		if args[i] == "--config-json" {
			cfgPath = args[i+1]
			break
		}
	}
	if cfgPath == "" || cfgPath == "<auto:gallery-dl.json>" {
		t.Fatalf("expected real temp path for --config-json, got %q", cfgPath)
	}
	if _, err := os.Stat(cfgPath); err != nil {
		t.Fatalf("expected temp config file at %q: %v", cfgPath, err)
	}
	cleanup()
	if _, err := os.Stat(cfgPath); !os.IsNotExist(err) {
		t.Fatalf("expected temp config file %q to be deleted after cleanup", cfgPath)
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

	s.Capture.YTTpl = "%(channel)s/%(upload_date>%Y-%m-%d)s [%(resolution)s].%(ext)s"
	ytCustom := ResolvePathPreview(s)
	if !strings.HasSuffix(ytCustom, "Kurzgesagt/2026-11-14 [2160p].mkv") {
		t.Fatalf("custom yt path preview = %q", ytCustom)
	}

	s.Capture.Engine = model.EngineGalleryDL
	s.Capture.GDLTpl = "{category}/{user[id]} - {user[name]}/{date:%Y-%m-%d}_{id} - {title}/{num:>02}.{extension}"
	gdlCustom := ResolvePathPreview(s)
	wantGDL := "pixiv/11246082 - Miv4t/2026-11-14_124908112 - Sunset/01.png"
	if !strings.HasSuffix(gdlCustom, wantGDL) {
		t.Fatalf("custom gdl path preview = %q, want suffix %q", gdlCustom, wantGDL)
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

func TestUTF8EnvSetsPythonUTF8(t *testing.T) {
	base := []string{"PATH=C:\\Windows", "pythonutf8=0", "PythonIOEncoding=cp936"}
	got := utf8Env(base)
	joined := strings.Join(got, "\n")
	if strings.Contains(joined, "pythonutf8=0") || strings.Contains(joined, "PythonIOEncoding=cp936") {
		t.Fatalf("expected old Python encoding vars to be replaced, got %v", got)
	}
	var hasUTF8, hasIO bool
	for _, e := range got {
		if e == "PYTHONUTF8=1" {
			hasUTF8 = true
		}
		if e == "PYTHONIOENCODING=utf-8" {
			hasIO = true
		}
	}
	if !hasUTF8 || !hasIO {
		t.Fatalf("expected PYTHONUTF8=1 and PYTHONIOENCODING=utf-8 in %v", got)
	}
}

func TestRunnerCancelTerminatesProcessTree(t *testing.T) {
	s := model.NewDefaultState()
	s.Settings.DownloadDir = t.TempDir()
	s.Settings.ArchiveDir = t.TempDir()

	runner := NewRunner(s, func(fn func()) {
		s.Mu.Lock()
		defer s.Mu.Unlock()
		fn()
	}, nil)

	task := &model.TaskItem{
		ID:     "cancel-tree-test",
		Title:  "Cancel Tree",
		Engine: model.EngineYTDLP,
		Status: model.TaskQueued,
	}
	s.Mu.Lock()
	s.Tasks = []*model.TaskItem{task}
	s.Mu.Unlock()

	bin := "sleep"
	args := []string{"20"}
	if runtime.GOOS == "windows" {
		bin = "cmd"
		args = []string{"/c", "ping", "-n", "20", "127.0.0.1"}
	}

	runner.Enqueue(task, bin, args, "", "", nil)

	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		s.Mu.Lock()
		st := task.Status
		s.Mu.Unlock()
		if st == model.TaskRunning {
			break
		}
		time.Sleep(25 * time.Millisecond)
	}
	s.Mu.Lock()
	if task.Status != model.TaskRunning {
		st := task.Status
		s.Mu.Unlock()
		t.Fatalf("task never entered running state (status=%s)", st)
	}
	s.Mu.Unlock()

	runner.Cancel(task.ID)

	cancelDeadline := time.Now().Add(4 * time.Second)
	for time.Now().Before(cancelDeadline) {
		s.Mu.Lock()
		st := task.Status
		s.Mu.Unlock()
		if st == model.TaskPaused {
			return
		}
		time.Sleep(25 * time.Millisecond)
	}

	s.Mu.Lock()
	st := task.Status
	eta := task.ETA
	s.Mu.Unlock()
	t.Fatalf("expected task to become paused after Cancel within 4s, got status=%s eta=%q", st, eta)
}

func TestHasPixivAuthInPaths(t *testing.T) {
	dir := t.TempDir()
	missingCfg := filepath.Join(dir, "missing.json")
	missingCache := filepath.Join(dir, "missing.sqlite3")
	if hasPixivAuthInPaths([]string{missingCfg}, []string{missingCache}) {
		t.Fatalf("expected false when neither config nor cache exists")
	}

	// Config with explicit refresh-token
	cfgToken := filepath.Join(dir, "with_token.json")
	if err := os.WriteFile(cfgToken, []byte(`{"extractor":{"pixiv":{"refresh-token":"tok-123"}}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if !hasPixivAuthInPaths([]string{cfgToken}, []string{missingCache}) {
		t.Fatalf("expected true when extractor.pixiv.refresh-token is configured")
	}

	// Config with "cache" only and no cache db -> false
	cfgCacheOnly := filepath.Join(dir, "cache_only.json")
	if err := os.WriteFile(cfgCacheOnly, []byte(`{"extractor":{"pixiv":{"refresh-token":"cache"}}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if hasPixivAuthInPaths([]string{cfgCacheOnly}, []string{missingCache}) {
		t.Fatalf("expected false when refresh-token is 'cache' without cache db")
	}

	// SQLite cache containing _refresh_token_cache
	cacheDB := filepath.Join(dir, "cache.sqlite3")
	buf := make([]byte, 256)
	copy(buf, "SQLite format 3\x00")
	copy(buf[120:], "gallery_dl.extractor.pixiv._refresh_token_cache-user")
	if err := os.WriteFile(cacheDB, buf, 0o644); err != nil {
		t.Fatal(err)
	}
	if !hasPixivAuthInPaths([]string{cfgCacheOnly}, []string{cacheDB}) {
		t.Fatalf("expected true when cache db contains _refresh_token_cache")
	}
}

func TestStreamOutputProgressModes(t *testing.T) {
	s := model.NewDefaultState()
	runner := NewRunner(s, func(fn func()) { fn() }, nil)

	ytTask := &model.TaskItem{
		ID: "yt-prog", Engine: model.EngineYTDLP, Status: model.TaskRunning, StartedAt: time.Now(),
	}
	runner.streamOutput(ytTask, io.NopCloser(strings.NewReader("[download]  47.5% of   10.00MiB at    2.50MiB/s ETA 00:02\n")), nil)
	if !ytTask.HasProgress || ytTask.Progress != 47.5 {
		t.Fatalf("expected determinate yt-dlp progress 47.5 (HasProgress=true), got %.1f (%v)", ytTask.Progress, ytTask.HasProgress)
	}

	gdlTask := &model.TaskItem{
		ID: "gdl-prog", Engine: model.EngineGalleryDL, Status: model.TaskRunning, StartedAt: time.Now(),
	}
	gdlOut := "# pixiv/1.png\npixiv/2.png\npixiv/3.png\n"
	runner.streamOutput(gdlTask, io.NopCloser(strings.NewReader(gdlOut)), nil)
	if gdlTask.HasProgress || gdlTask.Progress != 0 {
		t.Fatalf("expected indeterminate gallery-dl progress (HasProgress=false, Progress=0), got %.1f (%v)", gdlTask.Progress, gdlTask.HasProgress)
	}
	if gdlTask.Batch != "下载 2 · 跳过 1" {
		t.Fatalf("Batch = %q, want '下载 2 · 跳过 1'", gdlTask.Batch)
	}
}

func TestRunnerWritesFullLogFile(t *testing.T) {
	s := model.NewDefaultState()
	s.Settings.DownloadDir = t.TempDir()
	s.Settings.ArchiveDir = t.TempDir()

	runner := NewRunner(s, func(fn func()) {
		s.Mu.Lock()
		defer s.Mu.Unlock()
		fn()
	}, nil)

	task := &model.TaskItem{
		ID:     fmt.Sprintf("full-log-%d", time.Now().UnixNano()),
		Title:  "Full Log",
		Engine: model.EngineYTDLP,
		Status: model.TaskQueued,
	}
	s.Mu.Lock()
	s.Tasks = []*model.TaskItem{task}
	s.Mu.Unlock()
	t.Cleanup(func() {
		if task.LogFile != "" {
			_ = os.Remove(task.LogFile)
		}
	})

	bin := "sh"
	args := []string{"-c", "i=1; while [ $i -le 25 ]; do echo log-line-$i; i=$((i+1)); done"}
	if runtime.GOOS == "windows" {
		bin = "cmd"
		args = []string{"/c", "for /L %i in (1,1,25) do @echo log-line-%i"}
	}
	runner.Enqueue(task, bin, args, "", "", nil)

	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		s.Mu.Lock()
		st := task.Status
		s.Mu.Unlock()
		if st == model.TaskDone || st == model.TaskFailed {
			break
		}
		time.Sleep(25 * time.Millisecond)
	}

	s.Mu.Lock()
	st := task.Status
	memCount := len(task.Logs)
	logFile := task.LogFile
	s.Mu.Unlock()

	if st != model.TaskDone {
		t.Fatalf("expected TaskDone, got %s", st)
	}
	if memCount != 20 {
		t.Fatalf("expected bounded 20 in-memory log lines, got %d", memCount)
	}
	raw, err := os.ReadFile(logFile)
	if err != nil {
		t.Fatalf("expected full log file at %q: %v", logFile, err)
	}
	content := string(raw)
	if !strings.Contains(content, "log-line-1") || !strings.Contains(content, "log-line-25") {
		t.Fatalf("expected full log file to contain log-line-1..25, got:\n%s", content)
	}
}

func TestInspectCookiesFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "cookies.txt")
	body := strings.Join([]string{
		"# Netscape HTTP Cookie File",
		"# https://curl.haxx.se/rfc/cookie_spec.html",
		".youtube.com\tTRUE\t/\tTRUE\t1893456000\tSID\tabc",
		"www.youtube.com\tFALSE\t/\tTRUE\t1893456000\tPREF\txyz",
		"#HttpOnly_.x.com\tTRUE\t/\tTRUE\t1893456000\tauth_token\tsecret",
		".pixiv.net\tTRUE\t/\tTRUE\t1893456000\tPHPSESSID\tpix",
		"",
	}, "\n")
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}

	sum := InspectCookiesFile(path)
	if !sum.Valid {
		t.Fatalf("expected valid cookies summary, got err=%q", sum.Err)
	}
	if sum.CookieCount != 4 {
		t.Fatalf("expected 4 cookies, got %d", sum.CookieCount)
	}
	if sum.DomainCount != 4 {
		t.Fatalf("expected 4 unique domains, got %d (%v)", sum.DomainCount, sum.Domains)
	}
	if !sum.HasDomain("https://www.youtube.com/watch?v=123") {
		t.Fatalf("expected HasDomain to match youtube.com")
	}
	if !sum.HasDomain("https://x.com/user/status/1") {
		t.Fatalf("expected HasDomain to match #HttpOnly_ x.com entry")
	}
	if sum.HasDomain("https://bilibili.com/video/BV1") {
		t.Fatalf("did not expect bilibili.com to match")
	}
	formatted := sum.FormatSummary()
	if !strings.Contains(formatted, "已加载 4 条") || !strings.Contains(formatted, "youtube.com") {
		t.Fatalf("unexpected formatted summary: %q", formatted)
	}

	missing := InspectCookiesFile(filepath.Join(dir, "missing.txt"))
	if missing.Valid || missing.Err == "" {
		t.Fatalf("expected error for missing file, got %+v", missing)
	}

	invalidPath := filepath.Join(dir, "bad.txt")
	if err := os.WriteFile(invalidPath, []byte("not a cookie file\njust text\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	invalid := InspectCookiesFile(invalidPath)
	if invalid.Valid || invalid.Err == "" {
		t.Fatalf("expected invalid format error, got %+v", invalid)
	}
}

func TestDiagnoseAuthFailure(t *testing.T) {
	cases := []struct {
		name       string
		logs       []string
		wantAction string
		wantHint   string
	}{
		{
			name:       "explicit pixiv oauth",
			logs:       []string{"[pixiv][error] AuthenticationError: Run 'gallery-dl oauth:pixiv' to get a refresh token"},
			wantAction: "oauth:pixiv",
			wantHint:   "pixiv",
		},
		{
			name:       "explicit reddit oauth",
			logs:       []string{"[reddit][warning] Use 'gallery-dl oauth:reddit' for private feeds"},
			wantAction: "oauth:reddit",
			wantHint:   "reddit",
		},
		{
			name:       "chrome dpapi cookie lock",
			logs:       []string{"ERROR: Could not copy Chrome cookie database", "Failed to decrypt with DPAPI"},
			wantAction: "settings",
			wantHint:   "Firefox",
		},
		{
			name:       "youtube login wall",
			logs:       []string{"ERROR: [youtube] xyz: Sign in to confirm you're not a bot. Use --cookies-from-browser or --cookies"},
			wantAction: "settings",
			wantHint:   "cookies.txt",
		},
		{
			name:       "generic 401 unauthorized",
			logs:       []string{"[patreon][error] HttpError: '401 Unauthorized'"},
			wantAction: "settings",
			wantHint:   "05 SYS",
		},
		{
			name:       "non-auth 404 failure",
			logs:       []string{"ERROR: HTTP Error 404: Not Found"},
			wantAction: "",
			wantHint:   "",
		},
	}

	for _, tc := range cases {
		hint, action := DiagnoseAuthFailure(tc.logs)
		if action != tc.wantAction {
			t.Fatalf("%s: expected action=%q, got %q (hint=%q)", tc.name, tc.wantAction, action, hint)
		}
		if tc.wantHint != "" && !strings.Contains(hint, tc.wantHint) {
			t.Fatalf("%s: expected hint to contain %q, got %q", tc.name, tc.wantHint, hint)
		}
		if tc.wantAction == "" && hint != "" {
			t.Fatalf("%s: expected empty hint for non-auth failure, got %q", tc.name, hint)
		}
	}
}
