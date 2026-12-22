package main

import (
	"fmt"
	"runtime"
	"runtime/debug"
)

func veces(gogc int) uint32 {
	debug.SetGCPercent(gogc)
	runtime.GC()
	var antes, luego runtime.MemStats
	runtime.ReadMemStats(&antes)
	for range 200 {
		basura = make([]byte, 1<<20) // 1 MB cada vez
	}
	runtime.ReadMemStats(&luego)
	return luego.NumGC - antes.NumGC
}

var basura []byte

func main() {
	normal, poco := veces(100), veces(400)
	fmt.Println("con 400 pasa menos veces:", poco < normal)
}
