package ui

import (
	"fmt"
	"stashmaid/internal/model"

	mui "github.com/egoist/mygo/ui"
)

func renderSyncView(c *mui.Context, s *model.AppState) {
	_, winH := c.Size()

	centeredStage(c, winH, func() {
		mui.Row(c).FillWidth().Justify(mui.SpaceBetween).AlignItems(mui.Center).Padding(0, 0, 20, 0).Children(func() {
			mui.Text(c, fmt.Sprintf("03 // 续下载订阅库 (%d)", len(s.Syncs))).FontSize(13).Bold().TextColor(ColDarkMuted)
			PrimaryCTA(c, "全部同步 ↻", HeightCtrl, "对所有订阅来源执行增量续下载检查", func() {
				if s.Handlers.OnSyncAll != nil {
					s.Handlers.OnSyncAll()
				}
			})
		})

		if len(s.Syncs) == 0 {
			NotchCard(c, false, func() {
				mui.Text(c, "暂无续下载订阅").FontSize(22).Bold().TextColor(ColBlack)
			}, func() {
				mui.Text(c, "在 01 抓取执行任务后会自动收入订阅库").FontSize(12).TextColor(ColLightMuted)
			}, "前往抓取 ->", "", func() {
				s.ActiveView = model.ViewCapture
			})
			return
		}

		mui.Column(c).FillWidth().Gap(20).Children(func() {
			for _, src := range s.Syncs {
				item := src
				engBg, engFg := engineColors(item.Engine)

				btnLabel := "检查新增 ↻"
				if item.Checking {
					btnLabel = "检查中..."
				}

				NotchCard(c, item.Updated, func() {
					mui.Row(c).FillWidth().Justify(mui.SpaceBetween).AlignItems(mui.Center).Children(func() {
						mui.Row(c).Gap(10).AlignItems(mui.Center).Children(func() {
							mui.Row(c).Padding(4, 10).Background(engBg).Children(func() {
								mui.Text(c, string(item.Engine)).FontSize(11).Bold().TextColor(engFg)
							})
							metaCol := ColLightMuted
							if item.Updated {
								metaCol = ColBlack
							}
							mui.Text(c, "LAST SYNC · "+item.LastSync).FontSize(11).Bold().TextColor(metaCol)
						})
						mui.Text(c, fmt.Sprintf("%d ARCHIVED", item.Archived)).FontSize(18).Bold().TextColor(ColBlack)
					})
					mui.Box(c).Height(8)
					mui.Text(c, item.Name).FontSize(20).Bold().TextColor(ColBlack).MaxLines(1).Ellipsis("...")
				}, func() {
					footCol := ColLightMuted
					if item.Updated {
						footCol = ColBlack
					}
					mui.Text(c, "DIR // "+s.Settings.DownloadDir+"/"+item.TargetDir).FontSize(12).Bold().TextColor(footCol).MaxLines(1).Ellipsis("...")
				}, btnLabel, "仅抓取本地归档中尚不存在的新项目", func() {
					if s.Handlers.OnSyncSource != nil {
						s.Handlers.OnSyncSource(item.ID)
					}
				})
			}
		})
	})
}
