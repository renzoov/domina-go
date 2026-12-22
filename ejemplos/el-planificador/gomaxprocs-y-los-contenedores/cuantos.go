package main

import (
	"fmt"
	"runtime"
)

func main() {
	n := runtime.GOMAXPROCS(0) // 0: solo preguntar
	fmt.Println("al menos uno:", n >= 1)
	fmt.Println("nunca más que núcleos:", n <= runtime.NumCPU())
}
