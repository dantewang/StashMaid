# StashMaid

StashMaid 是一个基于 Go 与 [MyGo](https://github.com/egoist/mygo)（`v0.10.0` native 模式，无 CGO）构建的轻量级桌面下载前端，用于统一调度本机已安装的 **`yt-dlp`** 与 **`gallery-dl`**。

## 主要功能

- **URL 智能路由与双引擎切换**：粘贴链接后自动识别并匹配 `yt-dlp`（视频/播放列表/音频）或 `gallery-dl`（图库/Pixiv/社媒媒体），支持站点双引擎手动切换。
- **可管理的参数预设**：内置视频、纯音频、Pixiv、社媒与按序播放列表等预设，支持新建、编辑、删除、恢复默认，以及在抓取页微调后一键存为新预设。
- **有条理的文件组织**：提供常用目录/命名方案与快捷模板字段，支持播放列表按序号（`001 - ...`）与图集按发布日期/ID 分夹归档。
- **增量续下载与订阅同步**：自动维护 `--download-archive`（文本与 SQLite），支持在 `03 续下载` 批量增量检查更新。
- **下载队列与凭据支持**：支持浏览器 Cookies / `cookies.txt` / `gallery-dl.conf`、Pixiv OAuth 本地状态检测与快捷授权终端、进度条（确定态/流式不确定态）、即时中断进程树及完整日志文件查看。

## 运行依赖

StashMaid 不内置也不托管命令行下载器，请先在本机安装并加入 `PATH`（或在界面 `05 SYS` 中指定路径）：

- `yt-dlp` — 视频/音频/字幕与播放列表抓取
- `gallery-dl` — 图集、Pixiv Ugoira 与创作者主页批量抓取
- `ffmpeg` — 音视频混流、字幕内封与 Ugoira 转 MP4
- `deno` — `yt-dlp` 所需的 JS 运行时

## 测试与构建

环境要求：Go `1.27+`

```powershell
# 运行测试
go test ./...

# 编译检查
go build ./...

# 打包便携版 Windows 可执行文件（输出至 dist/windows-amd64/StashMaid.exe）
go run github.com/egoist/mygo/cmd/mygo@v0.10.0 build -skip-installer
```
