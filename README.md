# tapa

![tapa demo](assets/demo.gif)

so i made a little typing visualizer for the terminal.

you know cava? the thing that makes pretty bars when music is playing? well, this one does that when you're typing instead. because apparently even keyboards deserve their own little light show. yeah.

it watches key press timings and turns them into moving bars. start typing and they go up. stop typing and they go down. that's pretty much it :p

## about privacy...

before anyone gets suspicious: tapa reads raw linux input events to notice when a key is pressed. it skips the keycode bytes (`buf[18:20]`), so it never reads which key you actually pressed.

the timestamps stay in memory for six seconds. they're used for the animation and the keys-per-minute counter, then they expire.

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

### pre-built binaries

pre-built binaries for `linux/amd64` and `linux/arm64` are available on the [releases page](https://github.com/xkill0labs/tapa/releases), along with `checksums.txt`.

### building from source

you'll need Go installed.

```sh
git clone https://github.com/xkill0labs/tapa.git
cd tapa
go build -o tapa ./cmd/tapa
```

## running it

```sh
./tapa
./tapa --demo
./tapa --theme tokyonight
./tapa --minimal
./tapa --device /dev/input/event3
./tapa --version
```

`--demo` lets you see the bars without needing keyboard input. useful for trying out themes too.

## themes (20)

| | | | |
|---|---|---|---|
| `ansi`<br>![ansi](themes/ansi.png) | `monochrome`<br>![monochrome](themes/monochrome.png) | `catppuccin`<br>![catppuccin](themes/catppuccin.png) | `tokyonight`<br>![tokyonight](themes/tokyonight.png) |
| `gruvbox`<br>![gruvbox](themes/gruvbox.png) | `nord`<br>![nord](themes/nord.png) | `dracula`<br>![dracula](themes/dracula.png) | `rosepine`<br>![rosepine](themes/rosepine.png) |
| `everforest`<br>![everforest](themes/everforest.png) | `kanagawa`<br>![kanagawa](themes/kanagawa.png) | `onedark`<br>![onedark](themes/onedark.png) | `solarized`<br>![solarized](themes/solarized.png) |
| `cyberpunk`<br>![cyberpunk](themes/cyberpunk.png) | `synthwave`<br>![synthwave](themes/synthwave.png) | `matrix`<br>![matrix](themes/matrix.png) | `amber`<br>![amber](themes/amber.png) |
| `ice`<br>![ice](themes/ice.png) | `sakura`<br>![sakura](themes/sakura.png) | `lava`<br>![lava](themes/lava.png) | `sunset`<br>![sunset](themes/sunset.png) |

## keyboard shortcuts

- `t` switch themes (saved automatically)
- `c` switch terminal colours (ansi theme, saved automatically)
- `r` reset stats (peak and kpm)
- `q` / `ctrl+c` quit

## configuration

your theme and ansi colour choice are saved in:

`$XDG_CONFIG_HOME/tapa/config.json`

if `XDG_CONFIG_HOME` isn't set, that's usually:

`~/.config/tapa/config.json`

if the config file is invalid or can't be written, tapa warns you and starts fresh.

## a small linux caveat

linux doesn't let ordinary applications access keyboard input devices by default. to use tapa, add your user to the `input` group:

```sh
sudo usermod -aG input $USER
```

then log out and back in.

tapa opens detected `*-event-kbd` devices, so it can handle multiple keyboards. it checks each device's kernel capabilities before treating it as a keyboard, and deduplicates symlinks so the same device isn't opened twice.

if one keyboard disconnects, the others keep working. the disconnected device shows up in the status line.

also, tapa doesn't draw a background colour. it just sits in your terminal and gets along with whatever colours you've already chosen.

have fun :)
