package main

import (
	"fmt"
	"runtime"
	"time"
)

func primera(fs ...func() int) int {
	c := make(chan int, len(fs))
	for _, f := range fs {
		go func() { c <- f() }()
	}
	return <-c
}

func main() {
	time.Sleep(time.Millisecond) // deja el reloj en marcha
	antes := runtime.NumGoroutine()
	primera(func() int { return 1 }, func() int { return 2 }, func() int { return 3 })
	time.Sleep(20 * time.Millisecond)
	fmt.Println("fugas:", runtime.NumGoroutine()-antes)
}
