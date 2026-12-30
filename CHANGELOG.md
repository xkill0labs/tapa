# changelog

## v0.5.0

- added `T` theme picker popup with scrolling, spaced 3-circle gradient swatches, and live preview (`enter` saves, `esc` restores)
- colored the `?` help popup and `i` keyboard selector popup with the active theme palette
- added `+`/`-` bar count control (`density` in `config.json`, works in `bars` and `mirrored`) and `?` minimal help popup
- added `SIGHUP` live config reload (useful for `pywal`/`matugen` theme hooks)
- added automatic 2s keyboard reconnect on USB unplug/replug
- added minimal interactive keyboard selector (`i` key, arrow/`j`/`k` navigation, `enter` to switch, `esc` to cancel)
- added `evdev.Manager` for safe, leak-free runtime keyboard switching and deterministic shutdown (serialized `Switch`/`Sync`/`Close`)
- persisted selected keyboard name (`keyboard`) and `minimal` setting in `~/.config/tapa/config.json`
- fixed the `s` (minimal) toggle not saving to `config.json`, and live reloads without the field no longer clobber `--minimal`
- `SYN_DROPPED` notices (kernel queue overflow) no longer trigger a full keyboard restart two seconds later; the reader resyncs itself, and real disconnects still reconnect
- fixed OSC 4 channel parsing truncating 3-digit hex values (e.g. `f00`) instead of scaling them to 8-bit
- custom themes removed from `config.json` now disappear on live reload instead of lingering in the theme cycle until restart
- clamped popup rendering to a minimum 1x1 pane so zero-size terminals can't produce malformed frames
- input producers are now stopped explicitly on the program-error exit path instead of relying on deferred cleanup that `os.Exit` skips
- added `fsync` on temp config files and parent directory after atomic rename
- added benchmarks (`BenchmarkTap`, `BenchmarkTick`, `BenchmarkKPM`, `BenchmarkRender*`), fuzz tests (`FuzzParseEvent`, `FuzzConfigLoad`), and popup tests
- made evdev shutdown deterministic in fact: device readers poll readiness with `poll(2)` and check cancellation every few ms, so manager shutdown/switching waits for readers to actually exit instead of abandoning them after a 50ms timeout
- theme reload now resolves the active theme by name (removed custom themes fall back safely instead of pointing at whatever slid into the stale index), picker cursors are clamped on reload, and save/view indexing is bounds-safe
- config validation rejects custom theme names with control characters or over 32 characters, startup warnings/errors are sanitized before printing, and directory sync failures (other than unsupported filesystems) are reported instead of swallowed
- ci now builds the nix flake alongside the go checks, and all workflow actions bumped to their latest releases (checkout v7.0.1, setup-go v7.1.0, action-gh-release v3.1.1, nix-installer-action v23)
- slimmed the demo gif from 36mb to 12mb (palette + resize + lossy, same demo)

## v0.4.0

- added rolling-average braille waveform overlay on top of classic bars (`w` to toggle, configurable `wave_tau_ms`)
- added active-time KPM (`act` in the footer, excludes idle gaps longer than `active_threshold_ms`)
- added `waveform` (shaded braille area graph) and `mirrored` visualization modes (`--mode` flag and `m` keybinding)
- added `s` keybinding to toggle minimal mode (stats footer) inside the app
- added OSC 4 runtime terminal color querying so the `ansi` theme shades smoothly from dark to light using your terminal's actual palette
- added `--list-devices` diagnostic flag (lists name, path, accessibility, usability, and rejection reason)
- added explicit saving of all config fields (`theme`, `color`, `mode`, `show_wave`, `show_active_kpm`, `wave_tau_ms`, `active_threshold_ms`, `decay`, `sensitivity`, `fps`) and validated `custom_themes` in `config.json`
- fixed evdev discovery so sysfs fallback runs even when preferred `by-path`/`by-id` candidates fail validation
- preserved partial evdev reads across `EINTR` interruptions and reported kernel `SYN_DROPPED` queue overflows
- cleared evdev event buffer after each read so keycode bytes aren't left in reusable memory
- made animation progression time-based (`dt`) so changing FPS changes smoothness, not animation speed
- refined active-time KPM to count measured burst intervals (`activeHits / activeMinutes`) so short bursts aren't inflated
- reused a scratch buffer for frame smoothing to avoid per-frame allocations
- sorted custom theme registration for deterministic theme cycling and sanitized terminal control characters
- guarded `waitErr()` against closed error channels
- brought `release.yml` up to parity with `ci.yml` (`gofmt` and `go vet`)
- fixed display-width truncation (`TruncateWidth`) for wide Unicode/emoji status and warning text
- cleared obsolete timestamp entries from `hits` backing array on `prune()` and full state reset on `Reset()`
- guarded against backwards clock skew in `Tap()` and `Tick()`
- updated README privacy, permissions, and configuration docs
- made bar smoothing fully time-based (chase/gravity/blend scale with elapsed time, so 30/60/120 fps converge on the same curves) and excluded future timestamps from kpm
- completed `SYN_DROPPED` recovery: events are ignored until the next `SYN_REPORT` after a kernel queue overflow, partial reads survive `EINTR`, and wedged `(0, nil)` readers give up with a report instead of spinning
- moved OSC 4 palette queries to a one-time prewarm before the TUI starts reading the tty, so the colour lookup can never eat bubble tea's keystrokes
- rejected custom theme names containing control characters or over 32 characters, enforced owner-only config dir permissions on pre-existing dirs, and sanitized startup warnings/errors before printing
- fixed the OSC 4 prewarm echoing terminal replies into the prompt: queries now run in raw mode with poll reads and leftover reply bytes are drained instead of abandoned
- made spatial smoothing time-based too, so tick rate no longer changes blur strength and zero-length ticks leave the bars completely untouched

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
