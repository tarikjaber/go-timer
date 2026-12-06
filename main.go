package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	"charm.land/bubbles/v2/timer"
	tea "charm.land/bubbletea/v2"
	"github.com/gen2brain/beeep"
)

type model struct {
	timer   timer.Model
	timeout time.Duration
	repeats int
	current int
}

func initialModel(minutes int, repeats int) model {
	timeout := time.Minute * time.Duration(minutes)

	return model{
		timer:   timer.New(timeout),
		timeout: timeout,
		repeats: repeats,
		current: 1,
	}
}

func (m model) Init() tea.Cmd {
	return m.timer.Init()
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	case timer.TickMsg:
		var cmd tea.Cmd
		m.timer, cmd = m.timer.Update(msg)
		return m, cmd

	case timer.TimeoutMsg:
		note := notify(m.notification())
		if m.repeats != 0 && m.current >= m.repeats {
			return m, tea.Sequence(note, tea.Quit)
		}

		m.current++
		m.timer = timer.New(m.timeout)
		return m, tea.Batch(note, m.timer.Init())

	case tea.KeyPressMsg:

		switch msg.String() {

		case "ctrl+c", "q":
			return m, tea.Quit

		}
	}

	return m, nil
}

func (m model) View() tea.View {
	remaining := m.timer.View()

	s := remaining
	if m.repeats == 0 {
		s += fmt.Sprintf("\n%d", m.current)
	} else if m.repeats != 1 {
		s += fmt.Sprintf("\n%d / %d", m.current, m.repeats)
	}

	v := tea.NewView(s)
	v.WindowTitle = remaining
	return v
}

func (m model) notification() string {
	switch {
	case m.repeats == 1:
		return "Interval complete"
	case m.repeats == 0:
		return fmt.Sprintf("Interval %d complete", m.current)
	default:
		return fmt.Sprintf("Interval %d / %d complete", m.current, m.repeats)
	}
}

func notify(body string) tea.Cmd {
	return func() tea.Msg {
		_ = beeep.Notify("Timer", body, "")
		return nil
	}
}

func main() {
	minutesPtr := flag.Int("minutes", 10, "minutes per interval")
	repeatsPtr := flag.Int("repeats", 1, "number of intervals, 0 repeats forever")

	flag.Parse()

	if *minutesPtr < 1 || *repeatsPtr < 0 {
		fmt.Fprintln(os.Stderr, "-minutes must be at least 1 and -repeats must be 0 or more")
		os.Exit(1)
	}

	beeep.AppName = "Timer"

	p := tea.NewProgram(initialModel(*minutesPtr, *repeatsPtr))
	if _, err := p.Run(); err != nil {
		fmt.Printf("Alas, there's been an error: %v", err)
		os.Exit(1)
	}
}
