# StashMaid

StashMaid is a Go + MyGo `0.10.0` (`native` mode, CGO-free) desktop GUI wrapper for locally installed `yt-dlp` and `gallery-dl`.

## Host Dependencies

StashMaid does **not** install or manage external CLI binaries. It assumes the user has already installed them on the host (e.g., via Scoop on Windows) and discovers them from `PATH` or configured overrides:

- `yt-dlp` (video/audio/subtitle extraction & playlists/channels)
- `gallery-dl` (image galleries, Pixiv ugoira, artist/account bulk sync)
- `ffmpeg` (stream muxing, subtitle embedding, ugoira → MP4 conversion)
- `deno` (JS runtime used by `yt-dlp`)

## Architecture & Directory Layout

```
main.go                  # Entry point & MyGo native window setup
internal/
  model/                 # Pure state structs & defaults (UI + queue + settings)
  ui/                    # MyGo 0.10.0 native views, Marathon theme & notched cards
  engine/                # Binary detector, URL router, CLI builder, archive sync, runner
  storage/               # JSON config, presets, sync sources & history persistence
references/              # Ignored local reference clones (yt-dlp, gallery-dl, yt-dlp-gui)
```

## UI Design Conventions (Marathon Graphic Realism)

- **Canvas & Reading Surfaces**: Pitch-black (`#060708`) structural canvas, left `104px` navigation spine, and negative space; stark white (`#FFFFFF`) slabs strictly for reading/input surfaces (URL input, expanded parameter sheet, queue/sync/presets/settings cards, history drawer).
- **Signature Accents**:
  - Acid Lime `#CCFF00` (with `#060708` black ink): active spine route, primary CTA, active toggles, completed/featured cards.
  - Safety Orange `#FF4D00` (`yt-dlp` engine identity).
  - Electric Cyan `#00C8F0` (`gallery-dl` engine identity).
  - Signal Magenta `#FF1E6E` (dual-engine indicator).
- **Notched-Corner Cards**: White or Acid Lime L-shaped cards with a seamless `#060708` bottom-right cutout button that reveals a `2px` border on hover.
- **Borderless-Until-Hover & Uniform Heights**: Interactive controls reserve a `2px` transparent border at rest and reveal `2px` borders on hover. Strict uniform heights: `84px` URL bar, `64px` primary action row, `48px` parameter/card controls, `40px` utility chips, `56px` card notch buttons.
- **Centered & Minimal**: All 5 views (`01`–`05`) are centered without giant top title bars. Presets hide detailed parameters by default; clicking `微调参数` expands the inline parameter sheet directly below the URL intake row. Explanations live strictly in hover tooltips.

## Build, Test & Git Conventions

```powershell
go test ./...
go build ./...
go run github.com/egoist/mygo/cmd/mygo@v0.10.0 build -skip-installer
```

- Always pass `-skip-installer` when running `mygo build` on Windows: ship only the portable `StashMaid.exe` and do **not** generate the NSIS `stashmaid-setup-*.exe` installer.
- Default branch is `master`.
- Commit cleanly at logical milestones.
- Keep `references/` and runtime/database outputs ignored via `.gitignore`.
