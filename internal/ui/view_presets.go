package ui

import (
	"fmt"
	"stashmaid/internal/model"

	mui "github.com/egoist/mygo/ui"
)

func renderPresetsView(c *mui.Context, s *model.AppState) {
	_, winH := c.Size()

	centeredStage(c, winH, func() {
		mui.Row(c).FillWidth().Padding(0, 0, 20, 0).Children(func() {
			mui.Text(c, "04 // 参数预设").FontSize(13).Bold().TextColor(ColDarkMuted)
		})

		// 2-column grid of Marathon Notched Cards
		for i := 0; i < len(s.Presets); i += 2 {
			rowIdx := i
			mui.Row(c).FillWidth().Gap(20).AlignItems(mui.Stretch).Children(func() {
				renderPresetCard(c, s, s.Presets[rowIdx], rowIdx)
				if rowIdx+1 < len(s.Presets) {
					renderPresetCard(c, s, s.Presets[rowIdx+1], rowIdx+1)
				} else {
					mui.Box(c).Grow(1)
				}
			})
			if rowIdx+2 < len(s.Presets) {
				mui.Box(c).Height(20)
			}
		}
	})
}

func renderPresetCard(c *mui.Context, s *model.AppState, p *model.Preset, idx int) {
	active := s.Capture.ActivePreset == p.ID
	engBg, engFg := engineColors(p.Engine)

	btnLabel := "应用预设 ↗"
	if active {
		btnLabel = "当前启用 ✓"
	}

	mui.Column(c).Grow(1).Children(func() {
		NotchCard(c, active, func() {
			subCol := ColLightMuted
			tagBg := ColLightCtrl
			if active {
				subCol = ColBlack
				tagBg = ColAlpha08
			}
			mui.Text(c, p.Subtitle).FontSize(11).Bold().TextColor(subCol)
			mui.Box(c).Height(6)
			mui.Text(c, p.Name).FontSize(22).Bold().TextColor(ColBlack)
			mui.Box(c).Height(12)

			mui.Row(c).Gap(6).Wrap().Children(func() {
				mui.Row(c).Padding(5, 10).Background(engBg).Children(func() {
					mui.Text(c, string(p.Engine)).FontSize(11).Bold().TextColor(engFg)
				})
				for _, tag := range p.Tags {
					mui.Row(c).Padding(5, 10).Background(tagBg).Children(func() {
						mui.Text(c, tag).FontSize(11).Bold().TextColor(ColBlack)
					})
				}
			})
		}, func() {
			footCol := ColLightMuted
			if active {
				footCol = ColBlack
			}
			mui.Text(c, fmt.Sprintf("PROFILE %02d", idx+1)).FontSize(12).Bold().TextColor(footCol)
		}, btnLabel, "加载该预设并跳转至抓取界面", func() {
			s.ApplyPreset(p.ID)
			s.ActiveView = model.ViewCapture
		})
	})
}
