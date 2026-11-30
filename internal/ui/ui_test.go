package ui

import (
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
}
