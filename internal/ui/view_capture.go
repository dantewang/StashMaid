package ui

import (
	"fmt"
	"stashmaid/internal/model"
	"strings"

	mui "github.com/egoist/mygo/ui"
)

func renderCaptureView(c *mui.Context, s *model.AppState) {
	_, winH := c.Size()
	footerH := float32(42)
	if s.Capture.CLIOpen {
		footerH += 68
	}

	centeredStage(c, winH-footerH, func() {
		// 84px Stark White URL Input Slab
		mui.Row(c).FillWidth().Height(HeightURL).Background(ColWhite).AlignItems(mui.Stretch).Children(func() {
			mui.Row(c).Height(HeightURL).PaddingX(26).Center().Background(ColLime).Children(func() {
				mui.Text(c, "URL //").FontSize(19).Bold().TextColor(ColBlack)
			})
			mui.Row(c).Grow(1).Height(HeightURL).PaddingX(22).AlignItems(mui.Center).Children(func() {
				inp := mui.TextInputBase(c, &s.Capture.URL).
					Grow(1).
					FontSize(20).
					Bold().
					TextColor(ColBlack).
					Placeholder("粘贴视频、图库、合集或作者主页链接...").
					PlaceholderColor(ColLightMuted).
					CaretColor(ColBlack).
					SelectionColor(ColLime)
				if inp.Changed() && s.Handlers.OnURLChanged != nil {
					s.Handlers.OnURLChanged(s.Capture.URL)
				}
				if inp.Submitted() && s.Handlers.OnExecute != nil {
					s.Handlers.OnExecute()
				}
			})
			clrBtn := mui.ButtonBase(c).Height(HeightURL).PaddingX(26).Center().Tooltip("清空当前输入")
			if clrBtn.Hovered() {
				clrBtn.Background(ColLightHover).Border(2, ColBlack)
			} else {
				clrBtn.Background(ColLightCtrl).Border(2, mui.Transparent)
			}
			clrBtn.Children(func() {
				mui.Text(c, "CLR").FontSize(15).Bold().TextColor(ColBlack)
			})
			if clrBtn.Clicked() {
				s.Capture.URL = ""
				if s.Handlers.OnURLChanged != nil {
					s.Handlers.OnURLChanged("")
				}
			}
		})

		// 64px Uniform Primary Action Row
		mui.Row(c).FillWidth().Padding(14, 0, 0, 0).Justify(mui.SpaceBetween).AlignItems(mui.Center).Gap(10).Wrap().Children(func() {
			mui.Row(c).AlignItems(mui.Center).Gap(10).Wrap().Children(func() {
				presetOpts := make([]SelectOption, 0, len(s.Presets))
				for _, p := range s.Presets {
					presetOpts = append(presetOpts, SelectOption{Value: p.ID, Label: "预设 · " + p.Name})
				}
				DarkSelect(c, &s.Capture.ActivePreset, presetOpts, HeightPrimary, "选用预设即可直接下载，无需展开参数面板", func() {
					s.ApplyPreset(s.Capture.ActivePreset)
					if s.Handlers.OnURLChanged != nil && s.Capture.URL != "" {
						// Keep URL-driven dual flag accurate while applying preset
					}
				})

				if s.Capture.Modified {
					mui.Row(c).Height(HeightPrimary).PaddingX(16).Center().Background(ColLime).
						Tooltip("已在下方微调了预设参数").Children(func() {
						mui.Text(c, "已微调").FontSize(14).Bold().TextColor(ColBlack)
					})
				}

				if s.Capture.DualSupported {
					mui.Row(c).Gap(6).AlignItems(mui.Center).Tooltip("该站点双引擎均支持，点击切换").Children(func() {
						DarkToggle(c, "yt-dlp", s.Capture.Engine == model.EngineYTDLP, HeightPrimary, "视频流、字幕、SponsorBlock", func() {
							s.Capture.Engine = model.EngineYTDLP
						})
						DarkToggle(c, "gallery-dl", s.Capture.Engine == model.EngineGalleryDL, HeightPrimary, "原图批量抓取、Ugoira、推文媒体", func() {
							s.Capture.Engine = model.EngineGalleryDL
						})
					})
				} else {
					if s.BinariesDetected && !s.HasEngine(s.Capture.Engine) {
						mui.Row(c).Height(HeightPrimary).PaddingX(18).Gap(8).Center().Background(ColDarkCtrl).
							Tooltip("未在 PATH 中检测到该引擎 · 请在 05 SYS 配置").Children(func() {
							mui.Box(c).Size(10, 10).Background(ColMagenta)
							mui.Text(c, string(s.Capture.Engine)).FontSize(15).Bold().TextColor(ColWhiteOff)
						})
					} else {
						EngineBadge(c, s.Capture.Engine, HeightPrimary)
					}
				}

				deltaLabel := model.FormatDeltaLabel(s.Capture.ArchiveEnabled, s.Capture.ArchiveCount)
				DarkToggle(c, deltaLabel, s.Capture.ArchiveEnabled, HeightPrimary, "增量续下载 (--download-archive)，自动跳过已下载项目", func() {
					s.Capture.ArchiveEnabled = !s.Capture.ArchiveEnabled
				})
			})

			mui.Row(c).AlignItems(mui.Center).Gap(10).Children(func() {
				arrow := "▾"
				if s.Capture.InlineOpen {
					arrow = "▴"
				}
				DarkToggle(c, "微调参数 "+arrow, s.Capture.InlineOpen, HeightPrimary, "在下方展开或收起画质、字幕、命名与网络参数", func() {
					s.Capture.InlineOpen = !s.Capture.InlineOpen
				})
				PrimaryCTA(c, "EXECUTE ↵", HeightPrimary, "将任务加入队列并立即执行", func() {
					if s.Handlers.OnExecute != nil {
						s.Handlers.OnExecute()
					}
				})
			})
		})

		// Both-Engines-Missing Alert Card
		if s.BothEnginesMissing() {
			mui.Box(c).Height(18)
			NotchCard(c, false, func() {
				mui.Row(c).Gap(10).AlignItems(mui.Center).Children(func() {
					mui.Row(c).Padding(4, 10).Background(ColMagenta).Children(func() {
						mui.Text(c, "NO ENGINE").FontSize(11).Bold().TextColor(ColWhite)
					})
					mui.Text(c, "未检测到 yt-dlp 与 gallery-dl").FontSize(18).Bold().TextColor(ColBlack)
				})
			}, func() {
				mui.Text(c, "请在 05 SYS 配置本机路径或安装命令行").FontSize(12).TextColor(ColLightMuted)
			}, "前往 05 SYS ↗", "配置本地可执行文件路径", func() {
				s.ActiveView = model.ViewSettings
			})
		}

		// Pixiv OAuth Prompt Card
		if s.Capture.IsPixiv && s.BinariesDetected && s.HasEngine(model.EngineGalleryDL) && !s.PixivAuthOK {
			mui.Box(c).Height(18)
			NotchCard(c, false, func() {
				mui.Row(c).Gap(10).AlignItems(mui.Center).Children(func() {
					mui.Row(c).Padding(4, 10).Background(ColCyan).Children(func() {
						mui.Text(c, "PIXIV OAUTH").FontSize(11).Bold().TextColor(ColBlack)
					})
					mui.Text(c, "未检测到 Pixiv 登录凭据").FontSize(18).Bold().TextColor(ColBlack)
				})
			}, func() {
				mui.Row(c).Gap(12).AlignItems(mui.Center).Children(func() {
					mui.Text(c, "gallery-dl 下载 Pixiv 需先完成授权").FontSize(12).TextColor(ColLightMuted)
					LightButton(c, "重新检测 ↻", 34, "授权完成后重新检测本地凭据", func() {
						if s.Handlers.OnCheckPixivAuth != nil {
							s.Handlers.OnCheckPixivAuth()
						}
					})
				})
			}, "启动授权终端 ↗", "弹出终端运行 gallery-dl oauth:pixiv", func() {
				if s.Handlers.OnPixivOAuth != nil {
					s.Handlers.OnPixivOAuth()
				}
			})
		}

		// Inline Expanded Parameter Notched Card (Hidden by default when using presets!)
		if s.Capture.InlineOpen {
			mui.Box(c).Height(20)
			renderInlineParamsCard(c, s)
		}

		// 40px Utility Row (Clipboard Paste + History)
		mui.Row(c).FillWidth().Padding(18, 0, 0, 0).Justify(mui.SpaceBetween).AlignItems(mui.Center).Gap(10).Wrap().Children(func() {
			DarkButton(c, "从剪贴板粘贴", HeightMicro, "读取剪贴板中的 URL 并自动识别引擎", func() {
				clip := strings.TrimSpace(c.ReadClipboard())
				if clip == "" {
					s.StatusMsg = "剪贴板为空"
					return
				}
				s.Capture.URL = clip
				s.StatusMsg = ""
				if s.Handlers.OnURLChanged != nil {
					s.Handlers.OnURLChanged(clip)
				}
			})

			DarkButton(c, "历史记录 ↗", HeightMicro, "查看最近抓取过的 URL", func() {
				s.Capture.HistoryOpen = true
			})
		})
	})

	if s.Capture.CLIOpen {
		renderCLIDrawer(c, s)
	}

	// Bottom Slim Telemetry Strip
	renderFooterTelemetry(c, s)
}

func renderInlineParamsCard(c *mui.Context, s *model.AppState) {
	cliPreview := "$ " + buildCLIPreviewSafe(s)
	pathPreview := "-> " + buildPathPreviewSafe(s)
	markDirty := func() {
		s.Capture.Modified = true
	}

	NotchCard(c, false, func() {
		if s.Capture.Engine == model.EngineYTDLP {
			renderYTDLPParamRows(c, &s.Capture.YTFormat, &s.Capture.YTContainer, &s.Capture.SubMode, &s.Capture.SubLangs,
				&s.Capture.EmbedThumb, &s.Capture.EmbedMeta, &s.Capture.SponsorBlk,
				&s.Capture.YTPlaylistMode, &s.Capture.YTPlaylistItems, &s.Capture.YTPlaylistReverse, markDirty)
		} else {
			renderGDLParamRows(c, &s.Capture.GDLOrig, &s.Capture.GDLUgoira, &s.Capture.GDLJSON, &s.Capture.GDLSubdir,
				&s.Capture.GDLRange, &s.Capture.GDLFilter, markDirty)
		}

		rowDivider(c)

		// Naming Rule
		paramRow(c, "命名规则", func() {
			mui.Column(c).FillWidth().Gap(8).Children(func() {
				tplPtr := &s.Capture.YTTpl
				if s.Capture.Engine == model.EngineGalleryDL {
					tplPtr = &s.Capture.GDLTpl
				}
				renderOrgSchemes(c, s.Capture.Engine, tplPtr, markDirty)
				LightInput(c, tplPtr, "输出文件名模板...", HeightCtrl, "点击上方方案一键套用，或点击下方字段快捷插入", markDirty)
				renderTemplateTokens(c, s.Capture.Engine, tplPtr, markDirty)
				mui.Row(c).FillWidth().Height(HeightCtrl).PaddingX(12).AlignItems(mui.Center).Background(ColWhiteOff).Children(func() {
					mui.Text(c, pathPreview).FontSize(12).TextColor(ColLightMuted).MaxLines(1).Ellipsis("...")
				})
			})
		})

		rowDivider(c)

		// Archive Scope & Network
		paramRow(c, "归档 / 网络", func() {
			mui.Column(c).FillWidth().Gap(8).Children(func() {
				mui.Row(c).FillWidth().Gap(10).Children(func() {
					mui.Column(c).Grow(1).Children(func() {
						LightSelect(c, &s.Capture.ArchiveScope, []SelectOption{
							{Value: "source", Label: "按来源分库"},
							{Value: "global", Label: "全局统一库"},
						}, HeightCtrl, "增量续下载索引作用域", markDirty)
					})
					mui.Column(c).Grow(1).Children(func() {
						LightSelect(c, &s.Capture.Cookies, []SelectOption{
							{Value: "firefox", Label: "Cookies: Firefox"},
							{Value: "chrome", Label: "Cookies: Chrome"},
							{Value: "edge", Label: "Cookies: Edge"},
							{Value: "file", Label: "Cookies: cookies.txt 文件"},
							{Value: "", Label: "无 Cookies"},
						}, HeightCtrl, "登录凭据来源（Windows 推荐 Firefox 或 cookies.txt）", markDirty)
					})
					mui.Column(c).Grow(1).Children(func() {
						LightInput(c, &s.Capture.Proxy, "代理 (例: http://127.0.0.1:7890)", HeightCtrl, "--proxy", markDirty)
					})
				})
				if s.Capture.Cookies == "file" {
					mui.Row(c).FillWidth().Gap(8).AlignItems(mui.Center).Children(func() {
						mui.Column(c).Grow(1).Children(func() {
							LightInput(c, &s.Capture.CookiesFile, "选择或输入 Netscape cookies.txt 文件路径...", HeightCtrl, "--cookies <path>", markDirty)
						})
						LightButton(c, "选择文件", HeightCtrl, "选择本地 cookies.txt 文件", func() {
							if s.Handlers.OnPickFile != nil {
								s.Handlers.OnPickFile("选择 cookies.txt 文件", s.Capture.CookiesFile, func(path string) {
									s.Capture.CookiesFile = path
									s.Capture.Modified = true
								})
							}
						})
					})
				}
			})
		})

		rowDivider(c)

		// Extra CLI Args
		paramRow(c, "额外参数", func() {
			LightInput(c, &s.Capture.ExtraArgs, "可选附加 CLI 参数（追加到命令行末尾）", HeightCtrl, "例: --sleep-interval 2 --limit-rate 5M", markDirty)
		})
	}, func() {
		mui.Row(c).FillWidth().Gap(12).AlignItems(mui.Center).Children(func() {
			LightButton(c, "存为新预设 +", HeightCtrl, "将当前参数另存为新的预设", func() {
				s.StartNewPresetFromCapture()
			})
			mui.Column(c).Grow(1).Children(func() {
				mui.Text(c, cliPreview).FontSize(12).TextColor(ColLightMuted).MaxLines(1).Ellipsis("...")
			})
		})
	}, "重置预设 ↺", "放弃微调并还原当前预设默认参数", func() {
		s.ApplyPreset(s.Capture.ActivePreset)
		if s.Handlers.OnURLChanged != nil {
			s.Handlers.OnURLChanged(s.Capture.URL)
		}
	})
}

func renderYTDLPParamRows(c *mui.Context, ytFormat, ytContainer, subMode *string, subLangs *map[string]bool, embedThumb, embedMeta, sponsorBlk *bool, playlistMode, playlistItems *string, playlistReverse *bool, onDirty func()) {
	touch := func() {
		if onDirty != nil {
			onDirty()
		}
	}

	// Quality & Container
	paramRow(c, "画质 / 容器", func() {
		mui.Row(c).FillWidth().Justify(mui.SpaceBetween).AlignItems(mui.Center).Gap(8).Wrap().Children(func() {
			mui.Row(c).Gap(6).Wrap().Children(func() {
				qualities := []struct {
					label string
					fmt   string
					tip   string
				}{
					{"2160P AV1", "bestvideo[height<=2160]+bestaudio/best", "4K 2160p AV1/VP9 + 最佳音轨"},
					{"1080P60 H.264", "bestvideo[height<=1080][vcodec^=avc]+bestaudio/best[height<=1080]", "1080p60 通用兼容"},
					{"720P", "bestvideo[height<=720]+bestaudio/best[height<=720]", "720p 轻量流"},
					{"仅音频 OPUS", "bestaudio/best", "仅提取音轨"},
				}
				for _, q := range qualities {
					LightToggle(c, q.label, *ytFormat == q.fmt, HeightCtrl, q.tip, func() {
						*ytFormat = q.fmt
						touch()
					})
				}
			})
			mui.Row(c).Gap(6).Tooltip("--merge-output-format").Children(func() {
				for _, cnt := range []string{"mkv", "mp4", "webm"} {
					LightToggle(c, strings.ToUpper(cnt), *ytContainer == cnt, HeightCtrl, "", func() {
						*ytContainer = cnt
						touch()
					})
				}
			})
		})
	})

	rowDivider(c)

	// Subtitles
	paramRow(c, "字幕选项", func() {
		mui.Row(c).FillWidth().Justify(mui.SpaceBetween).AlignItems(mui.Center).Gap(8).Wrap().Children(func() {
			mui.Row(c).Gap(6).Wrap().Children(func() {
				langs := []struct {
					code  string
					label string
				}{
					{"zh-Hans", "简中"},
					{"zh-Hant", "繁中"},
					{"en", "EN"},
					{"ja", "JA"},
					{"auto", "AUTO"},
				}
				for _, l := range langs {
					LightToggle(c, l.label, (*subLangs)[l.code], HeightCtrl, l.code, func() {
						if *subLangs == nil {
							*subLangs = map[string]bool{}
						}
						(*subLangs)[l.code] = !(*subLangs)[l.code]
						touch()
					})
				}
			})
			mui.Row(c).Gap(6).Children(func() {
				modes := []struct {
					val   string
					label string
				}{
					{"embed", "内封"},
					{"ext", "外挂"},
					{"off", "关"},
				}
				for _, m := range modes {
					LightToggle(c, m.label, *subMode == m.val, HeightCtrl, "", func() {
						*subMode = m.val
						touch()
					})
				}
			})
		})
	})

	rowDivider(c)

	// Post-processing
	paramRow(c, "后处理", func() {
		mui.Row(c).Gap(8).Wrap().Children(func() {
			LightToggle(c, "嵌入封面", *embedThumb, HeightCtrl, "--embed-thumbnail", func() {
				*embedThumb = !*embedThumb
				touch()
			})
			LightToggle(c, "嵌入元数据", *embedMeta, HeightCtrl, "--embed-metadata", func() {
				*embedMeta = !*embedMeta
				touch()
			})
			LightToggle(c, "SponsorBlock 去赞助", *sponsorBlk, HeightCtrl, "--sponsorblock-remove default", func() {
				*sponsorBlk = !*sponsorBlk
				touch()
			})
		})
	})

	rowDivider(c)

	// Playlist Ordering & Selection
	paramRow(c, "列表控制", func() {
		mui.Row(c).FillWidth().Gap(8).AlignItems(mui.Center).Children(func() {
			mui.Row(c).Gap(6).Children(func() {
				plModes := []struct {
					val   string
					label string
					tip   string
				}{
					{"", "自动", "按 URL 自动判断播放列表或单视频"},
					{"yes", "整表下载", "--yes-playlist 强制按播放列表抓取"},
					{"no", "仅单视频", "--no-playlist 即使 URL 含 list= 也只抓当前视频"},
				}
				for _, m := range plModes {
					LightToggle(c, m.label, *playlistMode == m.val, HeightCtrl, m.tip, func() {
						*playlistMode = m.val
						touch()
					})
				}
				LightToggle(c, "倒序编号", *playlistReverse, HeightCtrl, "--playlist-reverse 从列表末尾倒序抓取与编号", func() {
					*playlistReverse = !*playlistReverse
					touch()
				})
			})
			mui.Column(c).Grow(1).Children(func() {
				LightInput(c, playlistItems, "范围 (例: 1-20,25)", HeightCtrl, "--playlist-items 仅下载指定序号条目", touch)
			})
		})
	})
}

func renderGDLParamRows(c *mui.Context, gdlOrig, gdlUgoira, gdlJSON, gdlSubdir *bool, gdlRange, gdlFilter *string, onDirty func()) {
	touch := func() {
		if onDirty != nil {
			onDirty()
		}
	}

	paramRow(c, "图库策略", func() {
		mui.Row(c).Gap(8).Wrap().Children(func() {
			LightToggle(c, "原图优先", *gdlOrig, HeightCtrl, "请求最高原始分辨率", func() {
				*gdlOrig = !*gdlOrig
				touch()
			})
			LightToggle(c, "Ugoira -> MP4", *gdlUgoira, HeightCtrl, "转换 Pixiv 动图为 MP4 (gallery-dl ugoira postprocessor)", func() {
				*gdlUgoira = !*gdlUgoira
				touch()
			})
			LightToggle(c, "保存 JSON", *gdlJSON, HeightCtrl, "--write-metadata", func() {
				*gdlJSON = !*gdlJSON
				touch()
			})
			LightToggle(c, "多图分夹", *gdlSubdir, HeightCtrl, "按多图作品建立子目录", func() {
				*gdlSubdir = !*gdlSubdir
				touch()
			})
		})
	})

	rowDivider(c)

	paramRow(c, "范围 / 过滤", func() {
		mui.Row(c).FillWidth().Gap(10).Children(func() {
			mui.Column(c).Grow(1).Children(func() {
				LightInput(c, gdlRange, "范围 --range (例: 1-50)", HeightCtrl, "限制抓取索引区间", touch)
			})
			mui.Column(c).Grow(1).Children(func() {
				LightInput(c, gdlFilter, "过滤 --filter (例: width>=1200)", HeightCtrl, "按元数据条件过滤", touch)
			})
		})
	})
}

func renderOrgSchemes(c *mui.Context, engine model.EngineKind, tplPtr *string, onDirty func()) {
	type scheme struct {
		label string
		tpl   string
		tip   string
	}
	var schemes []scheme
	if engine == model.EngineYTDLP {
		schemes = []scheme{
			{"按作者/日期", model.DefaultYTTpl, "按上传者分目录，日期+标题命名"},
			{"列表/001序号", model.DefaultYTPlaylistTpl, "按播放列表建文件夹，文件名前加 001/002 按序排列"},
			{"作者/列表/序号", model.DefaultYTAuthorPlaylistTpl, "作者目录 -> 播放列表子目录 -> 001 按序文件名"},
			{"智能兼容", model.DefaultYTSmartTpl, "播放列表自动带子目录与 001 序号，单视频直接落入作者目录"},
		}
	} else {
		schemes = []scheme{
			{"站点/作者/作品", model.DefaultGDLTpl, "按站点/作者分目录，作品 ID + 页码命名"},
			{"作品分夹", model.DefaultGDLSubdirTpl, "每部多图作品单独建子文件夹（适合漫画/画集）"},
			{"按日期归档", model.DefaultGDLDateTpl, "按发布日期 + 作品 ID 前缀排序"},
			{"按日期分夹", model.DefaultGDLDateSubdirTpl, "每部作品按发布日期+ID+标题单独建子文件夹（体现发布顺序）"},
		}
	}
	mui.Row(c).Gap(6).Wrap().Children(func() {
		for _, sc := range schemes {
			LightToggle(c, sc.label, *tplPtr == sc.tpl, HeightCtrl, sc.tip, func() {
				*tplPtr = sc.tpl
				if onDirty != nil {
					onDirty()
				}
			})
		}
	})
}

func renderTemplateTokens(c *mui.Context, engine model.EngineKind, tplPtr *string, onDirty func()) {
	tokens := []string{
		"%(uploader)s", "%(channel)s", "%(playlist_title)s", "%(playlist_index)03d",
		"%(upload_date>%Y-%m-%d)s", "%(title)s", "%(id)s", "%(resolution)s", "%(ext)s", "/",
	}
	if engine == model.EngineGalleryDL {
		tokens = []string{
			"{category}", "{user[name]}", "{user[id]}", "{date:%Y-%m-%d}",
			"{title}", "{id}", "{num:>02}", "{subcategory}", "{extension}", "/",
		}
	}
	mui.Row(c).Gap(6).Wrap().Children(func() {
		for _, tok := range tokens {
			LightButton(c, tok, HeightCtrl, "插入 "+tok, func() {
				if tok == "/" {
					if !strings.HasSuffix(*tplPtr, "/") {
						*tplPtr += "/"
					}
				} else {
					if *tplPtr != "" && !strings.HasSuffix(*tplPtr, "/") {
						*tplPtr += "_"
					}
					*tplPtr += tok
				}
				if onDirty != nil {
					onDirty()
				}
			})
		}
	})
}

func paramRow(c *mui.Context, label string, content func()) {
	mui.Row(c).FillWidth().PaddingY(12).Gap(16).AlignItems(mui.Start).Children(func() {
		mui.Row(c).Width(104).Height(HeightCtrl).AlignItems(mui.Center).Shrink(0).Children(func() {
			mui.Text(c, label).FontSize(12).Bold().TextColor(ColLightMuted)
		})
		mui.Column(c).Grow(1).Children(content)
	})
}

func rowDivider(c *mui.Context) {
	mui.Box(c).FillWidth().Height(1).Background(ColLightLine)
}

func renderCLIDrawer(c *mui.Context, s *model.AppState) {
	cli := buildCLIPreviewSafe(s)

	mui.Row(c).FillWidth().Background(ColBlack2).
		BorderWidth(1, 0, 0, 0).BorderColor(ColBlackLine).
		Padding(12, 44).Gap(14).AlignItems(mui.Center).Children(func() {
		mui.Row(c).Padding(4, 10).Background(ColLime).Shrink(0).Children(func() {
			mui.Text(c, "CLI //").FontSize(11).Bold().TextColor(ColBlack)
		})

		mui.Column(c).Grow(1).Children(func() {
			mui.Text(c, "$ "+cli).FontSize(12).TextColor(ColWhiteOff).MaxLines(3).Ellipsis("...")
		})

		copyBtn := mui.ButtonBase(c).Height(28).PaddingX(12).Center().Shrink(0).Tooltip("复制构建出的命令行")
		if copyBtn.Hovered() {
			copyBtn.Background(ColDarkHover).Border(2, ColLime)
		} else {
			copyBtn.Background(ColDarkCtrl).Border(2, mui.Transparent)
		}
		copyBtn.Children(func() {
			t := mui.Text(c, "复制").FontSize(11).Bold()
			if copyBtn.Hovered() {
				t.TextColor(ColLime)
			} else {
				t.TextColor(ColWhiteOff)
			}
		})
		if copyBtn.Clicked() {
			c.WriteClipboard(cli)
			s.StatusMsg = "已复制命令行"
		}
	})
}

func renderFooterTelemetry(c *mui.Context, s *model.AppState) {
	mui.Row(c).FillWidth().Height(42).PaddingX(44).Justify(mui.SpaceBetween).AlignItems(mui.Center).
		BorderWidth(1, 0, 0, 0).BorderColor(ColBlackLine).Children(func() {
		mui.Row(c).Gap(18).AlignItems(mui.Center).Children(func() {
			for _, name := range []string{"yt-dlp", "gallery-dl"} {
				b := s.Binaries[name]
				dotCol := ColDarkMuted
				if b.Found {
					switch name {
					case "yt-dlp":
						dotCol = ColOrange
					case "gallery-dl":
						dotCol = ColCyan
					default:
						dotCol = ColLime
					}
				}
				mui.Row(c).Gap(6).AlignItems(mui.Center).Tooltip(b.Path).Children(func() {
					mui.Box(c).Size(8, 8).Background(dotCol)
					mui.Text(c, fmt.Sprintf("%s %s", strings.ToUpper(name), b.Version)).FontSize(11).Bold().TextColor(ColDarkMuted)
				})
			}
		})
		mui.Row(c).Gap(12).AlignItems(mui.Center).Children(func() {
			if s.StatusMsg != "" {
				mui.Text(c, s.StatusMsg).FontSize(11).Bold().TextColor(ColLime)
			}
			cliLabel := "$_ 命令行 ▴"
			if s.Capture.CLIOpen {
				cliLabel = "$_ 命令行 ▾"
			}
			cliBtn := mui.ButtonBase(c).Height(28).PaddingX(12).Center().Tooltip("展开或隐藏构建出的命令行预览")
			switch {
			case s.Capture.CLIOpen && cliBtn.Hovered():
				cliBtn.Background(ColLime).Border(2, ColWhite)
			case s.Capture.CLIOpen:
				cliBtn.Background(ColLime).Border(2, mui.Transparent)
			case cliBtn.Hovered():
				cliBtn.Background(ColDarkHover).Border(2, ColLime)
			default:
				cliBtn.Background(ColDarkCtrl).Border(2, mui.Transparent)
			}
			cliBtn.Children(func() {
				t := mui.Text(c, cliLabel).FontSize(11).Bold()
				switch {
				case s.Capture.CLIOpen:
					t.TextColor(ColBlack)
				case cliBtn.Hovered():
					t.TextColor(ColWhiteOff)
				default:
					t.TextColor(ColDarkMuted)
				}
			})
			if cliBtn.Clicked() {
				s.Capture.CLIOpen = !s.Capture.CLIOpen
			}
		})
	})
}

func renderHistoryOverlay(c *mui.Context, s *model.AppState) {
	mui.Overlay(c, func() {
		mui.Row(c).Fill().Children(func() {
			scrim := mui.ButtonBase(c).Grow(1).FillHeight().Background(ColScrim)
			if scrim.Clicked() {
				s.Capture.HistoryOpen = false
			}

			mui.Row(c).Width(420).FillHeight().Background(ColWhite).Children(func() {
				mui.Box(c).Width(4).FillHeight().Background(ColLime)
				mui.Column(c).Grow(1).FillHeight().Children(func() {
					mui.Row(c).FillWidth().Height(60).PaddingX(24).Justify(mui.SpaceBetween).AlignItems(mui.Center).Background(ColBlack).Children(func() {
						mui.Text(c, "历史 URL").FontSize(15).Bold().TextColor(ColWhite)
						DarkButton(c, "✕", 38, "关闭", func() {
							s.Capture.HistoryOpen = false
						})
					})
					mui.Scroll(c).Grow(1).FillWidth().Children(func() {
						mui.Column(c).FillWidth().Children(func() {
							if len(s.History) == 0 {
								mui.Row(c).FillWidth().Padding(24, 24).Children(func() {
									mui.Text(c, "暂无历史记录").FontSize(13).TextColor(ColLightMuted)
								})
							}
							for _, h := range s.History {
								entry := h
								btn := mui.ButtonBase(c).FillWidth().Padding(14, 24).BorderWidth(0, 0, 1, 0).BorderColor(ColLightLine)
								if btn.Hovered() {
									btn.Background(ColLightCtrl)
								} else {
									btn.Background(ColWhite)
								}
								btn.Children(func() {
									mui.Column(c).FillWidth().Gap(3).Children(func() {
										mui.Text(c, entry.Title).FontSize(13).Bold().TextColor(ColBlack).MaxLines(1).Ellipsis("...")
										mui.Text(c, entry.URL+" · "+entry.Time).FontSize(11).TextColor(ColLightMuted).MaxLines(1).Ellipsis("...")
									})
								})
								if btn.Clicked() {
									s.Capture.URL = entry.URL
									s.Capture.HistoryOpen = false
									if s.Handlers.OnURLChanged != nil {
										s.Handlers.OnURLChanged(entry.URL)
									}
								}
							}
						})
					})
				})
			})
		})
	})
}

func buildCLIPreviewSafe(s *model.AppState) string {
	if s.Handlers.BuildCLIPreview != nil {
		return s.Handlers.BuildCLIPreview(s)
	}
	u := strings.TrimSpace(s.Capture.URL)
	if u == "" {
		u = "<URL>"
	}
	return fmt.Sprintf(`%s "%s"`, s.Capture.Engine, u)
}

func buildPathPreviewSafe(s *model.AppState) string {
	if s.Handlers.BuildPathPreview != nil {
		return s.Handlers.BuildPathPreview(s)
	}
	if s.Capture.Engine == model.EngineYTDLP {
		return s.Settings.DownloadDir + `/` + s.Capture.YTTpl
	}
	return s.Settings.DownloadDir + `/` + s.Capture.GDLTpl
}
