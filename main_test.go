package main

import (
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
