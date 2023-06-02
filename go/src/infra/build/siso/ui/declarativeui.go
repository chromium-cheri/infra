// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package ui

import (
	"fmt"
	"strings"
	"time"

	bubblesSpinner "github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/maruel/subcommands"
	"go.chromium.org/luci/common/cli"
)

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

type printLinesMsg []string
type startSpinnerMsg string
type stopSpinnerMsg struct {
	err error
}

type appFinishedMsg int

type model struct {
	app    func() int
	result int
	output []string
	// Spinner vars are set when a long running operation should be shown with a spinner.
	spinner        bubblesSpinner.Model
	spinnerStarted time.Time
	spinnerText    string
}

func (m model) Init() tea.Cmd {
	return tea.Batch(
		func() tea.Msg {
			return appFinishedMsg(m.app())
		},
		m.spinner.Tick)
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case printLinesMsg:
		lines := []string(msg)
		newOutput := m.output
		if len(lines) > 0 && lines[0] == "\n" {
			lines = lines[1:]
		} else {
			// Clear up to the last N lines, where N is len(lines).
			newOutput = m.output[:len(m.output)-min(len(m.output), len(lines))]
		}
		for _, line := range lines {
			// Strip trailing \n, it's used as a hack to ensure newlines in implui.
			newOutput = append(newOutput, strings.TrimSuffix(line, "\n"))
		}
		m.output = newOutput
		return m, nil
	case appFinishedMsg:
		m.result = int(msg)
		return m, nil
	case startSpinnerMsg:
		m.spinnerStarted = time.Now()
		m.spinnerText = string(msg)
		return m, nil
	case stopSpinnerMsg:
		err := msg.err
		if err != nil {
			m.output = append(m.output, fmt.Sprintf("%s failed %s %v", m.spinnerText, time.Since(m.spinnerStarted), err), "")
		} else {
			m.output = append(m.output, fmt.Sprintf("%s done %s", m.spinnerText, time.Since(m.spinnerStarted)), "")
		}
		m.spinnerText = ""
		return m, nil
	case bubblesSpinner.TickMsg:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c":
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m model) View() string {
	greenBg := lipgloss.NewStyle().Bold(true).Background(lipgloss.Color("2")).Foreground(lipgloss.Color("0"))
	header := greenBg.Render("siso experimental ui "+m.spinner.View()) + "\n"
	lines := m.output[:]
	if m.spinnerText != "" {
		lines = append(lines, m.spinnerText+m.spinner.View())
	}
	return header + strings.Join(lines, "\n")
}

type declui struct {
	model   model
	program *tea.Program
}

func (u *declui) Run(app *cli.Application) int {
	u.model = model{
		app:     func() int { return subcommands.Run(app, nil) },
		spinner: bubblesSpinner.New(bubblesSpinner.WithSpinner(bubblesSpinner.Line)),
	}
	u.program = tea.NewProgram(u.model)
	if _, err := u.program.Run(); err != nil {
		fmt.Printf("Unhandled error during declui execution: %v", err)
		return 1
	}
	fmt.Printf("declui ended")
	return u.model.result
}

func (u *declui) PrintLines(msgs ...string) {
	if u.program != nil {
		u.program.Send(printLinesMsg(msgs))
	}
}

func (u *declui) NewSpinner() spinner {
	return &spinnerState{program: u.program}
}

type spinnerState struct {
	msg     string
	started time.Time
	program *tea.Program
}

func (s *spinnerState) Start(format string, args ...any) {
	if s.program != nil && s.msg == "" && format != "" {
		s.msg = fmt.Sprintf(format, args...)
		s.program.Send(startSpinnerMsg(s.msg))
	}
}

func (s *spinnerState) Stop(err error) {
	if s.program != nil {
		s.program.Send(stopSpinnerMsg{err: err})
	}
}
