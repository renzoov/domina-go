package main

import (
	"fmt"
	"runtime"
)

var guarda [1000]*[33]byte

func main() {
	var antes, luego runtime.MemStats
	runtime.ReadMemStats(&antes)
	for i := range guarda {
		guarda[i] = new([33]byte)
	}
	runtime.ReadMemStats(&luego)
	fmt.Println((luego.TotalAlloc-antes.TotalAlloc)/1000, "bytes cada uno")
}
