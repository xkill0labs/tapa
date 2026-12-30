# the full v0.5.0 tour: flags, version, devices, every theme, picker, modes, density, popups, and quit keys.
# needs vhs + ffmpeg + ttyd + go: `vhs assets/demo.tape`
Output assets/demo.gif

Set Shell "bash"
Set FontFamily "JetBrainsMono Nerd Font"
Set FontSize 20
Set Width 1280
Set Height 720
Set Padding 28
Set Framerate 60
Set TypingSpeed 35ms
Set LoopOffset 0%
Set CursorBlink false

# pitch black terminal so the tapa gradients carry all the colour
Set Theme { "name": "pitch-black", "background": "#000000", "foreground": "#e8e8e8", "cursor": "#e8e8e8", "cursorAccent": "#000000", "cursorColor": "#e8e8e8", "selection": "#313244", "selectionBackground": "#313244", "black": "#000000", "red": "#f38ba8", "green": "#a6e3a1", "yellow": "#f9e2af", "blue": "#89b4fa", "magenta": "#cba6f7", "purple": "#cba6f7", "cyan": "#94e2d5", "white": "#cdd6f4", "brightBlack": "#585b70", "brightRed": "#f38ba8", "brightGreen": "#a6e3a1", "brightYellow": "#f9e2af", "brightBlue": "#89b4fa", "brightMagenta": "#cba6f7", "brightPurple": "#cba6f7", "brightCyan": "#89dceb", "brightWhite": "#f5e0dc" }

Env XDG_CONFIG_HOME "/tmp/tapa-demo-config"

Hide
Type "go build -o tapa ./cmd/tapa"
Enter
Sleep 4s
Type "clear"
Enter
Show

# flags and version
Type "./tapa --version"
Enter
Sleep 1.2s
Type "./tapa -h"
Enter
Sleep 2.5s

# devices diagnostic, then launch on ansi so t can tour every theme
Type "./tapa --list-devices"
Enter
Sleep 2s
Type "./tapa --demo --theme ansi"
Enter
Sleep 2s

# c cycles the ansi colour slot
Type "c"
Sleep 1s
Type "c"
Sleep 1s

# t through all 20 themes, in order (r resets stats halfway)
Type "t"
Sleep 1.2s
Type "t"
Sleep 1.2s
Type "t"
Sleep 1.2s
Type "t"
Sleep 1.2s
Type "t"
Sleep 1.2s
Type "t"
Sleep 1.2s
Type "t"
Sleep 1.2s
Type "t"
Sleep 1.2s
Type "t"
Sleep 1.2s
Type "t"
Sleep 1.2s
Type "r"
Sleep 1s
Type "t"
Sleep 1.2s
Type "t"
Sleep 1.2s
Type "t"
Sleep 1.2s
Type "t"
Sleep 1.2s
Type "t"
Sleep 1.2s
Type "t"
Sleep 1.2s
Type "t"
Sleep 1.2s
Type "t"
Sleep 1.2s
Type "t"
Sleep 1.2s

# theme picker popup (T) with spaced gradient circles and live preview
Type "T"
Sleep 0.8s
Type "j"
Sleep 0.6s
Type "j"
Sleep 0.6s
Type "j"
Sleep 0.6s
Enter
Sleep 1.2s

# bar count density (+ / -)
Type "+"
Sleep 0.8s
Type "-"
Sleep 0.8s
Type "-"
Sleep 0.8s
Type "+"
Sleep 0.8s

# cycle modes: bars -> waveform (braille) -> mirrored -> bars
Type "m"
Sleep 2s
Type "m"
Sleep 2s
Type "m"
Sleep 1s

# toggle rolling-average waveform overlay (w) and reset stats (r)
Type "w"
Sleep 1.5s
Type "r"
Sleep 1s
Type "w"
Sleep 0.6s

# minimal mode toggle (s)
Type "s"
Sleep 1.2s
Type "s"
Sleep 0.8s

# keyboard selector popup (i)
Type "i"
Sleep 1.5s
Escape
Sleep 0.6s

# help popup (?)
Type "?"
Sleep 1.8s
Escape
Sleep 0.6s

# quit cleanly
Type "q"
Sleep 0.8s

# minimal mode tour and the other quit key
Type "./tapa --demo --minimal"
Enter
Sleep 2.5s
Ctrl+C
Sleep 0.8s
