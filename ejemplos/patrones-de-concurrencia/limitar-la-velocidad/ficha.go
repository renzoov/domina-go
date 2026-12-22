package main

import (
	"fmt"

	"golang.org/x/time/rate"
)

func main() {
	l := rate.NewLimiter(1, 3) // 1 por segundo, ráfaga de 3
	for i := range 5 {
		fmt.Println(i, l.Allow())
	}
}
