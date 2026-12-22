package main

import (
	"fmt"
	"runtime"
	"slices"
)

func main() {
	conocido := []string{"windows", "linux", "darwin", "js"}
	fmt.Println(slices.Contains(conocido, runtime.GOOS))
}
