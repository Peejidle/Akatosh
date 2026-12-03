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
		<-ticker.C
		fmt.Printf("\r%3d", i)
	}
	fmt.Println("\rDone")
}
