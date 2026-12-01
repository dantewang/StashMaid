package ui

import (
	"fmt"
	"stashmaid/internal/model"

	mui "github.com/egoist/mygo/ui"
)

func renderSettingsView(c *mui.Context, s *model.AppState) {
	_, winH := c.Size()

	centeredStage(c, winH, func() {
		mui.Row(c).FillWidth().Padding(0, 0, 14, 0).Children(func() {
			mui.Text(c, "05 // 系统环境与配置").FontSize(13).Bold().TextColor(ColDarkMuted)
		})

		mui.Column(c).FillWidth().Gap(14).Children(func() {
			// Card 1: Local Binaries (yt-dlp, gallery-dl, ffmpeg, deno)
			NotchCard(c, false, func() {
				mui.Text(c, "LOCAL BINARIES // SYSTEM PATH").FontSize(11).Bold().TextColor(ColLightMuted)
				mui.Box(c).Height(2)
				mui.Text(c, "本机命令行引擎").FontSize(20).Bold().TextColor(ColBlack)
				mui.Box(c).Height(10)

				mui.Column(c).FillWidth().Gap(8).Children(func() {
					binaryRow(c, "yt-dlp", &s.Settings.YTDLPPath, s.Binaries["yt-dlp"], ColOrange, ColWhite)
					binaryRow(c, "gallery-dl", &s.Settings.GalleryDLPath, s.Binaries["gallery-dl"], ColCyan, ColBlack)
					binaryRow(c, "ffmpeg", &s.Settings.FFmpegPath, s.Binaries["ffmpeg"], ColBlack, ColWhite)
					binaryRow(c, "deno", &s.Settings.DenoPath, s.Binaries["deno"], ColBlack, ColLime)
				})
			}, func() {
				mui.Text(c, "不内置安装器，直接调用本机已有命令行").FontSize(12).TextColor(ColLightMuted)
			}, "重新检测 ↻", "扫描 PATH 与配置路径中的可执行文件版本", func() {
				if s.Handlers.OnDetectBins != nil {
					s.Handlers.OnDetectBins()
				}
			})

			// Card 2: Directories
			NotchCard(c, false, func() {
				mui.Text(c, "STORAGE & ARCHIVE INDEX").FontSize(11).Bold().TextColor(ColLightMuted)
				mui.Box(c).Height(4)
				mui.Text(c, "下载与归档目录").FontSize(22).Bold().TextColor(ColBlack)
				mui.Box(c).Height(14)

				mui.Row(c).FillWidth().Gap(12).Children(func() {
					mui.Column(c).Grow(1).Gap(6).Children(func() {
						mui.Text(c, "下载根目录").FontSize(12).Bold().TextColor(ColLightMuted)
						mui.Row(c).FillWidth().Gap(6).AlignItems(mui.Center).Children(func() {
							mui.Column(c).Grow(1).Children(func() {
								LightInput(c, &s.Settings.DownloadDir, "输入下载目录路径", HeightCtrl, "文件默认落盘根目录", nil)
							})
							LightButton(c, "选择", HeightCtrl, "通过系统对话框选择目录", func() {
								if s.Handlers.OnPickDir != nil {
									s.Handlers.OnPickDir("选择下载根目录", s.Settings.DownloadDir, func(dir string) {
										s.Settings.DownloadDir = dir
									})
								}
							})
						})
					})
					mui.Column(c).Grow(1).Gap(6).Children(func() {
						mui.Text(c, "归档索引目录").FontSize(12).Bold().TextColor(ColLightMuted)
						mui.Row(c).FillWidth().Gap(6).AlignItems(mui.Center).Children(func() {
							mui.Column(c).Grow(1).Children(func() {
								LightInput(c, &s.Settings.ArchiveDir, "输入归档索引目录路径", HeightCtrl, "存放 yt-dlp 与 gallery-dl 续下载数据库", nil)
							})
							LightButton(c, "选择", HeightCtrl, "通过系统对话框选择目录", func() {
								if s.Handlers.OnPickDir != nil {
									s.Handlers.OnPickDir("选择归档索引目录", s.Settings.ArchiveDir, func(dir string) {
										s.Settings.ArchiveDir = dir
									})
								}
							})
						})
					})
				})
			}, func() {
				mui.Text(c, "按来源或全局自动维护 --download-archive").FontSize(12).TextColor(ColLightMuted)
			}, "打开目录 ↗", "在文件管理器中打开下载根目录", func() {
				if s.Handlers.OnOpenDir != nil {
					s.Handlers.OnOpenDir(s.Settings.DownloadDir)
				}
			})

			// Card 3: Defaults
			NotchCard(c, false, func() {
				mui.Text(c, "RUNTIME DEFAULTS").FontSize(11).Bold().TextColor(ColLightMuted)
				mui.Box(c).Height(4)
				mui.Text(c, "全局默认策略").FontSize(22).Bold().TextColor(ColBlack)
				mui.Box(c).Height(14)

				mui.Row(c).FillWidth().Gap(12).Children(func() {
					mui.Column(c).Grow(1).Gap(6).Children(func() {
						mui.Text(c, "默认 COOKIES").FontSize(12).Bold().TextColor(ColLightMuted)
						LightSelect(c, &s.Settings.DefaultCookies, []SelectOption{
							{Value: "firefox", Label: "Firefox (推荐)"},
							{Value: "chrome", Label: "Chrome"},
							{Value: "edge", Label: "Edge"},
							{Value: "file", Label: "cookies.txt 文件"},
							{Value: "", Label: "不使用"},
						}, HeightCtrl, "新建任务的默认 Cookies 来源（Windows 推荐 Firefox 或 cookies.txt）", nil)
					})
					mui.Column(c).Grow(1).Gap(6).Children(func() {
						mui.Text(c, "默认代理").FontSize(12).Bold().TextColor(ColLightMuted)
						LightInput(c, &s.Settings.DefaultProxy, "http://127.0.0.1:7890", HeightCtrl, "留空则直连", nil)
					})
					mui.Column(c).Width(150).Gap(6).Children(func() {
						mui.Text(c, "最大并发任务").FontSize(12).Bold().TextColor(ColLightMuted)
						concStr := fmt.Sprintf("%d", s.Settings.MaxConcurrent)
						LightSelect(c, &concStr, []SelectOption{
							{Value: "1", Label: "1 并发"},
							{Value: "2", Label: "2 并发"},
							{Value: "3", Label: "3 并发"},
							{Value: "4", Label: "4 并发"},
						}, HeightCtrl, "同时运行的队列任务上限", func() {
							var n int
							_, _ = fmt.Sscanf(concStr, "%d", &n)
							if n > 0 {
								s.Settings.MaxConcurrent = n
							}
						})
					})
				})
				mui.Box(c).Height(10)
				if s.Settings.DefaultCookies == "file" {
					mui.Column(c).FillWidth().Gap(6).Children(func() {
						mui.Text(c, "COOKIES.TXT 路径").FontSize(12).Bold().TextColor(ColLightMuted)
						mui.Row(c).FillWidth().Gap(6).AlignItems(mui.Center).Children(func() {
							mui.Column(c).Grow(1).Children(func() {
								LightInput(c, &s.Settings.DefaultCookiesFile, "选择或输入 Netscape 格式 cookies.txt 文件路径", HeightCtrl, "--cookies <path>", nil)
							})
							LightButton(c, "选择", HeightCtrl, "通过系统对话框选择 cookies.txt 文件", func() {
								if s.Handlers.OnPickFile != nil {
									s.Handlers.OnPickFile("选择默认 cookies.txt 文件", s.Settings.DefaultCookiesFile, func(path string) {
										s.Settings.DefaultCookiesFile = path
									})
								}
							})
						})
					})
					mui.Box(c).Height(10)
				}
				mui.Column(c).FillWidth().Gap(6).Children(func() {
					mui.Text(c, "GALLERY-DL 配置文件 (CONFIG.JSON)").FontSize(12).Bold().TextColor(ColLightMuted)
					mui.Row(c).FillWidth().Gap(6).AlignItems(mui.Center).Children(func() {
						mui.Column(c).Grow(1).Children(func() {
							LightInput(c, &s.Settings.GalleryDLConfigPath, "留空使用默认配置（支持 Pixiv OAuth / 多站点凭据）", HeightCtrl, "gallery-dl --config <path>", nil)
						})
						LightButton(c, "选择", HeightCtrl, "通过系统对话框选择 gallery-dl 配置文件", func() {
							if s.Handlers.OnPickFile != nil {
								s.Handlers.OnPickFile("选择 gallery-dl 配置文件", s.Settings.GalleryDLConfigPath, func(path string) {
									s.Settings.GalleryDLConfigPath = path
								})
							}
						})
					})
				})
				mui.Box(c).Height(10)
				mui.Row(c).FillWidth().Children(func() {
					LightToggle(c, "关闭时最小化到托盘", s.Settings.CloseToTray, HeightCtrl, "点击窗口关闭按钮时隐藏到系统托盘，从托盘菜单可彻底退出", func() {
						s.Settings.CloseToTray = !s.Settings.CloseToTray
					})
				})
			}, func() {
				mui.Text(c, "配置保存至程序目录 data\\config.json").FontSize(12).TextColor(ColLightMuted)
			}, "保存配置 ✓", "持久化当前设置到本机", func() {
				if s.Handlers.OnSaveSettings != nil {
					s.Handlers.OnSaveSettings()
				}
			})
		})
	})
}

func binaryRow(c *mui.Context, label string, pathPtr *string, info model.BinaryInfo, badgeBg, badgeFg mui.Color) {
	mui.Row(c).FillWidth().Gap(8).AlignItems(mui.Center).Children(func() {
		mui.Row(c).Width(104).Height(HeightCtrl).Center().Background(badgeBg).Children(func() {
			mui.Text(c, label).FontSize(13).Bold().TextColor(badgeFg)
		})
		mui.Column(c).Grow(1).Children(func() {
			LightInput(c, pathPtr, label, HeightCtrl, "可执行文件名称或完整路径", nil)
		})
		verBg := ColLightCtrl
		verFg := ColLightMuted
		verText := "未找到"
		if info.Found {
			verBg = ColLime
			verFg = ColBlack
			verText = info.Version
		} else if info.Version != "" {
			verText = info.Version
		}
		mui.Row(c).Height(HeightCtrl).MinWidth(130).PaddingX(14).Center().Background(verBg).Children(func() {
			mui.Text(c, verText).FontSize(12).Bold().TextColor(verFg).MaxLines(1).Ellipsis("...")
		})
	})
}
