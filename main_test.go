package main

import (
	"os"
	"path/filepath"
	"stashmaid/internal/model"
	"testing"
)

func TestRefreshCaptureRouteFallsBackWhenDualEngineMissing(t *testing.T) {
	s := model.NewDefaultState()
	s.BinariesDetected = true
	s.Binaries["yt-dlp"] = model.BinaryInfo{Name: "yt-dlp", Found: true}
	s.Binaries["gallery-dl"] = model.BinaryInfo{Name: "gallery-dl", Found: false}

	// x.com/.../media normally defaults to gallery-dl, but since only yt-dlp is installed,
	// dual routing should prefer yt-dlp automatically.
	refreshCaptureRoute(s, "https://x.com/baboratory/media", true)
	if !s.Capture.DualSupported {
		t.Fatalf("expected DualSupported=true for x.com")
	}
	if s.Capture.Engine != model.EngineYTDLP {
		t.Fatalf("expected fallback to yt-dlp, got %s", s.Capture.Engine)
	}
}

func TestBothEnginesMissingHelper(t *testing.T) {
	s := model.NewDefaultState()
	s.BinariesDetected = true
	s.Binaries["yt-dlp"] = model.BinaryInfo{Name: "yt-dlp", Found: false}
	s.Binaries["gallery-dl"] = model.BinaryInfo{Name: "gallery-dl", Found: false}
	if !s.BothEnginesMissing() {
		t.Fatalf("expected BothEnginesMissing() to return true")
	}
}

func TestRefreshCaptureRouteKeepsCustomSameEnginePreset(t *testing.T) {
	s := model.NewDefaultState()
	s.StartEditPreset(s.Presets[0])
	s.PresetEditor.EditingID = ""
	s.PresetEditor.Name = "PIXIV 副本"
	s.PresetEditor.OutputTpl = model.DefaultGDLSubdirTpl
	if !s.SavePresetEditor() {
		t.Fatalf("failed to save custom gallery-dl preset")
	}
	custom := s.Presets[len(s.Presets)-1]
	s.ApplyPreset(custom.ID)

	// Pasting a Pixiv URL matches gallery-dl: must keep custom preset instead of reverting to p3.
	refreshCaptureRoute(s, "https://www.pixiv.net/users/12345678", true)
	if s.Capture.ActivePreset != custom.ID {
		t.Fatalf("ActivePreset = %q, want custom %q", s.Capture.ActivePreset, custom.ID)
	}
	if s.Capture.GDLTpl != model.DefaultGDLSubdirTpl {
		t.Fatalf("GDLTpl = %q, want %q", s.Capture.GDLTpl, model.DefaultGDLSubdirTpl)
	}

	// Pasting a YouTube URL requires switching engine to yt-dlp.
	refreshCaptureRoute(s, "https://www.youtube.com/watch?v=dQw4w9WgXcQ", true)
	if s.Capture.Engine != model.EngineYTDLP {
		t.Fatalf("Engine = %s, want yt-dlp", s.Capture.Engine)
	}
	if s.Capture.ActivePreset == custom.ID {
		t.Fatalf("expected ActivePreset to switch away from gallery-dl preset on YouTube URL")
	}
}

func TestClearDoneDeletesSucceededTaskLogFile(t *testing.T) {
	dir := t.TempDir()
	doneLog := filepath.Join(dir, "done.log")
	failedLog := filepath.Join(dir, "failed.log")
	if err := os.WriteFile(doneLog, []byte("done log\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(failedLog, []byte("failed log\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	s := model.NewDefaultState()
	s.Tasks = []*model.TaskItem{
		{ID: "t-done", Status: model.TaskDone, LogFile: doneLog},
		{ID: "t-fail", Status: model.TaskFailed, LogFile: failedLog},
	}
	s.ClearDoneTasks()

	if len(s.Tasks) != 1 || s.Tasks[0].ID != "t-fail" {
		t.Fatalf("expected only t-fail to remain, got %+v", s.Tasks)
	}
	if _, err := os.Stat(doneLog); !os.IsNotExist(err) {
		t.Fatalf("expected done log %q to be deleted", doneLog)
	}
	if _, err := os.Stat(failedLog); err != nil {
		t.Fatalf("expected failed log %q to remain: %v", failedLog, err)
	}
}
