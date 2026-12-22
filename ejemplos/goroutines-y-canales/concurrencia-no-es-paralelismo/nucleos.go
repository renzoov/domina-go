package main

import (
	"fmt"
	"runtime"
)

func main() {
	fmt.Println("¿más de cero?", runtime.NumCPU() > 0)
	fmt.Println("goroutines:", runtime.NumGoroutine())
}
