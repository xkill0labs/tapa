# tapa

![demo gif file](demo.gif)

![brainmade logo](black-logo.svg)

so i made a little typing visualizer for the terminal.

you know cava? the thing that makes pretty bars when music is playing? well, this one does that when you're typing instead. because apparently even keyboards deserve their own little light show. yeah.

it watches key press timings and turns them into moving bars. nothing particularly life-changing, but it's rather fun to look at while pretending to be productive.

## about privacy...

before anyone gets suspicious: no, tapa doesn't read what you're typing.

it only checks when a key is pressed. which key it was is never even looked at. it keeps those timestamps around for about six seconds, uses them for the animation, and works out keys per minute from them.

that's it.

- no passwords or text recorded
- no words per minute or typing accuracy
- no network access
- everything stays on your machine

your keyboard secrets are safe. :)

## building it

```sh
go build .
```

yes, that's the installation process. no complicated rituals required ;p

## running it (weee)

```sh
./tapa
./tapa --demo
./tapa --theme tokyonight
./tapa --minimal
./tapa --device /dev/input/event3
```

`--demo` is there if you just want to see what it looks like without setting anything up.

## keyboard shortcuts :D

- `t` switch themes
- `c` switch terminal colours (ansi theme)
- `r` reset stats (peak and kpm)
- `q` quit
- `ctrl+c` also works, obviously

## themes

18 of them. `t` cycles through them in this order, or pick one at launch with `--theme <name>`: `./tapa --theme cyberpunk`, that sort of thing. (the `c` key only does anything on ansi.)

all shot the same way (pitch black terminal, demo mode):

| | |
|---|---|
| **ansi** | **catppuccin** |
| ![ansi](themes/ansi.png) | ![catppuccin](themes/catppuccin.png) |
| **tokyonight** | **gruvbox** |
| ![tokyonight](themes/tokyonight.png) | ![gruvbox](themes/gruvbox.png) |
| **nord** | **dracula** |
| ![nord](themes/nord.png) | ![dracula](themes/dracula.png) |
| **rosepine** | **everforest** |
| ![rosepine](themes/rosepine.png) | ![everforest](themes/everforest.png) |
| **kanagawa** | **onedark** |
| ![kanagawa](themes/kanagawa.png) | ![onedark](themes/onedark.png) |
| **solarized** | **cyberpunk** |
| ![solarized](themes/solarized.png) | ![cyberpunk](themes/cyberpunk.png) |
| **synthwave** | **matrix** |
| ![synthwave](themes/synthwave.png) | ![matrix](themes/matrix.png) |
| **amber** | **ice** |
| ![amber](themes/amber.png) | ![ice](themes/ice.png) |
| **sakura** | **lava** |
| ![sakura](themes/sakura.png) | ![lava](themes/lava.png) |

## a small linux caveat

linux doesn't let ordinary applications access keyboard input devices by default. to use tapa with your keyboard, you'll need to add your user to the `input` group and log back in.

```sh
sudo usermod -aG input $USER
```

you can skip all that and use `./tapa --demo` if you just want to have a look.

also, tapa doesn't draw a background colour. it just sits in your terminal and gets along with whatever colours you've already chosen.

## if you want to re-record the demo

`demo.tape` is the vhs script behind `demo.gif`: all 18 themes, all the keys, the flags, the lot, against a pitch black terminal. it builds `./tapa` itself while hidden, so you just need go, vhs, ffmpeg and ttyd:

```sh
vhs demo.tape
```

that's pretty much it. a tiny terminal toy that makes typing look unnecessarily interesting.

have fun :)
