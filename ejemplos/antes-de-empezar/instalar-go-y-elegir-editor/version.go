package main

import (
	"fmt"
	"runtime"
)

func main() {
	fmt.Println("Este programa corre con", runtime.Version())
}
