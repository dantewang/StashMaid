# StashMaid Bug Lessons & Engineering Constraints

This log records fixed bugs, their root causes, reusable engineering constraints, and the regression tests that guard against them. Keep `AGENT.MD` focused on architecture and build conventions; record bug-derived constraints here.

---

## 1. Preserve Active Same-Engine Preset on URL Routing
- **Symptom**: Applying a custom `gallery-dl` (or `yt-dlp`) preset copy and then pasting a matching URL (e.g. a Pixiv user URL) reverted `ActivePreset` back to the built-in default preset (`p3` / `p1`).
- **Root Cause**: `refreshCaptureRoute` in `main.go` unconditionally picked `FirstPresetForEngine(chosen)` whenever `!state.Capture.Modified` or `autoSelectPreset` was true, ignoring that the currently selected preset already matched `chosen`.
- **Constraint**:
  - When routing a URL in `refreshCaptureRoute`, inspect the currently active preset first; only auto-switch presets if no valid preset is selected, `curPreset.Engine != chosen`, or upgrading default `p1` to playlist preset `p5` on a playlist URL.
  - Never override a user-selected custom preset that already targets the resolved engine.
- **Regression Test**: `TestRefreshCaptureRouteKeepsCustomSameEnginePreset` in `main_test.go`.

## 2. Use Dynamic `--config-json` Instead of Nested CLI `-o` Flags for `gallery-dl`
- **Symptom**: Using multi-segment or space-containing `gallery-dl` templates (such as `{category}/{user[name]}/{id} - {title}/{num:>02}.{extension}`) failed at runtime with argument parsing errors; passing `--ugoira-conv mp4` also failed because `--ugoira-conv` is a zero-argument flag in `gallery-dl`.
- **Root Cause**:
  - Splitting templates with `filepath.Dir` + `-o directory=["..."]` produced platform path separators and nested quotes across Windows/Go `exec.Command` argument quoting.
  - `--ugoira-conv` in `gallery-dl` takes no value (`nargs=0`, hardcoding `vp8`); MP4 ugoira conversion requires the `ugoira` postprocessor config (`extension: "mp4"`, `ffmpeg-args`, `libx264-prevent-odd: true`).
- **Constraint**:
  - Always pass `gallery-dl` structured options (`base-directory`, `directory` array, `filename`, `archive`, `ugoira`, `postprocessors`) via a dynamically generated temporary JSON file passed to `--config-json` (`BuildGalleryDLConfig` / `WriteGalleryDLConfig` / `PrepareCommand` in `internal/engine/command.go`), and clean up the temp file via `Runner.Enqueue`'s `defer cleanup()`.
  - Load user's `--config <path>` before `--config-json <temp.json>` so per-site credentials (e.g. Pixiv OAuth `refresh-token`) are preserved while StashMaid's output paths and postprocessors take effect.
  - Do not pass `--ugoira-conv mp4` or `-o directory=[...]` on the `gallery-dl` CLI.
- **Regression Tests**: `TestBuildCommandGalleryDL` and `TestPrepareCommandGalleryDLWritesAndCleansTempConfig` in `internal/engine/engine_test.go`.

## 3. `mygo` v0.10.0 `KeepScrollbars(true)` Forces `Hover` Scrollbar Color
- **Symptom**: Setting `.KeepScrollbars(true)` on `mui.Scroll` caused the scrollbar thumb to render permanently in `ScrollbarStyle.Hover` (`ColLime`) even when the pointer was away, bypassing `ScrollbarStyle.Thumb` (`ColWhite`).
- **Root Cause**: In `github.com/egoist/mygo@v0.10.0/ui/paint.go`, `keep || overV` selects `style.Hover` whenever `KeepScrollbars(true)` is set.
- **Constraint**:
  - Keep `centeredStage`'s `mui.Scroll(c)` without `.KeepScrollbars(true)` and configure `Theme.ScrollbarStyle` in `internal/ui/theme.go` (`Thumb: ColWhite`, `Hover: ColLime`, `Active: ColLime`, `Track: ColBlack`, `Square: true`) so the thumb is white when hovering the page and turns Acid Lime when hovering/dragging the scrollbar track.
- **Regression / Visual Test**: `TestSnapshotScrollbars` in `internal/ui/ui_test.go`.

## 4. Force UTF-8 Subprocess Output for `yt-dlp` and `gallery-dl` on Windows
- **Symptom**: Queue logs rendered non-ASCII / Chinese filenames as `??` when capturing stdout/stderr from `yt-dlp` or `gallery-dl`.
- **Root Cause**: When Python CLI tools (`yt-dlp`, `gallery-dl`) run under a redirected pipe (`!isatty()`) without a console on Windows, Python defaults stream encoding to the system ANSI code page (`cp1252` / `cp936` with `errors='replace'`), replacing unencodable characters with `?`.
- **Constraint**:
  - Always inject `PYTHONUTF8=1` and `PYTHONIOENCODING=utf-8` (removing any conflicting case-insensitive overrides) into `cmd.Env` via `utf8Env(os.Environ())` in `internal/engine/runner.go`.
  - In `BuildGalleryDLConfig` (`internal/engine/command.go`), explicitly emit `"output": {"stdout": "utf-8", "stderr": "utf-8"}` so `gallery-dl`'s `configure_standard_streams()` always uses UTF-8.
- **Regression Tests**: `TestUTF8EnvSetsPythonUTF8` and `TestBuildCommandGalleryDL` in `internal/engine/engine_test.go`.

## 5. Kill Entire Windows Process Tree on Task Cancellation
- **Symptom**: Clicking `暂停任务` during an active download failed to interrupt the running download (task remained stuck in running state or hung waiting for pipe EOF).
- **Root Cause**: `exec.CommandContext` only calls `TerminateProcess` on the direct child PID. On Windows, Scoop shims, PyInstaller bootloaders, and `yt-dlp`/`gallery-dl` spawn grandchild processes (`python.exe`, `ffmpeg.exe`, `deno.exe`) that inherit stdout/stderr pipe handles and keep `cmd.StdoutPipe` / `cmd.StderrPipe` open after the shim exits, blocking `wg.Wait()`.
- **Constraint**:
  - Configure `cmd.Cancel` on Windows (`internal/engine/proc_windows.go`, `configureCancel`) to terminate the entire process tree via `taskkill /T /F /PID <pid>` (with `hideWindow` so no console window flashes, falling back to `cmd.Process.Kill()`), and set `cmd.WaitDelay = 3 * time.Second` so `cmd.Wait()` never hangs on leaked pipe handles.
  - Update `Runner.Cancel` (`internal/engine/runner.go`) to immediately show `"正在取消..."` on the task card before invoking `cancel()`.
- **Regression Test**: `TestRunnerCancelTerminatesProcessTree` in `internal/engine/engine_test.go`.
