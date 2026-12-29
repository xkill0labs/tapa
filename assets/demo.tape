# the full v0.4.0 tour: version, help, --list-devices, all modes, rolling wave,
# minimal toggle, all 20 themes, every keybind, and both quit keys.
# needs vhs + ffmpeg + ttyd + go: `vhs assets/demo.tape`
Output assets/demo.gif

Set Shell "bash"
Set FontFamily "JetBrainsMono Nerd Font"
Set FontSize 18
Set Width 960
Set Height 420
Set Padding 20
Set Framerate 60
Set TypingSpeed 35ms
Set LoopOffset 0%
Set CursorBlink false

# pitch black terminal so the tapa gradients carry all the colour. the
# cursor stays light on purpose - black on black just vanishes while typing.
Set Theme { "name": "pitch-black", "background": "#000000", "foreground": "#e8e8e8", "cursor": "#e8e8e8", "cursorAccent": "#000000", "cursorColor": "#e8e8e8", "selection": "#313244", "selectionBackground": "#313244", "black": "#000000", "red": "#f38ba8", "green": "#a6e3a1", "yellow": "#f9e2af", "blue": "#89b4fa", "magenta": "#cba6f7", "purple": "#cba6f7", "cyan": "#94e2d5", "white": "#cdd6f4", "brightBlack": "#585b70", "brightRed": "#f38ba8", "brightGreen": "#a6e3a1", "brightYellow": "#f9e2af", "brightBlue": "#89b4fa", "brightMagenta": "#cba6f7", "brightPurple": "#cba6f7", "brightCyan": "#89dceb", "brightWhite": "#f5e0dc" }

# build while nobody's watching, then clear the stage
Hide
Type "go build -o tapa ./cmd/tapa"
Enter
Sleep 4s
Type "clear"
Enter
Show

# flags, version, and device diagnostics first
Type "./tapa --version"
Enter
Sleep 1.2s
Type "./tapa --list-devices"
Enter
Sleep 2s
Type "./tapa -h"
Enter
Sleep 3.5s

# start on ansi so the c key has something to do
Type "./tapa --demo --theme ansi"
Enter
Sleep 2s

# c cycles the terminal colour slot (ansi theme only)
Type "c"
Sleep 1s
Type "c"
Sleep 1s

# t walks through the first batch of gradient themes
Type "t"
Sleep 1.2s
Type "t"
Sleep 1.2s

# m cycles visualization modes: bars -> waveform (shaded braille) -> mirrored -> bars
Type "m"
Sleep 2.5s
Type "m"
Sleep 2.5s
Type "m"
Sleep 1.5s

# w toggles the braille rolling-average waveform overlay on top of classic bars
Type "w"
Sleep 2.5s
Type "w"
Sleep 1s

# s toggles minimal mode (stats footer) right inside the app
Type "s"
Sleep 1.8s
Type "s"
Sleep 1.2s

# r resets peak, kpm, active-time kpm, and total hits mid-tour
Type "r"
Sleep 1.2s

# t walks through the rest of the 20 built-in themes
Type "t"
Sleep 1.1s
Type "t"
Sleep 1.1s
Type "t"
Sleep 1.1s
Type "t"
Sleep 1.1s
Type "t"
Sleep 1.1s
Type "t"
Sleep 1.1s
Type "t"
Sleep 1.1s
Type "t"
Sleep 1.1s
Type "t"
Sleep 1.1s
Type "t"
Sleep 1.1s
Type "t"
Sleep 1.1s
Type "t"
Sleep 1.1s
Type "t"
Sleep 1.1s
Type "t"
Sleep 1.1s
Type "t"
Sleep 1.1s
Type "t"
Sleep 1.1s
Type "t"
Sleep 1.2s

# sunset's the last one. q quits.
Type "q"
Sleep 1s

# minimal + waveform mode straight from flags
Type "./tapa --demo --minimal --mode waveform --theme catppuccin"
Enter
Sleep 3s
Type "t"
Sleep 1.5s

# ctrl+c quits too, obviously
Ctrl+C
Sleep 1s
