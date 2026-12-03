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

func (m Model) init() tea.Cmd {
	return nil
}
