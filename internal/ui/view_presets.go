package ui

import (
	"fmt"
	"stashmaid/internal/model"

	mui "github.com/egoist/mygo/ui"
)

func renderPresetsView(c *mui.Context, s *model.AppState) {
	_, winH := c.Size()

	centeredStage(c, winH, func() {
		if s.PresetEditor.Open {
			renderPresetEditor(c, s)
			return
		}

		mui.Row(c).FillWidth().Justify(mui.SpaceBetween).AlignItems(mui.Center).Padding(0, 0, 20, 0).Children(func() {
			mui.Text(c, fmt.Sprintf("04 // 参数预设 (%d)", len(s.Presets))).FontSize(13).Bold().TextColor(ColDarkMuted)
			mui.Row(c).Gap(10).AlignItems(mui.Center).Children(func() {
				DarkButton(c, "恢复默认", HeightCtrl, "恢复 4 个内置默认预设（保留自定义预设）", func() {
					s.RestoreDefaultPresets()
				})
				PrimaryCTA(c, "+ 新建预设", HeightCtrl, "创建一个新的下载参数预设", func() {
					s.StartNewPreset()
				})
			})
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
			mui.Row(c).FillWidth().Justify(mui.SpaceBetween).AlignItems(mui.Center).Gap(10).Children(func() {
				mui.Column(c).Grow(1).Children(func() {
					mui.Text(c, p.Subtitle).FontSize(11).Bold().TextColor(subCol).MaxLines(1).Ellipsis("...")
				})
				editBtn := mui.ButtonBase(c).Height(26).PaddingX(10).Center().Shrink(0).Tooltip("编辑或删除此预设")
				if active {
					if editBtn.Hovered() {
						editBtn.Background(ColBlack).Border(2, ColBlack)
					} else {
						editBtn.Background(ColAlpha08).Border(2, mui.Transparent)
					}
				} else {
					if editBtn.Hovered() {
						editBtn.Background(ColLightHover).Border(2, ColBlack)
					} else {
						editBtn.Background(ColLightCtrl).Border(2, mui.Transparent)
					}
				}
				editBtn.Children(func() {
					t := mui.Text(c, "编辑").FontSize(11).Bold()
					switch {
					case active && editBtn.Hovered():
						t.TextColor(ColLime)
					case active || editBtn.Hovered():
						t.TextColor(ColBlack)
					default:
						t.TextColor(ColLightMuted)
					}
				})
				if editBtn.Clicked() {
					s.StartEditPreset(p)
				}
			})
			mui.Box(c).Height(6)
			mui.Text(c, p.Name).FontSize(22).Bold().TextColor(ColBlack).MaxLines(1).Ellipsis("...")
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

func renderPresetEditor(c *mui.Context, s *model.AppState) {
	ed := &s.PresetEditor
	title := "04 // 新建预设"
	if ed.EditingID != "" {
		title = "04 // 编辑预设"
	}

	mui.Row(c).FillWidth().Justify(mui.SpaceBetween).AlignItems(mui.Center).Padding(0, 0, 20, 0).Children(func() {
		mui.Text(c, title).FontSize(13).Bold().TextColor(ColDarkMuted)
		DarkButton(c, "← 返回预设列表", HeightCtrl, "放弃未保存修改并返回", func() {
			s.PresetEditor = model.PresetEditorState{}
		})
	})

	NotchCard(c, false, func() {
		paramRow(c, "预设名称", func() {
			mui.Row(c).FillWidth().Gap(10).Children(func() {
				mui.Column(c).Grow(1).Children(func() {
					LightInput(c, &ed.Name, "预设名称（必填，例：B站 1080P60 归档）", HeightCtrl, "显示在预设列表与抓取页下拉框", func() {
						ed.ErrorMsg = ""
					})
				})
				mui.Column(c).Grow(1).Children(func() {
					LightInput(c, &ed.Subtitle, "简介副标（选填，留空自动生成）", HeightCtrl, "展示在卡片顶部的简短说明", nil)
				})
			})
		})

		rowDivider(c)

		paramRow(c, "目标引擎", func() {
			mui.Row(c).Gap(8).Children(func() {
				LightToggle(c, "yt-dlp", ed.Engine == model.EngineYTDLP, HeightCtrl, "视频流、音频、字幕提取", func() {
					ed.Engine = model.EngineYTDLP
				})
				LightToggle(c, "gallery-dl", ed.Engine == model.EngineGalleryDL, HeightCtrl, "原图批量抓取、Ugoira、社媒图库", func() {
					ed.Engine = model.EngineGalleryDL
				})
			})
		})

		rowDivider(c)

		if ed.Engine == model.EngineYTDLP {
			renderYTDLPParamRows(c, &ed.YTFormat, &ed.YTContainer, &ed.SubMode, &ed.SubLangs,
				&ed.EmbedThumb, &ed.EmbedMeta, &ed.SponsorBlk,
				&ed.YTPlaylistMode, &ed.YTPlaylistItems, &ed.YTPlaylistReverse, nil)
		} else {
			renderGDLParamRows(c, &ed.GDLOrig, &ed.GDLUgoira, &ed.GDLJSON, &ed.GDLSubdir,
				&ed.GDLRange, &ed.GDLFilter, nil)
		}

		rowDivider(c)

		paramRow(c, "归档策略", func() {
			mui.Row(c).FillWidth().Gap(10).AlignItems(mui.Center).Children(func() {
				LightToggle(c, "默认开启增量续下载", ed.Archive, HeightCtrl, "--download-archive 自动跳过已下载项", func() {
					ed.Archive = !ed.Archive
				})
				mui.Column(c).Grow(1).Children(func() {
					LightSelect(c, &ed.ArchiveScope, []SelectOption{
						{Value: "source", Label: "按来源分库"},
						{Value: "global", Label: "全局统一库"},
					}, HeightCtrl, "增量续下载索引作用域", nil)
				})
			})
		})

		rowDivider(c)

		paramRow(c, "命名模板", func() {
			mui.Column(c).FillWidth().Gap(8).Children(func() {
				renderOrgSchemes(c, ed.Engine, &ed.OutputTpl, nil)
				LightInput(c, &ed.OutputTpl, "留空则使用引擎默认命名模板", HeightCtrl, "点击上方方案一键套用，或自定义输出路径与文件名模板", nil)
				renderTemplateTokens(c, ed.Engine, &ed.OutputTpl, nil)
			})
		})

		rowDivider(c)

		paramRow(c, "额外参数", func() {
			LightInput(c, &ed.ExtraArgs, "可选附加 CLI 参数，例: --sleep-interval 2 --limit-rate 5M", HeightCtrl, "追加到命令行末尾的额外参数", nil)
		})

		if ed.ErrorMsg != "" {
			mui.Box(c).Height(10)
			mui.Text(c, ed.ErrorMsg).FontSize(12).Bold().TextColor(ColMagenta)
		}
	}, func() {
		mui.Row(c).Gap(10).AlignItems(mui.Center).Children(func() {
			LightButton(c, "取消", HeightCtrl, "放弃修改并返回", func() {
				s.PresetEditor = model.PresetEditorState{}
			})
			if ed.EditingID != "" {
				if !ed.ConfirmDelete {
					LightButton(c, "删除预设", HeightCtrl, "删除当前预设", func() {
						ed.ConfirmDelete = true
					})
				} else {
					delBtn := mui.ButtonBase(c).Height(HeightCtrl).PaddingX(16).Center().Tooltip("再次点击确认删除此预设")
					if delBtn.Hovered() {
						delBtn.Background(ColMagenta).Border(2, ColBlack)
					} else {
						delBtn.Background(ColMagenta).Border(2, mui.Transparent)
					}
					delBtn.Children(func() {
						mui.Text(c, "确认删除?").FontSize(fontSizeForHeight(HeightCtrl)).Bold().TextColor(ColWhite)
					})
					if delBtn.Clicked() {
						s.DeleteEditingPreset()
					}
				}
			}
		})
	}, "保存预设 ✓", "保存预设配置并写入本地 config.json", func() {
		s.SavePresetEditor()
	})
}
