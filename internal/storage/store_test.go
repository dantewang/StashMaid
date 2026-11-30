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
	s1.Settings.MaxConcurrent = 4
	s1.Settings.CloseToTray = false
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
	if s2.Settings.MaxConcurrent != 4 {
		t.Fatalf("MaxConcurrent = %d, want 4", s2.Settings.MaxConcurrent)
	}
	if s2.Settings.CloseToTray {
		t.Fatalf("CloseToTray = true, want false")
	}
	if len(s2.History) != len(s1.History) {
		t.Fatalf("History len = %d, want %d", len(s2.History), len(s1.History))
	}
}
