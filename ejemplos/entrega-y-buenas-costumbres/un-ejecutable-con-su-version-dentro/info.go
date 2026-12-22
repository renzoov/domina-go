package main

import (
	"fmt"
	"runtime/debug"
	"strings"
)

func main() {
	i, ok := debug.ReadBuildInfo()
	if !ok {
		fmt.Println("sin información")
		return
	}
	fmt.Println(strings.HasPrefix(i.GoVersion, "go1."))
	for _, s := range i.Settings {
		if s.Key == "GOARCH" {
			fmt.Println("tengo la arquitectura:", s.Value != "")
		}
	}
}
