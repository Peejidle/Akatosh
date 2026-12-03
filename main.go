package main

import (
	"flag"
	"fmt"
	"time"
)

var tFlag = flag.Int("t", 10, "countdown length in seconds")

func main() {
	flag.Parse()
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()

	for i := *tFlag; i > 0; i-- {
		fmt.Printf("\r%s", formatTime(i))
		<-ticker.C
	}
	fmt.Println("\rDone!")
}

func formatTime(total int) string {
	minutes := total / 60
	seconds := total % 60
	return fmt.Sprintf("%02d:%02d", minutes, seconds)
}
