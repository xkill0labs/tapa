package main

import (
	"flag"
	"fmt"
	"math/rand/v2"
	"os"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/xkill0labs/tapa/internal/config"
	"github.com/xkill0labs/tapa/internal/draw"
	"github.com/xkill0labs/tapa/internal/evdev"
	"github.com/xkill0labs/tapa/internal/rhythm"
)

const (
	version    = "0.4.0"
	defaultFPS = 60
)

var colorSlots = []int{6, 4, 5, 2, 3, 1, 7}

type tickMsg time.Time
type hitMsg time.Time
type errMsg struct{ err error }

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
	cfgPath       string
	baseCfg       config.Config
	warn          string
	now           time.Time
}

func (m model) Init() tea.Cmd {
	return tea.Batch(tickCmd(m.fps), waitHit(m.hits, m.done), waitErr(m.errs, m.done))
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
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		case "t":
			m.themeIdx = (m.themeIdx + 1) % len(draw.Themes)
			m.saveConfig()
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
		case "r":
			m.r.Reset()
		}
		return m, nil

	case errMsg:
		if msg.err == nil {
			return m, nil
		}
		// a keyboard died or a save failed: show it instead of going quiet
		m.warn = draw.SanitizeText(msg.err.Error())
		return m, waitErr(m.errs, m.done)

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

func (m *model) saveConfig() {
	if m.cfgPath == "" {
		return
	}
	sw := m.showWave
	sak := m.showActiveKPM
	cfg := m.baseCfg
	cfg.Theme = draw.Themes[m.themeIdx].Name
	cfg.Color = m.colorIdx
	cfg.Mode = draw.Modes[m.modeIdx]
	cfg.ShowWave = &sw
	cfg.ShowActiveKPM = &sak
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
		m.warn = fmt.Sprintf("couldn't save config (%v), theme changes won't stick", err)
	}
}

func (m model) View() tea.View {
	content := draw.RenderWithOptions(m.r, m.now, m.w, m.h, m.themeIdx, colorSlots[m.colorIdx], m.minimal, draw.Options{
		Mode:          draw.Modes[m.modeIdx],
		ShowWave:      m.showWave,
		ShowActiveKPM: m.showActiveKPM,
	})
	if m.warn != "" && m.w > 0 {
		warn := draw.TruncateWidth(m.warn, m.w)
		content += "\n" + lipgloss.NewStyle().Foreground(lipgloss.Color("#f9e2af")).Render(warn)
	}
	v := tea.NewView(content)
	v.AltScreen = true
	return v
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

	if *demo {
		go runDemo(hits, done)
	} else {
		files, opened, warnings, err := evdev.Open(*device)
		if err != nil {
			printErr(err)
			os.Exit(1)
		}
		for _, w := range warnings {
			printWarn(w)
		}
		for i, f := range files {
			f := f
			defer func() { _ = f.Close() }()
			go evdev.Read(opened[i], f, hits, done, errs)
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
		minimal:       *minimal,
		cfgPath:       cfgPath,
		baseCfg:       cfg,
		now:           time.Now(),
	}

	// ask the terminal for its real ansi palette before bubbletea starts
	// reading the tty. two readers on one terminal eat each other's input,
	// and the render path only ever looks at the cache from here on.
	if draw.Themes[themeIdx].Name == "ansi" {
		draw.PrewarmANSIColors(colorSlots)
	}

	p := tea.NewProgram(m)
	finalModel, err := p.Run()
	if err != nil {
		printErr(err)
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
