package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"stashmaid/internal/engine"
	"stashmaid/internal/model"
	"stashmaid/internal/storage"
	"stashmaid/internal/ui"
	"strings"
	"sync"
	"testing"
	"time"

	mui "github.com/egoist/mygo/ui"
)

type fakeInvocationRecord struct {
	Args        []string `json:"args"`
	PythonUTF8  string   `json:"python_utf8"`
	PythonIOEnc string   `json:"python_io_enc"`
	ConfigPath  string   `json:"config_path"`
	ConfigRaw   string   `json:"config_raw"`
}

func TestMain(m *testing.M) {
	if os.Getenv("STASHMAID_FAKE_CLI") == "1" {
		os.Exit(runFakeCLI())
	}
	os.Exit(m.Run())
}

func runFakeCLI() int {
	rec := fakeInvocationRecord{
		Args:        os.Args[1:],
		PythonUTF8:  os.Getenv("PYTHONUTF8"),
		PythonIOEnc: os.Getenv("PYTHONIOENCODING"),
	}
	for i := 0; i < len(os.Args)-1; i++ {
		if os.Args[i] == "--config-json" || os.Args[i] == "--config" || os.Args[i] == "-c" {
			rec.ConfigPath = os.Args[i+1]
			if raw, err := os.ReadFile(rec.ConfigPath); err == nil {
				rec.ConfigRaw = string(raw)
			}
			break
		}
	}
	if recPath := os.Getenv("STASHMAID_FAKE_RECORD"); recPath != "" {
		if data, err := json.Marshal(rec); err == nil {
			_ = os.WriteFile(recPath, data, 0o644)
		}
	}

	joined := strings.Join(os.Args[1:], " ")
	for _, a := range os.Args[1:] {
		if a == "--version" {
			fmt.Println("2026.11.23")
			return 0
		}
	}

	switch {
	case strings.Contains(joined, "401001"):
		fmt.Fprintln(os.Stderr, "[pixiv][error] AuthenticationError: Run 'gallery-dl oauth:pixiv' to get a refresh token")
		return 1
	case strings.Contains(joined, "dpapilock1"):
		fmt.Fprintln(os.Stderr, "ERROR: Could not copy Chrome cookie database")
		fmt.Fprintln(os.Stderr, "Failed to decrypt with DPAPI")
		return 1
	case strings.Contains(joined, "200200"):
		for i := 1; i <= 8; i++ {
			fmt.Printf("pixiv/画师/%03d - 春日樱花_%d.png\n", i, i)
		}
		fmt.Println("# pixiv/画师/009 - 跳过已存在.png")
		fmt.Println("pixiv/画师/010 - 春日樱花.png")
		return 0
	case strings.Contains(joined, "hangcancel"):
		fmt.Println("[download]  15.0% of 100.00MiB at 10.00MiB/s ETA 00:08")
		time.Sleep(30 * time.Second)
		return 0
	default:
		fmt.Println("done")
		return 0
	}
}

type e2eHarness struct {
	state      *model.AppState
	tester     *mui.Tester
	recPath    string
	exePath    string
	uiMu       sync.Mutex
	pendingUI  []func()
	mu         sync.Mutex
	oauthCalls [][2]string
}

func newE2EApp(t *testing.T) *e2eHarness {
	t.Helper()
	dir := t.TempDir()
	dlDir := filepath.Join(dir, "downloads")
	archDir := filepath.Join(dir, "archives")
	cfgPath := filepath.Join(dir, "config.json")
	recPath := filepath.Join(dir, "fake_record.json")

	exe, err := os.Executable()
	if err != nil {
		t.Fatalf("os.Executable failed: %v", err)
	}

	t.Setenv("STASHMAID_FAKE_CLI", "1")
	t.Setenv("STASHMAID_FAKE_RECORD", recPath)

	state := model.NewDefaultState()
	state.Settings.YTDLPPath = exe
	state.Settings.GalleryDLPath = exe
	state.Settings.DownloadDir = dlDir
	state.Settings.ArchiveDir = archDir
	state.Settings.DefaultCookies = "firefox"
	state.Capture.Cookies = "firefox"
	state.BinariesDetected = true
	state.Binaries["yt-dlp"] = model.BinaryInfo{Name: "yt-dlp", Path: exe, Version: "2026.11.23", Found: true}
	state.Binaries["gallery-dl"] = model.BinaryInfo{Name: "gallery-dl", Path: exe, Version: "1.32.21", Found: true}

	h := &e2eHarness{
		state:   state,
		recPath: recPath,
		exePath: exe,
	}

	updateUI := func(fn func()) {
		h.uiMu.Lock()
		h.pendingUI = append(h.pendingUI, fn)
		h.uiMu.Unlock()
	}
	saveCfg := func() {
		_ = storage.Save(cfgPath, state)
	}
	runner := engine.NewRunner(state, updateUI, saveCfg)

	wireHandlers(state, runner, appDeps{
		updateUI: updateUI,
		saveCfg:  saveCfg,
		openDir:  func(string) {},
		openFile: func(string) {},
		launchOAuth: func(bin, site string) error {
			h.mu.Lock()
			h.oauthCalls = append(h.oauthCalls, [2]string{bin, site})
			h.mu.Unlock()
			return nil
		},
	})

	h.tester = mui.NewTester(func(c *mui.Context) {
		ui.RenderApp(c, state)
	}, 1280, 840)

	t.Cleanup(func() {
		h.drainUI()
		tasks := append([]*model.TaskItem{}, state.Tasks...)
		for _, task := range tasks {
			runner.Cancel(task.ID)
			if task.LogFile != "" {
				_ = os.Remove(task.LogFile)
			}
		}
	})

	return h
}

func (h *e2eHarness) drainUI() {
	for {
		h.uiMu.Lock()
		batch := h.pendingUI
		h.pendingUI = nil
		h.uiMu.Unlock()
		if len(batch) == 0 {
			return
		}
		for _, fn := range batch {
			fn()
		}
	}
}

func (h *e2eHarness) frame() {
	h.drainUI()
	h.tester.Frame()
	h.drainUI()
}

func (h *e2eHarness) waitTaskStatus(t *testing.T, id string, want ...model.TaskStatus) *model.TaskItem {
	t.Helper()
	deadline := time.Now().Add(8 * time.Second)
	for time.Now().Before(deadline) {
		h.drainUI()
		for _, task := range h.state.Tasks {
			if task.ID == id {
				for _, w := range want {
					if task.Status == w {
						return task
					}
				}
			}
		}
		time.Sleep(25 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for task %s to reach %v", id, want)
	return nil
}

func (h *e2eHarness) readRecord(t *testing.T) fakeInvocationRecord {
	t.Helper()
	raw, err := os.ReadFile(h.recPath)
	if err != nil {
		t.Fatalf("read fake invocation record: %v", err)
	}
	var rec fakeInvocationRecord
	if err := json.Unmarshal(raw, &rec); err != nil {
		t.Fatalf("unmarshal fake invocation record: %v", err)
	}
	return rec
}

func TestE2ECookiesInspectionAndDomainHint(t *testing.T) {
	h := newE2EApp(t)
	cookiePath := filepath.Join(t.TempDir(), "cookies.txt")
	body := strings.Join([]string{
		"# Netscape HTTP Cookie File",
		".youtube.com\tTRUE\t/\tTRUE\t1893456000\tSID\tabc",
		"#HttpOnly_.x.com\tTRUE\t/\tTRUE\t1893456000\tauth_token\txyz",
	}, "\n")
	if err := os.WriteFile(cookiePath, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}

	h.state.ActiveView = model.ViewSettings
	h.state.Settings.DefaultCookies = "file"
	h.state.Settings.DefaultCookiesFile = cookiePath
	h.state.Handlers.OnSaveSettings()
	h.tester.Frame()

	if !strings.Contains(h.state.CookiesSummary, "已加载 2 条") {
		t.Fatalf("expected CookiesSummary populated after save, got %q", h.state.CookiesSummary)
	}
	h.tester.Scroll(640, 420, 0, 450)
	h.tester.Frame()
	if !h.tester.HasText("已加载 2 条") {
		t.Fatalf("expected Settings UI to render loaded cookies summary")
	}

	h.state.ActiveView = model.ViewCapture
	h.state.Capture.URL = "https://vimeo.com/12345"
	h.state.Handlers.OnURLChanged(h.state.Capture.URL)
	if !strings.Contains(h.state.StatusMsg, "未包含该站点域名") {
		t.Fatalf("expected non-blocking cookies domain hint, got StatusMsg=%q", h.state.StatusMsg)
	}

	h.state.StatusMsg = ""
	h.state.Capture.URL = "https://www.youtube.com/watch?v=dQw4w9WgXcQ"
	h.state.Handlers.OnURLChanged(h.state.Capture.URL)
	if strings.Contains(h.state.StatusMsg, "未包含该站点域名") {
		t.Fatalf("did not expect domain mismatch warning for youtube.com, got %q", h.state.StatusMsg)
	}
}

func TestE2EPixivOAuthFailureAndRecovery(t *testing.T) {
	h := newE2EApp(t)
	h.state.Capture.URL = "https://www.pixiv.net/users/401001"
	h.state.Handlers.OnURLChanged(h.state.Capture.URL)
	h.state.Handlers.OnExecute()

	if len(h.state.Tasks) != 1 {
		t.Fatalf("expected 1 enqueued task, got %d", len(h.state.Tasks))
	}
	task := h.waitTaskStatus(t, h.state.Tasks[0].ID, model.TaskFailed)

	rec := h.readRecord(t)
	if rec.PythonUTF8 != "1" {
		t.Fatalf("expected PYTHONUTF8=1 in child env, got %q", rec.PythonUTF8)
	}
	if rec.ConfigPath == "" || rec.ConfigRaw == "" {
		t.Fatalf("expected gallery-dl temp config to be passed and readable during child run, got %+v", rec)
	}
	if _, err := os.Stat(rec.ConfigPath); !os.IsNotExist(err) {
		t.Fatalf("expected temporary gallery-dl config %q to be cleaned up after exit", rec.ConfigPath)
	}

	h.tester.Frame()
	if !h.tester.HasText("AUTH") || !h.tester.HasText("启动 oauth:pixiv ↗") {
		t.Fatalf("expected queue UI to render AUTH strip and oauth:pixiv button (hint=%q action=%q)", task.AuthHint, task.AuthAction)
	}
	if err := h.tester.Click("启动 oauth:pixiv ↗"); err != nil {
		t.Fatalf("click oauth recovery button: %v", err)
	}

	h.mu.Lock()
	calls := append([][2]string{}, h.oauthCalls...)
	h.mu.Unlock()
	if len(calls) != 1 || calls[0][0] != h.exePath || calls[0][1] != "pixiv" {
		t.Fatalf("expected OAuth launcher called with (%q, pixiv), got %+v", h.exePath, calls)
	}
}

func TestE2EChromeDPAPIFailureNavigatesToSettings(t *testing.T) {
	h := newE2EApp(t)
	h.state.Capture.URL = "https://www.youtube.com/watch?v=dpapilock1"
	h.state.Handlers.OnURLChanged(h.state.Capture.URL)
	h.state.Handlers.OnExecute()

	if len(h.state.Tasks) != 1 {
		t.Fatalf("expected 1 task, got %d", len(h.state.Tasks))
	}
	h.waitTaskStatus(t, h.state.Tasks[0].ID, model.TaskFailed)

	h.tester.Frame()
	if !h.tester.HasText("前往 05 SYS ↗") {
		t.Fatalf("expected queue UI to render settings navigation recovery button")
	}
	if err := h.tester.Click("前往 05 SYS ↗"); err != nil {
		t.Fatalf("click settings recovery button: %v", err)
	}
	h.tester.Frame()

	if h.state.ActiveView != model.ViewSettings {
		t.Fatalf("expected ActiveView=ViewSettings after clicking recovery button, got %v", h.state.ActiveView)
	}
	h.tester.Scroll(640, 420, 0, 450)
	h.tester.Frame()
	if !h.tester.HasText("登录与凭据") {
		t.Fatalf("expected ViewSettings to render 登录与凭据 card")
	}
}

func TestE2EStreamingChineseAndLogCleanup(t *testing.T) {
	h := newE2EApp(t)
	h.state.Capture.URL = "https://www.pixiv.net/users/200200"
	h.state.Handlers.OnURLChanged(h.state.Capture.URL)
	h.state.Handlers.OnExecute()

	if len(h.state.Tasks) != 1 {
		t.Fatalf("expected 1 task, got %d", len(h.state.Tasks))
	}
	task := h.waitTaskStatus(t, h.state.Tasks[0].ID, model.TaskDone)

	logBytes, err := os.ReadFile(task.LogFile)
	if err != nil {
		t.Fatalf("expected log file on disk: %v", err)
	}
	logStr := string(logBytes)
	if !strings.Contains(logStr, "春日樱花.png") || strings.Contains(logStr, "??") {
		t.Fatalf("expected UTF-8 Chinese filenames preserved in log file, got:\n%s", logStr)
	}

	h.tester.Frame()
	if err := h.tester.Click("清除已完成"); err != nil {
		t.Fatalf("click 清除已完成: %v", err)
	}
	if len(h.state.Tasks) != 0 {
		t.Fatalf("expected queue cleared, got %d tasks", len(h.state.Tasks))
	}
	if _, err := os.Stat(task.LogFile); !os.IsNotExist(err) {
		t.Fatalf("expected done task log file %q deleted on clear", task.LogFile)
	}
}

func TestE2ECancelRunningTask(t *testing.T) {
	h := newE2EApp(t)
	h.state.Capture.URL = "https://www.youtube.com/watch?v=hangcancel"
	h.state.Handlers.OnURLChanged(h.state.Capture.URL)
	h.state.Handlers.OnExecute()

	if len(h.state.Tasks) != 1 {
		t.Fatalf("expected 1 task, got %d", len(h.state.Tasks))
	}
	task := h.waitTaskStatus(t, h.state.Tasks[0].ID, model.TaskRunning)

	h.tester.Frame()
	if err := h.tester.Click("暂停任务"); err != nil {
		t.Fatalf("click 暂停任务: %v", err)
	}

	h.waitTaskStatus(t, task.ID, model.TaskPaused)
}
