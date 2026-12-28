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
	version = "0.3.0"
	fps     = 60
)

var colorSlots = []int{6, 4, 5, 2, 3, 1, 7}

type tickMsg time.Time
type hitMsg time.Time
type errMsg struct{ err error }

type model struct {
	r        *rhythm.State
	hits     <-chan time.Time
	errs     <-chan error
	done     <-chan struct{}
	w, h     int
	themeIdx int
	colorIdx int
	minimal  bool
	cfgPath  string
	warn     string
	now      time.Time
}

func (m model) Init() tea.Cmd {
	return tea.Batch(tickCmd(), waitHit(m.hits, m.done), waitErr(m.errs, m.done))
}

func tickCmd() tea.Cmd {
	return tea.Tick(time.Second/fps, func(t time.Time) tea.Msg {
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
		case e := <-ch:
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
		case "r":
			m.r.Reset()
		}
		return m, nil

	case errMsg:
		// a keyboard died or a save failed: show it instead of going quiet
		m.warn = msg.err.Error()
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
		return m, tickCmd()
	}
	return m, nil
}

func (m *model) saveConfig() {
	if m.cfgPath == "" {
		return
	}
	if err := config.Save(m.cfgPath, config.Config{
		Theme: draw.Themes[m.themeIdx].Name,
		Color: m.colorIdx,
	}); err != nil {
		m.warn = fmt.Sprintf("couldn't save config (%v), theme changes won't stick", err)
	}
}

func (m model) View() tea.View {
	content := draw.Render(m.r, m.now, m.w, m.h, m.themeIdx, colorSlots[m.colorIdx], m.minimal)
	if m.warn != "" && m.w > 0 {
		warn := m.warn
		if r := []rune(warn); len(r) > m.w {
			warn = string(r[:m.w])
		}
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
		fmt.Fprintf(os.Stderr, "  %s        hide the stats footer\n", opt.Render("--minimal"))
		fmt.Fprintf(os.Stderr, "  %s   starting theme (default: catppuccin)\n", opt.Render("--theme string"))
		fmt.Fprintf(os.Stderr, "  %s        print version and exit\n", opt.Render("--version"))
		fmt.Fprintf(os.Stderr, "\n%s\n", dim.Render("keys:"))
		fmt.Fprintf(os.Stderr, "  %s   cycle theme    %s   cycle ansi color\n", opt.Render("t"), opt.Render("c"))
		fmt.Fprintf(os.Stderr, "  %s   reset stats    %s   quit\n", opt.Render("r"), opt.Render("q"))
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

	themeSet := false
	flag.Visit(func(f *flag.Flag) {
		if f.Name == "theme" {
			themeSet = true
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

	colorIdx := cfg.Color
	if colorIdx < 0 || colorIdx >= len(colorSlots) {
		colorIdx = 0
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
		r:        rhythm.New(40),
		hits:     hits,
		errs:     errs,
		done:     done,
		w:        40,
		h:        8,
		themeIdx: themeIdx,
		colorIdx: colorIdx,
		minimal:  *minimal,
		cfgPath:  cfgPath,
		now:      time.Now(),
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

// validateArgs rejects flag combinations that make no sense, instead of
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

func printWarn(err error) {
	label := lipgloss.NewStyle().Foreground(lipgloss.Color("#f9e2af")).Bold(true).Render("WARN")
	msg := lipgloss.NewStyle().Foreground(lipgloss.Color("#f5e0dc")).Render(err.Error())
	fmt.Fprintf(os.Stderr, "%s %s\n", label, msg)
}

func printErr(err error) {
	label := lipgloss.NewStyle().Foreground(lipgloss.Color("#f7768e")).Bold(true).Render("ERROR")
	msg := lipgloss.NewStyle().Foreground(lipgloss.Color("#ff9e64")).Render(err.Error())
	fmt.Fprintf(os.Stderr, "%s %s\n", label, msg)
}
