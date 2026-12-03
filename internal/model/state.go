package model

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const (
	DefaultYTTpl               = "%(uploader)s/%(upload_date)s - %(title)s [%(id)s].%(ext)s"
	DefaultYTPlaylistTpl       = "%(playlist_title)s/%(playlist_index)03d - %(title)s [%(id)s].%(ext)s"
	DefaultYTAuthorPlaylistTpl = "%(uploader)s/%(playlist_title)s/%(playlist_index)03d - %(title)s [%(id)s].%(ext)s"
	DefaultYTSmartTpl          = "%(uploader)s/%(playlist_title&{}/|)s%(playlist_index&{:03d} - |)s%(title)s [%(id)s].%(ext)s"

	DefaultGDLTpl           = "{category}/{user[name]}/{id}_p{num:>02}.{extension}"
	DefaultGDLSubdirTpl     = "{category}/{user[name]}/{id} - {title}/{num:>02}.{extension}"
	DefaultGDLDateTpl       = "{category}/{user[name]}/{date:%Y-%m-%d}_{id}_p{num:>02}.{extension}"
	DefaultGDLDateSubdirTpl = "{category}/{user[name]}/{date:%Y-%m-%d}_{id} - {title}/{num:>02}.{extension}"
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
	IsPixiv       bool
	SourceKey     string
	ActivePreset  string
	Modified      bool
	InlineOpen    bool
	CLIOpen       bool
	HistoryOpen   bool

	// Incremental archive ("续下载")
	ArchiveEnabled bool
	ArchiveCount   int
	ArchiveScope   string // "source" | "global"
	PinToSync      bool

	// yt-dlp visual options
	YTFormat          string
	YTContainer       string // "mkv" | "mp4" | "webm"
	SubMode           string // "embed" | "ext" | "off"
	SubLangs          map[string]bool
	EmbedThumb        bool
	EmbedMeta         bool
	SponsorBlk        bool
	YTPlaylistMode    string // "" | "yes" | "no"
	YTPlaylistItems   string
	YTPlaylistReverse bool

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
	Cookies     string
	CookiesFile string
	Proxy       string
	ExtraArgs   string
}

type TaskItem struct {
	ID          string
	Title       string
	URL         string
	Engine      EngineKind
	Status      TaskStatus
	Progress    float64 // 0..100
	HasProgress bool
	StartedAt   time.Time
	Speed       string
	ETA         string
	Batch       string
	OutDir      string
	Logs        []string
	LogFile     string
	ShowLogs    bool
	AuthHint    string
	AuthAction  string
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
	EmbedThumb        bool       `json:"embed_thumb,omitempty"`
	EmbedMeta         bool       `json:"embed_meta,omitempty"`
	SponsorBlk        bool       `json:"sponsor_blk,omitempty"`
	YTPlaylistMode    string     `json:"yt_playlist_mode,omitempty"`
	YTPlaylistItems   string     `json:"yt_playlist_items,omitempty"`
	YTPlaylistReverse bool       `json:"yt_playlist_reverse,omitempty"`
	GDLOrig      bool       `json:"gdl_orig,omitempty"`
	GDLUgoira    bool       `json:"gdl_ugoira,omitempty"`
	GDLJSON      bool       `json:"gdl_json,omitempty"`
	GDLSubdir    bool       `json:"gdl_subdir,omitempty"`
	GDLRange     string     `json:"gdl_range,omitempty"`
	GDLFilter    string     `json:"gdl_filter,omitempty"`
	Archive      bool       `json:"archive"`
	ArchiveScope string     `json:"archive_scope,omitempty"`
	OutputTpl    string     `json:"output_tpl,omitempty"`
	ExtraArgs    string     `json:"extra_args,omitempty"`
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
	YTDLPPath           string `json:"yt_dlp_path"`
	GalleryDLPath       string `json:"gallery_dl_path"`
	FFmpegPath          string `json:"ffmpeg_path"`
	DenoPath            string `json:"deno_path"`
	DownloadDir         string `json:"download_dir"`
	ArchiveDir          string `json:"archive_dir"`
	DefaultCookies      string `json:"default_cookies"`
	DefaultCookiesFile  string `json:"default_cookies_file,omitempty"`
	GalleryDLConfigPath string `json:"gallery_dl_config_path,omitempty"`
	DefaultProxy        string `json:"default_proxy"`
	MaxConcurrent       int    `json:"max_concurrent"`
	CloseToTray         bool   `json:"close_to_tray"`
}

// Handlers connects UI interactions to backend services.
type Handlers struct {
	OnURLChanged     func(url string)
	OnExecute        func()
	OnToggleTask     func(id string)
	OnClearDone      func()
	OnOpenDir        func(dir string)
	OnOpenFile       func(path string)
	OnPickDir        func(title string, current string, onPicked func(string))
	OnPickFile       func(title string, current string, onPicked func(string))
	OnSyncSource     func(id string)
	OnSyncAll        func()
	OnDetectBins     func()
	OnSaveSettings   func()
	OnPresetsChanged func()
	OnPixivOAuth     func()
	OnGalleryDLOAuth func(site string)
	OnCheckPixivAuth func()
	BuildCLIPreview  func(s *AppState) string
	BuildPathPreview func(s *AppState) string
}

type PresetEditorState struct {
	Open      bool
	EditingID string
	Name      string
	Subtitle  string
	Engine    EngineKind

	YTFormat          string
	YTContainer       string
	SubMode           string
	SubLangs          map[string]bool
	EmbedThumb        bool
	EmbedMeta         bool
	SponsorBlk        bool
	YTPlaylistMode    string
	YTPlaylistItems   string
	YTPlaylistReverse bool

	GDLOrig   bool
	GDLUgoira bool
	GDLJSON   bool
	GDLSubdir bool
	GDLRange  string
	GDLFilter string

	Archive      bool
	ArchiveScope string
	OutputTpl    string
	ExtraArgs    string

	ConfirmDelete bool
	ErrorMsg      string
}

type AppState struct {
	Mu sync.Mutex

	ActiveView       ViewID
	Capture          CaptureState
	PresetEditor     PresetEditorState
	Tasks            []*TaskItem
	Syncs            []*SyncSource
	Presets          []*Preset
	SeededPresets    []string
	History          []HistoryEntry
	Binaries         map[string]BinaryInfo
	BinariesDetected bool
	PixivAuthOK      bool
	CookiesSummary   string
	OAuthSite        string
	Settings         Settings
	StatusMsg        string

	Handlers Handlers
}

func DefaultPresets() []*Preset {
	return []*Preset{
		{
			ID: "p3", Name: "PIXIV 画师全原图", Subtitle: "ORIGINAL. UGOIRA->MP4. DELTA SYNC.",
			Engine: EngineGalleryDL, Tags: []string{"原图", "Ugoira->MP4", "续下载"},
			GDLOrig: true, GDLUgoira: true, GDLSubdir: true, Archive: true, ArchiveScope: "source",
		},
		{
			ID: "p1", Name: "4K MKV 双语归档", Subtitle: "2160P AV1. EMBEDDED SUBS. ARCHIVE.",
			Engine: EngineYTDLP, Tags: []string{"2160P AV1", "MKV", "zh+en 内封"},
			YTFormat: "bestvideo[height<=2160]+bestaudio/best", YTContainer: "mkv",
			SubMode: "embed", SubLangs: []string{"zh-Hans", "en"}, EmbedThumb: true, EmbedMeta: true, Archive: true, ArchiveScope: "source",
		},
		{
			ID: "p2", Name: "纯音频归档", Subtitle: "BESTAUDIO. EMBED THUMBNAIL & META.",
			Engine: EngineYTDLP, Tags: []string{"BestAudio", "封面", "元数据"},
			YTFormat: "bestaudio/best", YTContainer: "mp4",
			SubMode: "off", EmbedThumb: true, EmbedMeta: true, Archive: true, ArchiveScope: "source",
		},
		{
			ID: "p4", Name: "X / 社媒备份", Subtitle: "MEDIA + JSON. GLOBAL SQLITE ARCHIVE.",
			Engine: EngineGalleryDL, Tags: []string{"媒体+JSON", "全局归档"},
			GDLOrig: true, GDLUgoira: true, GDLJSON: true, GDLSubdir: true, Archive: true, ArchiveScope: "global",
		},
		{
			ID: "p5", Name: "播放列表按序归档", Subtitle: "PLAYLIST ORDER. 001-NNN. SUBFOLDER. DELTA SYNC.",
			Engine: EngineYTDLP, Tags: []string{"播放列表", "001按序", "2160P AV1", "MKV", "续下载"},
			YTFormat: "bestvideo[height<=2160]+bestaudio/best", YTContainer: "mkv",
			SubMode: "embed", SubLangs: []string{"zh-Hans", "en"}, EmbedThumb: true, EmbedMeta: true,
			YTPlaylistMode: "yes", Archive: true, ArchiveScope: "source", OutputTpl: DefaultYTPlaylistTpl,
		},
	}
}

func NewDefaultState() *AppState {
	presets := DefaultPresets()
	seeded := make([]string, 0, len(presets))
	for _, p := range presets {
		seeded = append(seeded, p.ID)
	}

	downloadDir := filepath.Join(".", "Downloads", "StashMaid")
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		downloadDir = filepath.Join(home, "Downloads", "StashMaid")
	}
	archiveDir := filepath.Join(downloadDir, ".archives")

	s := &AppState{
		ActiveView: ViewCapture,
		Capture: CaptureState{
			URL:            "",
			Engine:         EngineYTDLP,
			DualSupported:  false,
			SourceKey:      "",
			ActivePreset:   "p1",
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
			YTTpl:          DefaultYTTpl,
			GDLTpl:         DefaultGDLTpl,
			Cookies:        "chrome",
			Proxy:          "",
		},
		Presets:       presets,
		SeededPresets: seeded,
		Tasks:         []*TaskItem{},
		Syncs:         []*SyncSource{},
		History:       []HistoryEntry{},
		OAuthSite:     "pixiv",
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
			DownloadDir:    downloadDir,
			ArchiveDir:     archiveDir,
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
		if p.ArchiveScope != "" {
			s.Capture.ArchiveScope = p.ArchiveScope
		} else {
			s.Capture.ArchiveScope = "source"
		}
		s.Capture.ExtraArgs = p.ExtraArgs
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
			s.Capture.YTPlaylistMode = p.YTPlaylistMode
			s.Capture.YTPlaylistItems = p.YTPlaylistItems
			s.Capture.YTPlaylistReverse = p.YTPlaylistReverse
			if strings.TrimSpace(p.OutputTpl) != "" {
				s.Capture.YTTpl = p.OutputTpl
			} else {
				s.Capture.YTTpl = DefaultYTTpl
			}
		} else {
			s.Capture.GDLOrig = p.GDLOrig
			s.Capture.GDLUgoira = p.GDLUgoira
			s.Capture.GDLJSON = p.GDLJSON
			s.Capture.GDLSubdir = p.GDLSubdir
			s.Capture.GDLRange = p.GDLRange
			s.Capture.GDLFilter = p.GDLFilter
			if strings.TrimSpace(p.OutputTpl) != "" {
				s.Capture.GDLTpl = p.OutputTpl
			} else {
				s.Capture.GDLTpl = DefaultGDLTpl
			}
		}
		return
	}
}

func (s *AppState) FirstPresetForEngine(eng EngineKind) string {
	for _, p := range s.Presets {
		if p.Engine == eng {
			return p.ID
		}
	}
	if len(s.Presets) > 0 {
		return s.Presets[0].ID
	}
	return ""
}

func (s *AppState) FirstPlaylistPreset() string {
	for _, p := range s.Presets {
		if p.ID == "p5" {
			return p.ID
		}
	}
	for _, p := range s.Presets {
		if p.Engine == EngineYTDLP && (strings.Contains(p.OutputTpl, "playlist_index") || p.YTPlaylistMode == "yes") {
			return p.ID
		}
	}
	return s.FirstPresetForEngine(EngineYTDLP)
}

func DerivePresetMeta(p *Preset) (string, []string) {
	var tags []string
	var parts []string

	if p.Engine == EngineYTDLP {
		isPlaylist := strings.Contains(p.OutputTpl, "playlist_index") || p.YTPlaylistMode == "yes"
		if isPlaylist {
			tags = append(tags, "播放列表", "001按序")
			parts = append(parts, "PLAYLIST ORDER")
		} else if p.YTPlaylistMode == "no" {
			tags = append(tags, "仅单视频")
		}
		if p.YTPlaylistReverse {
			tags = append(tags, "倒序")
		}

		qTag := "CUSTOM"
		switch p.YTFormat {
		case "bestvideo[height<=2160]+bestaudio/best":
			qTag = "2160P AV1"
		case "bestvideo[height<=1080][vcodec^=avc]+bestaudio/best[height<=1080]":
			qTag = "1080P60"
		case "bestvideo[height<=720]+bestaudio/best[height<=720]":
			qTag = "720P"
		case "bestaudio/best":
			qTag = "BestAudio"
		}
		tags = append(tags, qTag)
		parts = append(parts, strings.ToUpper(qTag))

		if p.YTFormat != "bestaudio/best" && p.YTContainer != "" {
			cnt := strings.ToUpper(p.YTContainer)
			tags = append(tags, cnt)
			parts = append(parts, cnt)
		}
		if p.SubMode != "" && p.SubMode != "off" && len(p.SubLangs) > 0 {
			modeLbl := "内封"
			if p.SubMode == "ext" {
				modeLbl = "外挂"
			}
			tags = append(tags, strings.Join(p.SubLangs, "+")+" "+modeLbl)
			parts = append(parts, "SUBS")
		} else if p.EmbedThumb || p.EmbedMeta {
			if p.EmbedThumb {
				tags = append(tags, "封面")
			}
			if p.EmbedMeta {
				tags = append(tags, "元数据")
			}
			parts = append(parts, "META")
		}
		if p.SponsorBlk {
			tags = append(tags, "去赞助")
		}
	} else {
		if p.GDLOrig {
			tags = append(tags, "原图")
			parts = append(parts, "ORIGINAL")
		}
		if p.GDLUgoira {
			tags = append(tags, "Ugoira->MP4")
			parts = append(parts, "UGOIRA->MP4")
		}
		if p.GDLJSON {
			tags = append(tags, "JSON")
			parts = append(parts, "JSON")
		}
		if p.GDLSubdir {
			tags = append(tags, "分夹")
		}
		if strings.TrimSpace(p.GDLRange) != "" {
			tags = append(tags, "范围:"+strings.TrimSpace(p.GDLRange))
		}
	}

	if p.Archive {
		if p.ArchiveScope == "global" {
			tags = append(tags, "全局归档")
			parts = append(parts, "GLOBAL ARCHIVE")
		} else {
			tags = append(tags, "续下载")
			parts = append(parts, "DELTA SYNC")
		}
	}
	if strings.TrimSpace(p.ExtraArgs) != "" {
		tags = append(tags, "+CLI")
	}

	sub := strings.TrimSpace(p.Subtitle)
	if sub == "" {
		if len(parts) > 0 {
			sub = strings.Join(parts, ". ") + "."
		} else {
			sub = strings.ToUpper(string(p.Engine)) + " CUSTOM PROFILE."
		}
	}
	return sub, tags
}

func (s *AppState) StartNewPreset() {
	s.PresetEditor = PresetEditorState{
		Open:         true,
		Engine:       EngineYTDLP,
		YTFormat:     "bestvideo[height<=2160]+bestaudio/best",
		YTContainer:  "mkv",
		SubMode:      "embed",
		SubLangs:     map[string]bool{"zh-Hans": true, "en": true},
		EmbedThumb:   true,
		EmbedMeta:    true,
		GDLOrig:      true,
		GDLUgoira:    true,
		GDLSubdir:    true,
		Archive:      true,
		ArchiveScope: "source",
	}
}

func (s *AppState) StartNewPresetFromCapture() {
	langs := map[string]bool{}
	for k, v := range s.Capture.SubLangs {
		if v {
			langs[k] = true
		}
	}
	tpl := ""
	if s.Capture.Engine == EngineYTDLP {
		if strings.TrimSpace(s.Capture.YTTpl) != "" && s.Capture.YTTpl != DefaultYTTpl {
			tpl = s.Capture.YTTpl
		}
	} else {
		if strings.TrimSpace(s.Capture.GDLTpl) != "" && s.Capture.GDLTpl != DefaultGDLTpl {
			tpl = s.Capture.GDLTpl
		}
	}
	scope := s.Capture.ArchiveScope
	if scope == "" {
		scope = "source"
	}
	s.PresetEditor = PresetEditorState{
		Open:         true,
		Name:         s.ActivePresetName() + " (副本)",
		Engine:       s.Capture.Engine,
		YTFormat:     s.Capture.YTFormat,
		YTContainer:  s.Capture.YTContainer,
		SubMode:      s.Capture.SubMode,
		SubLangs:     langs,
		EmbedThumb:        s.Capture.EmbedThumb,
		EmbedMeta:         s.Capture.EmbedMeta,
		SponsorBlk:        s.Capture.SponsorBlk,
		YTPlaylistMode:    s.Capture.YTPlaylistMode,
		YTPlaylistItems:   s.Capture.YTPlaylistItems,
		YTPlaylistReverse: s.Capture.YTPlaylistReverse,
		GDLOrig:      s.Capture.GDLOrig,
		GDLUgoira:    s.Capture.GDLUgoira,
		GDLJSON:      s.Capture.GDLJSON,
		GDLSubdir:    s.Capture.GDLSubdir,
		GDLRange:     s.Capture.GDLRange,
		GDLFilter:    s.Capture.GDLFilter,
		Archive:      s.Capture.ArchiveEnabled,
		ArchiveScope: scope,
		OutputTpl:    tpl,
		ExtraArgs:    s.Capture.ExtraArgs,
	}
	s.ActiveView = ViewPresets
}

func (s *AppState) StartEditPreset(p *Preset) {
	if p == nil {
		return
	}
	langs := map[string]bool{}
	for _, l := range p.SubLangs {
		langs[l] = true
	}
	ytFmt := p.YTFormat
	if ytFmt == "" {
		ytFmt = "bestvideo[height<=2160]+bestaudio/best"
	}
	ytCnt := p.YTContainer
	if ytCnt == "" {
		ytCnt = "mkv"
	}
	subMode := p.SubMode
	if subMode == "" {
		subMode = "off"
	}
	scope := p.ArchiveScope
	if scope == "" {
		scope = "source"
	}
	s.PresetEditor = PresetEditorState{
		Open:         true,
		EditingID:    p.ID,
		Name:         p.Name,
		Subtitle:     p.Subtitle,
		Engine:       p.Engine,
		YTFormat:     ytFmt,
		YTContainer:  ytCnt,
		SubMode:      subMode,
		SubLangs:     langs,
		EmbedThumb:        p.EmbedThumb,
		EmbedMeta:         p.EmbedMeta,
		SponsorBlk:        p.SponsorBlk,
		YTPlaylistMode:    p.YTPlaylistMode,
		YTPlaylistItems:   p.YTPlaylistItems,
		YTPlaylistReverse: p.YTPlaylistReverse,
		GDLOrig:      p.GDLOrig,
		GDLUgoira:    p.GDLUgoira,
		GDLJSON:      p.GDLJSON,
		GDLSubdir:    p.GDLSubdir,
		GDLRange:     p.GDLRange,
		GDLFilter:    p.GDLFilter,
		Archive:      p.Archive,
		ArchiveScope: scope,
		OutputTpl:    p.OutputTpl,
		ExtraArgs:    p.ExtraArgs,
	}
}

func (s *AppState) SavePresetEditor() bool {
	ed := &s.PresetEditor
	name := strings.TrimSpace(ed.Name)
	if name == "" {
		ed.ErrorMsg = "请输入预设名称"
		return false
	}

	var langs []string
	for _, code := range []string{"zh-Hans", "zh-Hant", "en", "ja", "auto"} {
		if ed.SubLangs[code] {
			langs = append(langs, code)
		}
	}

	scope := ed.ArchiveScope
	if scope == "" {
		scope = "source"
	}

	p := &Preset{
		ID:           ed.EditingID,
		Name:         name,
		Subtitle:     strings.TrimSpace(ed.Subtitle),
		Engine:       ed.Engine,
		YTFormat:     ed.YTFormat,
		YTContainer:  ed.YTContainer,
		SubMode:      ed.SubMode,
		SubLangs:     langs,
		EmbedThumb:        ed.EmbedThumb,
		EmbedMeta:         ed.EmbedMeta,
		SponsorBlk:        ed.SponsorBlk,
		YTPlaylistMode:    ed.YTPlaylistMode,
		YTPlaylistItems:   strings.TrimSpace(ed.YTPlaylistItems),
		YTPlaylistReverse: ed.YTPlaylistReverse,
		GDLOrig:      ed.GDLOrig,
		GDLUgoira:    ed.GDLUgoira,
		GDLJSON:      ed.GDLJSON,
		GDLSubdir:    ed.GDLSubdir,
		GDLRange:     strings.TrimSpace(ed.GDLRange),
		GDLFilter:    strings.TrimSpace(ed.GDLFilter),
		Archive:      ed.Archive,
		ArchiveScope: scope,
		OutputTpl:    strings.TrimSpace(ed.OutputTpl),
		ExtraArgs:    strings.TrimSpace(ed.ExtraArgs),
	}
	if p.ID == "" {
		p.ID = fmt.Sprintf("p-%d", time.Now().UnixNano())
	}
	p.Subtitle, p.Tags = DerivePresetMeta(p)

	replaced := false
	for i, existing := range s.Presets {
		if existing.ID == p.ID {
			s.Presets[i] = p
			replaced = true
			break
		}
	}
	if !replaced {
		s.Presets = append(s.Presets, p)
	}

	s.PresetEditor = PresetEditorState{}
	if s.Capture.ActivePreset == p.ID || len(s.Presets) == 1 {
		s.ApplyPreset(p.ID)
	}
	if s.Handlers.OnPresetsChanged != nil {
		s.Handlers.OnPresetsChanged()
	}
	return true
}

func (s *AppState) DeleteEditingPreset() bool {
	if len(s.Presets) <= 1 {
		s.PresetEditor.ErrorMsg = "至少保留 1 个预设"
		s.PresetEditor.ConfirmDelete = false
		return false
	}
	targetID := s.PresetEditor.EditingID
	kept := make([]*Preset, 0, len(s.Presets))
	for _, p := range s.Presets {
		if p.ID != targetID {
			kept = append(kept, p)
		}
	}
	s.Presets = kept
	s.PresetEditor = PresetEditorState{}
	if s.Capture.ActivePreset == targetID && len(s.Presets) > 0 {
		s.ApplyPreset(s.Presets[0].ID)
	}
	if s.Handlers.OnPresetsChanged != nil {
		s.Handlers.OnPresetsChanged()
	}
	return true
}

func (s *AppState) RestoreDefaultPresets() {
	defaults := DefaultPresets()
	defByID := make(map[string]*Preset, len(defaults))
	for _, d := range defaults {
		defByID[d.ID] = d
	}

	seen := map[string]bool{}
	var custom []*Preset
	for _, p := range s.Presets {
		if _, isDefault := defByID[p.ID]; isDefault {
			seen[p.ID] = true
		} else {
			custom = append(custom, p)
		}
	}
	_ = seen

	merged := make([]*Preset, 0, len(defaults)+len(custom))
	merged = append(merged, defaults...)
	merged = append(merged, custom...)
	s.Presets = merged
	seededSet := make(map[string]bool, len(s.SeededPresets))
	for _, id := range s.SeededPresets {
		seededSet[id] = true
	}
	for _, d := range defaults {
		if !seededSet[d.ID] {
			s.SeededPresets = append(s.SeededPresets, d.ID)
			seededSet[d.ID] = true
		}
	}
	s.PresetEditor = PresetEditorState{}

	if len(s.Presets) > 0 {
		found := false
		for _, p := range s.Presets {
			if p.ID == s.Capture.ActivePreset {
				found = true
				break
			}
		}
		if found {
			s.ApplyPreset(s.Capture.ActivePreset)
		} else {
			s.ApplyPreset(s.Presets[0].ID)
		}
	}
	if s.Handlers.OnPresetsChanged != nil {
		s.Handlers.OnPresetsChanged()
	}
}

func (s *AppState) MergeMissingDefaultPresets() bool {
	existing := make(map[string]bool, len(s.Presets))
	for _, p := range s.Presets {
		existing[p.ID] = true
	}
	seeded := make(map[string]bool, len(s.SeededPresets))
	for _, id := range s.SeededPresets {
		seeded[id] = true
	}

	changed := false
	for _, d := range DefaultPresets() {
		if !existing[d.ID] && !seeded[d.ID] {
			s.Presets = append(s.Presets, d)
			existing[d.ID] = true
			changed = true
		}
		if !seeded[d.ID] {
			s.SeededPresets = append(s.SeededPresets, d.ID)
			seeded[d.ID] = true
			changed = true
		}
	}
	return changed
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

func (s *AppState) ClearDoneTasks() {
	kept := make([]*TaskItem, 0, len(s.Tasks))
	for _, t := range s.Tasks {
		if t.Status == TaskDone {
			if t.LogFile != "" {
				_ = os.Remove(t.LogFile)
			}
			continue
		}
		kept = append(kept, t)
	}
	s.Tasks = kept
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
