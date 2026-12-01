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
