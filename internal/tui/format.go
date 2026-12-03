package tui

import "fmt"

func formatTime(total int) string {
	minutes := total / 60
	seconds := total % 60
	return fmt.Sprintf("%02d:%02d", minutes, seconds)
}
