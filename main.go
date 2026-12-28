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
)

const version = "0.2.0"

// 60fps keeps the bars fluid without chewing through cpu in a corner pane
const fps = 60

var colorSlots = []int{6, 4, 5, 2, 3, 1, 7}

type tickMsg time.Time
type hitMsg time.Time

type model struct {
	r        *rhythm
	hits     <-chan time.Time
	done     <-chan struct{}
	w, h     int
	themeIdx int
	colorIdx int
	minimal  bool
	now      time.Time
}

func (m model) Init() tea.Cmd {
	return tea.Batch(tickCmd(), waitHit(m.hits, m.done))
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

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.w = msg.Width
		m.h = msg.Height
		// match the bin count to the pane width so bars stay sharp on resize
		m.r.resize(m.w)
		return m, nil

	case tea.KeyPressMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		case "t":
			m.themeIdx = (m.themeIdx + 1) % len(themes)
		case "c":
			m.colorIdx = (m.colorIdx + 1) % len(colorSlots)
		case "r":
			m.r.resetPeak()
		}
		return m, nil

	case hitMsg:
		t := time.Time(msg)
		m.now = t
		m.r.tap(t)
		return m, waitHit(m.hits, m.done)

	case tickMsg:
		t := time.Time(msg)
		m.now = t
		m.r.tick(t)
		return m, tickCmd()
	}
	return m, nil
}

func (m model) View() tea.View {
	content := render(m.r, m.now, m.w, m.h, m.themeIdx, colorSlots[m.colorIdx], m.minimal)
	v := tea.NewView(content)
	v.AltScreen = true
	return v
}

// synthetic bursty typing so anyone can try tapa without touching the input group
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

	if *showVersion {
		fmt.Printf("tapa %s\n", version)
		return
	}

	themeIdx := -1
	for i, th := range themes {
		if th.name == *themeName {
			themeIdx = i
			break
		}
	}
	if themeIdx == -1 {
		names := make([]string, len(themes))
		for i, th := range themes {
			names[i] = th.name
		}
		printErr(fmt.Errorf("unknown theme %q (available: %s)", *themeName, strings.Join(names, ", ")))
		os.Exit(1)
	}

	hits := make(chan time.Time, 64)
	done := make(chan struct{})
	defer close(done)

	if *demo {
		go runDemo(hits, done)
	} else {
		files, _, err := openEvdevs(*device)
		if err != nil {
			printErr(err)
			os.Exit(1)
		}
		for _, f := range files {
			f := f
			defer func() { _ = f.Close() }()
			go readEvdev(f, hits, done)
		}
	}

	m := model{
		r:        newRhythm(40),
		hits:     hits,
		done:     done,
		w:        40,
		h:        8,
		themeIdx: themeIdx,
		minimal:  *minimal,
		now:      time.Now(),
	}

	p := tea.NewProgram(m)
	if _, err := p.Run(); err != nil {
		printErr(err)
		os.Exit(1)
	}
}

func printErr(err error) {
	label := lipgloss.NewStyle().Foreground(lipgloss.Color("#f7768e")).Bold(true).Render("ERROR")
	msg := lipgloss.NewStyle().Foreground(lipgloss.Color("#ff9e64")).Render(err.Error())
	fmt.Fprintf(os.Stderr, "%s %s\n", label, msg)
}
