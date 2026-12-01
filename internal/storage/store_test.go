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
