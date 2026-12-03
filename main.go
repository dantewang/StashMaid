package main

import (
	_ "embed"
	"fmt"
	"log"
	"os"
	"stashmaid/internal/engine"
	"stashmaid/internal/model"
	"stashmaid/internal/storage"
	"stashmaid/internal/ui"
	"strings"
	"time"

	"github.com/egoist/mygo"
	mui "github.com/egoist/mygo/ui"
)

//go:embed resources/icon.png
var appIconPNG []byte

func main() {
	state := model.NewDefaultState()
	cfgPath, _ := storage.DefaultConfigPath()
	if cfgPath != "" {
		if err := storage.Load(cfgPath, state); os.IsNotExist(err) {
			_ = storage.Save(cfgPath, state)
		} else if err == nil {
			_ = storage.Save(cfgPath, state)
		}
	}
	state.Capture.Cookies = state.Settings.DefaultCookies
	state.Capture.CookiesFile = state.Settings.DefaultCookiesFile
	state.Capture.Proxy = state.Settings.DefaultProxy
	if len(state.Presets) > 0 {
		found := false
		for _, p := range state.Presets {
			if p.ID == state.Capture.ActivePreset {
				found = true
				break
			}
		}
		if !found {
			state.Capture.ActivePreset = state.Presets[0].ID
		}
		state.ApplyPreset(state.Capture.ActivePreset)
	}
	refreshCaptureRoute(state, state.Capture.URL, false)
	refreshSyncCounts(state)
	refreshCookiesSummary(state)

	var win *mygo.Window
	var runner *engine.Runner

	updateUI := func(fn func()) {
		if win == nil {
			fn()
			return
		}
		win.Update(fn)
	}
	saveCfg := func() {
		if cfgPath != "" {
			_ = storage.Save(cfgPath, state)
		}
	}

	runner = engine.NewRunner(state, updateUI, saveCfg)

	wireHandlers(state, runner, appDeps{
		updateUI: updateUI,
		saveCfg:  saveCfg,
		openDir:  engine.OpenDir,
		openFile: engine.OpenFile,
		pickDir: func(title, current string, done func(string)) {
			go func() {
				paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
					Parent:      win,
					Title:       title,
					DefaultPath: strings.TrimSpace(current),
					Directory:   true,
				})
				if err != nil || len(paths) == 0 || strings.TrimSpace(paths[0]) == "" {
					return
				}
				if done != nil {
					done(paths[0])
				}
			}()
		},
		pickFile: func(title, current string, done func(string)) {
			go func() {
				paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
					Parent:      win,
					Title:       title,
					DefaultPath: strings.TrimSpace(current),
					Directory:   false,
				})
				if err != nil || len(paths) == 0 || strings.TrimSpace(paths[0]) == "" {
					return
				}
				if done != nil {
					done(paths[0])
				}
			}()
		},
		launchOAuth: engine.LaunchGalleryDLOAuth,
	})

	mygo.App.WhenReady(func() {
		win = mygo.NewWindow(mygo.WindowOptions{
			Title:     "StashMaid",
			Width:     1280,
			Height:    840,
			MinWidth:  980,
			MinHeight: 680,
			Content: mui.View(func(c *mui.Context) {
				ui.RenderApp(c, state)
			}),
		})

		quitting := false
		var tray *mygo.Tray
		trayMenu := mygo.NewMenu([]*mygo.MenuItem{
			{
				Label: "显示主窗口",
				Click: func(_ *mygo.MenuItem, _ *mygo.Window) {
					if win != nil {
						win.Show()
					}
				},
			},
			mygo.Separator(),
			{
				Label: "退出 StashMaid",
				Click: func(_ *mygo.MenuItem, _ *mygo.Window) {
					quitting = true
					if tray != nil {
						tray.Destroy()
					}
					mygo.App.Quit()
				},
			},
		})
		if t, err := mygo.NewTray(mygo.TrayOptions{
			ID:      "stashmaid",
			Icon:    appIconPNG,
			ToolTip: "StashMaid",
			Menu:    trayMenu,
		}); err == nil {
			tray = t
			tray.OnClick(func() {
				if win != nil {
					win.Show()
				}
			})
		}

		win.OnClose(func(e *mygo.CloseEvent) {
			if !quitting && state.Settings.CloseToTray {
				e.PreventDefault()
				win.Hide()
			}
		})

		settingsCopy := state.Settings
		go func() {
			bins := engine.DetectBinaries(settingsCopy)
			updateUI(func() {
				state.Binaries = bins
				state.BinariesDetected = true
				refreshCaptureRoute(state, state.Capture.URL, false)
			})
		}()
	})

	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}

func refreshCaptureRoute(state *model.AppState, raw string, autoSelectPreset bool) {
	res := engine.RouteURL(raw)
	state.Capture.DualSupported = res.DualSupported
	state.Capture.IsPixiv = res.IsPixiv
	state.Capture.SourceKey = res.SourceKey
	if res.IsPixiv {
		state.PixivAuthOK = engine.HasPixivAuth(state.Settings.GalleryDLConfigPath)
	}
	chosen := res.Engine
	if res.DualSupported && state.BinariesDetected && !state.HasEngine(chosen) {
		alt := model.EngineYTDLP
		if chosen == model.EngineYTDLP {
			alt = model.EngineGalleryDL
		}
		if state.HasEngine(alt) {
			chosen = alt
		}
	}
	if autoSelectPreset || !state.Capture.Modified {
		var curPreset *model.Preset
		for _, p := range state.Presets {
			if p.ID == state.Capture.ActivePreset {
				curPreset = p
				break
			}
		}

		needSwitch := curPreset == nil || curPreset.Engine != chosen ||
			(res.IsPlaylist && chosen == model.EngineYTDLP && curPreset.ID == "p1")

		if needSwitch {
			var pid string
			if res.IsPlaylist && chosen == model.EngineYTDLP {
				pid = state.FirstPlaylistPreset()
			} else {
				pid = state.FirstPresetForEngine(chosen)
			}
			if pid != "" {
				state.ApplyPreset(pid)
			}
		}
		state.Capture.DualSupported = res.DualSupported
		state.Capture.SourceKey = res.SourceKey
		state.Capture.Engine = chosen
	}
	archPath := engine.ArchiveFilePath(state.Settings.ArchiveDir, state.Capture.ArchiveScope, state.Capture.Engine, res.SourceKey)
	state.Capture.ArchiveCount = engine.CountArchive(archPath, state.Capture.Engine)
	if !res.IsPixiv && state.Capture.Cookies == "file" && strings.TrimSpace(raw) != "" {
		cpath := strings.TrimSpace(state.Capture.CookiesFile)
		if cpath == "" {
			cpath = strings.TrimSpace(state.Settings.DefaultCookiesFile)
		}
		if cpath == "" {
			state.StatusMsg = "提示：已选择 cookies.txt 模式但尚未指定文件路径"
		} else if sum := engine.InspectCookiesFile(cpath); !sum.Valid {
			state.StatusMsg = "提示：cookies.txt " + sum.Err
		} else if sum.CookieCount > 0 && !sum.HasDomain(raw) {
			state.StatusMsg = "提示：当前 cookies.txt 未包含该站点域名（若该站需登录，请重新导出）"
		}
	}
}

func refreshCookiesSummary(state *model.AppState) {
	sum := engine.InspectCookiesFile(state.Settings.DefaultCookiesFile)
	state.CookiesSummary = sum.FormatSummary()
}

type appDeps struct {
	updateUI    func(func())
	saveCfg     func()
	openDir     func(string)
	openFile    func(string)
	pickDir     func(title, current string, done func(string))
	pickFile    func(title, current string, done func(string))
	launchOAuth func(bin, site string) error
}

func wireHandlers(state *model.AppState, runner *engine.Runner, deps appDeps) {
	saveCfg := func() {
		if deps.saveCfg != nil {
			deps.saveCfg()
		}
	}
	applyAsync := func(fn func()) {
		if deps.updateUI != nil {
			deps.updateUI(fn)
			return
		}
		fn()
	}

	state.Handlers = model.Handlers{
		BuildCLIPreview:  engine.FormatCLIPreview,
		BuildPathPreview: engine.ResolvePathPreview,
		OnURLChanged: func(raw string) {
			refreshCaptureRoute(state, raw, true)
		},
		OnExecute: func() {
			rawURL := strings.TrimSpace(state.Capture.URL)
			if rawURL == "" {
				return
			}
			if state.BinariesDetected && !state.HasEngine(state.Capture.Engine) {
				state.StatusMsg = fmt.Sprintf("未检测到 %s · 请在 05 SYS 配置路径", state.Capture.Engine)
				return
			}
			state.StatusMsg = ""
			route := engine.RouteURL(rawURL)
			sourceKey := state.Capture.SourceKey
			if sourceKey == "" {
				sourceKey = route.SourceKey
			}
			bin, args, cleanup, err := engine.PrepareCommand(state, rawURL, state.Capture.Engine, sourceKey)
			if err != nil {
				state.StatusMsg = "生成命令配置失败: " + err.Error()
				return
			}
			archPath := ""
			if state.Capture.ArchiveEnabled {
				archPath = engine.ArchiveFilePath(state.Settings.ArchiveDir, state.Capture.ArchiveScope, state.Capture.Engine, sourceKey)
			}

			task := &model.TaskItem{
				ID:       fmt.Sprintf("t-%d", time.Now().UnixNano()),
				Title:    route.Label,
				URL:      rawURL,
				Engine:   state.Capture.Engine,
				Status:   model.TaskQueued,
				Progress: 0,
				Speed:    "-",
				ETA:      "排队中",
				Batch:    "准备中",
				OutDir:   state.Settings.DownloadDir,
			}
			state.Tasks = append([]*model.TaskItem{task}, state.Tasks...)

			addHistory(state, route.Label, rawURL)
			syncID := upsertSyncSource(state, route, state.Capture.Engine, sourceKey)
			state.ActiveView = model.ViewQueue
			saveCfg()

			runner.Enqueue(task, bin, args, archPath, syncID, cleanup)
		},
		OnToggleTask: func(id string) {
			for _, t := range state.Tasks {
				if t.ID != id {
					continue
				}
				if t.Status == model.TaskRunning || t.Status == model.TaskQueued {
					runner.Cancel(t.ID)
					return
				}
				if t.Status == model.TaskPaused || t.Status == model.TaskFailed {
					route := engine.RouteURL(t.URL)
					bin, args, cleanup, err := engine.PrepareCommand(state, t.URL, t.Engine, route.SourceKey)
					if err != nil {
						state.StatusMsg = "生成命令配置失败: " + err.Error()
						return
					}
					archPath := engine.ArchiveFilePath(state.Settings.ArchiveDir, state.Capture.ArchiveScope, t.Engine, route.SourceKey)
					t.Status = model.TaskQueued
					t.Progress = 0
					t.ETA = "排队中"
					runner.Enqueue(t, bin, args, archPath, "", cleanup)
				}
				return
			}
		},
		OnClearDone: func() {
			state.ClearDoneTasks()
		},
		OnOpenDir: func(dir string) {
			if strings.TrimSpace(dir) == "" {
				dir = state.Settings.DownloadDir
			}
			if deps.openDir != nil {
				deps.openDir(dir)
			}
		},
		OnOpenFile: func(path string) {
			if deps.openFile != nil {
				deps.openFile(path)
			}
		},
		OnPickDir: func(title string, current string, onPicked func(string)) {
			if deps.pickDir == nil {
				return
			}
			deps.pickDir(title, current, func(picked string) {
				applyAsync(func() {
					if onPicked != nil {
						onPicked(picked)
					}
					refreshCaptureRoute(state, state.Capture.URL, false)
					refreshSyncCounts(state)
					saveCfg()
					state.StatusMsg = "目录已更新并保存"
				})
			})
		},
		OnPickFile: func(title string, current string, onPicked func(string)) {
			if deps.pickFile == nil {
				return
			}
			deps.pickFile(title, current, func(picked string) {
				applyAsync(func() {
					if onPicked != nil {
						onPicked(picked)
					}
					saveCfg()
					refreshCookiesSummary(state)
					state.StatusMsg = "文件已选择并保存"
				})
			})
		},
		OnSyncSource: func(id string) {
			startSyncForID(state, runner, id)
		},
		OnSyncAll: func() {
			for _, src := range state.Syncs {
				if !src.Checking {
					startSyncForID(state, runner, src.ID)
				}
			}
		},
		OnDetectBins: func() {
			state.StatusMsg = "正在检测本机命令行..."
			settingsCopy := state.Settings
			go func() {
				bins := engine.DetectBinaries(settingsCopy)
				applyAsync(func() {
					state.Binaries = bins
					state.BinariesDetected = true
					refreshCaptureRoute(state, state.Capture.URL, false)
					state.StatusMsg = "本机引擎检测完成"
				})
			}()
		},
		OnSaveSettings: func() {
			if !state.Capture.Modified {
				state.Capture.Cookies = state.Settings.DefaultCookies
				state.Capture.CookiesFile = state.Settings.DefaultCookiesFile
				state.Capture.Proxy = state.Settings.DefaultProxy
			}
			saveCfg()
			refreshCookiesSummary(state)
			state.StatusMsg = "配置已保存"
		},
		OnPresetsChanged: func() {
			saveCfg()
			state.StatusMsg = "预设已保存"
		},
		OnPixivOAuth: func() {
			launchGalleryDLOAuth(state, "pixiv", deps.launchOAuth)
		},
		OnGalleryDLOAuth: func(site string) {
			launchGalleryDLOAuth(state, site, deps.launchOAuth)
		},
		OnCheckPixivAuth: func() {
			state.PixivAuthOK = engine.HasPixivAuth(state.Settings.GalleryDLConfigPath)
			if state.PixivAuthOK {
				state.StatusMsg = "已检测到 Pixiv 授权凭据"
			} else {
				state.StatusMsg = "尚未检测到 Pixiv 授权凭据"
			}
		},
	}
}

func launchGalleryDLOAuth(state *model.AppState, site string, launcher func(bin, site string) error) {
	bin := state.Settings.GalleryDLPath
	if b, ok := state.Binaries["gallery-dl"]; ok && b.Found && b.Path != "" {
		bin = b.Path
	}
	if strings.TrimSpace(bin) == "" {
		bin = "gallery-dl"
	}
	if strings.TrimSpace(site) == "" {
		site = "pixiv"
	}
	if launcher == nil {
		launcher = engine.LaunchGalleryDLOAuth
	}
	if err := launcher(bin, site); err != nil {
		state.StatusMsg = "启动授权终端失败: " + err.Error()
		return
	}
	state.StatusMsg = "已打开 " + site + " 授权终端"
}

func refreshSyncCounts(state *model.AppState) {
	for _, src := range state.Syncs {
		archPath := engine.ArchiveFilePath(state.Settings.ArchiveDir, "source", src.Engine, src.SourceKey)
		if n := engine.CountArchive(archPath, src.Engine); n > 0 {
			src.Archived = n
		}
	}
}

func startSyncForID(state *model.AppState, runner *engine.Runner, id string) {
	for _, src := range state.Syncs {
		if src.ID != id || src.Checking {
			continue
		}
		if state.BinariesDetected && !state.HasEngine(src.Engine) {
			state.StatusMsg = fmt.Sprintf("未检测到 %s · 无法同步 %s", src.Engine, src.Name)
			return
		}
		src.Checking = true
		savedArch := state.Capture.ArchiveEnabled
		savedScope := state.Capture.ArchiveScope
		state.Capture.ArchiveEnabled = true
		state.Capture.ArchiveScope = "source"
		bin, args, cleanup, err := engine.PrepareCommand(state, src.URL, src.Engine, src.SourceKey)
		state.Capture.ArchiveEnabled = savedArch
		state.Capture.ArchiveScope = savedScope
		if err != nil {
			src.Checking = false
			state.StatusMsg = "生成同步配置失败: " + err.Error()
			return
		}

		archPath := engine.ArchiveFilePath(state.Settings.ArchiveDir, "source", src.Engine, src.SourceKey)
		task := &model.TaskItem{
			ID:       fmt.Sprintf("sync-%d", time.Now().UnixNano()),
			Title:    src.Name + " (增量同步)",
			URL:      src.URL,
			Engine:   src.Engine,
			Status:   model.TaskQueued,
			Progress: 0,
			Speed:    "-",
			ETA:      "检查新增",
			Batch:    "增量扫描",
			OutDir:   state.Settings.DownloadDir,
		}
		state.Tasks = append([]*model.TaskItem{task}, state.Tasks...)
		runner.Enqueue(task, bin, args, archPath, src.ID, cleanup)
		return
	}
}

func addHistory(state *model.AppState, title, rawURL string) {
	entry := model.HistoryEntry{
		Title: title,
		URL:   rawURL,
		Time:  time.Now().Format("01/02 15:04"),
	}
	out := []model.HistoryEntry{entry}
	for _, h := range state.History {
		if h.URL != rawURL && len(out) < 20 {
			out = append(out, h)
		}
	}
	state.History = out
}

func upsertSyncSource(state *model.AppState, route engine.RouteResult, eng model.EngineKind, sourceKey string) string {
	for _, src := range state.Syncs {
		if src.URL == state.Capture.URL || (sourceKey != "" && src.SourceKey == sourceKey && src.Engine == eng) {
			return src.ID
		}
	}
	if !state.Capture.PinToSync {
		return ""
	}
	id := fmt.Sprintf("s-%d", time.Now().UnixNano())
	state.Syncs = append([]*model.SyncSource{{
		ID:        id,
		Name:      route.Label,
		URL:       state.Capture.URL,
		Engine:    eng,
		SourceKey: sourceKey,
		Archived:  state.Capture.ArchiveCount,
		LastSync:  "同步中",
		TargetDir: sourceKey,
	}}, state.Syncs...)
	return id
}
