package main

import (
	"fmt"
	"time"
)

func main() {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()

	for i := 10; i > 0; i-- {
		<-ticker.C
		fmt.Println(i)
	}
	fmt.Println("Done")
}
