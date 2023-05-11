// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package ui

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/stopwatch"
	tea "github.com/charmbracelet/bubbletea"
)

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

type printLinesMsg []string

type subcmdFinishedMsg int

type model struct {
	subcmd    Subcommand
	result    int
	output    []string
	spinner   spinner.Model
	stopwatch stopwatch.Model
}

func (m model) Init() tea.Cmd {
	return tea.Batch(
		func() tea.Msg {
			return subcmdFinishedMsg(m.subcmd())
		},
		m.spinner.Tick,
		m.stopwatch.Init())
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case printLinesMsg:
		msgs := []string(msg)
		if len(msgs) > 0 && msgs[0] == "\n" {
			m.output = append(m.output, msgs...)
		} else {
			// Clear up to the last N lines, where N is len(msgs).
			m.output = append(m.output[:min(len(m.output), len(msgs))], msgs...)
		}
	case subcmdFinishedMsg:
		m.result = int(msg)
	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit
		}
	}
	var cmd tea.Cmd
	m.stopwatch, cmd = m.stopwatch.Update(msg)
	return m, cmd
}

func (m model) View() string {
	return "🌿 siso experimental declarative ui " + m.spinner.View() + "\n" + strings.Join(m.output[:], "\n") + "\nElapsed: " + m.stopwatch.View()
}

type declui struct {
	model   model
	program *tea.Program
}

func (u *declui) PrintLines(msgs []string) { //why does this not work proerly if not *
	if u.program != nil {
		u.program.Send(printLinesMsg(msgs))
	}
}

func (u *declui) Run(subcmd Subcommand) int {
	u.model = model{
		subcmd:    subcmd,
		spinner:   spinner.New(spinner.WithSpinner(spinner.Line)),
		stopwatch: stopwatch.NewWithInterval(time.Millisecond),
	}
	u.program = tea.NewProgram(u.model)
	if _, err := u.program.Run(); err != nil {
		fmt.Printf("Unhandled error during declui execution: %v", err)
		return 1
	}
	fmt.Printf("ended")
	return u.model.result
}
