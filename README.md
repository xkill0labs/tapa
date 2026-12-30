# tapa

![tapa demo](assets/demo.gif)

so i made a little typing visualizer for the terminal.

you know cava? the thing that makes pretty bars when music is playing? well, this one does that when you're typing instead. because apparently even keyboards deserve their own little light show. yeah.

it watches key press timings and turns them into moving bars. nothing particularly life-changing, but it's rather fun to look at while pretending to be productive.

| `bars` | `waveform` | `mirrored` |
|---|---|---|
| ![bars](assets/bars.png) | ![waveform](assets/waveform.png) | ![mirrored](assets/mirrored.png) |

## about privacy...

before anyone gets suspicious: tapa reads raw linux `struct input_event` records (24 bytes) to notice *when* a key is pressed, ignores the keycode bytes (`buf[18:20]`) completely, and clears the reusable read buffer immediately after each event. which key it was is never interpreted, stored, logged, or sent anywhere.

it keeps recent key-press timestamps around for six seconds for the rolling KPM window, plus lightweight in-memory counters for active-time KPM and the smoothed waveform.

- no passwords or text recorded
- no words per minute or typing accuracy
- no network access
- everything stays on your machine

## installing

### arch linux

tapa is available on the AUR as `tapa-bin`.

with yay:

```sh
yay -S tapa-bin
```

or paru:

```sh
paru -S tapa-bin
```

the AUR package is maintained by my close friend [Rafael Baboni Dominiquini](https://github.com/Dominiquini). it might take a little while for new releases to show up there.

if you want the latest version, you can grab the binaries directly from [GitHub releases](https://github.com/xkill0labs/tapa/releases).

### nix

run it directly with flakes:

```sh
nix run github:xkill0labs/tapa
```

or install it into your profile:

```sh
nix profile install github:xkill0labs/tapa
```

### pre-built binaries

pre-built binaries for `linux/amd64` and `linux/arm64` are available on the [releases page](https://github.com/xkill0labs/tapa/releases), along with `checksums.txt`.

### building from source

you'll need Go installed.

```sh
git clone https://github.com/xkill0labs/tapa.git
cd tapa
go build -o tapa ./cmd/tapa
```

or with `just` (if you have it): `just install` puts `tapa` in your `GOPATH/bin` (usually `~/go/bin`, make sure that's on your PATH), and there's also `just build`, `just demo`, `just test`, `just lint`, `just gen-demo`.

## running it

```sh
./tapa
./tapa --demo
./tapa --list-devices
./tapa --mode mirrored
./tapa --theme tokyonight
./tapa --minimal
./tapa --device /dev/input/event3
./tapa --version
```

`--demo` is there if you just want to see what it looks like without setting anything up.
`--list-devices` prints detected keyboard devices, their accessibility/usability status, and exits without starting the TUI.

## themes (20)

| | | | |
|---|---|---|---|
| `ansi`<br>![ansi](themes/ansi.png) | `monochrome`<br>![monochrome](themes/monochrome.png) | `catppuccin`<br>![catppuccin](themes/catppuccin.png) | `tokyonight`<br>![tokyonight](themes/tokyonight.png) |
| `gruvbox`<br>![gruvbox](themes/gruvbox.png) | `nord`<br>![nord](themes/nord.png) | `dracula`<br>![dracula](themes/dracula.png) | `rosepine`<br>![rosepine](themes/rosepine.png) |
| `everforest`<br>![everforest](themes/everforest.png) | `kanagawa`<br>![kanagawa](themes/kanagawa.png) | `onedark`<br>![onedark](themes/onedark.png) | `solarized`<br>![solarized](themes/solarized.png) |
| `cyberpunk`<br>![cyberpunk](themes/cyberpunk.png) | `synthwave`<br>![synthwave](themes/synthwave.png) | `matrix`<br>![matrix](themes/matrix.png) | `amber`<br>![amber](themes/amber.png) |
| `ice`<br>![ice](themes/ice.png) | `sakura`<br>![sakura](themes/sakura.png) | `lava`<br>![lava](themes/lava.png) | `sunset`<br>![sunset](themes/sunset.png) |

## keyboard shortcuts

- `i` open keyboard selector (only the keyboard name is saved, nothing else about the device)
- `?` toggle minimal help popup
- `+` / `-` increase or decrease bar count (saved as `density`)
- `SIGHUP` (`pkill -HUP tapa`) reloads `~/.config/tapa/config.json` live
- `t` switch themes (saved automatically, see the config note)
- `T` open theme picker popup (live preview, `enter` to save, `esc` to cancel)
- `c` switch terminal colours (ansi theme, saved automatically)
- `m` cycle visualization mode (`bars`, `waveform`, `mirrored`)
- `w` toggle rolling-average waveform overlay
- `s` toggle stats footer (minimal mode)
- `r` reset stats (peak, kpm, active-time kpm, total hits, and waveform)
- `q` / `ctrl+c` quit

## configuration

your preferences live in `config.json` inside your XDG config directory (`$XDG_CONFIG_HOME/tapa/config.json`, usually `~/.config/tapa/config.json`). all fields are optional and backward compatible:

```json
{
  "theme": "catppuccin",
  "color": 0,
  "mode": "bars",
  "show_wave": true,
  "show_active_kpm": true,
  "minimal": false,
  "wave_tau_ms": 1200,
  "active_threshold_ms": 2000,
  "decay": 0.92,
  "sensitivity": 1.0,
  "fps": 60,
  "custom_themes": {
    "mytheme": ["#112233", "#223344", "#334455", "#445566", "#556677"]
  }
}
```

- `wave_tau_ms`: exponential smoothing time constant (ms, `100`–`15000`, default `1200`) for the rolling waveform overlay.
- `active_threshold_ms`: inactivity gap (ms, `200`–`30000`, default `2000`) that ends an active typing burst. active-time kpm is `active_hits / active_minutes`: only keypress intervals inside a burst count towards both numbers, so a single lonely keypress is 0 and two keypresses one second apart are 60.
- `decay`: bar falloff multiplier (`0.50`–`0.99`, default `0.92`).
- `sensitivity`: tap amplitude multiplier (`0.2`–`5.0`, default `1.0`).
- `fps`: frame rate (`10`–`120`, default `60`).

if the config file is broken or can't be written, tapa warns you and starts fresh instead of crashing. the config dir and file are kept owner-only (`0700`/`0600`) even if the directory already existed, and custom theme names with control characters or more than 32 characters are rejected.

## performance

measured with `go test -bench=. -benchmem` on an i5-1235u (`linux/amd64`), medians of 3 runs:

- **physics tick (`BenchmarkTick`):** `~570 ns/op`, `0 allocs/op`
- **kpm window (`BenchmarkKPM`):** `~250 ns/op`, `0 allocs/op`
- **key press (`BenchmarkTap`):** `~18 µs/op`, `0 allocs/op`
- **frame render (`BenchmarkRenderBars`, 80x12):** `~79 µs/op` (waveform ~75 µs, mirrored ~80 µs)
- **live (`--demo` at 60fps, 80x24, steady state):** `~14 MB` ram (rss), `~6%` cpu of one core

## a small linux caveat

linux doesn't let ordinary applications access keyboard input devices by default. first check whether your desktop session already grants access via logind/udev ACLs (`tapa --list-devices`). if not, adding your user to the `input` group grants broad access to raw input events across your system, so consider the security trade-off before running:

```sh
sudo usermod -aG input $USER
```

tapa opens all detected `*-event-kbd` devices at once (deduplicated by symlink), so a plugged-in mouse macro interface won't hijack your real keyboard. each one still has to prove it's a keyboard via kernel capabilities before tapa trusts it. if one device disconnects, the other readers keep running, and the dead one says so in the status line instead of going quiet.

also, tapa doesn't draw a background colour. it just sits in your terminal and gets along with whatever colours you've already chosen.

have fun :)
