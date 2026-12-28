# the full tour: flags, version, every theme (all 20), every key, and both quit keys.
# needs vhs + ffmpeg + ttyd + go: `vhs assets/demo.tape`
Output assets/demo.gif

Set Shell "bash"
Set FontFamily "JetBrainsMono Nerd Font"
Set FontSize 18
Set Width 920
Set Height 310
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

# flags and version first
Type "./tapa --version"
Enter
Sleep 1.2s
Type "./tapa -h"
Enter
Sleep 3s

# start on ansi so the c key has something to do
Type "./tapa --demo --theme ansi"
Enter
Sleep 2s

# c cycles the terminal colour slot (ansi theme only)
Type "c"
Sleep 1s
Type "c"
Sleep 1s

# t walks through all 19 gradient themes: monochrome, catppuccin ... lava, sunset
Type "t"
Sleep 1.4s
Type "t"
Sleep 1.4s
Type "t"
Sleep 1.4s
Type "t"
Sleep 1.4s
Type "t"
Sleep 1.4s

# r resets the peak and kpm window mid-tour - watch the status line
Type "r"
Sleep 1.2s

Type "t"
Sleep 1.4s
Type "t"
Sleep 1.4s
Type "t"
Sleep 1.4s
Type "t"
Sleep 1.4s
Type "t"
Sleep 1.4s
Type "t"
Sleep 1.4s
Type "t"
Sleep 1.4s
Type "t"
Sleep 1.4s
Type "t"
Sleep 1.4s
Type "t"
Sleep 1.4s
Type "t"
Sleep 1.4s
Type "t"
Sleep 1.4s
Type "t"
Sleep 1.4s
Type "t"
Sleep 1.4s

# sunset's the last one. q quits.
Type "q"
Sleep 1s

# minimal: same bars, no status line, default theme (catppuccin) applies
Type "./tapa --demo --minimal"
Enter
Sleep 3s
Type "t"
Sleep 1.5s

# ctrl+c quits too, obviously
Ctrl+C
Sleep 1s
