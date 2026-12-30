package main

import (
	"errors"
	"flag"
	"fmt"
	"math/rand/v2"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/xkill0labs/tapa/internal/config"
	"github.com/xkill0labs/tapa/internal/draw"
	"github.com/xkill0labs/tapa/internal/evdev"
	"github.com/xkill0labs/tapa/internal/rhythm"
)

const (
	version    = "0.5.0"
	defaultFPS = 60
)

var colorSlots = []int{6, 4, 5, 2, 3, 1, 7}

type tickMsg time.Time
type hitMsg time.Time
type errMsg struct{ err error }
type kbdListMsg struct{ items []string }
type kbdSwitchedMsg struct {
	sel string
	err error
}
type reloadCfgMsg struct{}
type reconnectMsg struct{}
type watchMsg struct{}

type model struct {
	r             *rhythm.State
	hits          <-chan time.Time
	errs          <-chan error
	done          <-chan struct{}
	w, h          int
	themeIdx      int
	colorIdx      int
	modeIdx       int
	showWave      bool
	showActiveKPM bool
	fps           int
	minimal       bool
	density       int
	helpOpen      bool
	themeOpen     bool
	themeCursor   int
	themePrev     int
	cfgPath       string
	cfgMod        time.Time
	watchTick     int
	baseCfg       config.Config
	evMgr         *evdev.Manager
	kbdOpen       bool
	kbdItems      []string
	kbdCursor     int
	warn          string
	now           time.Time
}

func (m model) Init() tea.Cmd {
	return tea.Batch(tickCmd(m.fps), waitHit(m.hits, m.done), waitErr(m.errs, m.done), watchCmd())
}

func watchCmd() tea.Cmd {
	return tea.Tick(250*time.Millisecond, func(time.Time) tea.Msg {
		return watchMsg{}
	})
}

func tickCmd(fps int) tea.Cmd {
	if fps <= 0 {
		fps = defaultFPS
	}
	return tea.Tick(time.Second/time.Duration(fps), func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

func waitHit(ch <-chan time.Time, done <-chan struct{}) tea.Cmd {
	return func() tea.Msg {
		select {
		case t, ok := <-ch:
			if !ok {
				return nil
			}
			return hitMsg(t)
		case <-done:
			return nil
		}
	}
}

func waitErr(ch <-chan error, done <-chan struct{}) tea.Cmd {
	return func() tea.Msg {
		select {
		case e, ok := <-ch:
			if !ok || e == nil {
				return nil
			}
			return errMsg{e}
		case <-done:
			return nil
		}
	}
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.w = msg.Width
		m.h = msg.Height
		m.r.Resize(m.w)
		return m, nil

	case tea.KeyPressMsg:
		if m.themeOpen {
			switch msg.String() {
			case "esc", "T":
				m.themeIdx = m.themePrev
				m.themeOpen = false
			case "up", "k":
				if m.themeCursor > 0 {
					m.themeCursor--
					m.themeIdx = m.themeCursor
				}
			case "down", "j":
				if m.themeCursor < len(draw.Themes)-1 {
					m.themeCursor++
					m.themeIdx = m.themeCursor
				}
			case "enter":
				m.themeIdx = m.themeCursor
				m.themeOpen = false
				m.saveConfig()
			case "q", "ctrl+c":
				return m, tea.Quit
			}
			return m, nil
		}
		if m.helpOpen {
			switch msg.String() {
			case "esc", "?", "q", "ctrl+c":
				if msg.String() == "q" || msg.String() == "ctrl+c" {
					return m, tea.Quit
				}
				m.helpOpen = false
			}
			return m, nil
		}
		if m.kbdOpen {
			switch msg.String() {
			case "esc", "i":
				m.kbdOpen = false
			case "up", "k":
				if m.kbdCursor > 0 {
					m.kbdCursor--
				}
			case "down", "j":
				if m.kbdCursor < len(m.kbdItems)-1 {
					m.kbdCursor++
				}
			case "enter":
				if len(m.kbdItems) > 0 && m.kbdCursor >= 0 && m.kbdCursor < len(m.kbdItems) {
					sel := m.kbdItems[m.kbdCursor]
					if sel == "all keyboards" {
						sel = ""
					}
					m.kbdOpen = false
					if m.evMgr != nil {
						return m, switchKeyboardCmd(m.evMgr, sel)
					}
					m.baseCfg.Keyboard = sel
					m.saveConfig()
				} else {
					m.kbdOpen = false
				}
			case "q", "ctrl+c":
				return m, tea.Quit
			}
			return m, nil
		}
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		case "i":
			m.kbdItems = []string{"all keyboards"}
			m.kbdCursor = 0
			m.kbdOpen = true
			return m, loadKeyboardsCmd()
		case "t":
			m.themeIdx = (m.themeIdx + 1) % len(draw.Themes)
			m.saveConfig()
		case "T":
			m.themePrev = m.themeIdx
			m.themeCursor = m.themeIdx
			m.themeOpen = true
		case "c":
			m.colorIdx = (m.colorIdx + 1) % len(colorSlots)
			m.saveConfig()
		case "m":
			m.modeIdx = (m.modeIdx + 1) % len(draw.Modes)
			m.saveConfig()
		case "w":
			m.showWave = !m.showWave
			m.saveConfig()
		case "s":
			m.minimal = !m.minimal
			m.saveConfig()
		case "r":
			m.r.Reset()
		case "+", "=":
			if m.density == 0 {
				m.density = 1
			} else if m.density > 1 {
				m.density--
			}
			m.saveConfig()
		case "-", "_":
			if m.density == 0 {
				m.density = 3
			} else if m.density < 4 {
				m.density++
			}
			m.saveConfig()
		case "?":
			m.helpOpen = true
		}
		return m, nil

	case kbdListMsg:
		prevName := ""
		if m.kbdCursor >= 0 && m.kbdCursor < len(m.kbdItems) {
			prevName = m.kbdItems[m.kbdCursor]
		}
		m.kbdItems = msg.items
		m.kbdCursor = 0
		target := prevName
		if target == "" {
			target = m.baseCfg.Keyboard
		}
		if target == "" {
			target = "all keyboards"
		}
		for idx, name := range m.kbdItems {
			if name == target {
				m.kbdCursor = idx
				break
			}
		}
		return m, nil

	case kbdSwitchedMsg:
		if msg.err != nil {
			m.warn = draw.SanitizeText(msg.err.Error())
		} else {
			m.warn = ""
			m.baseCfg.Keyboard = msg.sel
			m.saveConfig()
		}
		return m, nil

	case errMsg:
		if msg.err == nil {
			return m, nil
		}
		// a keyboard died or a save failed: show it and schedule a reconnect check.
		// a SYN_DROPPED notice is different: the reader resyncs by itself at the
		// next SYN_REPORT, so restarting the device would only drop more input.
		m.warn = draw.SanitizeText(msg.err.Error())
		if errors.Is(msg.err, evdev.ErrDropped) {
			return m, waitErr(m.errs, m.done)
		}
		return m, tea.Batch(waitErr(m.errs, m.done), reconnectCmd())

	case reconnectMsg:
		if m.evMgr != nil {
			return m, switchKeyboardCmd(m.evMgr, m.baseCfg.Keyboard)
		}
		return m, nil

	case watchMsg:
		m.watchTick++
		cmds := []tea.Cmd{watchCmd()}
		if m.cfgPath != "" {
			if st, err := os.Stat(m.cfgPath); err == nil && !st.ModTime().Equal(m.cfgMod) {
				m.cfgMod = st.ModTime()
				cmds = append(cmds, func() tea.Msg { return reloadCfgMsg{} })
			}
		}
		// only scan /dev/input every 2s (8 x 250ms) so we don't hammer open/ioctl
		if m.watchTick%8 == 0 {
			if m.kbdOpen {
				cmds = append(cmds, loadKeyboardsCmd())
			} else if m.evMgr != nil {
				cmds = append(cmds, syncDevicesCmd(m.evMgr, m.baseCfg.Keyboard))
			}
		}
		return m, tea.Batch(cmds...)

	case reloadCfgMsg:
		if m.cfgPath != "" {
			if cfg, err := config.Load(m.cfgPath); err != nil {
				// keep the last known good config running, but say so
				m.warn = draw.SanitizeText(fmt.Sprintf("config reload failed (%v), keeping last known good", err))
			} else {
				m.baseCfg = cfg
				prevName := themeNameAt(m.themeIdx)
				draw.RegisterCustomThemes(cfg.CustomThemes)
				// resolve by name, not position: removing a custom theme
				// shrinks the slice out from under a stale numeric index
				m.themeIdx = resolveThemeIndex(cfg.Theme, prevName)
				m.themeCursor = clampIndex(m.themeCursor, len(draw.Themes))
				m.themePrev = clampIndex(m.themePrev, len(draw.Themes))
				if cfg.Color >= 0 && cfg.Color < len(colorSlots) {
					m.colorIdx = cfg.Color
				}
				for i, mode := range draw.Modes {
					if mode == cfg.Mode {
						m.modeIdx = i
						break
					}
				}
				m.showWave = cfg.ShowWaveEnabled()
				m.showActiveKPM = cfg.ShowActiveKPMEnabled()
				// only override minimal when the file actually sets it, so a
				// config without the field can't clobber the --minimal flag
				if cfg.Minimal != nil {
					m.minimal = *cfg.Minimal
				}
				m.density = cfg.Density
				m.warn = ""
			}
		}
		return m, nil

	case hitMsg:
		t := time.Time(msg)
		m.now = t
		m.r.Tap(t)
		return m, waitHit(m.hits, m.done)

	case tickMsg:
		t := time.Time(msg)
		m.now = t
		m.r.Tick(t)
		return m, tickCmd(m.fps)
	}
	return m, nil
}

// themeNameAt, modeNameAt and colorSlotAt are bounds-safe accessors: indexes
// can go stale when themes are removed at reload, and a panic in save/view
// paths is never the right outcome for a config edit.
func themeNameAt(idx int) string {
	n := len(draw.Themes)
	if n == 0 {
		return ""
	}
	return draw.Themes[wrapIndex(idx, n)].Name
}

func modeNameAt(idx int) string {
	n := len(draw.Modes)
	if n == 0 {
		return ""
	}
	return draw.Modes[wrapIndex(idx, n)]
}

func colorSlotAt(idx int) int {
	return colorSlots[wrapIndex(idx, len(colorSlots))]
}

func wrapIndex(idx, n int) int {
	return ((idx % n) + n) % n
}

func clampIndex(idx, n int) int {
	if n <= 0 || idx < 0 {
		return 0
	}
	if idx >= n {
		return n - 1
	}
	return idx
}

// resolveThemeIndex finds want in the theme list, falling back to the
// previously active theme, then to catppuccin, then to the first theme.
func resolveThemeIndex(want, fallback string) int {
	for _, name := range []string{want, fallback, "catppuccin"} {
		if name == "" {
			continue
		}
		for i, th := range draw.Themes {
			if th.Name == name {
				return i
			}
		}
	}
	return 0
}

func (m *model) saveConfig() {
	if m.cfgPath == "" {
		return
	}
	sw := m.showWave
	sak := m.showActiveKPM
	min := m.minimal
	cfg := m.baseCfg
	cfg.Theme = themeNameAt(m.themeIdx)
	cfg.Color = clampIndex(m.colorIdx, len(colorSlots))
	cfg.Mode = modeNameAt(m.modeIdx)
	cfg.ShowWave = &sw
	cfg.ShowActiveKPM = &sak
	cfg.Minimal = &min
	cfg.Density = m.density
	if cfg.WaveTauMs == 0 {
		cfg.WaveTauMs = config.DefaultWaveTauMs
	}
	if cfg.ActiveThresholdMs == 0 {
		cfg.ActiveThresholdMs = config.DefaultActiveThresholdMs
	}
	if cfg.Decay == 0 {
		cfg.Decay = config.DefaultDecay
	}
	if cfg.Sensitivity == 0 {
		cfg.Sensitivity = config.DefaultSensitivity
	}
	if cfg.FPS == 0 {
		cfg.FPS = m.fps
	}
	if err := config.Save(m.cfgPath, cfg); err != nil {
		m.warn = draw.SanitizeText(fmt.Sprintf("couldn't save config (%v), theme changes won't stick", err))
		return
	}
	m.baseCfg = cfg
	if st, err := os.Stat(m.cfgPath); err == nil {
		m.cfgMod = st.ModTime()
	}
}

func (m model) View() tea.View {
	content := draw.RenderWithOptions(m.r, m.now, m.w, m.h, m.themeIdx, colorSlotAt(m.colorIdx), m.minimal, draw.Options{
		Mode:          modeNameAt(m.modeIdx),
		ShowWave:      m.showWave,
		ShowActiveKPM: m.showActiveKPM,
		Density:       m.density,
	})
	if m.warn != "" && m.w > 0 {
		warn := draw.TruncateWidth(m.warn, m.w)
		content += "\n" + lipgloss.NewStyle().Foreground(lipgloss.Color("#f9e2af")).Render(warn)
	}
	if m.helpOpen {
		content = renderHelpPopup(m.themeIdx, colorSlotAt(m.colorIdx), m.w, m.h)
	} else if m.themeOpen {
		content = renderThemePopup(m.themeCursor, m.w, m.h)
	} else if m.kbdOpen {
		content = renderKeyboardPopup(m.kbdItems, m.kbdCursor, m.themeIdx, colorSlotAt(m.colorIdx), m.w, m.h)
	}
	v := tea.NewView(content)
	v.AltScreen = true
	return v
}

func loadKeyboardsCmd() tea.Cmd {
	return func() tea.Msg {
		return kbdListMsg{items: usableKeyboardNames()}
	}
}

func switchKeyboardCmd(mgr *evdev.Manager, sel string) tea.Cmd {
	return func() tea.Msg {
		_, err := mgr.Switch(sel)
		return kbdSwitchedMsg{sel: sel, err: err}
	}
}

func syncDevicesCmd(mgr *evdev.Manager, sel string) tea.Cmd {
	return func() tea.Msg {
		changed, err := mgr.Sync(sel)
		if !changed && err == nil {
			return nil
		}
		return kbdSwitchedMsg{sel: sel, err: err}
	}
}

func reconnectCmd() tea.Cmd {
	return tea.Tick(2*time.Second, func(time.Time) tea.Msg {
		return reconnectMsg{}
	})
}

func usableKeyboardNames() []string {
	out := []string{"all keyboards"}
	seen := map[string]bool{"all keyboards": true}
	for _, d := range evdev.ListDevices() {
		if !d.Usable || d.Name == "" || seen[d.Name] {
			continue
		}
		seen[d.Name] = true
		out = append(out, d.Name)
	}
	return out
}

func renderHelpPopup(themeIdx, colorIdx, w, h int) string {
	if w < 1 {
		w = 1
	}
	if h < 1 {
		h = 1
	}
	n := len(draw.Themes)
	th := draw.Themes[((themeIdx%n)+n)%n]
	var keyStyle, descStyle, boxStyle lipgloss.Style
	if th.Name == "ansi" {
		keyStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.ANSIColor(colorIdx + 8))
		descStyle = lipgloss.NewStyle().Foreground(lipgloss.ANSIColor(colorIdx))
		boxStyle = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.ANSIColor(colorIdx)).Padding(0, 1)
	} else {
		keyStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color(th.Stops[4]))
		descStyle = lipgloss.NewStyle().Foreground(lipgloss.Color(th.Stops[1]))
		boxStyle = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color(th.Stops[2])).Padding(0, 1)
	}
	entries := [][2]string{
		{"i", "keyboards"},
		{"t / T", "theme / picker"},
		{"c", "ansi color"},
		{"m", "mode"},
		{"w", "wave overlay"},
		{"s", "minimal"},
		{"+ / -", "bar count"},
		{"r", "reset stats"},
		{"?", "close help"},
		{"q", "quit"},
	}
	var b strings.Builder
	for i, e := range entries {
		if i > 0 {
			b.WriteByte('\n')
		}
		b.WriteString(keyStyle.Render(fmt.Sprintf("%-6s", e[0])) + " " + descStyle.Render(e[1]))
	}
	return lipgloss.Place(w, h, lipgloss.Center, lipgloss.Center, boxStyle.Render(b.String()))
}

func renderThemePopup(cursor, w, h int) string {
	if w < 1 {
		w = 1
	}
	if h < 1 {
		h = 1
	}
	maxRows := max(3, h-4)
	start := 0
	if cursor >= maxRows {
		start = cursor - maxRows + 1
	}
	end := min(len(draw.Themes), start+maxRows)
	var b strings.Builder
	for i := start; i < end; i++ {
		if i > start {
			b.WriteByte('\n')
		}
		prefix := "  "
		if i == cursor {
			prefix = "> "
		}
		th := draw.Themes[i]
		var swatch string
		if th.Name == "ansi" {
			dot := lipgloss.NewStyle().Foreground(lipgloss.ANSIColor(colorSlots[0])).Render("●")
			swatch = dot + " " + dot + " " + dot
		} else {
			swatch = lipgloss.NewStyle().Foreground(lipgloss.Color(th.Stops[0])).Render("●") + " " +
				lipgloss.NewStyle().Foreground(lipgloss.Color(th.Stops[2])).Render("●") + " " +
				lipgloss.NewStyle().Foreground(lipgloss.Color(th.Stops[4])).Render("●")
		}
		name := draw.TruncateWidth(draw.SanitizeText(th.Name), max(1, w-10))
		if i == cursor {
			name = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#89b4fa")).Render(name)
		}
		b.WriteString(prefix + swatch + "  " + name)
	}
	box := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("#585b70")).
		Padding(0, 1).
		Render(b.String())
	return lipgloss.Place(w, h, lipgloss.Center, lipgloss.Center, box)
}

func renderKeyboardPopup(items []string, cursor, themeIdx, colorIdx, w, h int) string {
	if w < 1 {
		w = 1
	}
	if h < 1 {
		h = 1
	}
	n := len(draw.Themes)
	th := draw.Themes[((themeIdx%n)+n)%n]
	var selStyle, itemStyle, boxStyle lipgloss.Style
	if th.Name == "ansi" {
		selStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.ANSIColor(colorIdx + 8))
		itemStyle = lipgloss.NewStyle().Foreground(lipgloss.ANSIColor(colorIdx))
		boxStyle = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.ANSIColor(colorIdx)).Padding(0, 1)
	} else {
		selStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color(th.Stops[4]))
		itemStyle = lipgloss.NewStyle().Foreground(lipgloss.Color(th.Stops[1]))
		boxStyle = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color(th.Stops[2])).Padding(0, 1)
	}
	var b strings.Builder
	for i, name := range items {
		if i > 0 {
			b.WriteByte('\n')
		}
		prefix := "  "
		if i == cursor {
			prefix = "> "
		}
		line := draw.TruncateWidth(prefix+draw.SanitizeText(name), max(1, w-4))
		if i == cursor {
			line = selStyle.Render(line)
		} else {
			line = itemStyle.Render(line)
		}
		b.WriteString(line)
	}
	return lipgloss.Place(w, h, lipgloss.Center, lipgloss.Center, boxStyle.Render(b.String()))
}

func runDemo(ch chan<- time.Time, done <-chan struct{}) {
	for {
		burst := 6 + rand.IntN(14)
		for i := 0; i < burst; i++ {
			delay := time.Duration(45+rand.IntN(95)) * time.Millisecond
			select {
			case <-done:
				return
			case <-time.After(delay):
			}
			select {
			case ch <- time.Now():
			case <-done:
				return
			}
		}
		pause := time.Duration(350+rand.IntN(900)) * time.Millisecond
		select {
		case <-done:
			return
		case <-time.After(pause):
		}
	}
}

func main() {
	device := flag.String("device", "", "evdev keyboard path (default: auto-detect)")
	demo := flag.Bool("demo", false, "run synthetic bursty typing loop")
	minimal := flag.Bool("minimal", false, "hide the stats footer")
	themeName := flag.String("theme", "catppuccin", "starting color theme name")
	modeFlag := flag.String("mode", "", "visualization mode: bars, waveform, mirrored")
	listDevices := flag.Bool("list-devices", false, "list detected keyboard devices and exit")
	showVersion := flag.Bool("version", false, "print version and exit")
	flag.Usage = func() {
		title := lipgloss.NewStyle().Foreground(lipgloss.Color("#cba6f7")).Bold(true).Render("tapa")
		dim := lipgloss.NewStyle().Faint(true)
		opt := lipgloss.NewStyle().Foreground(lipgloss.Color("#89b4fa"))

		fmt.Fprintf(os.Stderr, "%s %s\n\n", title, dim.Render("cava for your keyboard"))
		fmt.Fprintf(os.Stderr, "%s\n", dim.Render("usage:"))
		fmt.Fprintf(os.Stderr, "  tapa [flags]\n\n")
		fmt.Fprintf(os.Stderr, "%s\n", dim.Render("flags:"))
		fmt.Fprintf(os.Stderr, "  %s  evdev keyboard path (default: auto-detect)\n", opt.Render("--device string"))
		fmt.Fprintf(os.Stderr, "  %s           run synthetic bursty typing loop\n", opt.Render("--demo"))
		fmt.Fprintf(os.Stderr, "  %s   list detected keyboard devices and exit\n", opt.Render("--list-devices"))
		fmt.Fprintf(os.Stderr, "  %s        hide the stats footer\n", opt.Render("--minimal"))
		fmt.Fprintf(os.Stderr, "  %s    visualization mode (bars, waveform, mirrored)\n", opt.Render("--mode string"))
		fmt.Fprintf(os.Stderr, "  %s   starting theme (default: catppuccin)\n", opt.Render("--theme string"))
		fmt.Fprintf(os.Stderr, "  %s        print version and exit\n", opt.Render("--version"))
		fmt.Fprintf(os.Stderr, "\n%s\n", dim.Render("keys:"))
		fmt.Fprintf(os.Stderr, "  %s   cycle theme    %s   cycle ansi color\n", opt.Render("t"), opt.Render("c"))
		fmt.Fprintf(os.Stderr, "  %s   cycle mode     %s   toggle rolling wave\n", opt.Render("m"), opt.Render("w"))
		fmt.Fprintf(os.Stderr, "  %s   toggle stats   %s   reset stats    %s   quit\n", opt.Render("s"), opt.Render("r"), opt.Render("q"))
	}
	flag.Parse()

	if err := validateArgs(flag.Args(), *demo, *device); err != nil {
		fmt.Fprintln(os.Stderr, err)
		flag.Usage()
		os.Exit(2)
	}

	if *showVersion {
		fmt.Printf("tapa %s\n", version)
		return
	}

	if *listDevices {
		title := lipgloss.NewStyle().Foreground(lipgloss.Color("#cba6f7")).Bold(true)
		dim := lipgloss.NewStyle().Faint(true)
		pathStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#89b4fa"))
		okStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#a6e3a1"))
		badStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#f38ba8"))
		warnStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#f9e2af"))

		infos := evdev.ListDevices()
		fmt.Printf("%s %s\n\n", title.Render("tapa"), dim.Render("detected keyboards"))
		if len(infos) == 0 {
			fmt.Println(dim.Render("none found under /dev/input"))
			return
		}

		for _, info := range infos {
			name := info.Name
			if name == "" {
				name = "(unknown)"
			}
			state := okStyle.Render("ok")
			if !info.Usable {
				state = badStyle.Render("unusable")
			}
			if !info.Accessible {
				state = badStyle.Render("no access")
			}
			fmt.Printf("  %s  %s  %s\n", state, pathStyle.Render(info.Path), dim.Render(name))
			if info.Reason != "" {
				fmt.Printf("      %s\n", warnStyle.Render(info.Reason))
			}
		}
		return
	}

	themeSet := false
	modeSet := false
	flag.Visit(func(f *flag.Flag) {
		switch f.Name {
		case "theme":
			themeSet = true
		case "mode":
			modeSet = true
		}
	})

	cfgPath, cfgErr := config.Path()
	if cfgErr != nil {
		printWarn(fmt.Errorf("no config path available (%v), preferences won't be saved", cfgErr))
		cfgPath = ""
	}
	var cfg config.Config
	if cfgPath != "" {
		var lerr error
		cfg, lerr = config.Load(cfgPath)
		if lerr != nil {
			// a broken config must not crash tapa, but it also must not
			// fail silently: say so once, then start fresh
			printWarn(fmt.Errorf("config at %s looks broken (%v), starting fresh", cfgPath, lerr))
			cfg = config.Config{}
		}
	}

	draw.RegisterCustomThemes(cfg.CustomThemes)

	selectedTheme := *themeName
	if !themeSet && cfg.Theme != "" {
		selectedTheme = cfg.Theme
	}

	themeIdx := -1
	for i, th := range draw.Themes {
		if th.Name == selectedTheme {
			themeIdx = i
			break
		}
	}
	if themeIdx == -1 && !themeSet {
		// fall back to default if a saved config references a removed theme
		for i, th := range draw.Themes {
			if th.Name == *themeName {
				themeIdx = i
				break
			}
		}
	}
	if themeIdx == -1 {
		printErr(fmt.Errorf("unknown theme %q (available: %s)", selectedTheme, strings.Join(draw.ThemeNames(), ", ")))
		os.Exit(1)
	}

	selectedMode := config.DefaultMode
	if cfg.Mode != "" {
		selectedMode = cfg.Mode
	}
	if modeSet && *modeFlag != "" {
		selectedMode = strings.ToLower(strings.TrimSpace(*modeFlag))
	}
	modeIdx := -1
	for i, md := range draw.Modes {
		if md == selectedMode {
			modeIdx = i
			break
		}
	}
	if modeIdx == -1 {
		printErr(fmt.Errorf("unknown mode %q (available: %s)", selectedMode, strings.Join(draw.Modes, ", ")))
		os.Exit(1)
	}

	colorIdx := cfg.Color
	if colorIdx < 0 || colorIdx >= len(colorSlots) {
		colorIdx = 0
	}

	fpsVal := cfg.FPS
	if fpsVal <= 0 {
		fpsVal = defaultFPS
	}

	rOpts := rhythm.Options{
		Decay:       cfg.Decay,
		Sensitivity: cfg.Sensitivity,
	}
	if cfg.WaveTauMs > 0 {
		rOpts.WaveTau = time.Duration(cfg.WaveTauMs) * time.Millisecond
	}
	if cfg.ActiveThresholdMs > 0 {
		rOpts.ActiveThreshold = time.Duration(cfg.ActiveThresholdMs) * time.Millisecond
	}

	hits := make(chan time.Time, 256)
	errs := make(chan error, 16)
	done := make(chan struct{})
	defer close(done)

	var evMgr *evdev.Manager
	if *demo {
		go runDemo(hits, done)
	} else {
		evMgr = evdev.NewManager(hits, errs)
		defer evMgr.Close()
		sel := *device
		if sel == "" {
			sel = cfg.Keyboard
		}
		warnings, err := evMgr.Switch(sel)
		if err != nil {
			printErr(err)
			evMgr.Close()
			os.Exit(1)
		}
		for _, w := range warnings {
			printWarn(w)
		}
	}

	m := model{
		r:             rhythm.NewWithOptions(40, rOpts),
		hits:          hits,
		errs:          errs,
		done:          done,
		w:             40,
		h:             8,
		themeIdx:      themeIdx,
		colorIdx:      colorIdx,
		modeIdx:       modeIdx,
		showWave:      cfg.ShowWaveEnabled(),
		showActiveKPM: cfg.ShowActiveKPMEnabled(),
		fps:           fpsVal,
		minimal:       *minimal || cfg.MinimalEnabled(),
		density:       cfg.Density,
		cfgPath:       cfgPath,
		baseCfg:       cfg,
		evMgr:         evMgr,
		now:           time.Now(),
	}

	// ask the terminal for its real ansi palette before bubbletea starts
	// reading the tty. two readers on one terminal eat each other's input,
	// and the render path only ever looks at the cache from here on.
	if draw.Themes[themeIdx].Name == "ansi" {
		draw.PrewarmANSIColors(colorSlots)
	}

	p := tea.NewProgram(m)
	sighup := make(chan os.Signal, 1)
	signal.Notify(sighup, syscall.SIGHUP)
	defer signal.Stop(sighup)
	go func() {
		for {
			select {
			case <-sighup:
				p.Send(reloadCfgMsg{})
			case <-done:
				return
			}
		}
	}()
	finalModel, err := p.Run()
	if err != nil {
		printErr(err)
		// os.Exit skips the deferred cleanup, so stop the input producers
		// explicitly before dying (single close: the defer will not run)
		close(done)
		if evMgr != nil {
			evMgr.Close()
		}
		os.Exit(1)
	}
	if fm, ok := finalModel.(model); ok && fm.warn != "" {
		printWarn(fmt.Errorf("%s", fm.warn))
	}
}

// validateargs rejects flag combinations that make no sense, instead of
// quietly ignoring whatever the user typed.
func validateArgs(args []string, demo bool, device string) error {
	if len(args) > 0 {
		return fmt.Errorf("unexpected arguments: %s", strings.Join(args, " "))
	}
	if demo && device != "" {
		return fmt.Errorf("--demo and --device can't be used together: demo invents typing, device picks a real keyboard, pick one")
	}
	return nil
}

// printwarn and printerr sanitize before printing: device names and config
// contents are untrusted text and must not smuggle escape sequences into
// the user's terminal via an error message.
func printWarn(err error) {
	label := lipgloss.NewStyle().Foreground(lipgloss.Color("#f9e2af")).Bold(true).Render("WARN")
	msg := lipgloss.NewStyle().Foreground(lipgloss.Color("#f5e0dc")).Render(draw.SanitizeText(err.Error()))
	fmt.Fprintf(os.Stderr, "%s %s\n", label, msg)
}

func printErr(err error) {
	label := lipgloss.NewStyle().Foreground(lipgloss.Color("#f7768e")).Bold(true).Render("ERROR")
	msg := lipgloss.NewStyle().Foreground(lipgloss.Color("#ff9e64")).Render(draw.SanitizeText(err.Error()))
	fmt.Fprintf(os.Stderr, "%s %s\n", label, msg)
}
