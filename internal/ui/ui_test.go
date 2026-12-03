package ui

import (
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"stashmaid/internal/model"
	"testing"

	mui "github.com/egoist/mygo/ui"
)

func TestRenderAllViews(t *testing.T) {
	s := model.NewDefaultState()

	tester := mui.NewTester(func(c *mui.Context) {
		RenderApp(c, s)
	}, 1280, 840)

	// 01 Capture (collapsed + expanded inline params + CLI drawer + history overlay)
	tester.Frame()
	if !tester.HasText("EXECUTE ↵") {
		t.Fatalf("expected EXECUTE button on Capture view")
	}
	if tester.HasText("UESC.01") {
		t.Fatalf("did not expect UESC.01 label under top-left monogram")
	}
	if !tester.HasText("YT-DLP") || !tester.HasText("GALLERY-DL") {
		t.Fatalf("expected yt-dlp and gallery-dl versions in footer telemetry")
	}
	if tester.HasText("FFMPEG") || tester.HasText("DENO") {
		t.Fatalf("did not expect ffmpeg or deno in footer telemetry")
	}
	if tester.HasText("CLI //") {
		t.Fatalf("expected CLI preview area to be hidden by default")
	}
	s.Capture.CLIOpen = true
	tester.Frame()
	if !tester.HasText("CLI //") {
		t.Fatalf("expected CLI preview area when CLIOpen is true")
	}
	s.Capture.CLIOpen = false

	s.Capture.InlineOpen = true
	s.Capture.Cookies = "file"
	s.Capture.CookiesFile = `D:\Auth\cookies.txt`
	tester.Frame()
	if !tester.HasText("选择文件") || !tester.HasText("存为新预设 +") {
		t.Fatalf("expected cookies.txt picker and save-as-preset button on Capture inline params")
	}
	s.Capture.Engine = model.EngineYTDLP
	tester.Frame()
	s.Capture.HistoryOpen = true
	tester.Frame()
	s.Capture.HistoryOpen = false

	// Test Save-From-Capture -> Preset Editor -> Save -> Edit -> Delete -> Restore Defaults
	baseCount := len(model.DefaultPresets())
	s.StartNewPresetFromCapture()
	tester.Frame()
	if s.ActiveView != model.ViewPresets || !s.PresetEditor.Open || !tester.HasText("保存预设 ✓") {
		t.Fatalf("expected preset editor to open from capture")
	}
	s.PresetEditor.Name = "测试自定义预设"
	if !s.SavePresetEditor() || len(s.Presets) != baseCount+1 {
		t.Fatalf("expected new preset to be saved (len=%d, want %d)", len(s.Presets), baseCount+1)
	}
	tester.Frame()

	s.StartNewPreset()
	if s.SavePresetEditor() {
		t.Fatalf("expected empty preset name validation to fail")
	}
	tester.Frame()
	if !tester.HasText("请输入预设名称") {
		t.Fatalf("expected validation error message in preset editor")
	}
	s.PresetEditor = model.PresetEditorState{}

	s.StartEditPreset(s.Presets[len(s.Presets)-1])
	tester.Frame()
	if !s.DeleteEditingPreset() || len(s.Presets) != baseCount {
		t.Fatalf("expected custom preset to be deleted (len=%d, want %d)", len(s.Presets), baseCount)
	}
	s.RestoreDefaultPresets()
	if len(s.Presets) != baseCount {
		t.Fatalf("expected %d default presets after restore, got %d", baseCount, len(s.Presets))
	}

	// 02 Queue (determinate yt-dlp + indeterminate gallery-dl), 03 Sync, 04 Presets, 05 SYS
	s.Tasks = []*model.TaskItem{
		{
			ID: "yt-1", Title: "YouTube Determinate", Engine: model.EngineYTDLP,
			Status: model.TaskRunning, Progress: 62, HasProgress: true, Speed: "10 MB/s", ETA: "00:12", Batch: "1/3",
		},
		{
			ID: "gdl-1", Title: "Pixiv Indeterminate", Engine: model.EngineGalleryDL,
			Status: model.TaskRunning, HasProgress: false, Speed: "-", ETA: "已用 00:15", Batch: "下载 12 · 跳过 5",
		},
		{
			ID: "fail-oauth", Title: "Pixiv OAuth Needed", Engine: model.EngineGalleryDL,
			Status: model.TaskFailed, AuthHint: "该站点需要完成 pixiv 授权，请点击右侧按钮启动授权终端", AuthAction: "oauth:pixiv",
			Speed: "-", ETA: "退出异常", Batch: "失败",
		},
		{
			ID: "fail-cookies", Title: "Cookie Lock Failed", Engine: model.EngineYTDLP,
			Status: model.TaskFailed, AuthHint: "Windows 下 Chrome / Edge 受应用加密锁保护，建议改用 Firefox 或导出 cookies.txt", AuthAction: "settings",
			Speed: "-", ETA: "退出异常", Batch: "失败",
		},
	}
	for _, v := range []model.ViewID{
		model.ViewQueue,
		model.ViewSync,
		model.ViewPresets,
		model.ViewSettings,
	} {
		s.ActiveView = v
		if v == model.ViewSettings {
			s.Settings.DefaultCookies = "file"
			s.CookiesSummary = "已加载 3 条 · 覆盖 2 个站点 (youtube.com, x.com)"
		}
		tester.Frame()
		if v == model.ViewQueue {
			if !tester.HasText("AUTH") || !tester.HasText("启动 oauth:pixiv ↗") || !tester.HasText("前往 05 SYS ↗") {
				t.Fatalf("expected auth diagnostic strip and recovery buttons in ViewQueue")
			}
		}
		if v == model.ViewSettings {
			if !tester.HasText("登录与凭据") || !tester.HasText("启动授权终端 ↗") || !tester.HasText("已加载 3 条") {
				t.Fatalf("expected unified auth card, OAuth launcher button, and cookies summary in ViewSettings")
			}
		}
	}

	// Both-engines-missing alert card on 01 Capture
	s.ActiveView = model.ViewCapture
	s.BinariesDetected = true
	s.Binaries["yt-dlp"] = model.BinaryInfo{Name: "yt-dlp", Found: false}
	s.Binaries["gallery-dl"] = model.BinaryInfo{Name: "gallery-dl", Found: false}
	tester.Frame()
	if !tester.HasText("NO ENGINE") {
		t.Fatalf("expected NO ENGINE alert card when both engines are missing")
	}

	// Pixiv OAuth prompt card when gallery-dl is available, IsPixiv is true, and PixivAuthOK is false
	s.Binaries["gallery-dl"] = model.BinaryInfo{Name: "gallery-dl", Found: true}
	s.Capture.IsPixiv = true
	s.PixivAuthOK = false
	tester.Frame()
	if !tester.HasText("PIXIV OAUTH") || !tester.HasText("启动授权终端 ↗") {
		t.Fatalf("expected PIXIV OAUTH prompt card when PixivAuthOK is false")
	}
	s.PixivAuthOK = true
	tester.Frame()
	if tester.HasText("PIXIV OAUTH") {
		t.Fatalf("did not expect PIXIV OAUTH card when PixivAuthOK is true")
	}
}

func TestSnapshotViews(t *testing.T) {
	outDir := os.Getenv("STASHMAID_SNAP_DIR")
	if outDir == "" {
		t.Skip("STASHMAID_SNAP_DIR not set")
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		t.Fatal(err)
	}

	s := model.NewDefaultState()
	s.Binaries["yt-dlp"] = model.BinaryInfo{Name: "yt-dlp", Path: "yt-dlp", Version: "2026.11.23", Found: true}
	s.Binaries["gallery-dl"] = model.BinaryInfo{Name: "gallery-dl", Path: "gallery-dl", Version: "1.32.21", Found: true}
	s.Binaries["ffmpeg"] = model.BinaryInfo{Name: "ffmpeg", Path: "ffmpeg", Version: "9.1", Found: true}
	s.Binaries["deno"] = model.BinaryInfo{Name: "deno", Path: "deno", Version: "2.9.8", Found: true}
	s.Capture.URL = "https://www.pixiv.net/users/12345678"
	s.Capture.Engine = model.EngineGalleryDL
	s.Capture.ActivePreset = "p3"
	s.Capture.ArchiveCount = 412
	s.Tasks = []*model.TaskItem{
		{
			ID: "run-gdl", Title: "Pixiv · 画师 #12345678（流式抓取）",
			URL: "https://www.pixiv.net/users/12345678", Engine: model.EngineGalleryDL,
			Status: model.TaskRunning, HasProgress: false, Speed: "-", ETA: "已用 00:42", Batch: "下载 24 · 跳过 108",
			LogFile: `C:\Users\dante_local\AppData\Local\Temp\stashmaid-logs\run-gdl.log`, ShowLogs: true,
			Logs: []string{
				`pixiv/Miv4t/124908110 - 春日/01.png`,
				`pixiv/Miv4t/124908111 - 夕阳/01.png`,
				`pixiv/Miv4t/124908112 - 夜空/01.png`,
				`# pixiv/Miv4t/124908113 - 跳过已存在.png`,
				`pixiv/Miv4t/124908114 - 星空插画/01.png`,
				`pixiv/Miv4t/124908115 - 角色设定稿/01.png`,
			},
		},
		{
			ID: "run-1", Title: "YouTube · 4K 纪录片合集",
			URL: "https://www.youtube.com/watch?v=dQw4w9WgXcQ", Engine: model.EngineYTDLP,
			Status: model.TaskRunning, Progress: 41, HasProgress: true, Speed: "18.2 MB/s", ETA: "01:08", Batch: "3/7 · 跳过 12 项",
			LogFile: `C:\Users\dante_local\AppData\Local\Temp\stashmaid-logs\run-1.log`,
		},
		{
			ID: "done-1", Title: "Pixiv · 画师 #87654321",
			URL: "https://www.pixiv.net/users/87654321", Engine: model.EngineGalleryDL,
			Status: model.TaskDone, Progress: 100, HasProgress: true, Speed: "-", ETA: "完成", Batch: "8/8 · 跳过 412 项",
			LogFile: `C:\Users\dante_local\AppData\Local\Temp\stashmaid-logs\done-1.log`,
		},
	}
	s.Syncs = []*model.SyncSource{
		{ID: "s1", Name: "Pixiv · 画师 #12345678", URL: "https://www.pixiv.net/users/12345678", Engine: model.EngineGalleryDL, Archived: 412, LastSync: "3 天前", TargetDir: "pixiv", Updated: true},
		{ID: "s2", Name: "YouTube · Kurzgesagt", URL: "https://www.youtube.com/@kurzgesagt", Engine: model.EngineYTDLP, Archived: 186, LastSync: "2 周前", TargetDir: "YouTube"},
	}
	s.History = []model.HistoryEntry{
		{Title: "Pixiv · 画师 #12345678", URL: "https://www.pixiv.net/users/12345678", Time: "今天 21:10"},
	}
	s.Handlers.BuildCLIPreview = func(st *model.AppState) string {
		if st.Capture.Engine == model.EngineGalleryDL {
			return `gallery-dl -d "D:/Downloads/StashMaid" --ugoira-conv mp4 --download-archive "D:/Downloads/StashMaid/.archives/pixiv_12345678.sqlite" --cookies-from-browser chrome "https://www.pixiv.net/users/12345678"`
		}
		if st.Capture.YTPlaylistMode == "yes" {
			return `yt-dlp -f "bestvideo[height<=2160]+bestaudio/best" --merge-output-format mkv --yes-playlist -o "%(playlist_title)s/%(playlist_index)03d - %(title)s [%(id)s].%(ext)s" "https://www.youtube.com/playlist?list=PL1234567890"`
		}
		return `yt-dlp -f "bestvideo[height<=2160]+bestaudio/best" --merge-output-format mkv --embed-subs --embed-thumbnail --embed-metadata --cookies-from-browser chrome "https://x.com/baboratory/media"`
	}
	s.Handlers.BuildPathPreview = func(st *model.AppState) string {
		if st.Capture.Engine == model.EngineYTDLP {
			if st.Capture.YTTpl == model.DefaultYTPlaylistTpl {
				return `D:/Downloads/StashMaid/Space Documentaries/001 - Black Holes Explained [dQw4w9WgXcQ].mkv`
			}
			return `D:/Downloads/StashMaid/Kurzgesagt/20261114 - Black Holes Explained [dQw4w9WgXcQ].mkv`
		}
		return `D:/Downloads/StashMaid/pixiv/Miv4t/124908112_p01.png`
	}

	tester := mui.NewTester(func(c *mui.Context) {
		RenderApp(c, s)
	}, 1280, 840)

	save := func(name string) {
		tester.Frame()
		tester.Frame()
		img := tester.Image()
		f, err := os.Create(filepath.Join(outDir, name))
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		if err := png.Encode(f, img); err != nil {
			t.Fatal(err)
		}
	}

	save("snap_01_capture.png")

	s.BinariesDetected = true
	s.Capture.IsPixiv = true
	s.PixivAuthOK = false
	save("snap_01_pixiv_oauth.png")
	s.PixivAuthOK = true

	s.Capture.CLIOpen = true
	save("snap_01_capture_cli_open.png")
	s.Capture.CLIOpen = false

	s.Capture.InlineOpen = true
	s.Capture.Cookies = "file"
	s.Capture.CookiesFile = `D:\Auth\cookies.txt`
	save("snap_01_capture_inline.png")

	s.Capture.URL = "https://x.com/baboratory/media"
	s.Capture.DualSupported = true
	s.Capture.Engine = model.EngineYTDLP
	s.Capture.ArchiveCount = 95
	s.Capture.Cookies = "firefox"
	save("snap_01_capture_yt_dual.png")

	s.ApplyPreset("p5")
	s.Capture.URL = "https://www.youtube.com/playlist?list=PL1234567890"
	s.Capture.InlineOpen = true
	s.Capture.Cookies = "firefox"
	save("snap_01_capture_playlist.png")
	s.Capture.InlineOpen = false

	s.Capture.HistoryOpen = true
	save("snap_01_history.png")
	s.Capture.HistoryOpen = false

	s.ActiveView = model.ViewQueue
	save("snap_02_queue.png")
	save("snap_02_queue_ux.png")

	s.Tasks = append(s.Tasks,
		&model.TaskItem{
			ID: "fail-oauth", Title: "Pixiv · 需终端完成 OAuth 授权",
			URL: "https://www.pixiv.net/users/998877", Engine: model.EngineGalleryDL,
			Status: model.TaskFailed, Speed: "-", ETA: "退出异常", Batch: "0 项",
			AuthHint:   "该站点需要完成 pixiv 授权，请点击右侧按钮启动授权终端",
			AuthAction: "oauth:pixiv",
			LogFile:    `C:\Users\dante_local\AppData\Local\Temp\stashmaid-logs\fail-oauth.log`,
		},
		&model.TaskItem{
			ID: "fail-cookie", Title: "YouTube · Chrome Cookie 加密锁报错",
			URL: "https://www.youtube.com/watch?v=blocked123", Engine: model.EngineYTDLP,
			Status: model.TaskFailed, Speed: "-", ETA: "退出异常", Batch: "0/1",
			AuthHint:   "Windows 下 Chrome / Edge 受应用加密锁保护，建议改用 Firefox 或导出 cookies.txt",
			AuthAction: "settings",
			LogFile:    `C:\Users\dante_local\AppData\Local\Temp\stashmaid-logs\fail-cookie.log`,
		},
	)
	save("snap_02_queue_auth_diag.png")
	tester.Scroll(640, 420, 0, 720)
	save("snap_02_queue_auth_diag_scrolled.png")

	s.ActiveView = model.ViewSync
	save("snap_03_sync.png")

	s.ActiveView = model.ViewPresets
	save("snap_04_presets.png")

	s.StartEditPreset(s.Presets[1])
	save("snap_04_presets_editor.png")
	s.PresetEditor = model.PresetEditorState{}

	s.ActiveView = model.ViewSettings
	s.Settings.DefaultCookies = "file"
	s.Settings.DefaultCookiesFile = `D:\Auth\cookies.txt`
	s.CookiesSummary = "已加载 14 条 · 覆盖 3 个站点 (pixiv.net, x.com, youtube.com)"
	s.Settings.GalleryDLConfigPath = `D:\Auth\gallery-dl.conf`
	s.OAuthSite = "pixiv"
	save("snap_05_settings.png")
	save("snap_05_settings_auth.png")
	tester.Scroll(640, 420, 0, 650)
	save("snap_05_settings_auth_scrolled.png")
}

func TestSnapshotScrollbars(t *testing.T) {
	outDir := os.Getenv("STASHMAID_SNAP_DIR")
	if outDir == "" {
		t.Skip("STASHMAID_SNAP_DIR not set")
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		t.Fatal(err)
	}

	s := model.NewDefaultState()
	statuses := []model.TaskStatus{
		model.TaskRunning, model.TaskQueued, model.TaskDone,
		model.TaskPaused, model.TaskFailed, model.TaskDone,
	}
	for i := 0; i < 6; i++ {
		eng := model.EngineYTDLP
		if i%2 == 1 {
			eng = model.EngineGalleryDL
		}
		s.Tasks = append(s.Tasks, &model.TaskItem{
			ID: fmt.Sprintf("q-%d", i+1), Title: fmt.Sprintf("测试任务 #%d · 长列表合集归档", i+1),
			URL: fmt.Sprintf("https://example.com/item/%d", i+1), Engine: eng,
			Status: statuses[i], Progress: float64((i + 1) * 15 % 101), HasProgress: true, Speed: "14.2 MB/s", ETA: "00:42", Batch: fmt.Sprintf("%d/12", i+1),
		})
	}
	for i := 0; i < 6; i++ {
		eng := model.EngineGalleryDL
		if i%2 == 1 {
			eng = model.EngineYTDLP
		}
		s.Syncs = append(s.Syncs, &model.SyncSource{
			ID: fmt.Sprintf("sync-%d", i+1), Name: fmt.Sprintf("订阅源 #%d · 创作者合集", i+1),
			URL: fmt.Sprintf("https://example.com/creator/%d", i+1), Engine: eng,
			Archived: 120 + i*35, LastSync: "2 天前", TargetDir: fmt.Sprintf("creator_%d", i+1), Updated: i == 0,
		})
	}
	for i := 0; i < 3; i++ {
		s.Presets = append(s.Presets, &model.Preset{
			ID: fmt.Sprintf("extra-%d", i+1), Name: fmt.Sprintf("自定义预设 #%d", i+1),
			Subtitle: "CUSTOM OVERFLOW PROFILE.", Engine: model.EngineYTDLP,
			Tags: []string{"1080P60", "MP4", "续下载"}, Archive: true,
		})
	}

	tester := mui.NewTester(func(c *mui.Context) {
		RenderApp(c, s)
	}, 1280, 840)

	save := func(name string) {
		tester.Frame()
		tester.Frame()
		img := tester.Image()
		f, err := os.Create(filepath.Join(outDir, name))
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		if err := png.Encode(f, img); err != nil {
			t.Fatal(err)
		}
	}

	s.ActiveView = model.ViewQueue
	tester.Frame()
	tester.Move(640, 400)
	save("snap_02_queue_scroll.png")

	tester.Move(1274, 200)
	save("snap_02_queue_scroll_hover.png")

	s.ActiveView = model.ViewSync
	tester.Frame()
	tester.Move(640, 400)
	save("snap_03_sync_scroll.png")

	s.ActiveView = model.ViewPresets
	tester.Frame()
	tester.Move(640, 400)
	save("snap_04_presets_scroll.png")
}
