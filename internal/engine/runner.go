package engine

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"stashmaid/internal/model"
	"strconv"
	"strings"
	"sync"
	"time"
)

var (
	ytProgressRe = regexp.MustCompile(`\[download\]\s+([\d.]+)%\s+of\s+\S+\s+at\s+(\S+)(?:\s+ETA\s+(\S+))?`)
	ytPlaylistRe = regexp.MustCompile(`\[download\]\s+Downloading item (\d+) of (\d+)`)
)

type Runner struct {
	state   *model.AppState
	update  func(fn func())
	onSaved func()

	mu      sync.Mutex
	cancels map[string]context.CancelFunc
	sem     chan struct{}
}

func NewRunner(state *model.AppState, update func(fn func()), onSaved func()) *Runner {
	conc := state.Settings.MaxConcurrent
	if conc < 1 {
		conc = 2
	}
	return &Runner{
		state:   state,
		update:  update,
		onSaved: onSaved,
		cancels: make(map[string]context.CancelFunc),
		sem:     make(chan struct{}, conc),
	}
}

// TaskLogPath returns the full log file path for a task ID.
func TaskLogPath(taskID string) string {
	return filepath.Join(os.TempDir(), "stashmaid-logs", taskID+".log")
}

func (r *Runner) Enqueue(task *model.TaskItem, bin string, args []string, archivePath string, syncSourceID string, cleanup func()) {
	ctx, cancel := context.WithCancel(context.Background())
	r.mu.Lock()
	r.cancels[task.ID] = cancel
	r.mu.Unlock()

	logPath := TaskLogPath(task.ID)
	var logFile *os.File
	var logMu sync.Mutex
	if err := os.MkdirAll(filepath.Dir(logPath), 0o755); err == nil {
		if f, err := os.Create(logPath); err == nil {
			logFile = f
			r.update(func() {
				task.LogFile = logPath
			})
		}
	}
	writeLog := func(line string) {
		if logFile == nil {
			return
		}
		logMu.Lock()
		_, _ = fmt.Fprintln(logFile, line)
		logMu.Unlock()
	}

	go func() {
		defer func() {
			if logFile != nil {
				logMu.Lock()
				_ = logFile.Close()
				logMu.Unlock()
			}
			if cleanup != nil {
				cleanup()
			}
			r.mu.Lock()
			delete(r.cancels, task.ID)
			r.mu.Unlock()
		}()

		select {
		case r.sem <- struct{}{}:
			defer func() { <-r.sem }()
		case <-ctx.Done():
			r.markStopped(task, model.TaskPaused, "已取消", writeLog)
			return
		}

		cmdLine := "$ " + bin + " " + strings.Join(args, " ")
		writeLog(cmdLine)
		r.update(func() {
			task.Status = model.TaskRunning
			task.Progress = 0
			task.HasProgress = false
			task.AuthHint = ""
			task.AuthAction = ""
			task.StartedAt = time.Now()
			task.ETA = "启动中..."
			task.Logs = appendTrimmedLog(task.Logs, cmdLine)
		})

		_ = os.MkdirAll(r.state.Settings.DownloadDir, 0o755)
		_ = os.MkdirAll(r.state.Settings.ArchiveDir, 0o755)

		cmd := exec.CommandContext(ctx, bin, args...)
		hideWindow(cmd)
		configureCancel(cmd)
		cmd.Env = utf8Env(os.Environ())
		stdout, _ := cmd.StdoutPipe()
		stderr, _ := cmd.StderrPipe()

		if err := cmd.Start(); err != nil {
			r.markStopped(task, model.TaskFailed, err.Error(), writeLog)
			return
		}

		var wg sync.WaitGroup
		wg.Add(2)
		go func() { defer wg.Done(); r.streamOutput(task, stdout, writeLog) }()
		go func() { defer wg.Done(); r.streamOutput(task, stderr, writeLog) }()
		wg.Wait()

		err := cmd.Wait()
		if ctx.Err() != nil {
			r.markStopped(task, model.TaskPaused, "已暂停", writeLog)
			return
		}
		if err != nil {
			r.markStopped(task, model.TaskFailed, "退出异常: "+err.Error(), writeLog)
			return
		}

		newCount := CountArchive(archivePath, task.Engine)
		r.update(func() {
			task.Status = model.TaskDone
			task.Progress = 100
			task.HasProgress = true
			task.Speed = "-"
			task.ETA = "完成"
			if syncSourceID != "" {
				for _, src := range r.state.Syncs {
					if src.ID == syncSourceID {
						src.Checking = false
						src.Updated = true
						src.LastSync = "刚刚"
						if newCount > 0 {
							src.Archived = newCount
						}
					}
				}
			}
			if r.state.Capture.SourceKey != "" && newCount > 0 {
				r.state.Capture.ArchiveCount = newCount
			}
		})
		if r.onSaved != nil {
			r.onSaved()
		}
	}()
}

func (r *Runner) Cancel(taskID string) {
	r.mu.Lock()
	cancel, ok := r.cancels[taskID]
	r.mu.Unlock()
	if ok {
		if r.update != nil {
			r.update(func() {
				for _, t := range r.state.Tasks {
					if t.ID == taskID && (t.Status == model.TaskRunning || t.Status == model.TaskQueued) {
						t.ETA = "正在取消..."
						break
					}
				}
			})
		}
		cancel()
	}
}

func utf8Env(base []string) []string {
	out := make([]string, 0, len(base)+2)
	for _, entry := range base {
		upper := strings.ToUpper(entry)
		if strings.HasPrefix(upper, "PYTHONUTF8=") || strings.HasPrefix(upper, "PYTHONIOENCODING=") {
			continue
		}
		out = append(out, entry)
	}
	return append(out, "PYTHONUTF8=1", "PYTHONIOENCODING=utf-8")
}

func appendTrimmedLog(logs []string, line string) []string {
	logs = append(logs, line)
	if len(logs) > 20 {
		logs = logs[len(logs)-20:]
	}
	return logs
}

func (r *Runner) markStopped(task *model.TaskItem, status model.TaskStatus, msg string, writeLog func(string)) {
	if writeLog != nil {
		writeLog("[stashmaid] " + msg)
	}
	r.update(func() {
		task.Status = status
		task.Speed = "-"
		task.ETA = msg
		task.Logs = appendTrimmedLog(task.Logs, "[stashmaid] "+msg)
		if status == model.TaskFailed {
			task.AuthHint, task.AuthAction = DiagnoseAuthFailure(task.Logs)
		}
	})
}

func (r *Runner) streamOutput(task *model.TaskItem, pipe io.ReadCloser, writeLog func(string)) {
	if pipe == nil {
		return
	}
	sc := bufio.NewScanner(pipe)
	sc.Split(scanLinesOrCR)
	itemsDone := 0
	skipped := 0

	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		if writeLog != nil {
			writeLog(line)
		}
		r.update(func() {
			task.Logs = appendTrimmedLog(task.Logs, line)

			if m := ytProgressRe.FindStringSubmatch(line); len(m) >= 3 {
				if p, err := strconv.ParseFloat(m[1], 64); err == nil {
					task.Progress = p
					task.HasProgress = true
				}
				task.Speed = m[2]
				if len(m) >= 4 && m[3] != "" {
					task.ETA = m[3]
				}
			} else if m := ytPlaylistRe.FindStringSubmatch(line); len(m) == 3 {
				task.Batch = fmt.Sprintf("%s/%s · 跳过 %d", m[1], m[2], skipped)
			} else if strings.Contains(line, "has already been recorded in the archive") {
				skipped++
				task.Batch = fmt.Sprintf("跳过 %d 项", skipped)
			} else if task.Engine == model.EngineGalleryDL {
				if strings.HasPrefix(line, "# ") {
					skipped++
					task.Batch = fmt.Sprintf("下载 %d · 跳过 %d", itemsDone, skipped)
					task.ETA = formatElapsed(task.StartedAt)
				} else if !strings.HasPrefix(line, "[") {
					itemsDone++
					task.Batch = fmt.Sprintf("下载 %d · 跳过 %d", itemsDone, skipped)
					task.ETA = formatElapsed(task.StartedAt)
				}
			}
		})
	}
}

func formatElapsed(start time.Time) string {
	if start.IsZero() {
		return "抓取中"
	}
	d := time.Since(start).Round(time.Second)
	mins := int(d.Minutes())
	secs := int(d.Seconds()) % 60
	return fmt.Sprintf("已用 %02d:%02d", mins, secs)
}

func scanLinesOrCR(data []byte, atEOF bool) (advance int, token []byte, err error) {
	if atEOF && len(data) == 0 {
		return 0, nil, nil
	}
	for i, b := range data {
		if b == '\n' || b == '\r' {
			return i + 1, data[:i], nil
		}
	}
	if atEOF {
		return len(data), data, nil
	}
	return 0, nil, nil
}

// OpenDir opens a directory in the OS file explorer.
func OpenDir(dir string) {
	if strings.TrimSpace(dir) == "" {
		return
	}
	_ = os.MkdirAll(dir, 0o755)
	_ = exec.Command("explorer.exe", dir).Start()
}
