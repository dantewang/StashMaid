package storage

import (
	"encoding/json"
	"os"
	"path/filepath"
	"stashmaid/internal/model"
)

type PersistedConfig struct {
	Settings      model.Settings       `json:"settings"`
	Presets       []*model.Preset      `json:"presets"`
	SeededPresets []string             `json:"seeded_presets,omitempty"`
	Syncs         []*model.SyncSource  `json:"syncs"`
	History       []model.HistoryEntry `json:"history"`
}

func DefaultConfigPath() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	return filepath.Join(filepath.Dir(exe), "data", "config.json"), nil
}

func Load(path string, state *model.AppState) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var cfg PersistedConfig
	if err := json.Unmarshal(raw, &cfg); err != nil {
		return err
	}
	if cfg.Settings.DownloadDir != "" {
		state.Settings = cfg.Settings
	}
	state.SeededPresets = cfg.SeededPresets
	if len(cfg.Presets) > 0 {
		state.Presets = cfg.Presets
	}
	state.MergeMissingDefaultPresets()
	if len(cfg.Syncs) > 0 {
		state.Syncs = cfg.Syncs
	}
	if len(cfg.History) > 0 {
		state.History = cfg.History
	}
	return nil
}

func Save(path string, state *model.AppState) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	cfg := PersistedConfig{
		Settings:      state.Settings,
		Presets:       state.Presets,
		SeededPresets: state.SeededPresets,
		Syncs:         state.Syncs,
		History:       state.History,
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}
