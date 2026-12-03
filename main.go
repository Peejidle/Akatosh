package main

import (
	"flag"
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"
	"github.com/Peejidle/akatosh/internal/tui"
)

var tFlag = flag.Int("t", 10, "countdown length in seconds")

func main() {
	flag.Parse()

	if *tFlag <= 0 {
		fmt.Fprintln(os.Stderr, "Akatosh: -t must be a positive number of seconds")
		os.Exit(1)
	}

	p := tea.NewProgram(tui.NewModel(*tFlag))
	if _, err := p.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "Theres been an error")
		os.Exit(1)
	}
}
