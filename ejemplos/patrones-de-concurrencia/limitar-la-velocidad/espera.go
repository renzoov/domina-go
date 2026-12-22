package main

import (
	"context"
	"fmt"
	"time"

	"golang.org/x/time/rate"
)

func main() {
	l := rate.NewLimiter(rate.Every(20*time.Millisecond), 1)
	inicio := time.Now()
	for range 4 {
		if err := l.Wait(context.Background()); err != nil {
			fmt.Println(err)
		}
	}
	fmt.Println("¿al menos 50 ms?", time.Since(inicio) > 50*time.Millisecond)
}
