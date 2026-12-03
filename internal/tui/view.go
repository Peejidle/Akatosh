package tui

import (
	tea "charm.land/bubbletea/v2"
)

func (m Model) View() tea.View {
	s := "Basic countdown timer\n\n"

	s += formatTime(m.secondsLeft)

	s += "\n\nPress q to quit."

	return tea.NewView(s)
}
