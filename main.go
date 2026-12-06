package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	"charm.land/bubbles/v2/timer"
	tea "charm.land/bubbletea/v2"
)

type model struct {
	seconds_left int
	interval     int
	timer        timer.Model
}

func initialModel(minutes int, repeats int) model {
	timeout := time.Minute * time.Duration(minutes)

	return model{
		timer:        timer.New(timeout, timer.WithInterval(time.Millisecond)),
		interval:     0,
		seconds_left: 0,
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

	case tea.KeyPressMsg:

		switch msg.String() {

		case "ctrl+c", "q":
			return m, tea.Quit

		}
	}

	return m, nil
}

func (m model) View() tea.View {
	hours := m.seconds_left / (60 * 60)
	minutes := m.seconds_left / 60
	seconds := m.seconds_left - hours*60*60 - minutes*60

	s := fmt.Sprintf("%02d:%02d:%02d", hours, minutes, seconds)
	s += "\nPress q to quit.\n"

	s = m.timer.View()

	return tea.NewView(s)
}

func main() {
	minutesPtr := flag.Int("minutes", 10, "minutes per interval")
	repeatsPtr := flag.Int("repeats", 1, "number of times the interval is repeated")

	p := tea.NewProgram(initialModel())
	if _, err := p.Run(); err != nil {
		fmt.Printf("Alas, there's been an error: %v", err)
		os.Exit(1)
	}
}
