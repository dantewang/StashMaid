package model

import (
	"fmt"
	"sync"
)

type ViewID int

const (
	ViewCapture ViewID = iota
	ViewQueue
	ViewSync
	ViewPresets
	ViewSettings
)

type EngineKind string

const (
	EngineYTDLP     EngineKind = "yt-dlp"
	EngineGalleryDL EngineKind = "gallery-dl"
)

type TaskStatus string

const (
	TaskQueued  TaskStatus = "queued"
	TaskRunning TaskStatus = "running"
	TaskPaused  TaskStatus = "paused"
	TaskDone    TaskStatus = "done"
	TaskFailed  TaskStatus = "failed"
)

type CaptureState struct {
	URL           string
	Engine        EngineKind
	DualSupported bool
	SourceKey     string
	ActivePreset  string
	Modified      bool
	InlineOpen    bool
	HistoryOpen   bool

	// Incremental archive ("续下载")
	ArchiveEnabled bool
	ArchiveCount   int
	ArchiveScope   string // "source" | "global"
	PinToSync      bool

	// yt-dlp visual options
	YTFormat    string
	YTContainer string // "mkv" | "mp4" | "webm"
	SubMode     string // "embed" | "ext" | "off"
	SubLangs    map[string]bool
	EmbedThumb  bool
	EmbedMeta   bool
	SponsorBlk  bool

	// gallery-dl visual options
	GDLOrig   bool
	GDLUgoira bool
	GDLJSON   bool
	GDLSubdir bool
	GDLRange  string
	GDLFilter string

	// Naming templates
	YTTpl  string
	GDLTpl string

	// Network & auth overrides
	Cookies string
	Proxy   string
}

type TaskItem struct {
	ID       string
	Title    string
	URL      string
	Engine   EngineKind
	Status   TaskStatus
	Progress float64 // 0..100
	Speed    string
	ETA      string
	Batch    string
	OutDir   string
	Logs     []string
	ShowLogs bool
}

type SyncSource struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	URL        string `json:"url"`
	Engine     EngineKind `json:"engine"`
	SourceKey  string `json:"source_key"`
	Archived   int    `json:"archived"`
	LastSync   string `json:"last_sync"`
	TargetDir  string `json:"target_dir"`
	Checking   bool   `json:"-"`
	Updated    bool   `json:"-"`
}

type Preset struct {
	ID          string     `json:"id"`
	Name        string     `json:"name"`
	Subtitle    string     `json:"subtitle"`
	Engine      EngineKind `json:"engine"`
	Tags        []string   `json:"tags"`
	YTFormat    string     `json:"yt_format,omitempty"`
	YTContainer string     `json:"yt_container,omitempty"`
	SubMode     string     `json:"sub_mode,omitempty"`
	SubLangs    []string   `json:"sub_langs,omitempty"`
	EmbedThumb  bool       `json:"embed_thumb,omitempty"`
	EmbedMeta   bool       `json:"embed_meta,omitempty"`
	SponsorBlk  bool       `json:"sponsor_blk,omitempty"`
	GDLOrig     bool       `json:"gdl_orig,omitempty"`
	GDLUgoira   bool       `json:"gdl_ugoira,omitempty"`
	GDLJSON     bool       `json:"gdl_json,omitempty"`
	GDLSubdir   bool       `json:"gdl_subdir,omitempty"`
	Archive     bool       `json:"archive"`
}

type HistoryEntry struct {
	Title string `json:"title"`
	URL   string `json:"url"`
	Time  string `json:"time"`
}

type BinaryInfo struct {
	Name    string
	Path    string
	Version string
	Found   bool
}

type Settings struct {
	YTDLPPath      string `json:"yt_dlp_path"`
	GalleryDLPath  string `json:"gallery_dl_path"`
	FFmpegPath     string `json:"ffmpeg_path"`
	DenoPath       string `json:"deno_path"`
	DownloadDir    string `json:"download_dir"`
	ArchiveDir     string `json:"archive_dir"`
	DefaultCookies string `json:"default_cookies"`
	DefaultProxy   string `json:"default_proxy"`
	MaxConcurrent  int    `json:"max_concurrent"`
	CloseToTray    bool   `json:"close_to_tray"`
}

// Handlers connects UI interactions to backend services.
type Handlers struct {
	OnURLChanged    func(url string)
	OnExecute       func()
	OnToggleTask    func(id string)
	OnClearDone     func()
	OnOpenDir       func(dir string)
	OnSyncSource    func(id string)
	OnSyncAll       func()
	OnDetectBins    func()
	OnSaveSettings  func()
	BuildCLIPreview func(s *AppState) string
	BuildPathPreview func(s *AppState) string
}

type AppState struct {
	Mu sync.Mutex

	ActiveView       ViewID
	Capture          CaptureState
	Tasks            []*TaskItem
	Syncs            []*SyncSource
	Presets          []*Preset
	History          []HistoryEntry
	Binaries         map[string]BinaryInfo
	BinariesDetected bool
	Settings         Settings
	StatusMsg        string

	Handlers Handlers
}

func NewDefaultState() *AppState {
	presets := []*Preset{
		{
			ID: "p3", Name: "PIXIV 画师全原图", Subtitle: "ORIGINAL. UGOIRA->MP4. DELTA SYNC.",
			Engine: EngineGalleryDL, Tags: []string{"原图", "Ugoira->MP4", "续下载"},
			GDLOrig: true, GDLUgoira: true, GDLSubdir: true, Archive: true,
		},
		{
			ID: "p1", Name: "4K MKV 双语归档", Subtitle: "2160P AV1. EMBEDDED SUBS. ARCHIVE.",
			Engine: EngineYTDLP, Tags: []string{"2160P AV1", "MKV", "zh+en 内封"},
			YTFormat: "bestvideo[height<=2160]+bestaudio/best", YTContainer: "mkv",
			SubMode: "embed", SubLangs: []string{"zh-Hans", "en"}, EmbedThumb: true, EmbedMeta: true, Archive: true,
		},
		{
			ID: "p2", Name: "纯音频归档", Subtitle: "BESTAUDIO. EMBED THUMBNAIL & META.",
			Engine: EngineYTDLP, Tags: []string{"BestAudio", "封面", "元数据"},
			YTFormat: "bestaudio/best", YTContainer: "mp4",
			SubMode: "off", EmbedThumb: true, EmbedMeta: true, Archive: true,
		},
		{
			ID: "p4", Name: "X / 社媒备份", Subtitle: "MEDIA + JSON. GLOBAL SQLITE ARCHIVE.",
			Engine: EngineGalleryDL, Tags: []string{"媒体+JSON", "全局归档"},
			GDLOrig: true, GDLUgoira: true, GDLJSON: true, GDLSubdir: true, Archive: true,
		},
	}

	s := &AppState{
		ActiveView: ViewCapture,
		Capture: CaptureState{
			URL:            "https://www.pixiv.net/users/12345678",
			Engine:         EngineGalleryDL,
			DualSupported:  false,
			SourceKey:      "pixiv_user_12345678",
			ActivePreset:   "p3",
			ArchiveEnabled: true,
			ArchiveCount:   0,
			ArchiveScope:   "source",
			PinToSync:      true,
			YTFormat:       "bestvideo[height<=2160]+bestaudio/best",
			YTContainer:    "mkv",
			SubMode:        "embed",
			SubLangs:       map[string]bool{"zh-Hans": true, "en": true},
			EmbedThumb:     true,
			EmbedMeta:      true,
			GDLOrig:        true,
			GDLUgoira:      true,
			GDLSubdir:      true,
			YTTpl:          "%(uploader)s/%(upload_date)s - %(title)s [%(id)s].%(ext)s",
			GDLTpl:         "{category}/{user[name]}/{id}_p{num:>02}.{extension}",
			Cookies:        "chrome",
			Proxy:          "",
		},
		Presets: presets,
		Tasks: []*TaskItem{
			{
				ID: "demo-1", Title: "Pixiv · 画师 #12345678 (增量续下载)",
				URL: "https://www.pixiv.net/users/12345678", Engine: EngineGalleryDL,
				Status: TaskDone, Progress: 100, Speed: "-", ETA: "完成", Batch: "8/8 · 跳过 412 项",
				Logs: []string{"[gallery-dl] archive ready"},
			},
		},
		Syncs: []*SyncSource{
			{ID: "s1", Name: "Pixiv · 画师 #12345678", URL: "https://www.pixiv.net/users/12345678", Engine: EngineGalleryDL, SourceKey: "pixiv_user_12345678", Archived: 0, LastSync: "未同步", TargetDir: "pixiv"},
			{ID: "s2", Name: "YouTube · Kurzgesagt", URL: "https://www.youtube.com/@kurzgesagt", Engine: EngineYTDLP, SourceKey: "yt_kurzgesagt", Archived: 0, LastSync: "未同步", TargetDir: "YouTube"},
			{ID: "s3", Name: "X · @baboratory/media", URL: "https://x.com/baboratory/media", Engine: EngineGalleryDL, SourceKey: "x_baboratory", Archived: 0, LastSync: "未同步", TargetDir: "twitter"},
		},
		History: []HistoryEntry{
			{Title: "Pixiv · 画师 #12345678", URL: "https://www.pixiv.net/users/12345678", Time: "示例"},
			{Title: "X · @baboratory/media", URL: "https://x.com/baboratory/media", Time: "示例"},
			{Title: "YouTube · 示例视频", URL: "https://www.youtube.com/watch?v=dQw4w9WgXcQ", Time: "示例"},
		},
		Binaries: map[string]BinaryInfo{
			"yt-dlp":     {Name: "yt-dlp", Path: "yt-dlp", Version: "检测中..."},
			"gallery-dl": {Name: "gallery-dl", Path: "gallery-dl", Version: "检测中..."},
			"ffmpeg":     {Name: "ffmpeg", Path: "ffmpeg", Version: "检测中..."},
			"deno":       {Name: "deno", Path: "deno", Version: "检测中..."},
		},
		Settings: Settings{
			YTDLPPath:      "yt-dlp",
			GalleryDLPath:  "gallery-dl",
			FFmpegPath:     "ffmpeg",
			DenoPath:       "deno",
			DownloadDir:    `D:\Downloads\StashMaid`,
			ArchiveDir:     `D:\Downloads\StashMaid\.archives`,
			DefaultCookies: "chrome",
			DefaultProxy:   "",
			MaxConcurrent:  2,
			CloseToTray:    true,
		},
	}
	return s
}

func (s *AppState) ApplyPreset(id string) {
	for _, p := range s.Presets {
		if p.ID != id {
			continue
		}
		s.Capture.ActivePreset = p.ID
		s.Capture.Engine = p.Engine
		s.Capture.DualSupported = false
		s.Capture.Modified = false
		s.Capture.ArchiveEnabled = p.Archive
		if p.Engine == EngineYTDLP {
			if p.YTFormat != "" {
				s.Capture.YTFormat = p.YTFormat
			}
			if p.YTContainer != "" {
				s.Capture.YTContainer = p.YTContainer
			}
			if p.SubMode != "" {
				s.Capture.SubMode = p.SubMode
			}
			s.Capture.SubLangs = map[string]bool{}
			for _, l := range p.SubLangs {
				s.Capture.SubLangs[l] = true
			}
			s.Capture.EmbedThumb = p.EmbedThumb
			s.Capture.EmbedMeta = p.EmbedMeta
			s.Capture.SponsorBlk = p.SponsorBlk
		} else {
			s.Capture.GDLOrig = p.GDLOrig
			s.Capture.GDLUgoira = p.GDLUgoira
			s.Capture.GDLJSON = p.GDLJSON
			s.Capture.GDLSubdir = p.GDLSubdir
		}
		return
	}
}

func (s *AppState) ActivePresetName() string {
	for _, p := range s.Presets {
		if p.ID == s.Capture.ActivePreset {
			return p.Name
		}
	}
	return "自定义"
}

func (s *AppState) RunningCount() int {
	n := 0
	for _, t := range s.Tasks {
		if t.Status == TaskRunning || t.Status == TaskQueued {
			n++
		}
	}
	return n
}

func (s *AppState) HasEngine(eng EngineKind) bool {
	b, ok := s.Binaries[string(eng)]
	return ok && b.Found
}

func (s *AppState) BothEnginesMissing() bool {
	return s.BinariesDetected && !s.HasEngine(EngineYTDLP) && !s.HasEngine(EngineGalleryDL)
}

func FormatDeltaLabel(enabled bool, count int) string {
	if !enabled {
		return "↻ 全量抓取"
	}
	if count > 0 {
		return fmt.Sprintf("↻ 仅新增 · %d", count)
	}
	return "↻ 仅新增"
}
