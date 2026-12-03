package ui

import (
	"fmt"
	"stashmaid/internal/model"
	"strings"

	mui "github.com/egoist/mygo/ui"
)

func renderQueueView(c *mui.Context, s *model.AppState) {
	_, winH := c.Size()

	centeredStage(c, winH, func() {
		mui.Row(c).FillWidth().Justify(mui.SpaceBetween).AlignItems(mui.Center).Padding(0, 0, 20, 0).Children(func() {
			mui.Text(c, fmt.Sprintf("02 // 队列任务 (%d)", len(s.Tasks))).FontSize(13).Bold().TextColor(ColDarkMuted)
			DarkButton(c, "清除已完成", HeightCtrl, "移除已完成和已取消的任务卡片", func() {
				if s.Handlers.OnClearDone != nil {
					s.Handlers.OnClearDone()
					return
				}
				s.ClearDoneTasks()
			})
		})

		if len(s.Tasks) == 0 {
			NotchCard(c, false, func() {
				mui.Text(c, "队列为空").FontSize(22).Bold().TextColor(ColBlack)
			}, func() {
				mui.Text(c, "从 01 抓取提交任务后在此显示").FontSize(12).TextColor(ColLightMuted)
			}, "前往抓取 ->", "", func() {
				s.ActiveView = model.ViewCapture
			})
			return
		}

		mui.Column(c).FillWidth().Gap(20).Children(func() {
			for _, task := range s.Tasks {
				t := task
				isDone := t.Status == model.TaskDone
				engBg, engFg := engineColors(t.Engine)

				statusText := strings.ToUpper(string(t.Status))
				if isDone {
					statusText = "COMPLETE"
				} else if t.Status == model.TaskRunning {
					statusText = "TRANSFERRING"
				}

				btnLabel := "暂停任务"
				switch t.Status {
				case model.TaskPaused, model.TaskFailed:
					btnLabel = "重新运行 ↻"
				case model.TaskDone:
					btnLabel = "打开目录 ↗"
				}

				NotchCard(c, isDone, func() {
					mui.Row(c).FillWidth().Justify(mui.SpaceBetween).AlignItems(mui.Center).Children(func() {
						mui.Row(c).Gap(10).AlignItems(mui.Center).Children(func() {
							mui.Row(c).Padding(4, 10).Background(engBg).Children(func() {
								mui.Text(c, string(t.Engine)).FontSize(11).Bold().TextColor(engFg)
							})
							lblColor := ColLightMuted
							if isDone {
								lblColor = ColBlack
							}
							mui.Text(c, statusText).FontSize(11).Bold().TextColor(lblColor)
						})
						rightMetric := "-"
						switch {
						case isDone || t.HasProgress:
							rightMetric = fmt.Sprintf("%.0f%%", t.Progress)
						case t.Status == model.TaskRunning:
							if t.Batch != "" {
								rightMetric = t.Batch
							} else {
								rightMetric = "抓取中"
							}
						}
						mui.Text(c, rightMetric).FontSize(18).Bold().TextColor(ColBlack)
					})

					mui.Box(c).Height(8)
					mui.Text(c, t.Title).FontSize(20).Bold().TextColor(ColBlack).MaxLines(1).Ellipsis("...")
					mui.Box(c).Height(10)

					// Flat Marathon progress bar (determinate or flowing indeterminate)
					trackBg := ColLightCtrl
					fillCol := engBg
					if isDone {
						trackBg = ColAlpha08
						fillCol = ColBlack
					}
					if t.Status == model.TaskRunning && !t.HasProgress {
						c.AnimationFrame()
						const periodMs int64 = 1400
						const segW float32 = 28
						tNorm := float32((c.Now().UnixMilli()+350)%periodMs) / float32(periodMs)
						var lead float32
						if tNorm < 0.5 {
							lead = (tNorm * 2) * (100 - segW)
						} else {
							lead = (2 - tNorm*2) * (100 - segW)
						}
						mui.Row(c).FillWidth().Height(8).Background(trackBg).Children(func() {
							if lead > 0 {
								mui.Box(c).WidthPercent(lead).FillHeight()
							}
							mui.Box(c).WidthPercent(segW).FillHeight().Background(fillCol)
						})
					} else {
						pct := float32(t.Progress)
						if pct < 0 {
							pct = 0
						}
						if pct > 100 {
							pct = 100
						}
						mui.Row(c).FillWidth().Height(8).Background(trackBg).Children(func() {
							mui.Box(c).WidthPercent(pct).FillHeight().Background(fillCol)
						})
					}

					if t.ShowLogs && len(t.Logs) > 0 {
						mui.Box(c).Height(10)
						mui.Column(c).FillWidth().Padding(10, 12).Background(ColBlack).Gap(2).Children(func() {
							start := 0
							if len(t.Logs) > 6 {
								start = len(t.Logs) - 6
							}
							for _, line := range t.Logs[start:] {
								mui.Text(c, line).FontSize(11).TextColor(ColWhiteOff).MaxLines(1).Ellipsis("...")
							}
						})
					}
					if t.Status == model.TaskFailed && t.AuthHint != "" {
						mui.Box(c).Height(10)
						mui.Row(c).FillWidth().Padding(10, 12).Background(ColBlack).Gap(10).AlignItems(mui.Center).Children(func() {
							mui.Row(c).Padding(4, 8).Background(ColMagenta).Children(func() {
								mui.Text(c, "AUTH").FontSize(11).Bold().TextColor(ColWhite)
							})
							mui.Column(c).Grow(1).Children(func() {
								mui.Text(c, t.AuthHint).FontSize(12).Bold().TextColor(ColWhiteOff).MaxLines(2).Ellipsis("...")
							})
							if strings.HasPrefix(t.AuthAction, "oauth:") {
								site := strings.TrimPrefix(t.AuthAction, "oauth:")
								DarkButton(c, "启动 oauth:"+site+" ↗", 34, "打开终端运行 gallery-dl oauth:"+site, func() {
									if s.Handlers.OnGalleryDLOAuth != nil {
										s.Handlers.OnGalleryDLOAuth(site)
									} else if site == "pixiv" && s.Handlers.OnPixivOAuth != nil {
										s.Handlers.OnPixivOAuth()
									}
								})
							} else if t.AuthAction == "settings" {
								DarkButton(c, "前往 05 SYS ↗", 34, "跳转到系统配置调整 Cookies 或导出 cookies.txt", func() {
									s.ActiveView = model.ViewSettings
								})
							}
						})
					}
				}, func() {
					footCol := ColLightMuted
					if isDone {
						footCol = ColBlack
					}
					mui.Row(c).FillWidth().Justify(mui.SpaceBetween).AlignItems(mui.Center).Children(func() {
						mui.Row(c).Gap(16).AlignItems(mui.Center).Children(func() {
							mui.Text(c, t.Batch).FontSize(12).Bold().TextColor(footCol)
							if !(t.Engine == model.EngineGalleryDL && t.Status == model.TaskRunning && (t.Speed == "" || t.Speed == "-")) {
								mui.Text(c, "SPEED: "+t.Speed).FontSize(12).TextColor(footCol)
							}
							if t.Engine == model.EngineGalleryDL && t.Status == model.TaskRunning {
								mui.Text(c, t.ETA).FontSize(12).TextColor(footCol)
							} else {
								mui.Text(c, "ETA: "+t.ETA).FontSize(12).TextColor(footCol)
							}
						})
						mui.Row(c).Gap(6).AlignItems(mui.Center).Children(func() {
							logLabel := "日志 ▾"
							if t.ShowLogs {
								logLabel = "日志 ▴"
							}
							LightButton(c, logLabel, 34, "展开/收起最近 6 行输出", func() {
								t.ShowLogs = !t.ShowLogs
							})
							if t.LogFile != "" {
								LightButton(c, "完整日志 ↗", 34, "在默认编辑器中打开完整日志文件", func() {
									if s.Handlers.OnOpenFile != nil {
										s.Handlers.OnOpenFile(t.LogFile)
									}
								})
							}
						})
					})
				}, btnLabel, "", func() {
					if isDone {
						if s.Handlers.OnOpenDir != nil {
							s.Handlers.OnOpenDir(t.OutDir)
						}
						return
					}
					if s.Handlers.OnToggleTask != nil {
						s.Handlers.OnToggleTask(t.ID)
						return
					}
					if t.Status == model.TaskRunning {
						t.Status = model.TaskPaused
					} else {
						t.Status = model.TaskRunning
					}
				})
			}
		})
	})
}
