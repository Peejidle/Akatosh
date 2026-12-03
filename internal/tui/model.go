// Package tui implements the Akatosh countdown timer interface.
package tui

import tea "charm.land/bubbletea/v2"

type Model struct {
	secondsLeft int
}

func NewModel(startSeconds int) Model {
	return Model{
		secondsLeft: startSeconds,
	}
}

func (m Model) Init() tea.Cmd {
	return doTick()
}
