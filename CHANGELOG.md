# changelog

## v0.3.0

- added automatic theme and ansi color saving in `~/.config/tapa/config.json` (`internal/config`), so you don't have to hammer `t` every launch
- moved the code into `cmd/tapa` and `internal/` packages and put media in `assets/`
- fixed `prune()` so out-of-order timestamps from multiple keyboards don't confuse kpm
- added `clamp01()` so `NaN`/`Inf` can never sneak into the renderer
- switched gradient blending to gamma-corrected linear light so color ramps stay even instead of plateauing
- added `monochrome` and `sunset` themes (20 total) and smoothed out the rest of the palettes
- wrapped `themeIdx` safely and truncated narrow status footers
- extracted `parseInputEvent()` and made `readEvdev()` take an `io.Reader` so it's actually testable
- fixed `openEvdevs()` so error messages name the right device path
- bumped the `hits` channel buffer from `64` to `256`
- added unit tests for evdev, config, out-of-order kpm, clamp, and render bounds
- added ci workflow, contributing guide, code of conduct, security policy, ai policy, and issue/pr templates
- keypress delivery now blocks instead of dropping events when the queue fills up, and dead keyboards report disconnect/read errors instead of vanishing quietly
- keyboard detection now asks the kernel via `EVIOCGBIT` capability checks instead of trusting device names, explicit `--device` paths included
- config load/save failures are actually reported now (startup warning plus a status line note) instead of being swallowed, and config writes are atomic with temp cleanup and owner-only permissions
- cli now rejects stray positional arguments and the nonsensical `--demo --device` combo instead of quietly ignoring them

## v0.2.0

- opens all detected `*-event-kbd` devices at once (deduplicated by symlink), because my gaming mouse pretended to be a keyboard and stole focus
- switched evdev reads to `io.ReadFull` so partial records aren't dropped
- fixed 1-column terminal width wrapping in `drawBars()`
- invalid `--theme` names now fail cleanly and list what's available
- added `--version` flag
- made `waitHit()` select on `done` so shutdown actually exits cleanly
- fixed order-dependent neighbour smoothing by writing into a copy
- added `TestOneColumnRender`

## v0.1.0

- first release
- linux `evdev` typing rhythm visualizer built with bubble tea v2 and lip gloss v2
- 18 themes, `--demo`, `--theme`, `--minimal`, `--device`
- prebuilt `linux/amd64` and `linux/arm64` binaries with `checksums.txt`
