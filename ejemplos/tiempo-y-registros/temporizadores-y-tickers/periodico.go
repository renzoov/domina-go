package main

import (
	"fmt"
	"time"
)

func vigilar(cada time.Duration, salir <-chan struct{}, revisar func()) {
	t := time.NewTicker(cada)
	defer t.Stop()
	for {
		select {
		case <-t.C:
			revisar()
		case <-salir:
			return
		}
	}
}

func main() {
	salir := make(chan struct{})
	n := 0
	vigilar(5*time.Millisecond, salir, func() {
		n++
		if n == 4 {
			close(salir)
		}
	})
	fmt.Println("¿revisó al menos 4 veces?", n >= 4)
}
