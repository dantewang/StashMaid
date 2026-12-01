package storage

import (
	"os"
	"path/filepath"
	"stashmaid/internal/model"
	"strings"
	"testing"
)

func TestDefaultConfigPathIsBesideExecutable(t *testing.T) {
	p, err := DefaultConfigPath()
	if err != nil {
		t.Fatalf("DefaultConfigPath failed: %v", err)
	}
	wantSuffix := filepath.Join("data", "config.json")
	if !strings.HasSuffix(p, wantSuffix) {
		t.Fatalf("DefaultConfigPath() = %q, want suffix %q", p, wantSuffix)
	}
}

func TestFirstLaunchCreatesConfigFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "data", "config.json")

	s := model.NewDefaultState()
	if err := Load(path, s); !os.IsNotExist(err) {
		t.Fatalf("expected os.IsNotExist for missing config, got %v", err)
	}
	if err := Save(path, s); err != nil {
		t.Fatalf("Save failed: %v", err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("expected config file at %q: %v", path, err)
	}
}

func TestSaveAndLoadConfig(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")

	s1 := model.NewDefaultState()
	s1.Settings.DownloadDir = `E:\Media\Stash`
	s1.Settings.DefaultCookies = "file"
	s1.Settings.DefaultCookiesFile = `E:\Auth\cookies.txt`
	s1.Settings.GalleryDLConfigPath = `E:\Auth\gallery-dl.conf`
	s1.Settings.MaxConcurrent = 4
	s1.Settings.CloseToTray = false
	s1.Presets = append(s1.Presets, &model.Preset{
		ID:           "custom-1",
		Name:         "Custom Pixiv",
		Engine:       model.EngineGalleryDL,
		GDLRange:     "1-50",
		GDLFilter:    "width>=1200",
		Archive:      true,
		ArchiveScope: "global",
		OutputTpl:    "{category}/{id}.{extension}",
		ExtraArgs:    "--sleep-request 1.5",
	})
	s1.History = append(s1.History, model.HistoryEntry{
		Title: "Test", URL: "https://example.com/1", Time: "now",
	})

	if err := Save(path, s1); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	s2 := model.NewDefaultState()
	if err := Load(path, s2); err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	if s2.Settings.DownloadDir != `E:\Media\Stash` {
		t.Fatalf("DownloadDir = %q, want E:\\Media\\Stash", s2.Settings.DownloadDir)
	}
	if s2.Settings.DefaultCookies != "file" || s2.Settings.DefaultCookiesFile != `E:\Auth\cookies.txt` {
		t.Fatalf("cookies settings did not persist: %+v", s2.Settings)
	}
	if s2.Settings.GalleryDLConfigPath != `E:\Auth\gallery-dl.conf` {
		t.Fatalf("GalleryDLConfigPath = %q, want E:\\Auth\\gallery-dl.conf", s2.Settings.GalleryDLConfigPath)
	}
	if s2.Settings.MaxConcurrent != 4 {
		t.Fatalf("MaxConcurrent = %d, want 4", s2.Settings.MaxConcurrent)
	}
	if s2.Settings.CloseToTray {
		t.Fatalf("CloseToTray = true, want false")
	}
	if len(s2.Presets) != len(s1.Presets) {
		t.Fatalf("Presets len = %d, want %d", len(s2.Presets), len(s1.Presets))
	}
	last := s2.Presets[len(s2.Presets)-1]
	if last.GDLRange != "1-50" || last.GDLFilter != "width>=1200" || last.ArchiveScope != "global" || last.ExtraArgs != "--sleep-request 1.5" {
		t.Fatalf("custom preset fields did not persist: %+v", last)
	}
	if len(s2.History) != len(s1.History) {
		t.Fatalf("History len = %d, want %d", len(s2.History), len(s1.History))
	}
}

func TestLoadBackfillsMissingDefaultPresets(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")

	// Simulate a legacy config.json without seeded_presets and missing p2, p4, p5.
	legacyJSON := `{
  "settings": {"download_dir": "D:\\Downloads\\StashMaid"},
  "presets": [
    {"id": "p3", "name": "PIXIV 画师全原图", "engine": "gallery-dl", "archive": true},
    {"id": "p1", "name": "我的4K方案", "engine": "yt-dlp", "archive": true},
    {"id": "u1", "name": "用户自定义", "engine": "yt-dlp", "archive": false}
  ]
}`
	if err := os.WriteFile(path, []byte(legacyJSON), 0o644); err != nil {
		t.Fatal(err)
	}

	s := model.NewDefaultState()
	if err := Load(path, s); err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	if len(s.Presets) != 6 {
		t.Fatalf("expected 6 presets after backfill (3 existing + 3 missing defaults), got %d", len(s.Presets))
	}
	var foundModifiedP1, foundP5, foundCustom bool
	for _, p := range s.Presets {
		if p.ID == "p1" && p.Name == "我的4K方案" {
			foundModifiedP1 = true
		}
		if p.ID == "p5" {
			foundP5 = true
		}
		if p.ID == "u1" {
			foundCustom = true
		}
	}
	if !foundModifiedP1 || !foundP5 || !foundCustom {
		t.Fatalf("unexpected presets after backfill: modifiedP1=%v p5=%v custom=%v", foundModifiedP1, foundP5, foundCustom)
	}

	// Delete p5 while keeping SeededPresets, save, and reload: p5 must NOT be re-added.
	kept := make([]*model.Preset, 0, len(s.Presets)-1)
	for _, p := range s.Presets {
		if p.ID != "p5" {
			kept = append(kept, p)
		}
	}
	s.Presets = kept
	if err := Save(path, s); err != nil {
		t.Fatal(err)
	}

	s2 := model.NewDefaultState()
	if err := Load(path, s2); err != nil {
		t.Fatal(err)
	}
	for _, p := range s2.Presets {
		if p.ID == "p5" {
			t.Fatalf("expected deleted p5 not to be re-added when already in seeded_presets")
		}
	}
}
