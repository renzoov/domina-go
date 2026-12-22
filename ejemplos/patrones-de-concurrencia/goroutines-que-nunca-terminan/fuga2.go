package main

import (
	"fmt"
	"runtime"
	"time"
)

func pedir() string {
	c := make(chan string)
	go func() {
		time.Sleep(5 * time.Millisecond)
		c <- "tarde"
	}()
	select {
	case r := <-c:
		return r
	case <-time.After(time.Millisecond):
		return "me rindo"
	}
}

func main() {
	time.Sleep(time.Millisecond)
	antes := runtime.NumGoroutine()
	fmt.Println(pedir())
	time.Sleep(20 * time.Millisecond)
	fmt.Println("atrapadas:", runtime.NumGoroutine()-antes)
}
