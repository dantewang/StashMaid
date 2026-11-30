package ui

import (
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

	// 01 Capture (collapsed + expanded inline params + history overlay)
	tester.Frame()
	if !tester.HasText("EXECUTE ↵") {
		t.Fatalf("expected EXECUTE button on Capture view")
	}
	s.Capture.InlineOpen = true
	tester.Frame()
	s.Capture.Engine = model.EngineYTDLP
	tester.Frame()
	s.Capture.HistoryOpen = true
	tester.Frame()
	s.Capture.HistoryOpen = false

	// 02 Queue, 03 Sync, 04 Presets, 05 SYS
	for _, v := range []model.ViewID{
		model.ViewQueue,
		model.ViewSync,
		model.ViewPresets,
		model.ViewSettings,
	} {
		s.ActiveView = v
		tester.Frame()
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
			ID: "run-1", Title: "YouTube · 4K 纪录片合集",
			URL: "https://www.youtube.com/watch?v=dQw4w9WgXcQ", Engine: model.EngineYTDLP,
			Status: model.TaskRunning, Progress: 41, Speed: "18.2 MB/s", ETA: "01:08", Batch: "3/7 · 跳过 12 项",
		},
		{
			ID: "done-1", Title: "Pixiv · 画师 #12345678",
			URL: "https://www.pixiv.net/users/12345678", Engine: model.EngineGalleryDL,
			Status: model.TaskDone, Progress: 100, Speed: "-", ETA: "完成", Batch: "8/8 · 跳过 412 项",
		},
	}
	s.Syncs = []*model.SyncSource{
		{ID: "s1", Name: "Pixiv · 画师 #12345678", URL: "https://www.pixiv.net/users/12345678", Engine: model.EngineGalleryDL, Archived: 412, LastSync: "3 天前", TargetDir: "pixiv", Updated: true},
		{ID: "s2", Name: "YouTube · Kurzgesagt", URL: "https://www.youtube.com/@kurzgesagt", Engine: model.EngineYTDLP, Archived: 186, LastSync: "2 周前", TargetDir: "YouTube"},
	}
	s.History = []model.HistoryEntry{
		{Title: "Pixiv · 画师 #12345678", URL: "https://www.pixiv.net/users/12345678", Time: "今天 21:10"},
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

	s.Capture.InlineOpen = true
	save("snap_01_capture_inline.png")

	s.Capture.URL = "https://x.com/baboratory/media"
	s.Capture.DualSupported = true
	s.Capture.Engine = model.EngineYTDLP
	s.Capture.ArchiveCount = 95
	save("snap_01_capture_yt_dual.png")
	s.Capture.InlineOpen = false

	s.Capture.HistoryOpen = true
	save("snap_01_history.png")
	s.Capture.HistoryOpen = false

	s.ActiveView = model.ViewQueue
	save("snap_02_queue.png")

	s.ActiveView = model.ViewSync
	save("snap_03_sync.png")

	s.ActiveView = model.ViewPresets
	save("snap_04_presets.png")

	s.ActiveView = model.ViewSettings
	save("snap_05_settings.png")
}
