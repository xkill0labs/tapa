# tapa

![tapa demo](assets/demo.gif)

so i made a little typing visualizer for the terminal.

you know cava? the thing that makes pretty bars when music is playing? well, this one does that when you're typing instead. because apparently even keyboards deserve their own little light show. yeah.

it watches key press timings and turns them into moving bars. nothing particularly life-changing, but it's rather fun to look at while pretending to be productive.

## about privacy...

before anyone gets suspicious: tapa reads raw linux input events to notice *when* a key is pressed, and skips the keycode bytes (`buf[18:20]`) completely. which key it was is never read, stored, or sent anywhere.

it keeps those timestamps around for six seconds, uses them for the animation, and works out keys per minute from them.

- no passwords or text recorded
- no words per minute or typing accuracy
- no network access
- everything stays on your machine

## building it

```sh
go build -o tapa ./cmd/tapa
```

**or for prebuilts, use AUR helper (NEW)**

with yay:

```bash
yay -S tapa-bin
```

or with paru:

```bash
paru -S tapa-bin
```
> ![NOTE]
> this ![aur package](https://aur.archlinux.org/packages/tapa-bin) is maintained by my close friend ![Mr. Rafael Baboni Dominiquini](https://github.com/Dominiquini), and it takes time to update the AUR package, so it might delay by a day.
> if you really need the latest binaries in case the aur is behind, you can refer to the GitHub releases or build it yourself!!

pre-built binaries for `linux/amd64` and `linux/arm64` (plus `checksums.txt`) are also available on github releases.

## running it

```sh
./tapa
./tapa --demo
./tapa --theme tokyonight
./tapa --minimal
./tapa --device /dev/input/event3
./tapa --version
```

`--demo` is there if you just want to see what it looks like without setting anything up.

## themes (20)

| | | | |
|---|---|---|---|
| `ansi`<br>![ansi](themes/ansi.png) | `monochrome`<br>![monochrome](themes/monochrome.png) | `catppuccin`<br>![catppuccin](themes/catppuccin.png) | `tokyonight`<br>![tokyonight](themes/tokyonight.png) |
| `gruvbox`<br>![gruvbox](themes/gruvbox.png) | `nord`<br>![nord](themes/nord.png) | `dracula`<br>![dracula](themes/dracula.png) | `rosepine`<br>![rosepine](themes/rosepine.png) |
| `everforest`<br>![everforest](themes/everforest.png) | `kanagawa`<br>![kanagawa](themes/kanagawa.png) | `onedark`<br>![onedark](themes/onedark.png) | `solarized`<br>![solarized](themes/solarized.png) |
| `cyberpunk`<br>![cyberpunk](themes/cyberpunk.png) | `synthwave`<br>![synthwave](themes/synthwave.png) | `matrix`<br>![matrix](themes/matrix.png) | `amber`<br>![amber](themes/amber.png) |
| `ice`<br>![ice](themes/ice.png) | `sakura`<br>![sakura](themes/sakura.png) | `lava`<br>![lava](themes/lava.png) | `sunset`<br>![sunset](themes/sunset.png) |

## keyboard shortcuts

- `t` switch themes (saved automatically, see the config note)
- `c` switch terminal colours (ansi theme, saved automatically)
- `r` reset stats (peak and kpm)
- `q` / `ctrl+c` quit

a quick config note: your theme and ansi colour choice live in `config.json` inside your XDG config directory (`$XDG_CONFIG_HOME/tapa/config.json`, which is usually `~/.config/tapa/config.json`). if that file is broken or can't be written, tapa warns you and starts fresh instead of silently forgetting everything. think of it as a tiny paper note taped to the monitor.

## a small linux caveat

linux doesn't let ordinary applications access keyboard input devices by default. to use tapa with your keyboard, add your user to the `input` group and log back in:

```sh
sudo usermod -aG input $USER
```

tapa opens all detected `*-event-kbd` devices at once (deduplicated by symlink), so a plugged-in mouse macro interface won't hijack your real keyboard. each one still has to prove it's a keyboard via kernel capabilities before tapa trusts it. if one device disconnects, the other readers keep running, and the dead one says so in the status line instead of going quiet.

also, tapa doesn't draw a background colour. it just sits in your terminal and gets along with whatever colours you've already chosen.

have fun :)
