package ui

import (
	"fmt"
	"stashmaid/internal/model"

	mui "github.com/egoist/mygo/ui"
)

func RenderApp(c *mui.Context, s *model.AppState) {
	ApplyMarathonTheme(c)

	mui.Row(c).Fill().Background(ColBlack).Children(func() {
		renderSpine(c, s)

		mui.Column(c).Grow(1).FillHeight().Background(ColBlack).Children(func() {
			switch s.ActiveView {
			case model.ViewCapture:
				renderCaptureView(c, s)
			case model.ViewQueue:
				renderQueueView(c, s)
			case model.ViewSync:
				renderSyncView(c, s)
			case model.ViewPresets:
				renderPresetsView(c, s)
			case model.ViewSettings:
				renderSettingsView(c, s)
			}
		})
	})

	if s.Capture.HistoryOpen {
		renderHistoryOverlay(c, s)
	}
}

func renderSpine(c *mui.Context, s *model.AppState) {
	mui.Column(c).Width(SpineWidth).FillHeight().Background(ColBlack).
		Padding(24, 0, 20, 0).Justify(mui.SpaceBetween).AlignItems(mui.Center).
		BorderEndWidth(1).BorderColor(ColBlackLine).
		Children(func() {
			// Top Monogram
			mui.Column(c).AlignItems(mui.Center).Gap(6).Children(func() {
				mui.Row(c).Size(54, 54).Center().Background(ColLime).Children(func() {
					mui.Text(c, "//").FontSize(22).Bold().TextColor(ColBlack)
				})
				mui.Text(c, "UESC.01").FontSize(10).Bold().TextColor(ColDarkMuted)
			})

			// Oversized Full-Width Numeric Route Blocks
			mui.Column(c).FillWidth().Children(func() {
				qLabel := fmt.Sprintf("队列 %d", len(s.Tasks))
				routes := []struct {
					id    model.ViewID
					num   string
					label string
					tip   string
				}{
					{model.ViewCapture, "01", "抓取", "01 // URL 抓取与预设"},
					{model.ViewQueue, "02", qLabel, "02 // 下载队列与日志"},
					{model.ViewSync, "03", "续下载", "03 // 批量增量订阅库"},
					{model.ViewPresets, "04", "预设", "04 // 常用下载配置预设"},
					{model.ViewSettings, "05", "SYS", "05 // 本机引擎与目录设置"},
				}
				for _, r := range routes {
					active := s.ActiveView == r.id
					btn := mui.ButtonBase(c).FillWidth().PaddingY(15).Tooltip(r.tip)
					switch {
					case active:
						btn.Background(ColLime).Border(2, ColLime)
					case btn.Hovered():
						btn.Background(ColDarkHover).Border(2, ColLime)
					default:
						btn.Background(mui.Transparent).Border(2, mui.Transparent)
					}
					btn.Children(func() {
						mui.Column(c).AlignItems(mui.Center).Gap(2).Children(func() {
							num := mui.Text(c, r.num).FontSize(26).Bold()
							sub := mui.Text(c, r.label).FontSize(11).Bold()
							switch {
							case active:
								num.TextColor(ColBlack)
								sub.TextColor(ColBlack)
							case btn.Hovered():
								num.TextColor(ColWhite)
								sub.TextColor(ColWhite)
							default:
								num.TextColor(ColDarkMuted)
								sub.TextColor(ColDarkMuted)
							}
						})
					})
					if btn.Clicked() {
						s.ActiveView = r.id
					}
				}
			})

			// Bottom Signature
			mui.Column(c).AlignItems(mui.Center).Gap(8).Children(func() {
				mui.Row(c).Gap(3).AlignItems(mui.Center).Children(func() {
					mui.Box(c).Size(5, 14).Background(ColWhite)
					mui.Box(c).Size(2, 14).Background(ColWhite)
					mui.Box(c).Size(8, 14).Background(ColLime)
					mui.Box(c).Size(2, 14).Background(ColWhite)
					mui.Box(c).Size(6, 14).Background(ColWhite)
					mui.Box(c).Size(3, 14).Background(ColDarkMuted)
				})
				mui.Text(c, "STASHMAID").FontSize(10).Bold().TextColor(ColDarkMuted)
			})
		})
}

func centeredStage(c *mui.Context, minH float32, fn func()) {
	mui.Scroll(c).Grow(1).FillWidth().Children(func() {
		mui.Column(c).FillWidth().MinHeight(minH).Justify(mui.Center).AlignItems(mui.Center).Padding(28, 44).Children(func() {
			mui.Column(c).FillWidth().MaxWidth(MaxContentWidth).Children(fn)
		})
	})
}
